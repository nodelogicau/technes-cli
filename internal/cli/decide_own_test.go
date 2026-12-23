package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

// decideOwn answers as the person about a skill they wrote, and moves the clock
// on.
func (e *env) decideOwn(answer any, args ...string) result {
	e.t.Helper()
	e.terminal = true
	switch a := answer.(type) {
	case string:
		e.stdin = strings.NewReader(a)
	case *answering:
		e.stdin = a
	}
	defer func() { e.terminal, e.stdin = false, strings.NewReader("") }()
	r := e.in(append([]string{"decide"}, args...)...)
	e.tick()
	return r
}

func (e *env) decideOwnOK(answer string, args ...string) string {
	e.t.Helper()
	r := e.decideOwn(answer, args...)
	if r.exit != 0 {
		e.t.Fatalf("technes decide %v: exit %d\n%s%s", args, r.exit, r.out, r.err)
	}
	return r.out
}

func (e *env) workspace() *validate.Workspace {
	e.t.Helper()
	w, err := validate.Open(e.root, e.now, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	return w
}

// --- decisions ---

func TestAHarnessRunsDecideOnADirectory(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.stdin = strings.NewReader("standing\n")
	e.refused([]string{"decide", e.source("renew-cert", "Renew it."), "--no-claims", "--no-episodes"}, "at a terminal")
}

func TestAFirstVersionMadeStanding(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.", "run.sh", "echo renew\n")
	mine := snapshot(t, dir)
	out := e.decideOwnOK("standing\n", dir, "--no-claims", "--no-episodes")
	inOrder(t, out, "You are asked: make renew-cert/v1 your standing practice?", "--- SKILL.md ---", "| Renew it.",
		"run.sh (11 bytes)", "They are in your directory "+filepath.Clean(dir),
		"renew-cert/v1: It would be the next version of renew-cert, from "+filepath.Clean(dir), "records you as having written it",
		"have the harness draft it", "Make v1 standing (standing)", "Put v1 on trial (trial)", "Add v1 as a draft (drafted)",
		"Not now: nothing is written, and renew-cert/v1 isn't added.", "Each of these answers is your decision, drafted included",
		"What is the standing of renew-cert/v1? Type standing, trial or drafted in full", "renew-cert/v1 is now standing, by your own act")
	hasNot(t, out, "(retired)", "back to")
	same(t, mine, snapshot(t, dir))
	if got := read(t, e.path("skills/renew-cert/v1/renew-cert/run.sh")); got != "echo renew\n" {
		t.Error(got)
	}
	v := e.workspace().Find("renew-cert/v1")
	if len(v.Acts) != 1 || v.Acts[0].Standing != "standing" || v.Acts[0].Author != ada || v.Acts[0].Harness != "" || v.Acts[0].Model != "" || v.Decision != v.Acts[0] {
		t.Errorf("the acts are %+v", v.Acts)
	}
	has(t, e.inOK("show", "renew-cert"), ada+" approved it on")
	e.clean()
}

func TestALaterVersionOfTheirOwn(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.decideOwnOK("standing\n", e.source("renew-cert", "One.\nTwo."), "--no-claims", "--no-episodes")
	v1 := e.workspace().Find("renew-cert/v1")
	out := e.decideOwnOK("trial\n", e.source("renew-cert", "One.\nTwo, now."), "--rests-on", c1, "--no-episodes")
	inOrder(t, out, "What changed since renew-cert/v1", "- Two.\n+ Two, now.", "Reasons:\n+ \"Statement 1.\"", "renew-cert/v2 is now trial")
	v2 := e.workspace().Find("renew-cert/v2")
	if want := v1.Skill + "@" + *v1.Digest; len(v2.Supersedes) != 1 || v2.Supersedes[0] != want {
		t.Errorf("v2 supersedes %v, want %s", v2.Supersedes, want)
	}
	e.clean()
}

func TestThePersonPressesReturnAboutTheirOwn(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.")
	before := snapshot(t, e.root)
	for _, answer := range []string{"\n", "retired\n", "standing"} {
		out := e.decideOwnOK(answer, dir, "--no-claims", "--no-episodes")
		has(t, out, "Nothing was written, and renew-cert/v1 isn't added.")
		same(t, before, snapshot(t, e.root))
	}
	left, _ := filepath.Glob(filepath.Join(os.TempDir(), "technes-preview-*"))
	if len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestTheirSkillIsntValid(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.")
	file := filepath.Join(dir, "SKILL.md")
	write(t, file, strings.Replace(read(t, file), "Does it.", strings.Repeat("x", 1025), 1))
	before := snapshot(t, e.root)
	r := e.decideOwn("standing\n", dir, "--no-claims", "--no-episodes")
	if r.exit != 2 || !strings.Contains(r.err, "description") {
		t.Errorf("%+v", r)
	}
	hasNot(t, r.out, "What is the standing")
	same(t, before, snapshot(t, e.root))
}

func TestAReasonGivenOnTheCommandLine(t *testing.T) {
	e := newEnv(t)
	e.init()
	missing := claim(99)
	out := e.decideOwnOK("\n", e.source("renew-cert", "Renew it."), "--rests-on", missing, "--no-episodes")
	has(t, out, "Not checked: "+missing, "1 reason couldn't be checked")
	hasNot(t, out, "Statement")
}

func TestADirectoryIsWrittenAsAPath(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	here := t.TempDir()
	t.Chdir(here)
	write(t, filepath.Join(here, "search-web", "v1", "SKILL.md"), "---\nname: v1\n---\n")
	has(t, e.decide("\n", "search-web/v1"), "Drafted by claude on your behalf", "Nothing was written about search-web/v1")

	write(t, filepath.Join(here, "renew-cert", "SKILL.md"), "x")
	e.terminal = true
	r := e.in("decide", "renew-cert")
	e.terminal = false
	if r.exit != 3 || !strings.Contains(r.err, "technes decide ./renew-cert") {
		t.Errorf("%+v", r)
	}

	for arg, want := range map[string]bool{
		"./a": true, "../a": true, ".": true, "..": true, "/a": true, "a/v1": false, "a": false, ".a": false, "...": false,
	} {
		if isPath(arg, false) != want {
			t.Errorf("%q: want %v", arg, want)
		}
	}
	for arg, want := range map[string]bool{
		`.\a`: true, `..\a`: true, `C:\a`: true, `\a`: true, `a\v1`: false, "a/v1": false, "./a": true,
	} {
		if isPath(arg, true) != want {
			t.Errorf("windows %q: want %v", arg, want)
		}
	}
}

func TestTheirReasonsAreGivenOrDeclined(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.")
	e.terminal = true
	for _, args := range [][]string{{dir}, {dir, "--no-claims"}, {dir, "--rests-on", c1, "--no-claims", "--no-episodes"}} {
		e.refused(append([]string{"decide"}, args...), "--")
	}
	r := e.in("decide", dir)
	has(t, r.err, "an empty list has to be asked for")
	hasNot(t, r.out, "What is the standing")

	e.terminal = false
	e.decideOwnOK("drafted\n", dir, "--no-claims", "--no-episodes")
	e.terminal = true
	e.refused([]string{"decide", "renew-cert/v1", "--rests-on", c1}, "a version's reasons never change")
	e.refused([]string{"decide", "--no-claims"}, "a version's reasons never change")
	e.terminal = false
}

func TestTheirSkillIsEditedWhileItIsShown(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.")
	before := snapshot(t, e.root)
	r := e.decideOwn(&answering{func() { write(t, filepath.Join(dir, "SKILL.md"), read(t, filepath.Join(dir, "SKILL.md"))+"More.\n") }, strings.NewReader("standing\n")},
		dir, "--no-claims", "--no-episodes")
	if r.exit != 2 || !strings.Contains(r.err, "files in "+dir+" changed") {
		t.Errorf("%+v", r)
	}
	same(t, before, snapshot(t, e.root))
}

func TestAHarnessDraftsTheSameSkillMeanwhile(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("renew-cert", "Renew it.")
	r := e.decideOwn(&answering{func() { e.draft("renew-cert", "Another.") }, strings.NewReader("standing\n")},
		dir, "--no-claims", "--no-episodes")
	if r.exit != 2 || !strings.Contains(r.err, "another version of renew-cert was added") {
		t.Errorf("%+v", r)
	}
	w := e.workspace()
	if len(w.Skill("renew-cert")) != 1 || w.Find("renew-cert/v1").Decision != nil {
		t.Error("something was written")
	}
}

func TestThePersonLeavesTheirOwnDrafted(t *testing.T) {
	e := newEnv(t)
	e.init()
	out := e.decideOwnOK("drafted\n", e.source("renew-cert", "Renew it."), "--no-claims", "--no-episodes")
	has(t, out, "renew-cert/v1 is now drafted", "To decide about it later, run technes decide renew-cert/v1")
	for _, args := range [][]string{{"trial", "renew-cert/v1"}, {"trial", "renew-cert/v1", "--on-request"}, {"retire", "renew-cert/v1", "--on-request"}} {
		e.refused(args, "has decided about renew-cert/v1")
	}
	has(t, e.decide(""), "Nothing is waiting for a decision.")
	e.clean()
}

func TestTheirOwnWouldTakeThePlaceOfOneInUse(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.decideOwnOK("standing\n", e.source("renew-cert", "Renew it."), "--no-claims", "--no-episodes")
	out := e.decideOwnOK("\n", e.source("renew-cert", "Renew it, now."), "--no-claims", "--no-episodes")
	inOrder(t, out, "renew-cert/v1: It is standing.", "Approved by you on", "renew-cert/v2: It would be the next version",
		"Make v2 standing (standing): records that you approved renew-cert/v2, by your act alone. renew-cert/v2 is then your standing practice in place of renew-cert/v1")
}

func TestTheirReasonWasAlreadyWithdrawn(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.retract(c1, "2026-12-14T08:00:00Z", "It has a cursor now.")
	out := e.decideOwnOK("\n", e.source("renew-cert", "Renew it."), "--rests-on", c1, "--no-episodes")
	if !strings.HasPrefix(out, "The only reason for renew-cert/v1 was withdrawn\n") {
		t.Errorf("it doesn't come first:\n%s", out)
	}
	inOrder(t, out, "It has a cursor now.", "You are asked", "What is the standing")
}

// --- cli-interface ---

func TestAPersonTriesToDraft(t *testing.T) {
	e := newEnv(t)
	e.init()
	delete(e.vars, "TECHNES_HARNESS")
	e.refused([]string{"draft", e.source("search-web", "Do it."), "--no-claims", "--no-episodes"}, "records a skill they wrote with technes decide and its path", "technes decide ./")
}

// --- reading ---

func TestThePersonWroteTheVersion(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.decideOwnOK("drafted\n", e.source("renew-cert", "Renew it."), "--no-claims", "--no-episodes")
	out := e.inOK("show", "renew-cert/v1")
	has(t, out, ada+" drafted it on")
	hasNot(t, out, "set it back")

	out = e.decide("\n", "renew-cert/v1")
	has(t, out, "Drafted by you on 2026-12-14 09:00 UTC, as your decision.")
	hasNot(t, out, "Set back", "set back to drafted by you")
	if strings.Count(out, "2026-12-14 09:00 UTC") != 1 {
		t.Errorf("the act is told more than once:\n%s", out)
	}
}

func TestThePersonSetATrialBack(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.inOK("trial", "a/v1")
	e.tick()
	e.decide("drafted\n", "a/v1")
	has(t, e.inOK("show", "a/v1"), ada+" set it back to drafted on")
}

// --- mcp-server ---

func TestAProcedureThePersonWrote(t *testing.T) {
	e := approved(t, "a", c1)
	cs := e.connect()
	has(t, tools(t, cs)["draft"].Description, "Leave a skill the person wrote to them", "don't call this tool", "technes decide ./renew-cert", "--no-claims", "--no-episodes", "decide_ask can't take a directory")
	inOrder(t, cs.InitializeResult().Instructions, "Offer first", "isn't for the draft tool", "technes decide ./renew-cert", "isn't the person's approval"[6:])
}
