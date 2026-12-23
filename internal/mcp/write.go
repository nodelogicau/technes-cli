package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/text/unicode/norm"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// The most that one draft may hold, counted after based_on.
const (
	maxFiles = 100
	maxBytes = 1 << 20
)

// bound are the arguments that no tool takes, because the server sets them or
// nothing here does.
var bound = []string{"author", "harness", "policy", "standing"}

const draftDescription = `Write a skill as the next version of its name, as a draft. Nothing is approved by this.

Before you call it:
- Offer first. Tell the person what the skill would say and what it would rest on, and draft it once they agree or if they have asked for it. A version is never removed, and each is a decision they will be asked to make.
- Look for one that exists, in the skills that are listed and with the query of the technes ` + "`skill`" + ` tool. If one for this exists, draft a new version of it under the same name, not a second skill.
- Look for the reasons before you name them. For each step that is new or changed, search the recorded claims for what it depends on, with any tool you have that searches claims, such as claim_find of particulars. What the person tells you may be recorded already. Name a claim you find only if the step depends on it. With based_on, give again the earlier version's reasons for the steps you keep, unless one was withdrawn; they don't support a new step.
- Give reasons honestly. rests_on names a statement that the steps depend on and that could be withdrawn, such as a claim's id or the URL of the place that states it. drawn_from names a record of what happened, such as a run or a pull request. Each is a reference: never copy what it says, never invent one, and never give a link that grants access, such as one with a token in it. When you have looked and there is none, give [] and tell the person that the reason isn't recorded.
- Leave a skill the person wrote to them. If they wrote it themselves and want it kept as theirs, don't call this tool, which would record this harness as its writer. Find its reasons as you would for a draft, and give them the whole command to run in a terminal, such as technes decide ./renew-cert --rests-on <claim> --no-episodes, with the skill's path and its reason flags (--rests-on or --no-claims, --drawn-from or --no-episodes). decide_ask can't take a directory. If they would sooner have you draft it, it is your draft.

SKILL.md needs frontmatter with name, description, and metadata with technes: "technes/0.1". To change a few files of an earlier version, name it in based_on and give only the files that change, with the reasons again. dry_run checks the draft and writes nothing.

A draft or a trial isn't the person's approval. They give that themselves, by running technes decide in a terminal: give them the command in the result. Where decide_ask can show them the view, they can answer there, once they ask to decide.`

type draftFile struct {
	Path       string `json:"path" jsonschema:"where the file goes in the skill, relative and with / between segments, such as SKILL.md or scripts/run.sh"`
	Text       string `json:"text" jsonschema:"the whole text of the file"`
	Executable *bool  `json:"executable,omitempty" jsonschema:"whether the file can be run (default: as in based_on, else false)"`
}

type draftInput struct {
	Files       []draftFile `json:"files" jsonschema:"the skill's files; with based_on, only those that are new or changed"`
	BasedOn     string      `json:"based_on,omitempty" jsonschema:"a version of the same skill to start from, as <name>/v<n>; its reasons are not carried over"`
	Remove      []string    `json:"remove,omitempty" jsonschema:"paths in based_on to leave out"`
	RestsOn     []string    `json:"rests_on" jsonschema:"references to the statements the skill relies on: those behind each new or changed step, which you search the recorded claims for first, and those behind the steps you keep; [] says that you looked and there is none"`
	DrawnFrom   []string    `json:"drawn_from" jsonschema:"references to records of what happened that the skill was learned from; [] says that there is none"`
	AdaptedFrom []string    `json:"adapted_from,omitempty" jsonschema:"skills this was made from and doesn't replace"`
	Model       string      `json:"model,omitempty" jsonschema:"the model that writes this, if you know it"`
	DryRun      bool        `json:"dry_run,omitempty" jsonschema:"check the draft and give what would be written, and write nothing"`
}

type standingInput struct {
	Version   string `json:"version" jsonschema:"one version, as <name>/v<n>"`
	OnRequest bool   `json:"on_request,omitempty" jsonschema:"true only if the person asked for this in so many words; needed for a version that somebody else drafted"`
	Model     string `json:"model,omitempty" jsonschema:"the model that does this, if you know it"`
}

// wrote is a verb's JSON, with what the person does next.
type wrote struct {
	practice.Written
	Decide string   `json:"decide,omitempty"`
	Notes  []string `json:"notes,omitempty"`
}

// dryRun is what a draft would write.
type dryRun struct {
	DryRun     bool               `json:"dry_run"`
	Valid      bool               `json:"valid"`
	Skill      string             `json:"skill"`
	Digest     string             `json:"digest"`
	Supersedes *string            `json:"supersedes"`
	Breaches   []validate.Finding `json:"breaches"`
	Warnings   []validate.Finding `json:"warnings"`
	Notes      []string           `json:"notes,omitempty"`
}

// registerWriting adds the tools that write.
func (s *Server) registerWriting() {
	no := false
	writes := func() *sdk.ToolAnnotations {
		return &sdk.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no}
	}
	sdk.AddTool(s.srv, &sdk.Tool{Name: "draft", Annotations: writes(), Description: draftDescription},
		func(_ context.Context, req *sdk.CallToolRequest, in draftInput) (*sdk.CallToolResult, any, error) {
			return s.write(func() (any, error) { return s.draft(req, in) }), nil, nil
		})
	for _, t := range []struct{ name, standing, description string }{
		{"trial", "trial", "Put a version that you drafted on trial, so that it can be loaded with the technes `skill` tool and tried. It isn't the person's approval, which they give by running technes decide in a terminal, or in the view that decide_ask shows."},
		{"retire", "retired", "Set aside a version that you drafted. Its files and its history are kept. A version that the person has decided about is theirs to retire, by running technes decide in a terminal, or in the view that decide_ask shows."},
	} {
		sdk.AddTool(s.srv, &sdk.Tool{Name: t.name, Annotations: writes(), Description: t.description},
			func(_ context.Context, req *sdk.CallToolRequest, in standingInput) (*sdk.CallToolResult, any, error) {
				return s.write(func() (any, error) { return s.stand(req, t.standing, in) }), nil, nil
			})
	}
	s.srv.AddReceivingMiddleware(func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			if r, ok := req.(*sdk.CallToolRequest); ok && method == "tools/call" && r.Params != nil {
				if err := checkArguments(r.Params.Name, r.Params.Arguments); err != nil {
					return refusal(err), nil
				}
			}
			return next(ctx, method, req)
		}
	})
}

// checkArguments refuses what the tools' schemas would refuse less plainly: an
// argument that the server sets, and reasons that were forgotten.
func checkArguments(tool string, arguments json.RawMessage) error {
	if !slices.Contains([]string{"draft", "trial", "retire"}, tool) {
		return nil
	}
	var given map[string]json.RawMessage
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &given); err != nil {
			return nil // the schema says what is wrong
		}
	}
	for _, name := range bound {
		if _, ok := given[name]; ok {
			return apperr.Usage("%s takes no %s. The server sets who an act is by, and only the person decides a skill's standing, by running technes decide", tool, name)
		}
	}
	if tool == "draft" {
		for _, name := range []string{"rests_on", "drawn_from"} {
			if v, ok := given[name]; !ok || string(v) == "null" {
				return apperr.Usage("give %s, or [] if there are none: an empty list has to be asked for", name)
			}
		}
	}
	return nil
}

// write runs a tool that writes. What it says names no path of the server's.
func (s *Server) write(f func() (any, error)) *sdk.CallToolResult {
	v, err := f()
	if err != nil {
		return refusal(hide(err, s.o.Root, "the workspace"))
	}
	return result(v)
}

// hide takes a directory's path out of an error's message.
func hide(err error, dir, name string) error {
	if dir == "" || !strings.Contains(err.Error(), dir) {
		return err
	}
	e := apperr.Classify(err)
	return &apperr.Error{Code: e.Code, ErrCode: e.ErrCode, Err: errors.New(strings.ReplaceAll(err.Error(), dir, name))}
}

// source is who an act by this client is by: the workspace's person, and the
// harness that the server was given, else the name that the client gave.
func (s *Server) source(req *sdk.CallToolRequest, w *validate.Workspace, model string) (store.Source, error) {
	harness := strings.TrimSpace(s.o.Harness)
	if c := req.ClientInfo(); harness == "" && c != nil {
		harness = strings.TrimSpace(c.Name)
	}
	if harness == "" {
		return store.Source{}, apperr.Usage("this client gave no name, and an act without a harness could be taken for the person's own. The server has to be started with --harness, or with TECHNES_HARNESS set")
	}
	return store.Source{Author: w.Person, Harness: harness, Model: strings.TrimSpace(model)}, nil
}

func (s *Server) stand(req *sdk.CallToolRequest, standing string, in standingInput) (any, error) {
	w, err := validate.Open(s.o.Root, s.o.Now(), nil)
	if err != nil {
		return nil, err
	}
	by, err := s.source(req, w, in.Model)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(in.Version, "/v") {
		return nil, apperr.Usage("name one version, such as %s/v1", in.Version)
	}
	done, err := store.WriteAct(s.o.Root, s.o.Now, store.ActRequest{
		Skill: in.Version, Standing: standing, Source: by,
		Check: func(w *validate.Workspace, v *validate.Version) error {
			return practice.MayAct(w, v, by, in.OnRequest, "on_request")
		},
	})
	if err != nil {
		return nil, err
	}
	out := wrote{Written: practice.WrittenOf(done)}
	if standing == "trial" {
		out.Decide = decideCommand(done.Version)
	}
	return out, nil
}

func decideCommand(v *validate.Version) string { return "technes decide " + v.Short() }

func (s *Server) draft(req *sdk.CallToolRequest, in draftInput) (any, error) {
	w, err := validate.Open(s.o.Root, s.o.Now(), nil)
	if err != nil {
		return nil, err
	}
	by, err := s.source(req, w, in.Model)
	if err != nil {
		return nil, err
	}
	for _, l := range []struct {
		name string
		refs *[]string
	}{{"rests_on", &in.RestsOn}, {"drawn_from", &in.DrawnFrom}, {"adapted_from", &in.AdaptedFrom}} {
		if err := practice.References(l.name, l.refs); err != nil {
			return nil, err
		}
	}
	var notes []string
	if len(in.RestsOn) == 0 {
		notes = append(notes, "What this skill rests on isn't recorded, so nothing can tell when it stops being true. Tell the person.")
	}
	if len(in.DrawnFrom) == 0 {
		notes = append(notes, "What this skill was learned from isn't recorded. Tell the person.")
	}
	files, err := draftFiles(w, in)
	if err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "technes-draft-")
	if err != nil {
		return nil, hide(err, filepath.Clean(os.TempDir()), "the temporary directory")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	here := func(err error) error {
		return hide(hide(err, dir, "the draft"), filepath.Clean(os.TempDir()), "the temporary directory")
	}
	if err := store.WriteFiles(dir, files); err != nil {
		return nil, here(err)
	}
	r := store.DraftRequest{Dir: dir, RestsOn: in.RestsOn, DrawnFrom: in.DrawnFrom, AdaptedFrom: in.AdaptedFrom, Source: by, Standing: "drafted"}
	if in.DryRun {
		p, err := store.Preview(s.o.Root, s.o.Now, r)
		if err != nil {
			return nil, here(err)
		}
		out := dryRun{DryRun: true, Valid: len(p.Breaches) == 0, Skill: p.Skill, Digest: p.Digest, Breaches: p.Breaches, Warnings: p.Warnings, Notes: notes}
		if p.Supersedes != "" {
			out.Supersedes = &p.Supersedes
		}
		for _, l := range []*[]validate.Finding{&out.Breaches, &out.Warnings} {
			if *l == nil {
				*l = []validate.Finding{}
			}
		}
		return out, nil
	}
	done, err := store.Draft(s.o.Root, s.o.Now, r)
	if err != nil {
		return nil, here(err)
	}
	return wrote{practice.WrittenOf(done), decideCommand(done.Version), notes}, nil
}

// draftFiles gives the files of a draft: those of the version it is based on,
// less those removed, with the files given added or put in their place.
func draftFiles(w *validate.Workspace, in draftInput) ([]validate.File, error) {
	var files []validate.File
	at := func(path string) int {
		return slices.IndexFunc(files, func(f validate.File) bool { return f.Path == path })
	}
	var base *validate.Version
	if in.BasedOn != "" {
		if base = w.Find(in.BasedOn); base == nil {
			return nil, apperr.NotFound("based_on: %s is not a version in the workspace; give one as <name>/v<n>", in.BasedOn)
		}
		if err := store.Unchanged(base); err != nil {
			return nil, err
		}
		var err error
		if files, _, _, err = validate.Files(w.Dir(base)); err != nil {
			return nil, err
		}
		if validate.Digest(files) != *base.Digest {
			return nil, apperr.Refused("the files of %s changed while they were read; try again", base.Short())
		}
		files = slices.DeleteFunc(files, func(f validate.File) bool { return f.Path == store.Marker })
	}
	modes := map[string]os.FileMode{}
	for _, f := range files {
		modes[f.Path] = f.Mode
	}
	for _, p := range in.Remove {
		if _, ok := modes[p]; !ok {
			return nil, apperr.Refused("remove: %q is not a file of based_on that can be left out", p)
		}
		if slices.ContainsFunc(in.Files, func(f draftFile) bool { return f.Path == p }) {
			return nil, apperr.Refused("%q is both in files and in remove", p)
		}
		if i := at(p); i >= 0 {
			files = slices.Delete(files, i, i+1)
		}
	}
	given := map[string]bool{}
	for _, f := range in.Files {
		if err := checkPath(f.Path); err != nil {
			return nil, err
		}
		if given[f.Path] {
			return nil, apperr.Refused("%q is in files more than once", f.Path)
		}
		given[f.Path] = true
		mode := modes[f.Path]
		if f.Executable != nil {
			mode = 0
			if *f.Executable {
				mode = 0o111
			}
		}
		file := validate.File{Path: f.Path, Data: []byte(f.Text), Mode: mode}
		if i := at(f.Path); i >= 0 {
			files[i] = file
		} else {
			files = append(files, file)
		}
	}
	if err := checkClashes(files); err != nil {
		return nil, err
	}
	size := 0
	for _, f := range files {
		size += len(f.Data)
	}
	if len(files) > maxFiles {
		return nil, apperr.Refused("the draft has %d files, and may have %d", len(files), maxFiles)
	}
	if size > maxBytes {
		return nil, apperr.Refused("the draft has %d bytes in all, and may have %d (1 MiB)", size, maxBytes)
	}
	if base != nil {
		if i := at("SKILL.md"); i >= 0 {
			front, err := validate.Frontmatter(files[i].Data)
			if name, ok := front["name"].(string); err == nil && ok && name != base.Name() {
				return nil, apperr.Refused("based_on is a version of %s, and the name in this SKILL.md is %q: based_on takes a version of the same skill", base.Name(), name)
			}
		}
	}
	return files, nil
}

// checkPath refuses a path that isn't plainly inside the skill on every system.
func checkPath(p string) error {
	bad := func(why string) error { return apperr.Refused("the path %q %s", p, why) }
	switch {
	case p == "":
		return bad("is empty")
	case strings.HasPrefix(p, "/"):
		return bad("is absolute; give it relative to the skill's directory")
	case strings.Contains(p, `\`):
		return bad("has a backslash; write / between segments")
	case strings.ContainsFunc(p, unicode.IsControl):
		return bad("has a control character")
	case folded(p) == store.Marker:
		return bad("is the file that draft writes itself, from rests_on and the other reasons")
	}
	for _, segment := range strings.Split(p, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return bad("has an empty, . or .. segment")
		}
	}
	if !filepath.IsLocal(filepath.FromSlash(p)) {
		return bad("can't be used on this system")
	}
	return nil
}

// folded gives a path as a disk sees it that ignores case and Unicode form.
func folded(p string) string {
	return norm.NFC.String(strings.ToLower(strings.ToUpper(norm.NFD.String(p))))
}

// checkClashes refuses files that would replace each other, or whose directories
// would become one, on a disk that ignores case or Unicode form.
func checkClashes(files []validate.File) error {
	type node struct {
		path string // as it was first given
		file bool
	}
	seen := map[string]node{}
	for _, f := range files {
		for i := range len(f.Path) + 1 {
			if i < len(f.Path) && f.Path[i] != '/' {
				continue
			}
			n := node{f.Path[:i], i == len(f.Path)}
			was, ok := seen[folded(n.path)]
			switch {
			case !ok:
				seen[folded(n.path)] = n
			case was.path != n.path:
				return apperr.Refused("the paths %q and %q differ only in case or Unicode form, and are one on some disks", was.path, n.path)
			case was.file || n.file:
				return apperr.Refused("%q can't be both a file and a directory", n.path)
			}
		}
	}
	return nil
}

func refusal(err error) *sdk.CallToolResult {
	e := apperr.Classify(err)
	return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: fmt.Sprintf("%s: %s", e.ErrCode, e.Error())}}}
}
