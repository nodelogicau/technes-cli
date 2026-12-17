package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nodelogicau/technes-cli/internal/validate"
)

// --- cli-interface ---

func TestAVerbFails(t *testing.T) {
	e := newEnv(t)
	e.init()
	r := e.in("show", "no-such-skill", "--json")
	if r.exit != 3 || r.out != "" {
		t.Errorf("exit %d, standard output %q", r.exit, r.out)
	}
	if m := object(t, r.err); at(m, "error", "code") != "not_found" || at(m, "error", "message") == "" {
		t.Error(r.err)
	}
	// Also when the flags can't be read at all.
	if r := e.in("show", "--bogus", "--json"); r.exit != 2 || at(object(t, r.err), "error", "code") != "usage" {
		t.Error(r)
	}
}

func TestAWorkspaceIsntValid(t *testing.T) {
	e := newEnv(t)
	e.init()
	write(t, e.path("acts/2026-12/act_nonsense.yaml"), "id: 1\n")
	r := e.run("validate", e.root, "--json")
	if r.exit != 4 || at(object(t, r.out), "valid") != false {
		t.Error(r)
	}
	if at(object(t, r.err), "error", "code") != "check_failed" {
		t.Error(r.err)
	}
}

func TestNoWorkspace(t *testing.T) {
	e := newEnv(t)
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"list"}, {"list", "--workspace", "."}, {"index"}, {"stale"}, {"serve", "--mcp"}, {"validate"}} {
		if r := e.run(args...); r.exit != 5 {
			t.Errorf("%v: %+v", args, r)
		}
	}
	e.vars["TECHNES_WORKSPACE"] = t.TempDir()
	if r := e.run("list"); r.exit != 5 {
		t.Errorf("%+v", r)
	}
}

func TestRunFromInsideASkill(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	t.Chdir(e.path("skills/search-web/v1/search-web"))
	has(t, e.ok("list"), "search-web", "drafted")

	// The flag comes before the variable, and that before the directory.
	other := newEnv(t)
	other.init()
	e.vars["TECHNES_WORKSPACE"] = other.root
	has(t, e.ok("list"), "no skills")
	has(t, e.inOK("list"), "search-web")
}

func TestAnotherVersionOfTheProfile(t *testing.T) {
	e := newEnv(t)
	e.init()
	write(t, e.path("technes.yaml"), strings.Replace(read(t, e.path("technes.yaml")), "technes/0.1", "technes/0.2", 1))
	for _, args := range [][]string{{"list"}, {"show", "a"}, {"stale"}, {"index"}, {"draft", "x", "--no-claims", "--no-episodes"}, {"serve", "--mcp"}} {
		if r := e.in(args...); r.exit != 1 || !strings.Contains(r.err, "technes/0.2") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := e.run("validate", e.root); r.exit != 1 || !strings.Contains(r.err, "technes/0.2") {
		t.Errorf("%+v", r)
	}
}

func TestNoHarnessIsGiven(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	delete(e.vars, "TECHNES_HARNESS")
	for _, args := range [][]string{
		{"retire", "search-web/v1"}, {"trial", "search-web/v1"}, {"trial", "search-web/v1", "--harness", " "},
		{"draft", e.source("b", "x"), "--no-claims", "--no-episodes"},
	} {
		e.refused(args, "no harness", "the person's own", "technes decide")
	}
}

func TestADraftInAGitRepository(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	e := newEnv(t)
	e.init()
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}} {
		if out, err := exec.Command(git, append([]string{"-C", e.root}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	before := snapshot(t, e.path(".git"))
	e.draft("search-web", "Do it.")
	same(t, before, snapshot(t, e.path(".git")))
}

// --- workspace ---

func TestAWorkspaceIsMade(t *testing.T) {
	e := newEnv(t)
	m := object(t, e.ok("init", e.root, "--person", ada, "--json"))
	if at(m, "person") != ada {
		t.Error(m)
	}
	e.clean()
	has(t, read(t, e.path(".gitattributes")), "\nskills/** -text\n")
	for _, d := range []string{"skills", "acts"} {
		if info, err := os.Stat(e.path(d)); err != nil || !info.IsDir() {
			t.Errorf("%s: %v", d, err)
		}
	}
	e.refused([]string{"init", e.root, "--person", ada}, "already has technes.yaml")
}

func TestNoPersonIsNamed(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{{"init", e.root}, {"init", e.root, "--person", " "}} {
		if r := e.run(args...); r.exit != 2 || !strings.Contains(r.err, "can't be changed") {
			t.Errorf("%+v", r)
		}
	}
	if _, err := os.Stat(e.root); err == nil {
		t.Error("something was made")
	}
}

func TestGitattributesIsKept(t *testing.T) {
	e := newEnv(t)
	write(t, e.path(".gitattributes"), "*.png binary\n")
	has(t, e.ok("init", e.root, "--person", ada), "skills/** -text")
	if got := read(t, e.path(".gitattributes")); got != "*.png binary\n" {
		t.Error(got)
	}
}

func TestAPersonThatYAMLWouldMisread(t *testing.T) {
	for _, person := range []string{"4821", "true", "Ada: the first", "0x1f", "~", `a "b" \ #c`, "Ada é"} {
		e := newEnv(t)
		e.ok("init", e.root, "--person", person)
		e.clean()
		w, err := validate.Open(e.root, e.now, nil)
		if err != nil || w.Person != person {
			t.Errorf("%q was read back as %+v, %v", person, w, err)
		}
	}
}

// --- act-index ---

func TestTwoDraftsAtOnce(t *testing.T) {
	e := newEnv(t)
	e.init()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	for i := range n {
		dir := e.source(fmt.Sprintf("skill-%d", i%4), fmt.Sprintf("Version %d.", i))
		wg.Go(func() {
			cmd := exec.Command(exe, "draft", dir, "--no-claims", "--no-episodes", "--harness", "claude", "--workspace", e.root)
			cmd.Env = append(os.Environ(), "TECHNES_TEST_TOOL=1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v: %s", err, out)
			}
		})
	}
	wg.Wait()
	e.now = time.Now()
	e.clean()
	if got := strings.Count(read(t, e.path("index.yaml")), "- id:"); got != n {
		t.Errorf("%d acts in the index, want %d", got, n)
	}
}

func TestASealedMonth(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.now = time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	e.draft("a", "One.")
	e.draft("b", "Two.")
	october := e.now
	e.now = time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	e.draft("c", "Three.")
	if _, err := os.Stat(e.path("index")); err == nil {
		t.Error("October was sealed too early")
	}
	e.now = time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	e.draft("d", "Four.")
	has(t, read(t, e.path("index.yaml")), "- path: index/2026-10.yaml\n    count: 2\n")
	if got := strings.Count(read(t, e.path("index/2026-10.yaml")), "- id:"); got != 2 {
		t.Errorf("%d acts in the segment", got)
	}
	e.clean()

	december := e.now
	e.now = october
	dir := e.source("late", "Late.")
	e.refused([]string{"draft", dir, "--no-claims", "--no-episodes"}, "2026-10 is sealed", "clock")
	e.now = december

	// An act was removed from a sealed month.
	segment := read(t, e.path("index/2026-10.yaml"))
	acts, _ := filepath.Glob(e.path("acts/2026-10/*"))
	saved := read(t, acts[0])
	id := strings.TrimSuffix(filepath.Base(acts[0]), ".yaml")
	if err := os.Remove(acts[0]); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, e.root)
	if r := e.in("index"); r.exit != 1 || !strings.Contains(r.err, id) {
		t.Errorf("%+v", r)
	}
	r := e.in("index", "--check", "--json")
	if r.exit != 4 || !strings.Contains(fmt.Sprint(at(object(t, r.out), "problem")), id) {
		t.Errorf("%+v", r)
	}
	e.refused([]string{"trial", "d/v1"}, "nothing was written", id)
	same(t, before, snapshot(t, e.root))
	if read(t, e.path("index/2026-10.yaml")) != segment {
		t.Error("the segment changed")
	}
	write(t, acts[0], saved)

	// A segment that is missing is written again.
	if err := os.Remove(e.path("index/2026-10.yaml")); err != nil {
		t.Fatal(err)
	}
	if r := e.in("index", "--check"); r.exit != 4 || !strings.Contains(r.out, "index/2026-10.yaml") {
		t.Errorf("%+v", r)
	}
	has(t, e.inOK("index"), "index/2026-10.yaml")
	if read(t, e.path("index/2026-10.yaml")) != segment {
		t.Error("the segment differs")
	}

	// A file that isn't an act keeps a segment from being written.
	if err := os.Remove(e.path("index/2026-10.yaml")); err != nil {
		t.Fatal(err)
	}
	write(t, e.path("index.yaml"), "<<<<<<< conflict\n")
	write(t, e.path("acts/2026-10/notes.yaml"), "a: b\n")
	if r := e.in("index"); r.exit != 1 || !strings.Contains(r.err, "acts/2026-10/notes.yaml") {
		t.Errorf("%+v", r)
	}
}

func TestTwoBranchesAreMerged(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "One.")
	e.draft("b", "Two.")
	good := read(t, e.path("index.yaml"))
	write(t, e.path("index.yaml"), "<<<<<<< HEAD\n"+good+"=======\n>>>>>>> other\n")
	if r := e.in("index", "--check"); r.exit != 4 {
		t.Errorf("%+v", r)
	}
	has(t, e.inOK("index"), "index.yaml")
	if read(t, e.path("index.yaml")) != good {
		t.Error(read(t, e.path("index.yaml")))
	}
	has(t, e.inOK("index"), "was up to date")
	// Line endings that git converted are not a change.
	write(t, e.path("index.yaml"), strings.ReplaceAll(good, "\n", "\r\n"))
	has(t, e.inOK("index", "--check"), "is up to date")
}

// --- skill-writing ---

func TestASecondVersion(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.", c1)
	e.decide("standing\n", "search-web/v1")
	e.clean()
	before := snapshot(t, e.root)
	dir := e.source("search-web", "Do it better.", "scripts/run.sh", "#!/bin/sh\n", ".DS_Store", "x", "scripts/Thumbs.db", "x")
	if err := os.Chmod(filepath.Join(dir, "scripts/run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := snapshot(t, dir)
	m := object(t, e.inOK("draft", dir, "--rests-on", c1, "--rests-on", c2, "--rests-on", c1, "--drawn-from", "https://example.com/run/1",
		"--adapted-from", "https://example.com/skills/search", "--json"))
	e.tick()
	same(t, src, snapshot(t, dir))
	if at(m, "skill") != "search-web/v2/search-web" || at(m, "standing") != "drafted" || len(at(m, "warnings").([]any)) != 0 {
		t.Error(m)
	}
	after := snapshot(t, e.root)
	got := added(before, after)
	want := []string{"SKILL.md", "scripts/run.sh", "technes.yaml"}
	if len(got) != 4 || !strings.HasPrefix(got[0], "acts/2026-12/act_") {
		t.Fatalf("added %v", got)
	}
	for i, w := range want {
		if got[i+1] != "skills/search-web/v2/search-web/"+w {
			t.Errorf("added %v", got)
		}
	}
	for p, text := range before {
		if p != "index.yaml" && after[p] != text {
			t.Errorf("%s was changed", p)
		}
	}
	w, err := validate.Open(e.root, e.now, nil)
	if err != nil {
		t.Fatal(err)
	}
	v1, v2 := w.Find("search-web/v1"), w.Find("search-web/v2")
	reasons := "rests_on:\n  - " + c1 + "\n  - " + c2 + "\ndrawn_from:\n  - https://example.com/run/1\nsupersedes: search-web/v1/search-web@" + *v1.Digest +
		"\nadapted_from: https://example.com/skills/search\n"
	if got := after["skills/search-web/v2/search-web/technes.yaml"]; got != reasons {
		t.Errorf("technes.yaml is:\n%s\nwant:\n%s", got, reasons)
	}
	if !v1.Is("standing") || !v2.Is("drafted") || v2.Latest.Author != ada || v2.Latest.Harness != "claude" || v2.Latest.Model != "a-model" {
		t.Errorf("%+v %+v", v1, v2.Latest)
	}
	if info, err := os.Stat(e.path("skills/search-web/v2/search-web/scripts/run.sh")); err != nil || os.PathSeparator == '/' && info.Mode()&0o100 == 0 {
		t.Errorf("the script can't be run: %v %v", info, err)
	}
	e.clean()
}

func TestTheSkillDoesntDeclareTheProfile(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := filepath.Join(t.TempDir(), "s")
	write(t, filepath.Join(dir, "SKILL.md"), "---\nname: a\ndescription: Does it.\n---\n")
	before := snapshot(t, dir)
	e.refused([]string{"draft", dir, "--no-claims", "--no-episodes"}, "metadata:\n  technes: \"technes/0.1\"\n")
	same(t, before, snapshot(t, dir))
}

func TestWhatDraftRefuses(t *testing.T) {
	e := newEnv(t)
	e.init()
	none := []string{"--no-claims", "--no-episodes"}
	draft := func(dir string, more ...string) []string {
		return append(append([]string{"draft", dir}, none...), more...)
	}
	e.refused(draft(e.source("a", "x", "technes.yaml", "rests_on: []\n")), "technes.yaml", "draft writes itself")
	e.refused(draft(e.source("a", "x", ".git/HEAD", "x")), "git repository")
	e.refused(draft(e.source("../../escape", "x")), "no name that a skill can have")
	e.refused(draft(e.source("a/b", "x")), "no name that a skill can have")
	e.refused(draft(t.TempDir()), "no SKILL.md")
	e.refused(draft(e.source("a", "x"), "--rests-on", c1), "can't both be given")
	e.refused([]string{"draft", e.source("a", "x"), "--rests-on", " ", "--no-episodes"}, "empty")
	secret := "https://example.com/log?token=hunter2"
	e.refused([]string{"draft", e.source("a", "x"), "--no-claims", "--drawn-from", secret}, "gives access")
	hasNot(t, e.in("draft", e.source("a", "x"), "--no-claims", "--drawn-from", secret).err, "hunter2")
	if r := e.in(draft(filepath.Join(t.TempDir(), "gone"))...); r.exit != 3 {
		t.Errorf("%+v", r)
	}

	// A directory that holds the workspace would be copied into itself.
	outer := filepath.Dir(e.root)
	write(t, filepath.Join(outer, "SKILL.md"), "---\nname: a\ndescription: Does it.\nmetadata:\n  technes: \"technes/0.1\"\n---\n")
	e.refused(draft(outer), "holds the workspace")

	if os.PathSeparator == '/' {
		dir := e.source("a", "x")
		if err := os.Symlink("SKILL.md", filepath.Join(dir, "link")); err != nil {
			t.Fatal(err)
		}
		e.refused(draft(dir), "symbolic link")
	}

	// The next version would name files that nobody wrote.
	e.draft("b", "One.")
	write(t, e.path("skills/b/v1/b/SKILL.md"), read(t, e.path("skills/b/v1/b/SKILL.md"))+"More.\n")
	e.refused(draft(e.source("b", "Two.")), "files of b/v1 have changed")
}

func TestReasonsAreForgotten(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("a", "x")
	e.refused([]string{"draft", dir, "--no-episodes"}, "--rests-on", "--no-claims", "has to be asked for")
	e.refused([]string{"draft", dir, "--no-claims"}, "--drawn-from", "--no-episodes", "has to be asked for")
}

func TestTheDescriptionIsTooLong(t *testing.T) {
	e := newEnv(t)
	e.init()
	dir := e.source("a", "x")
	write(t, filepath.Join(dir, "SKILL.md"), "---\nname: a\ndescription: "+strings.Repeat("x", 1025)+"\nmetadata:\n  technes: \"technes/0.1\"\n---\n")
	e.refused([]string{"draft", dir, "--no-claims", "--no-episodes"}, "SKILL.md: Agent Skills: description has 1025 characters")
	if entries, _ := os.ReadDir(e.path("skills")); len(entries) != 0 {
		t.Error("something was left in skills/")
	}
}

func TestAHarnessRetiresWhatThePersonApproved(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	e.decide("standing\n", "search-web/v1")
	w, _ := validate.Open(e.root, e.now, nil)
	act := w.Find("search-web/v1").Decision.ID
	e.refused([]string{"retire", "search-web/v1", "--on-request"}, act, ada, "technes decide search-web/v1")
	e.refused([]string{"trial", "search-web/v1", "--on-request"}, act)
}

func TestAHarnessTriesItsOwnDraft(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("search-web", "Do it.")
	e.draft("search-web", "Do it better.")
	e.inOK("trial", "search-web/v2")
	e.tick()
	has(t, e.inOK("show", "search-web/v2"), "search-web/v2: trial")
	e.inOK("retire", "search-web/v2/search-web")
	e.tick()
	has(t, e.inOK("show", "search-web/v2"), "search-web/v2: retired")
	e.clean()

	if r := e.in("trial", "search-web/v9"); r.exit != 3 {
		t.Errorf("%+v", r)
	}
	e.refused([]string{"trial", "search-web"}, "name one version")
}

func TestAHarnessTriesWhatAnotherWrote(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.refused([]string{"trial", "a/v1", "--harness", "other"}, "written by "+ada+" with claude", "--on-request")
	e.refused([]string{"trial", "a/v1", "--author", "https://example.com/bob"}, "--on-request")
	e.inOK("trial", "a/v1", "--harness", "other", "--on-request")
	e.tick()
	e.clean()
}

func TestAnActWithAnOlderClock(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.")
	e.now = e.now.Add(-time.Hour)
	e.refused([]string{"trial", "a/v1"}, "no effect", "clock")
}

// Acts in the same moment keep the order they were written in.
func TestActsInOneMoment(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.inOK("draft", e.source("a", "x"), "--no-claims", "--no-episodes")
	for _, verb := range []string{"trial", "retire", "trial", "retire", "trial"} {
		e.inOK(verb, "a/v1")
	}
	has(t, e.inOK("show", "a"), "a/v1: trial")
	e.clean()
}

func TestAKilledDraftIsSweptUp(t *testing.T) {
	e := newEnv(t)
	e.init()
	write(t, e.path(".technes-staging-123/v/a/SKILL.md"), "x")
	e.draft("a", "Do it.")
	if left, _ := filepath.Glob(e.path(".technes-staging-*")); len(left) > 0 {
		t.Error(left)
	}
	e.clean()
}
