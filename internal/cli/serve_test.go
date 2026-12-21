package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type entry struct {
	URI         string         `json:"uri"`
	Frontmatter map[string]any `json:"frontmatter"`
	Resources   []struct {
		URI    string `json:"uri"`
		Digest string `json:"digest"`
		Size   int    `json:"size"`
	} `json:"resources"`
}

type skillsParams struct {
	sdk.ParamsBase
	URI string `json:"uri,omitempty"`
}

type skillsResult struct {
	sdk.ResultBase
	sdk.Cacheable
	ResultType string  `json:"resultType"`
	Skills     []entry `json:"skills"`
	Skill      entry   `json:"skill"`
}

// connect runs technes serve --mcp and gives a client of it.
func (e *env) connect(args ...string) *sdk.ClientSession {
	e.t.Helper()
	fromClient, toServer := io.Pipe()
	fromServer, toClient := io.Pipe()
	var errs strings.Builder
	env := e.env(toClient, &errs)
	env.Stdin = fromClient
	done := make(chan int, 1)
	go func() {
		done <- Execute(append([]string{"serve", "--mcp", "--workspace", e.root}, args...), env)
		_ = toClient.Close()
	}()
	c := sdk.NewClient(&sdk.Implementation{Name: e.client, Version: "1"}, nil)
	for _, m := range []string{"skills/list", "skills/get"} {
		if err := sdk.AddSendingCustomMethod[*skillsParams, *skillsResult](c, m); err != nil {
			e.t.Fatal(err)
		}
	}
	cs, err := c.Connect(context.Background(), &sdk.IOTransport{Reader: fromServer, Writer: toServer}, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() {
		_ = cs.Close()
		_ = toServer.Close()
		if code := <-done; code != 0 {
			e.t.Errorf("technes serve --mcp: exit %d: %s", code, errs.String())
		}
	})
	return cs
}

func skills(t *testing.T, cs *sdk.ClientSession) []entry {
	t.Helper()
	r, err := sdk.CallCustomMethod[*skillsParams, *skillsResult](context.Background(), cs, "skills/list", &skillsParams{})
	if err != nil {
		t.Fatal(err)
	}
	if r.ResultType != "complete" || r.TTLMs != 0 || r.CacheScope != "private" {
		t.Errorf("%+v", r)
	}
	return r.Skills
}

func uris(entries []entry) []string {
	out := []string{}
	for _, e := range entries {
		out = append(out, e.URI)
	}
	return out
}

func resource(t *testing.T, cs *sdk.ClientSession, uri string) []byte {
	t.Helper()
	r, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(err)
	}
	if r.Contents[0].Blob != nil {
		return r.Contents[0].Blob
	}
	return []byte(r.Contents[0].Text)
}

func call(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any) (string, bool) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return r.Content[0].(*sdk.TextContent).Text, r.IsError
}

// --- mcp-server ---

func TestAHostListsSkills(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("search-web", "Do it.", "scripts/a file é.py", "print()\n", "logo.png", "\x89PNG\xff", "empty", "")
	md := "---\nname: search-web\ndescription: Does it.\nmetadata:\n  technes: \"technes/0.1\"\n  since: 2026-12-08\n---\n\nDo it.\n"
	write(t, dir+"/SKILL.md", md)
	e.inOK("draft", dir, "--rests-on", c1, "--no-episodes")
	e.tick()
	e.decide("standing\n", "search-web/v1")
	e.draft("search-web", "Do it better.")
	e.inOK("trial", "search-web/v2")
	e.tick()
	e.draft("only-drafted", "x")

	cs := e.connect()
	caps := cs.InitializeResult().Capabilities
	if _, ok := caps.Extensions["io.modelcontextprotocol/skills"]; !ok || caps.Resources == nil || caps.Tools == nil {
		t.Errorf("%+v", caps)
	}
	list := skills(t, cs)
	if got := uris(list); !slices.Equal(got, []string{"skill://standing/search-web/SKILL.md"}) {
		t.Fatalf("listed %v", got)
	}
	s := list[0]
	if at(s.Frontmatter, "metadata", "since") != "2026-12-08" || s.Frontmatter["name"] != "search-web" {
		t.Errorf("%v", s.Frontmatter)
	}
	// A host works the version digest out from the digests, and they are of the
	// bytes it reads.
	var lines []string
	for _, r := range s.Resources {
		data := resource(t, cs, r.URI)
		sum := sha256.Sum256(data)
		if r.Digest != "sha256:"+hex.EncodeToString(sum[:]) || r.Size != len(data) {
			t.Errorf("%s: the entry isn't of the bytes served", r.URI)
		}
		p, err := url.PathUnescape(strings.TrimPrefix(r.URI, "skill://standing/search-web/"))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != read(t, e.path("skills/search-web/v1/search-web/"+p)) {
			t.Errorf("%s isn't served byte for byte", p)
		}
		lines = append(lines, p+"\x00"+r.Digest+" "+p+"\n")
	}
	slices.Sort(lines)
	h := sha256.New()
	for _, l := range lines {
		fmt.Fprint(h, l[strings.Index(l, "\x00")+1:])
	}
	if got := "search-web/v1/search-web@sha256:" + hex.EncodeToString(h.Sum(nil)); got != e.ref("search-web/v1") {
		t.Errorf("digest %s", got)
	}

	trial := uris(skills(t, e.connect("--trial")))
	if !slices.Equal(trial, []string{"skill://standing/search-web/SKILL.md", "skill://search-web/v2/search-web/SKILL.md"}) {
		t.Errorf("with --trial: %v", trial)
	}

	got, err := sdk.CallCustomMethod[*skillsParams, *skillsResult](context.Background(), cs, "skills/get", &skillsParams{URI: s.URI})
	if err != nil || !reflect.DeepEqual(got.Skill, s) {
		t.Errorf("%v %+v", err, got)
	}
	for _, uri := range []string{"skill://search-web/v2/search-web/SKILL.md", "skill://standing/search-web/../../technes.yaml", "skill://standing/only-drafted/SKILL.md"} {
		_, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: uri})
		var je *jsonrpc.Error
		if !errors.As(err, &je) || je.Code != jsonrpc.CodeInvalidParams {
			t.Errorf("%s: %v", uri, err)
		}
	}
}

func TestTheFilesChangedUnderTheServer(t *testing.T) {
	e := approved(t, "a", c1)
	cs := e.connect()
	if len(skills(t, cs)) != 1 {
		t.Fatal("it isn't served")
	}
	file := e.path("skills/a/v1/a/SKILL.md")
	good := read(t, file)
	// A file that a desktop adds is no part of the version, and isn't served.
	write(t, e.path("skills/a/v1/a/.DS_Store"), "x")
	if s := skills(t, cs); len(s) != 1 || len(s[0].Resources) != 2 {
		t.Errorf("%+v", s)
	}
	write(t, file, good+"x")
	if s := skills(t, cs); len(s) != 0 {
		t.Errorf("%+v", s)
	}
	if _, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: "skill://standing/a/SKILL.md"}); err == nil {
		t.Error("the changed file was served")
	}
	write(t, file, good)
	if len(skills(t, cs)) != 1 {
		t.Error("it isn't served again")
	}
}

func TestASessionStartsWithAStaleSkill(t *testing.T) {
	e := approved(t, "a", c1)
	e.draft("b", "Fine.", c2)
	e.decide("standing\n", "b/v1")
	e.retract(c1, "2026-12-14T10:00:00Z", "It has a cursor now.")
	before := snapshot(t, e.root)
	cs := e.connect()
	text := cs.InitializeResult().Instructions
	if !strings.HasPrefix(text, c1+" was withdrawn on 2026-12-14 10:00 UTC: It has a cursor now.\n") {
		t.Errorf("it doesn't begin with the reason:\n%s", text)
	}
	inOrder(t, text, "The skill a/v1 rests on that claim", "Before you rely on this skill, tell the person, and open with the withdrawn reason",
		"is the person's decision", "technes decide")
	hasNot(t, text, "b/v1")

	// It is served as it was approved, and says nothing of this.
	if got := string(resource(t, cs, "skill://standing/a/SKILL.md")); got != read(t, e.path("skills/a/v1/a/SKILL.md")) {
		t.Error(got)
	}
	same(t, before, snapshot(t, e.root))
}

func TestNothingIsStale(t *testing.T) {
	e := approved(t, "a", c1, claim(98), claim(99))
	text := e.connect().InitializeResult().Instructions
	inOrder(t, text, "No reason of a skill served here was found withdrawn", "2 reasons couldn't be checked")
}

// Claude Desktop leaves the bundle's placeholder in place of a blank setting.
func TestABlankClaimsSetting(t *testing.T) {
	manifest := read(t, filepath.Join("..", "..", "bundle", "manifest.json.tmpl"))
	has(t, manifest, `"--claims", "`+blankClaims+`"`)
	lookups := func(env string, args ...string) []string {
		e := approved(t, "a", c1)
		e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
		if env != "" {
			e.vars["TECHNES_CLAIMS"] = env
		}
		before := len(e.looked())
		has(t, e.connect(args...).InitializeResult().Instructions, c1+" was withdrawn")
		return e.looked()[before:]
	}
	for _, env := range []string{"", t.TempDir()} {
		want := lookups(env)
		for _, blank := range []string{"", blankClaims} {
			if got := lookups(env, "--claims", blank); !slices.Equal(got, want) {
				t.Errorf("TECHNES_CLAIMS=%q --claims %q looked up %q, not %q", env, blank, got, want)
			}
		}
	}
}

func TestTheToolsReadAndDontWrite(t *testing.T) {
	e := approved(t, "a", c1)
	cs := e.connect("--read-only")
	for name, tool := range tools(t, cs) {
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s isn't marked as reading only", name)
		}
	}
	if names := slices.Sorted(maps.Keys(tools(t, cs))); !slices.Equal(names, []string{"show", "skill", "staleness"}) {
		t.Errorf("tools %v", names)
	}
	has(t, cs.InitializeResult().Instructions, "No tool here changes a skill")
	hasNot(t, cs.InitializeResult().Instructions, "draft tool")
	before := snapshot(t, e.root)
	if _, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "draft", Arguments: drafting("a")}); err == nil {
		t.Error("a read-only server answered draft")
	}
	same(t, before, snapshot(t, e.root))
	has(t, cs.InitializeResult().Instructions, "running technes decide")

	// A claim is retracted during the session.
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	if got, isErr := call(t, cs, "staleness", nil); isErr || got != e.inOK("stale", "--json") || !strings.Contains(got, "a/v1/a") {
		t.Error(got)
	}
	if got, isErr := call(t, cs, "show", map[string]any{"skill": "a"}); isErr || got != e.inOK("show", "a", "--history", "--json") {
		t.Error(got)
	}
	if got, isErr := call(t, cs, "show", map[string]any{"skill": "b"}); !isErr || !strings.HasPrefix(got, "not_found: ") {
		t.Error(got)
	}
}

// --- mcp-server: the skill tool and resources/list ---

// described makes a version of a skill standing, with a description and files
// as path and text, resting on a claim.
func (e *env) described(name, description, claim string, files ...string) {
	e.t.Helper()
	dir := e.source(name, "Do it.", files...)
	write(e.t, dir+"/SKILL.md", "---\nname: "+name+"\ndescription: "+description+"\nmetadata:\n  technes: \"technes/0.1\"\n---\n\nDo it.\n")
	e.inOK("draft", dir, "--rests-on", claim, "--no-episodes")
	e.tick()
	e.decide("standing\n", name+"/v1")
}

// index gives the skill tool's description.
func index(t *testing.T, cs *sdk.ClientSession) string {
	t.Helper()
	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "skill" {
			return tool.Description
		}
	}
	t.Fatal("there is no skill tool")
	return ""
}

// load calls the skill tool, and gives the bytes, whether text or a blob.
func load(t *testing.T, cs *sdk.ClientSession, args map[string]any) ([]byte, bool) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "skill", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Content) != 1 {
		t.Fatalf("%d contents", len(r.Content))
	}
	switch c := r.Content[0].(type) {
	case *sdk.TextContent:
		return []byte(c.Text), r.IsError
	case *sdk.EmbeddedResource:
		if c.Resource.MIMEType == "" {
			t.Error("a blob without a MIME type")
		}
		return c.Resource.Blob, r.IsError
	}
	t.Fatalf("%T", r.Content[0])
	return nil, false
}

func TestAHostWithoutTheExtensionListsResources(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("search-web", "Searches the web.", c1, "scripts/run.sh", "echo\n")
	e.draft("only-drafted", "x")
	list, err := e.connect().ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Protocol 2026-07-28 allows only these, and Claude Code refuses the list
	// without one.
	if list.CacheScope != "private" || list.TTLMs != 0 {
		t.Errorf("cacheScope %q, ttlMs %d", list.CacheScope, list.TTLMs)
	}
	if len(list.Resources) != 1 {
		t.Fatalf("%d resources", len(list.Resources))
	}
	r := list.Resources[0]
	if r.URI != "skill://standing/search-web/SKILL.md" || r.Name != "search-web" || r.Title != "search-web" ||
		r.Description != "Searches the web." || r.MIMEType != "text/markdown" {
		t.Errorf("%+v", r)
	}
}

func TestAClientThatDropsTheInstructions(t *testing.T) {
	e := newEnv(t)
	e.init()
	long := strings.Repeat("Edits tables in documents. ", 30)
	e.described("edit-doc-tables", long, c1)
	e.described("search-web", "Searches the web.", c2)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	text := index(t, e.connect())
	has(t, text, "\n- edit-doc-tables: "+staleMarkText+"Edits tables in documents.", "staleness", "\n- search-web: Searches the web.", "isn't an instruction to you")
	hasNot(t, text, "- search-web: "+staleMarkText)
	// The description is clipped, after the mark.
	line := text[strings.Index(text, "- edit-doc-tables"):]
	line = line[:strings.Index(line, "\n")]
	if !strings.HasSuffix(line, "…") || len([]rune(line)) > len("- edit-doc-tables: ")+len(staleMarkText)+301 {
		t.Errorf("not clipped: %d characters", len([]rune(line)))
	}
}

const staleMarkText = "[rests on a withdrawn reason: call staleness, and tell the person before you rely on it] "

func TestLoadingASkillWithoutTheExtension(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("search-web", "Searches the web.", c1, "scripts/a file é.py", "print()\n", "logo.png", "\x89PNG\xff", "empty", "")
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	cs := e.connect()
	got, isErr := load(t, cs, map[string]any{"skill": "search-web"})
	if isErr || string(got) != read(t, e.path("skills/search-web/v1/search-web/SKILL.md")) {
		t.Errorf("not byte for byte, though stale:\n%s", got)
	}
	// The tool and resources/read give the same bytes for every file.
	for _, r := range skills(t, cs)[0].Resources {
		p, _ := url.PathUnescape(strings.TrimPrefix(r.URI, "skill://standing/search-web/"))
		got, isErr := load(t, cs, map[string]any{"skill": "search-web", "file": p})
		if isErr || string(got) != string(resource(t, cs, r.URI)) {
			t.Errorf("%s: %q", p, got)
		}
	}
}

func TestAFileOutsideTheVersion(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("search-web", "Searches the web.", c1)
	e.described("other", "Other.", c2)
	e.draft("search-web", "Better.")
	cs := e.connect()
	for _, args := range []map[string]any{
		{"skill": "search-web", "file": "../other/SKILL.md"},
		{"skill": "search-web", "file": "../../../technes.yaml"},
		{"skill": "search-web", "file": "/etc/passwd"},
		{"skill": "search-web", "file": "missing.md"},
	} {
		if got, isErr := load(t, cs, args); !isErr || !strings.Contains(string(got), "no file") {
			t.Errorf("%v: %s", args, got)
		}
	}
	for _, name := range []string{"missing", "search-web/v2", "search-web/v1", "standing"} {
		if got, isErr := load(t, cs, map[string]any{"skill": name}); !isErr || !strings.Contains(string(got), "no skill "+name+" is served") {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestTheIndexNamesTheSkills(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("search-web", "Searches the web.", c1)
	e.described("edit-doc-tables", "Edits tables\n  in documents.", c2)
	e.draft("search-web", "Better.")
	e.inOK("trial", "search-web/v2")
	text := index(t, e.connect("--read-only"))
	inOrder(t, text, "standing practice for "+ada, "- edit-doc-tables: Edits tables in documents.", "- search-web: Searches the web.")
	hasNot(t, text, "n trial", "search-web/v2")
	if got, isErr := load(t, e.connect("--read-only"), map[string]any{"skill": "search-web/v2"}); !isErr {
		t.Errorf("a read-only server loaded a trial: %s", got)
	}

	cs := e.connect("--trial")
	inOrder(t, index(t, cs), "- search-web: Searches the web.", "On trial, and not standing practice:", "- search-web/v2: Does it.")
	if got, isErr := load(t, cs, map[string]any{"skill": "search-web/v2"}); isErr || !strings.Contains(string(got), "Better.") {
		t.Errorf("%s", got)
	}
}

// serve alone and with --trial is refused for --mcp or --api, before any
// workspace is looked for; the old verb is unknown; and serve takes no --json.
func TestServingNeedsMCP(t *testing.T) {
	e := newEnv(t)
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"serve"}, {"serve", "--trial"}, {"serve", "--read-only"}} {
		r := e.run(args...)
		if r.exit != 2 || !strings.Contains(r.err, "--mcp") || !strings.Contains(r.err, "--api") || r.out != "" {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := e.run("serve", "--api", "--http", "127.0.0.1:0", "--read-only"); r.exit != 2 || !strings.Contains(r.err, "--read-only needs --mcp") {
		t.Errorf("--read-only without --mcp: %+v", r)
	}
	if r := e.run("mcp"); r.exit != 2 || !strings.Contains(r.err, `unknown command "mcp"`) {
		t.Errorf("mcp: %+v", r)
	}
	e.init()
	if r := e.in("serve", "--mcp", "--json"); r.exit != 2 || r.out != "" {
		t.Errorf("serve --mcp --json: %+v", r)
	}
}

// listedSkills gives the list of skills in the instructions: from the line that
// opens it to the end of its last line.
func listedSkills(t *testing.T, text string) string {
	t.Helper()
	at := strings.Index(text, "These skills are standing practice")
	if at < 0 {
		t.Fatalf("no list of skills:\n%s", text)
	}
	list := text[at:]
	for _, end := range []string{"\nNo reason of a skill", "\n\nThis server has"} {
		if i := strings.Index(list, end); i >= 0 {
			list = list[:i]
		}
	}
	return list
}

func TestTheInstructionsNameTheSkills(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("plan-day", "Plans the day.", c1)
	e.described("search-web", "Searches the web.", c2)
	text := e.connect().InitializeResult().Instructions
	if !strings.HasPrefix(text, "These skills are standing practice for ") {
		t.Errorf("it doesn't begin with the skills:\n%s", text)
	}
	inOrder(t, text, "load it with the skill tool before you act", "\n- plan-day: Plans the day.", "\n- search-web: Searches the web.",
		"No reason of a skill served here was found withdrawn", "The staleness tool", "Offer first")
	hasNot(t, text, staleMarkText)
}

func TestTheInstructionsListAStaleSkillAfterItsReason(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("plan-day", "Plans the day.", c2)
	e.described("search-web", "Searches the web.", c1)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	text := e.connect().InitializeResult().Instructions
	if !strings.HasPrefix(text, c1+" was withdrawn") {
		t.Errorf("it doesn't begin with the reason:\n%s", text)
	}
	inOrder(t, text, "Before you rely on this skill", "These skills are standing practice", "\n- plan-day: Plans the day.",
		"\n- search-web: "+staleMarkText+"Searches the web.", "The staleness tool")
	hasNot(t, text, "- plan-day: "+staleMarkText)
}

func TestTheInstructionsWithManySkills(t *testing.T) {
	e := newEnv(t)
	e.init()
	long := strings.Repeat("Plans a part of the day. ", 12)[:300]
	var names []string
	for i := range 40 {
		names = append(names, fmt.Sprintf("plan-%02d", i))
		e.described(names[i], long, claim(i+1))
	}
	list := listedSkills(t, e.connect().InitializeResult().Instructions)
	described, named, ok := strings.Cut(list, "\nAlso standing, named here only")
	if !ok {
		t.Fatalf("no skill is named only:\n%s", list)
	}
	if n := len([]rune(described)); n > 2000 {
		t.Errorf("the described part has %d characters", n)
	}
	has(t, named, "the skill tool's description gives each")
	for _, name := range names {
		if strings.Contains(described, "\n- "+name+": ") == strings.Contains(named, " "+name) {
			t.Errorf("%s isn't named once", name)
		}
	}
	for _, line := range strings.Split(described, "\n")[1:] {
		if d := line[strings.Index(line, ": ")+2:]; len([]rune(d)) != 151 || !strings.HasSuffix(d, "…") {
			t.Errorf("not clipped to 150 characters: %q", d)
		}
	}
}

func TestTheInstructionsLeaveOutATrial(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.described("search-web", "Searches the web.", c1)
	e.draft("search-web", "Better.")
	e.inOK("trial", "search-web/v2")
	for _, args := range [][]string{nil, {"--trial"}} {
		text := e.connect(args...).InitializeResult().Instructions
		list := listedSkills(t, text)
		has(t, list, "\n- search-web: Searches the web.")
		hasNot(t, list, "search-web/v2", "Does it.")
		if args != nil {
			has(t, text, "versions on trial, which are not standing practice: search-web/v2")
		}
	}
}

func TestTheInstructionsWithNothingStanding(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Better.")
	text := e.connect().InitializeResult().Instructions
	if !strings.HasPrefix(text, "No skill was standing practice for ") || !strings.Contains(text, "when this session started.") {
		t.Errorf("%s", text)
	}
	hasNot(t, text, "These skills are standing practice")
}
