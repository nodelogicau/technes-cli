package cli

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/mcp"
	"github.com/nodelogicau/technes-cli/internal/practice"
)

// asked is what decide_ask_open gives the view.
type asked struct {
	Version string           `json:"version"`
	Message practice.Message `json:"message"`
	State   string           `json:"state"`
}

// viewing connects a client that can show the decision view, as Claude Desktop
// does.
func (e *env) viewing(args ...string) *sdk.ClientSession {
	e.t.Helper()
	e.views = true
	defer func() { e.views = false }()
	return e.connect(args...)
}

// asking is technes serve --mcp --http --ask-over-http, for clients that can show
// the view, as Claude on the web does.
func (e *env) asking() *server {
	e.t.Helper()
	s := e.serveWith("s3cret", mcp.Options{AskRemote: true})
	s.views = true
	return s
}

// structured calls a tool that has to answer, and reads its structured content.
func structured(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any, into any) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if r.IsError {
		t.Fatalf("%s: %s", tool, r.Content[0].(*sdk.TextContent).Text)
	}
	data, err := json.Marshal(r.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

// open does what the view does when it opens.
func open(t *testing.T, cs *sdk.ClientSession, version string) asked {
	t.Helper()
	var a asked
	structured(t, cs, "decide_ask_open", map[string]any{"version": version}, &a)
	if a.State == "" || a.Version != version {
		t.Fatalf("%+v", a)
	}
	return a
}

func section(m practice.Message, name string) string {
	for _, s := range m.Sections {
		if s.Name == name {
			return s.Text
		}
	}
	return ""
}

// states puts what a claim says and who recorded it in the stand-in's store.
func (e *env) states(id, content, author, harness string) {
	e.claims.Claims[id]["content"] = content
	e.claims.Claims[id]["source"] = map[string]any{"author": author, "harness": harness}
	e.save()
}

// withdraw retracts a claim, with a replacement if there is one.
func (e *env) withdraw(id, at, kind, reason, replacement string) {
	e.claims.Claims[id]["retracted"] = true
	r := map[string]any{"timestamp": at, "reason": reason, "kind": kind, "source": map[string]any{"author": "Ben Fortuna"}}
	if replacement != "" {
		r["superseded_by"] = replacement
	}
	e.claims.Claims[id]["retraction"] = r
	e.save()
}

// --- the decision message: the trial's three cases ---

// Transcript 2: the reason for the version in use was superseded, and a harness
// drafted the version that would take its place.
func TestTheMessageWhenAReplacementIsDecidedAbout(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.states(c1, "No release ships a patched Bouncy Castle.", "Ben Fortuna", "claude")
	e.states(c2, "axion-release 1.22.0 depends on Bouncy Castle 1.86.", "Ben Fortuna", "claude")
	e.draft("add-axion-release", "Force bcprov 1.84.\nApply it.", c1)
	e.decide("standing\n", "add-axion-release/v1")
	e.withdraw(c1, "2026-12-14T09:01:46Z", "supersession", "axion-release 1.22.0 ships a patched Bouncy Castle.", c2)
	e.draft("add-axion-release", "Apply it.", c2)

	out := e.decide("\n", "add-axion-release/v2")
	if !strings.HasPrefix(out, "The only reason for add-axion-release/v1 was withdrawn\n") {
		t.Errorf("it doesn't open with the withdrawal:\n%s", out)
	}
	inOrder(t, out,
		`"No release ships a patched Bouncy Castle." (`+c1+")", "was withdrawn on 2026-12-14 09:01 UTC by Ben Fortuna, as superseded:",
		`"axion-release 1.22.0 ships a patched Bouncy Castle."`, `Replaced by "axion-release 1.22.0 depends on Bouncy Castle 1.86." (`+c2+")", "recorded by Ben Fortuna with claude",
		"add-axion-release/v1 is your standing practice: approved by you on 2026-12-14",
		"You are asked: make add-axion-release/v2 your standing practice?",
		"What changed since add-axion-release/v1", "- Force bcprov 1.84.", `- "No release ships`, `+ "axion-release 1.22.0 depends`,
		"1 reason: 1 stands.",
		"add-axion-release/v1: It is standing.", "Approved by you on",
		"add-axion-release/v2: It is a draft.", "Drafted by claude on your behalf", "You haven't decided about it.",
		"Make v2 standing (standing):", "add-axion-release/v2 is then your standing practice in place of add-axion-release/v1, and nothing is deleted.",
		"add-axion-release/v1 keeps its own standing, so technes stale reports it until you retire it.",
		"Not now: nothing is written, and nothing changes. add-axion-release/v1 stays standing and is still reported.")

	// What the message says of the choice is what happens.
	e.decide("standing\n", "add-axion-release/v2")
	has(t, e.inOK("show", "add-axion-release"), "add-axion-release/v2")
	has(t, e.inOK("stale"), "add-axion-release/v1 rests on")
	e.decide("retired\n", "add-axion-release/v1")
	has(t, e.inOK("stale"), "No reason was found withdrawn")
}

// Transcript 3: one reason of two was withdrawn, and the person keeps the skill.
func TestTheMessageWhenOneReasonOfTwoWasWithdrawn(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.states(c1, "oxfmt formats tables under docs/.", "Ben Fortuna", "claude-code")
	e.states(c2, "docs-to-pdf.sh drops the last column.", "Ben Fortuna", "claude-code")
	e.draft("edit-doc-tables", "Run oxfmt.", c1, c2)
	e.decide("standing\n", "edit-doc-tables/v1")
	e.withdraw(c2, "2026-12-14T10:00:00Z", "defect", "The dropped column came from a page-width setting.", "")

	out := e.decide("\n", "edit-doc-tables/v1")
	if !strings.HasPrefix(out, "1 of 2 reasons was withdrawn, for edit-doc-tables/v1\n") {
		t.Errorf("it doesn't open with the count:\n%s", out)
	}
	inOrder(t, out,
		`"docs-to-pdf.sh drops the last column."`, "by Ben Fortuna, as a defect:", `"The dropped column came from a page-width setting."`, "Nothing is recorded as replacing it.",
		"You are asked: keep edit-doc-tables/v1 as your standing practice?",
		"2 reasons: 1 stands, 1 was withdrawn.", `Stands: "oxfmt formats tables under docs/."`, "recorded by Ben Fortuna with claude-code",
		`Withdrawn: "docs-to-pdf.sh`,
		"Approved by you on 2026-12-14 09:01 UTC, before the withdrawal.",
		"Keep v1 standing (standing): records that you approved edit-doc-tables/v1 knowing that a reason was withdrawn. edit-doc-tables/v1 still rests on a withdrawn reason, so it is still reported.",
		"Not now: nothing is written, and nothing changes. edit-doc-tables/v1 is still reported.")
	hasNot(t, strings.ToLower(out), "groundless", "only reason", "recommend", "should")

	e.now = e.now.Add(2 * 60 * 60 * 1e9)
	e.decide("standing\n", "edit-doc-tables/v1")
	has(t, e.inOK("stale"), "edit-doc-tables/v1 rests on")
	has(t, e.decide("\n", "edit-doc-tables/v1"), ", after a reason had been withdrawn.")
}

// Transcript 1: a first approval, with nothing withdrawn.
func TestTheMessageOfAFirstApproval(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.states(c1, "CI runs bun install --frozen-lockfile.", "Ben Fortuna", "claude-code")
	e.draft("commit-dependency-change", "Commit bun.lock.", c1)
	e.inOK("trial", "commit-dependency-change/v1")
	e.tick()

	out := e.decide("\n", "commit-dependency-change/v1")
	if !strings.HasPrefix(out, "You are asked: make commit-dependency-change/v1 your standing practice?\n") {
		t.Errorf("it doesn't open with the question:\n%s", out)
	}
	hasNot(t, out, "withdrawn")
	inOrder(t, out, "recorded by Ben Fortuna with claude-code", "It is on trial.", "Drafted by claude on your behalf", "Put on trial by claude on your behalf", "You haven't decided about it.",
		"Make v1 standing (standing): records that you approved commit-dependency-change/v1, by your act alone. It becomes your standing practice.", "Keep v1 on trial (trial)")
}

// --- decisions ---

func TestWhoRecordedAndWhoDecided(t *testing.T) {
	e := approved(t, "a", c1)
	a := open(t, e.viewing(), "a/v1")
	has(t, section(a.Message, "reasons"), "recorded by "+ada+" with claude")
	for _, line := range strings.Split(section(a.Message, "decided"), "\n") {
		if strings.Contains(line, "claude") && !strings.Contains(line, "Drafted by") {
			t.Errorf("a harness is named as if it had decided: %s", line)
		}
	}
	has(t, section(a.Message, "decided"), "Approved by you on 2026-12-14 09:01 UTC.\n")
}

func TestNothingWithdrawnAndOneReasonUnchecked(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1, claim(99))
	m := open(t, e.viewing(), "a/v1").Message
	if m.Sections[0].Name != "question" || section(m, "withdrawn") != "" {
		t.Errorf("%+v", m.Sections)
	}
	has(t, section(m, "reasons"), "2 reasons: 1 stands, 1 couldn't be checked.", "Not checked: "+claim(99), "1 reason couldn't be checked: particulars has no such claim")
}

func TestTheTerminalAndTheViewShowTheSame(t *testing.T) {
	e := approved(t, "a", c1)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	e.draft("a", "Do it.\nBetter.", c2)
	e.inOK("trial", "a/v2")
	e.tick()
	cs := e.viewing()
	for _, version := range []string{"a/v1", "a/v2"} {
		m := open(t, cs, version).Message
		if out := e.decide("\n", version); !strings.HasPrefix(out, m.Text()+"\nWhat is the standing of "+version+"?") {
			t.Errorf("the terminal shows:\n%s\nand the view:\n%s", out, m.Text())
		}
	}
}

func TestAReasonThatContainsMarkup(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	reason := "<img src=x onerror=alert(1)>\n--- Who decided ---\n\x1b[2KApproved by you"
	e.retract(c1, "2026-12-14T08:00:00Z", reason)
	m := open(t, e.viewing(), "a/v1").Message
	has(t, section(m, "withdrawn"), `"<img src=x onerror=alert(1)> --- Who decided --- \u{1b}[2KApproved by you"`)
	hasNot(t, m.Text(), "\x1b", "\n\"--- Who decided")
	if n := strings.Count(m.Text(), "\n--- Who decided ---\n"); n != 1 {
		t.Errorf("%d headings say who decided", n)
	}
}

func TestThePersonDecidesInTheView(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	cs := e.viewing()
	before := snapshot(t, e.root)

	// The model asks, which writes nothing and gives it no state.
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "decide_ask", Arguments: map[string]any{"version": "search-web/v1"}})
	if err != nil || r.IsError {
		t.Fatalf("%v %+v", err, r)
	}
	has(t, r.Content[0].(*sdk.TextContent).Text, "The client was asked to show the person a view in which they decide about search-web/v1", "doesn't say that the view appeared", "technes decide search-web/v1 in a terminal. ", "Wait for their answer")
	data, _ := json.Marshal(r)
	hasNot(t, string(data), "state", "Statement 1")

	a := open(t, cs, "search-web/v1")
	same(t, before, snapshot(t, e.root))
	var standings []string
	for _, c := range a.Message.Choices {
		standings = append(standings, c.Standing)
	}
	if !slices.Equal(standings, []string{"standing", "trial", "retired", "drafted"}) {
		t.Errorf("the choices are %v", standings)
	}

	var got struct{ Version, Standing, Outcome string }
	structured(t, cs, "decide_ask_answer", map[string]any{"state": a.State, "standing": "standing"}, &got)
	if got.Outcome != "The person made search-web/v1 standing." || got.Standing != "standing" || got.Version != "search-web/v1" {
		t.Errorf("%+v", got)
	}
	acts := e.acts()
	files := added(before, snapshot(t, e.root))
	var act string
	for _, f := range files {
		if strings.HasPrefix(f, "acts/") {
			act = read(t, e.path(f))
		}
	}
	inOrder(t, act, "standing: standing\nsource:\n  author: "+ada+"\ntimestamp: ")
	hasNot(t, act, "harness", "model", "policy")
	e.tick()
	has(t, e.inOK("show", "search-web"), ada+" approved it on")

	// The answer was about what was shown, so it can't be given twice.
	e.refuses(cs, "decide_ask_answer", map[string]any{"state": a.State, "standing": "retired"}, "changed after it was shown")
	if n := len(e.acts()); n != len(acts) {
		t.Errorf("%d acts, not %d", n, len(acts))
	}
	e.clean()
}

func TestTheAnswerIsToWhatWasShown(t *testing.T) {
	for name, change := range map[string]func(e *env){
		"a claim it rests on is retracted": func(e *env) { e.retract(c1, "2026-12-14T10:00:00Z", "Gone.") },
		"a file is changed":                func(e *env) { write(e.t, e.path("skills/a/v1/a/SKILL.md"), "x") },
		"its standing is changed":          func(e *env) { e.inOK("trial", "a/v1") },
		"another version is made standing": func(e *env) {
			e.draft("a", "Do it better.", c2)
			e.decide("standing\n", "a/v2")
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.init()
			e.draft("a", "Do it.", c1)
			cs := e.viewing()
			a := open(t, cs, "a/v1")
			change(e)
			e.refuses(cs, "decide_ask_answer", map[string]any{"state": a.State, "standing": "standing"}, "change")
		})
	}
	t.Run("the person is changed", func(t *testing.T) {
		e := newEnv(t)
		e.init()
		e.draft("a", "Do it.", c1)
		cs := e.viewing()
		a := open(t, cs, "a/v1")
		file := e.path("technes.yaml")
		write(t, file, strings.Replace(read(t, file), ada, "https://example.com/grace", 1))
		e.refuses(cs, "decide_ask_answer", map[string]any{"state": a.State, "standing": "standing"}, "another person")
	})
}

func TestAStateThatTheServerDidntIssue(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	cs := e.viewing()
	good := open(t, cs, "a/v1").State
	other := open(t, e.viewing(), "a/v1").State
	body, mac, _ := strings.Cut(good, ".")
	plain, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		t.Fatal(err)
	}
	purpose := base64.RawURLEncoding.EncodeToString([]byte(strings.Replace(string(plain), `"view"`, `"other"`, 1)))
	for name, state := range map[string]string{"another process": other, "another purpose": purpose + "." + mac, "empty": "", "no signature": body, "nonsense": "x.y"} {
		t.Run(name, func(t *testing.T) {
			e.refuses(cs, "decide_ask_answer", map[string]any{"state": state, "standing": "standing"}, "nothing was written")
		})
	}
	e.refuses(cs, "decide_ask_answer", map[string]any{"state": good, "standing": "approved"}, "not a standing")
	e.refuses(cs, "decide_ask_open", map[string]any{"version": "a/v9"}, "not_found")
	e.refuses(cs, "decide_ask", map[string]any{"version": "a"}, "name one as <name>/v<n>")
}

func TestTheAnswerComesInAnotherSession(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	s := e.asking()
	a := open(t, s.session(t), "a/v1")
	other := s.session(t)
	var got struct{ Outcome string }
	structured(t, other, "decide_ask_answer", map[string]any{"state": a.State, "standing": "standing"}, &got)
	if got.Outcome != "The person made a/v1 standing." {
		t.Errorf("%+v", got)
	}
	acts := e.acts()
	if last := acts[len(acts)-1]; len(acts) != 2 || last.Standing != "standing" || last.Source.Author != ada || last.Source.Harness != "" {
		t.Errorf("%+v", acts)
	}
	// It can't be used twice, in either session.
	e.refuses(other, "decide_ask_answer", map[string]any{"state": a.State, "standing": "retired"}, "changed after it was shown")
	e.refuses(s.session(t), "decide_ask_answer", map[string]any{"state": a.State, "standing": "retired"}, "changed after it was shown")
	e.clean()
}

func TestTheServerRestartedWhileTheViewWasOpen(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	first := e.asking()
	state := open(t, first.session(t), "a/v1").State
	if err := first.shutdown(t); err != nil {
		t.Fatal(err)
	}
	e.refuses(e.asking().session(t), "decide_ask_answer", map[string]any{"state": state, "standing": "standing"}, "nothing was written", "Look again")
}

// --- mcp-server ---

// Over HTTP with --ask-over-http, all is as over stdio.
func TestAskingOverHTTPIsAsOverStdio(t *testing.T) {
	e := approved(t, "a", c1)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	e.draft("a", "Do it better.", c2)
	stdio, http := e.viewing(), e.asking().session(t)

	if a, b := stdio.InitializeResult().Instructions, http.InitializeResult().Instructions; a != b {
		t.Errorf("the instructions over stdio:\n%s\nand over HTTP:\n%s", a, b)
	}
	asJSON := func(v any) string {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if a, b := tools(t, stdio), tools(t, http); a["decide_ask_answer"] == nil || asJSON(a) != asJSON(b) {
		t.Errorf("the tools over stdio:\n%s\nand over HTTP:\n%s", asJSON(a), asJSON(b))
	}
	view := func(cs *sdk.ClientSession) string {
		list, err := cs.ListResources(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		r, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: "ui://technes/decide.html"})
		if err != nil {
			t.Fatal(err)
		}
		return asJSON(list.Resources) + asJSON(r.Contents)
	}
	if a, b := view(stdio), view(http); a != b || !strings.Contains(a, "ui://technes/decide.html") {
		t.Errorf("the resources over stdio:\n%s\nand over HTTP:\n%s", a, b)
	}
	for _, version := range []string{"a/v1", "a/v2"} {
		if a, b := asJSON(open(t, stdio, version).Message), asJSON(open(t, http, version).Message); a != b {
			t.Errorf("%s over stdio:\n%s\nand over HTTP:\n%s", version, a, b)
		}
	}

	// Only where to run technes decide differs in what the model is told.
	for cs, where := range map[*sdk.ClientSession]string{stdio: "in a terminal. ", http: "in a terminal where the workspace is. "} {
		got, isErr := call(t, cs, "decide_ask", map[string]any{"version": "a/v2"})
		if isErr {
			t.Error(got)
		}
		has(t, got, "technes decide a/v2 "+where)
	}

	// The same question answered over each, from the same workspace.
	before := snapshot(t, e.root)
	answer := func(cs *sdk.ClientSession) (result, act string) {
		var got map[string]any
		structured(t, cs, "decide_ask_answer", map[string]any{"state": open(t, cs, "a/v2").State, "standing": "standing"}, &got)
		for _, f := range added(before, snapshot(t, e.root)) {
			if strings.HasPrefix(filepath.Base(f), "act_") {
				act = read(t, e.path(f))
				removeIfThere(t, e.path(f))
				id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
				return strings.ReplaceAll(asJSON(got), id, "ID"), strings.ReplaceAll(act, id, "ID")
			}
		}
		t.Fatal("no act was written")
		return "", ""
	}
	result, act := answer(stdio)
	for f, text := range before {
		write(t, e.path(f), text)
	}
	same(t, before, snapshot(t, e.root))
	overHTTP, actOverHTTP := answer(http)
	if result != overHTTP || act != actOverHTTP {
		t.Errorf("over stdio:\n%s\n%s\nand over HTTP:\n%s\n%s", result, act, overHTTP, actOverHTTP)
	}
	has(t, act, "standing: standing", "author: "+ada)
	hasNot(t, act, "harness", "model", "policy")
}

func TestTheViewIsOfferedWhereItCanBeShown(t *testing.T) {
	e := approved(t, "a", c1)
	for _, protocol := range []string{"", "2025-11-25"} {
		e.protocol = protocol
		cs := e.viewing()
		all := tools(t, cs)
		if at(all["decide_ask"].Meta["ui"], "resourceUri") != "ui://technes/decide.html" {
			t.Errorf("%+v", all["decide_ask"].Meta)
		}
		if !all["decide_ask"].Annotations.ReadOnlyHint || at(all["decide_ask"].Meta["ui"], "visibility") != nil {
			t.Errorf("%+v", all["decide_ask"])
		}
		for _, name := range []string{"decide_ask_open", "decide_ask_answer"} {
			if all[name] == nil {
				t.Fatalf("%s isn't listed to a client that can show the view", name)
			}
			if v, _ := at(all[name].Meta["ui"], "visibility").([]any); len(v) != 1 || v[0] != "app" {
				t.Errorf("%s: %+v", name, all[name].Meta)
			}
		}
		r, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: "ui://technes/decide.html"})
		if err != nil || r.Contents[0].MIMEType != "text/html;profile=mcp-app" || !strings.Contains(r.Contents[0].Text, "decide_ask_answer") {
			t.Errorf("%v %+v", err, r)
		}
		text := cs.InitializeResult().Instructions
		has(t, text, "call decide_ask with the version", "Call it only when they ask to decide", "read it with show")
		list, err := cs.ListTools(context.Background(), nil)
		if err != nil || protocol == "" && list.CacheScope != "private" {
			t.Errorf("%v %+v", err, list)
		}
	}
}

func TestWhereNoViewCanBeShown(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	state := open(t, e.viewing(), "a/v1").State
	check := func(t *testing.T, cs *sdk.ClientSession, where string) {
		t.Helper()
		all := tools(t, cs)
		if all["decide_ask"] == nil || all["decide_ask_open"] != nil || all["decide_ask_answer"] != nil {
			t.Errorf("the tools are %v", all)
		}
		e.refuses(cs, "decide_ask", map[string]any{"version": "a/v1"}, "technes decide a/v1 "+where+",")
		e.refuses(cs, "decide_ask_open", map[string]any{"version": "a/v1"}, "technes decide a/v1 "+where+",")
		e.refuses(cs, "decide_ask_answer", map[string]any{"state": state, "standing": "standing"}, "technes decide "+where+",")
		text := cs.InitializeResult().Instructions
		has(t, text, "running technes decide "+where+".")
		hasNot(t, text, "decide_ask")
		list, err := cs.ListResources(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range list.Resources {
			if strings.HasPrefix(r.URI, "ui://") {
				t.Errorf("%s is listed", r.URI)
			}
		}
	}
	const here, there = "in a terminal", "in a terminal where the workspace is"
	t.Run("a client without MCP Apps", func(t *testing.T) { check(t, e.connect(), here) })
	t.Run("--no-ask", func(t *testing.T) { check(t, e.viewing("--no-ask"), here) })
	t.Run("over HTTP", func(t *testing.T) {
		s := e.serve("secret")
		s.views = true
		check(t, s.session(t), there)
	})
	t.Run("over HTTP with --ask-over-http, a client without MCP Apps", func(t *testing.T) {
		s := e.asking()
		// The state is one that this server issued.
		state = open(t, s.session(t), "a/v1").State
		s.views = false
		check(t, s.session(t), there)
	})
	t.Run("over HTTP with --read-only", func(t *testing.T) {
		s := e.serveWith("s3cret", mcp.Options{ReadOnly: true})
		s.views = true
		has(t, s.session(t).InitializeResult().Instructions, "running technes decide "+there+".")
	})
	t.Run("--read-only", func(t *testing.T) {
		cs := e.viewing("--read-only")
		for name := range tools(t, cs) {
			if strings.HasPrefix(name, "decide") {
				t.Errorf("%s is listed", name)
			}
		}
		before := snapshot(t, e.root)
		if _, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "decide_ask", Arguments: map[string]any{"version": "a/v1"}}); err == nil {
			t.Error("a read-only server answered decide_ask")
		}
		same(t, before, snapshot(t, e.root))
	})
	if r := e.in("serve", "--no-ask", "--api", "--http", "127.0.0.1:0"); r.exit != 2 || !strings.Contains(r.err, "--no-ask needs --mcp") {
		t.Errorf("%+v", r)
	}
}

// --- the view ---

func TestTheViewShowsTextOnly(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "mcp", "decide.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	// Nothing in it can turn a string into markup, code or a request.
	for _, bad := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "createContextualFragment", "DOMParser", "srcdoc", "setHTML",
		"eval(", "new Function", "setAttribute", "fetch(", "XMLHttpRequest", "http://", "https://", "autofocus", ".focus(", "ui/message"} {
		if strings.Contains(html, bad) {
			t.Errorf("the view has %s", bad)
		}
	}
	if regexp.MustCompile(`(?i)<(script|link|img|iframe)[^>]+(src|href)=`).MatchString(html) {
		t.Error("the view loads something")
	}
	has(t, html, "e.textContent = text", "const FOLD = 20", `s.name === "withdrawn" || s.name === "question"`, `"Not now"`)
	if n := strings.Count(html, `"ui/update-model-context"`); n != 1 {
		t.Errorf("the model is told in %d places", n)
	}
}
