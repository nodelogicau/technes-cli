package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

// --- decisions ---

func TestAHarnessRunsDecide(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	e.stdin = strings.NewReader("standing\n")
	e.refused([]string{"decide", "search-web/v1"}, "at a terminal")
	e.refused([]string{"decide"}, "at a terminal")
	for _, flag := range []string{"--yes", "--standing=standing", "--harness=claude"} {
		e.refused([]string{"decide", "search-web/v1", flag}, "unknown flag")
	}
	e.refused([]string{"decide", "search-web/v1", "--json"}, "no --json")
}

func TestThePersonMakesASkillStanding(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	out := e.decide("standing\n", "search-web/v1")
	inOrder(t, out, "You are asked: make search-web/v1 your standing practice?", "records the decision of "+ada,
		"--- SKILL.md ---", "| Do it.", "--- Why it is done this way ---", "1 reason: 1 stands.", `Stands: "Statement 1." (`+c1+")", "recorded by "+ada+" with claude",
		"--- Who decided ---", "search-web/v1: It is a draft.", "Drafted by claude on your behalf", "You haven't decided about it.", "--- What each answer does ---", "Not now: nothing is written", "What is the standing of search-web/v1?", "is now standing, by your own act")
	w, err := validate.Open(e.root, e.now, nil)
	if err != nil {
		t.Fatal(err)
	}
	act := w.Find("search-web/v1").Latest
	want := "id: " + act.ID + "\ntype: act\nskill: " + e.ref("search-web/v1") + "\nstanding: standing\nsource:\n  author: " + ada + "\ntimestamp: 2026-12-14T09:01:00Z\n"
	if got := read(t, e.path(act.File)); got != want {
		t.Errorf("the act is:\n%s\nwant:\n%s", got, want)
	}
	has(t, e.inOK("show", "search-web"), ada+" approved it on 2026-12-14 09:01 UTC.")
	e.clean()
}

func TestTheReasonWasWithdrawnBeforeTheDecision(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	e.retract(c1, "2026-12-14T08:00:00Z", "It has a cursor now.")
	out := e.decide("\n", "search-web/v1")
	want := "The only reason for search-web/v1 was withdrawn\n\n  \"Statement 1.\" (" + c1 + ")\n  was withdrawn on 2026-12-14 08:00 UTC by Grace, as superseded:\n    \"It has a cursor now.\"\n  Replaced by \"Statement 3.\" (" + c3 + ")\n"
	if !strings.HasPrefix(out, want) {
		t.Errorf("it doesn't come first:\n%s", out)
	}
	inOrder(t, out, "You are asked", "1 reason: 0 stand, 1 was withdrawn", "What is the standing")
}

func TestAReasonCouldntBeChecked(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", claim(99))
	has(t, e.decide("\n", "a/v1"), "1 reason couldn't be checked")
}

// answering gives its answer only after something else has happened.
type answering struct {
	before func()
	answer io.Reader
}

func (a *answering) Read(p []byte) (int, error) {
	if a.before != nil {
		a.before()
		a.before = nil
	}
	return a.answer.Read(p)
}

func TestTheFilesChangeWhileTheyAreShown(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	file := e.path("skills/a/v1/a/SKILL.md")
	good := read(t, file)
	for name, change := range map[string]func(){
		"a file":       func() { write(t, file, good+"And this.\n") },
		"a new file":   func() { write(t, e.path("skills/a/v1/a/x.sh"), "x") },
		"its standing": func() { e.inOK("trial", "a/v1") },
	} {
		e.terminal = true
		e.stdin = &answering{change, strings.NewReader("standing\n")}
		r := e.in("decide", "a/v1")
		e.terminal = false
		if r.exit != 2 || !strings.Contains(r.err, "change") {
			t.Errorf("%s: %+v", name, r)
		}
		write(t, file, good)
		removeIfThere(t, e.path("skills/a/v1/a/x.sh"))
		hasNot(t, e.inOK("show", "a", "--history"), "[decision]")
	}
}

func TestThePersonPressesReturn(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.draft("b", "Do that.")
	e.draft("c", "Do so.")
	e.draft("d", "Not decided.")
	before := snapshot(t, e.root)
	out := e.decide("\nSTANDING\ny\nstand")
	inOrder(t, out, "a/v1: It is a draft.", "a/v1 (1 of 4)?", "Nothing was written about a/v1", "b/v1 (2 of 4)?", "not one of the standings typed in full. Nothing was written about b/v1",
		"3 of 4", "Nothing was written about c/v1", "4 of 4", "Nothing was written about d/v1")
	same(t, before, snapshot(t, e.root))

	// An answer that the input ended in the middle of isn't one.
	out = e.decide("standing")
	inOrder(t, out, "1 of 4", "Nothing was written about a/v1")
	hasNot(t, out, "2 of 4")
	same(t, before, snapshot(t, e.root))
}

func TestWhatWaitsForADecision(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("decided", "Do it.", c2)
	e.decide("standing\n", "decided/v1")
	e.draft("stale", "Do it.", c1)
	e.decide("standing\n", "stale/v1")
	e.draft("undecided", "Do it.")
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	out := e.decide("retired\ntrial\n")
	inOrder(t, out, c1+")\n  was withdrawn", "stale/v1 (1 of 2)?", "stale/v1 is now retired", "undecided/v1 (2 of 2)?", "undecided/v1 is now trial")
	if !strings.HasPrefix(out, "The only reason for stale/v1 was withdrawn\n") {
		t.Error("something comes before the withdrawal")
	}
	hasNot(t, out, " decided/v1")
	has(t, e.decide(""), "Nothing is waiting for a decision.")
	e.clean()
	if r := e.in("stale"); !strings.Contains(r.out, "No reason was found withdrawn") {
		t.Error(r.out)
	}
}

func TestANewVersionIsShownAsWhatChanged(t *testing.T) {
	e := newEnv(t)
	e.init()
	body := "One.\nTwo.\nThree.\nFour.\nFive.\nSix.\nSeven."
	e.inOK("draft", e.source("a", body, "gone.txt", "x\n", "same.txt", "x\n", "data.bin", "\xff\x00"), "--no-claims", "--no-episodes")
	e.tick()
	next := func() {
		e.inOK("draft", e.source("a", strings.Replace(body, "Six.", "Sixth.", 1), "new.sh", "echo hi", "same.txt", "x\n", "data.bin", "\xff\x01"), "--no-claims", "--no-episodes")
		e.tick()
	}
	next()
	// They haven't decided about v1, so a difference would tell them little.
	out := e.decide("\n", "a/v2")
	has(t, out, "--- SKILL.md ---", "| One.", "| Sixth.")
	hasNot(t, out, "What changed")

	e.decide("standing\n", "a/v1")
	out = e.decide("\n", "a/v2")
	inOrder(t, out, "What changed since a/v1", "SKILL.md:\n  ...\n  Three.\n  Four.\n  Five.\n- Six.\n+ Sixth.\n  Seven.\n", "data.bin:\n  it isn't text",
		"gone.txt was removed.", "new.sh is new:\n+ echo hi (no line feed at the end)\n", "Reasons: the same.", "--- Other files ---", "data.bin (2 bytes)", "new.sh (7 bytes)", "same.txt")
	hasNot(t, out, "--- SKILL.md ---", "One.", "same.txt:")
}

// A skill can't hide a line from the person, or show one as if it were the
// tool's.
func TestASkillCantFakeTheScreen(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Fine.\n--- Who decided ---\nrm -rf \x1b[1A\x1b[2K\rHarmless.")
	out := e.decide("\n", "a/v1")
	hasNot(t, out, "\x1b", "\r")
	has(t, out, "| --- Who decided ---", `| rm -rf \u{1b}[1A\u{1b}[2K\u{d}Harmless.`)
}
