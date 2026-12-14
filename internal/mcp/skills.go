// Origin: nodelogicau/particulars-cli internal/mcp/skills.go @ f92bd66
// (skills/list, skills/get and resources/read of skill:// URIs; the skills are
// read from the workspace at each request, and have many files)

package mcp

import (
	"context"
	"fmt"
	"mime"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

const (
	skillsExtension = "io.modelcontextprotocol/skills"
	skillScheme     = "skill://"
)

type skillResource struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int    `json:"size"`
}

type skillEntry struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []skillResource `json:"resources"`
}

type listSkillsParams struct {
	sdk.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

type listSkillsResult struct {
	sdk.ResultBase
	sdk.Cacheable
	ResultType string       `json:"resultType"`
	Skills     []skillEntry `json:"skills"`
}

type getSkillParams struct {
	sdk.ParamsBase
	URI string `json:"uri"`
}

type getSkillResult struct {
	sdk.ResultBase
	sdk.Cacheable
	ResultType string     `json:"resultType"`
	Skill      skillEntry `json:"skill"`
}

// served is one version as it is served: its entry, and the bytes the entry's
// digests cover.
type served struct {
	entry skillEntry
	files map[string][]byte // by URI
}

// skills reads what is served now.
func (s *Server) skills() ([]*served, error) {
	w, err := validate.Open(s.o.Root, s.o.Now(), nil)
	if err != nil {
		return nil, err
	}
	var out []*served
	for _, v := range s.versions(w) {
		sk, err := serve(w, v)
		if err == errNotServed {
			continue
		} else if err != nil {
			return nil, err
		}
		out = append(out, sk)
	}
	return out, nil
}

// serve reads a version's files once, and serves them only if they are those its
// standing is for.
func serve(w *validate.Workspace, v *validate.Version) (*served, error) {
	files, problems, _, err := validate.Files(w.Dir(v))
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 || v.Digest == nil || validate.Digest(files) != *v.Digest {
		return nil, errNotServed
	}
	base := "standing/" + v.Name()
	if v.Is("trial") {
		base = v.Skill
	}
	sk := &served{files: map[string][]byte{}, entry: skillEntry{URI: uri(base, "SKILL.md")}}
	for _, f := range files {
		u := uri(base, f.Path)
		sk.files[u] = f.Data
		sk.entry.Resources = append(sk.entry.Resources, skillResource{u, f.Digest(), len(f.Data)})
		if f.Path == "SKILL.md" {
			if sk.entry.Frontmatter, err = validate.Frontmatter(f.Data); err != nil {
				return nil, errNotServed // no host could load it
			}
		}
	}
	if sk.entry.Frontmatter == nil {
		return nil, errNotServed
	}
	return sk, nil
}

func uri(base, file string) string {
	segments := strings.Split(base+"/"+file, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return skillScheme + strings.Join(segments, "/")
}

// fresh says that a result isn't to be kept: a file or a standing can change at
// any time, and what is read is the person's own.
func fresh() sdk.Cacheable { return sdk.Cacheable{TTLMs: 0, CacheScope: "private"} }

func invalidParams(format string, args ...any) error {
	return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf(format, args...)}
}

func (s *Server) registerSkills() error {
	if err := sdk.AddReceivingCustomMethod(s.srv, "skills/list", func(context.Context, *sdk.ServerSession, *listSkillsParams) (*listSkillsResult, error) {
		skills, err := s.skills()
		if err != nil {
			return nil, err
		}
		res := &listSkillsResult{Cacheable: fresh(), ResultType: "complete", Skills: []skillEntry{}}
		for _, sk := range skills {
			res.Skills = append(res.Skills, sk.entry)
		}
		return res, nil
	}); err != nil {
		return err
	}
	if err := sdk.AddReceivingCustomMethod(s.srv, "skills/get", func(_ context.Context, _ *sdk.ServerSession, p *getSkillParams) (*getSkillResult, error) {
		skills, err := s.skills()
		if err != nil {
			return nil, err
		}
		for _, sk := range skills {
			if sk.entry.URI == p.URI {
				return &getSkillResult{Cacheable: fresh(), ResultType: "complete", Skill: sk.entry}, nil
			}
		}
		return nil, invalidParams("No skill is served at %s", p.URI)
	}); err != nil {
		return err
	}
	// A middleware answers for the files, so they stay out of resources/list.
	s.srv.AddReceivingMiddleware(func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			r, ok := req.(*sdk.ReadResourceRequest)
			if method != "resources/read" || !ok || r.Params == nil || !strings.HasPrefix(r.Params.URI, skillScheme) {
				return next(ctx, method, req)
			}
			return s.read(r.Params.URI)
		}
	})
	return nil
}

func (s *Server) read(uri string) (sdk.Result, error) {
	skills, err := s.skills()
	if err != nil {
		return nil, err
	}
	for _, sk := range skills {
		data, ok := sk.files[uri]
		if !ok {
			continue
		}
		c := &sdk.ResourceContents{URI: uri, MIMEType: mimeType(uri, data)}
		if utf8.Valid(data) {
			c.Text = string(data)
		} else {
			c.Blob = data
		}
		return &sdk.ReadResourceResult{Cacheable: fresh(), Contents: []*sdk.ResourceContents{c}}, nil
	}
	return nil, invalidParams("No skill file is served at %s", uri)
}

func mimeType(uri string, data []byte) string {
	ext := path.Ext(uri)
	if ext == ".md" {
		return "text/markdown"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	if utf8.Valid(data) {
		return "text/plain"
	}
	return "application/octet-stream"
}
