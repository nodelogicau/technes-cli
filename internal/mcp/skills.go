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
	"slices"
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
	name  string // as the skill tool takes it: the skill's name, or name/vN on trial
	skill string // the version's path
	trial bool
	// drafter is the harness that drafted a version on trial.
	drafter string
	base    string // the URI's path, before a file
	entry   skillEntry
	files   map[string][]byte // by URI
}

// skills reads what is served now.
func (s *Server) skills() ([]*served, error) {
	w, err := validate.Open(s.o.Root, s.o.Now(), nil)
	if err != nil {
		return nil, err
	}
	return s.skillsIn(w)
}

// skillsIn gives what is served from a workspace as it was read.
func (s *Server) skillsIn(w *validate.Workspace) ([]*served, error) {
	return serveAll(w, s.versions(w))
}

// loadable gives what the skill tool loads: what is served, and each version on
// trial unless the server is read-only. The extension lists a trial only with
// Trial, because a host loads what it lists as an ordinary skill.
func (s *Server) loadable(w *validate.Workspace) ([]*served, error) {
	versions := s.versions(w)
	if !s.o.ReadOnly {
		for _, v := range w.Versions {
			if v.Is("trial") && !slices.Contains(versions, v) {
				versions = append(versions, v)
			}
		}
	}
	return serveAll(w, versions)
}

func serveAll(w *validate.Workspace, versions []*validate.Version) ([]*served, error) {
	var out []*served
	for _, v := range versions {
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
	sk := &served{name: v.Name(), skill: v.Skill, base: "standing/" + v.Name(), files: map[string][]byte{}}
	if v.Is("trial") {
		sk.name, sk.trial, sk.drafter, sk.base = v.Short(), true, drafter(v), v.Skill
	}
	sk.entry.URI = uri(sk.base, "SKILL.md")
	for _, f := range files {
		u := uri(sk.base, f.Path)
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
	// A middleware answers for the files as they are at each request.
	// resources/list has only each SKILL.md, for a client without the
	// extension to offer; the extension carries the other files with digests.
	s.srv.AddReceivingMiddleware(func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			if _, ok := req.(*sdk.ListResourcesRequest); ok && method == "resources/list" {
				res, err := s.list()
				if err == nil && s.canShowView(req) {
					res.Resources = append(res.Resources, decideView)
				}
				return res, err
			}
			r, ok := req.(*sdk.ReadResourceRequest)
			if method != "resources/read" || !ok || r.Params == nil || !strings.HasPrefix(r.Params.URI, skillScheme) {
				return next(ctx, method, req)
			}
			return s.read(r.Params.URI)
		}
	})
	return nil
}

// list gives the SKILL.md of each version served now.
func (s *Server) list() (*sdk.ListResourcesResult, error) {
	skills, err := s.skills()
	if err != nil {
		return nil, err
	}
	res := &sdk.ListResourcesResult{Cacheable: fresh(), Resources: []*sdk.Resource{}}
	for _, sk := range skills {
		title, _ := sk.entry.Frontmatter["name"].(string)
		res.Resources = append(res.Resources, &sdk.Resource{
			URI: sk.entry.URI, Name: sk.name, Title: title, Description: describe(sk.entry.Frontmatter),
			MIMEType: "text/markdown", Size: int64(len(sk.files[sk.entry.URI])),
		})
	}
	return res, nil
}

// load answers the skill tool: what a query finds, or the bytes resources/read
// gives for the file, or would give with Trial, with nothing added.
func (s *Server) load(in skillInput) *sdk.CallToolResult {
	refuse := func(format string, args ...any) *sdk.CallToolResult {
		return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: fmt.Sprintf(format, args...)}}}
	}
	switch {
	case in.Skill != "" && in.Query != "":
		return refuse("usage: give skill, to load one, or query, to find some, and not both")
	case in.Query != "" && in.File != "":
		return refuse("usage: file goes with skill, not with query")
	case in.Query != "":
		return s.find(in.Query)
	case in.Skill == "":
		return refuse("usage: give skill, the name of one to load, or query, words to find some by")
	}
	w, err := validate.Open(s.o.Root, s.o.Now(), nil)
	if err != nil {
		return refuse("runtime: %v", err)
	}
	skills, err := s.loadable(w)
	if err != nil {
		return refuse("runtime: %v", err)
	}
	file := in.File
	if file == "" {
		file = "SKILL.md"
	}
	for _, sk := range skills {
		if sk.name != in.Skill {
			continue
		}
		u := uri(sk.base, file)
		data, ok := sk.files[u]
		if !ok {
			return refuse("not_found: %s has no file %s that is served", in.Skill, file)
		}
		if utf8.Valid(data) {
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(data)}}}
		}
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.EmbeddedResource{
			Resource: &sdk.ResourceContents{URI: u, MIMEType: mimeType(u, data), Blob: data}}}}
	}
	return refuse("not_found: no skill %s is served; give query to find those that are", in.Skill)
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
