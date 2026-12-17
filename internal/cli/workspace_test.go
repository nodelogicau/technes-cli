package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// --- cli-interface: Finding the workspace ---

// repo makes the workspace at <repo>/practice, gives the repository's root, and
// clears the environment that would name a workspace.
func repo(t *testing.T) (*env, string) {
	t.Helper()
	e := newEnv(t)
	e.init()
	t.Setenv("TECHNES_WORKSPACE", "")
	return e, filepath.Dir(e.root)
}

// found runs technes workspace --json and gives where and how it found one.
func (e *env) found() (root, by string) {
	e.t.Helper()
	m := object(e.t, e.ok("workspace", "--json"))
	return m["root"].(string), m["found_by"].(string)
}

func TestAPointerAtARepositorysRoot(t *testing.T) {
	e, top := repo(t)
	write(t, filepath.Join(top, ".technes"), "# the practice\n\npractice\n")
	src := filepath.Join(top, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(src)
	if root, by := e.found(); !samePath(root, e.root) || by != "pointer" {
		t.Errorf("found %s by %s", root, by)
	}
	e.ok("list")

	// --workspace and TECHNES_WORKSPACE may name the pointer's directory.
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"workspace", "--json", "--workspace", top}} {
		m := object(t, e.ok(args...))
		if !samePath(m["root"].(string), e.root) || m["found_by"] != "pointer" {
			t.Errorf("%v: %v", args, m)
		}
	}
	e.vars["TECHNES_WORKSPACE"] = top
	if root, by := e.found(); !samePath(root, e.root) || by != "pointer" {
		t.Errorf("TECHNES_WORKSPACE: found %s by %s", root, by)
	}
}

func TestAWorkspaceBesideAPointer(t *testing.T) {
	e, _ := repo(t)
	other := filepath.Join(t.TempDir(), "other")
	e.ok("init", other, "--person", ada)
	write(t, e.path(".technes"), other+"\n")
	t.Chdir(e.root)
	if root, by := e.found(); !samePath(root, e.root) || by != "marker" {
		t.Errorf("found %s by %s", root, by)
	}
}

func TestAPointerNamesNoWorkspace(t *testing.T) {
	e, _ := repo(t)
	sub := e.path("notes")
	write(t, filepath.Join(sub, ".technes"), t.TempDir()+"\n")
	t.Chdir(sub)
	r := e.run("list")
	// The pointer's own name, since Windows may spell a temporary path two ways.
	if r.exit != 5 || !strings.Contains(r.err, filepath.Join("notes", ".technes")) {
		t.Errorf("%+v", r)
	}
}

func TestAPointerNamesAPointer(t *testing.T) {
	e, top := repo(t)
	a, b := t.TempDir(), t.TempDir()
	write(t, filepath.Join(a, ".technes"), b+"\n")
	write(t, filepath.Join(b, ".technes"), top+"\n")
	t.Chdir(a)
	if r := e.run("list"); r.exit != 5 {
		t.Errorf("%+v", r)
	}
}

// --- workspace: A workspace is made for one person ---

func TestAWorkspaceIsMadeWithAPointer(t *testing.T) {
	e := newEnv(t)
	t.Setenv("TECHNES_WORKSPACE", "")
	top := t.TempDir()
	t.Chdir(top)
	out := object(t, e.ok("init", "practice", "--person", ada, "--pointer", "--json"))
	if at(out, "pointer", "target") != "practice" || at(out, "pointer", "relative") != true {
		t.Errorf("%v", out)
	}
	if got := read(t, filepath.Join(top, ".technes")); got != "practice\n" {
		t.Errorf(".technes holds %q", got)
	}
	if root, by := e.found(); !samePath(root, filepath.Join(top, "practice")) || by != "pointer" {
		t.Errorf("found %s by %s", root, by)
	}
}

func TestAPointerWithoutADirectory(t *testing.T) {
	e := newEnv(t)
	top := t.TempDir()
	t.Chdir(top)
	for _, args := range [][]string{{"init", "--person", ada, "--pointer"}, {"init", ".", "--person", ada, "--pointer"}} {
		if r := e.run(args...); r.exit != 2 || !strings.Contains(r.err, "--pointer") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if files := snapshot(t, top); len(files) != 0 {
		t.Errorf("wrote %v", files)
	}
}

// --- workspace: Saying which workspace is used ---

func TestFoundByWalkingUp(t *testing.T) {
	e, _ := repo(t)
	t.Chdir(e.path("skills"))
	m := object(t, e.ok("workspace", "--json"))
	if !samePath(m["root"].(string), e.root) || m["found_by"] != "marker" || m["format"] != "technes/0.1" || m["person"] != ada {
		t.Errorf("%v", m)
	}
	if _, ok := m["pointer"]; ok {
		t.Errorf("a pointer without one: %v", m)
	}
	has(t, e.ok("workspace"), "Workspace: ", "Found by:  searching up from here", "Person:    "+ada)
}

func TestWhereClaimsAreLookedUp(t *testing.T) {
	e, _ := repo(t)
	t.Chdir(e.root)
	knowledge := filepath.Join(t.TempDir(), "knowledge")

	// particulars, run in the workspace.
	e.claims.Root = knowledge
	e.save()
	m := object(t, e.ok("workspace", "--json"))
	if at(m, "claims", "given_by") != "particulars" || at(m, "claims", "root") != knowledge {
		t.Errorf("particulars: %v", m["claims"])
	}
	if looked := e.looked(); !slices.Contains(looked, "practice [workspace --json]") {
		t.Errorf("particulars was run as %v", looked)
	}

	// --claims, then TECHNES_CLAIMS.
	m = object(t, e.ok("workspace", "--json", "--claims", knowledge))
	if at(m, "claims", "given_by") != "--claims" || at(m, "claims", "root") != knowledge {
		t.Errorf("--claims: %v", m["claims"])
	}
	e.vars["TECHNES_CLAIMS"] = knowledge
	m = object(t, e.ok("workspace", "--json"))
	if at(m, "claims", "given_by") != "TECHNES_CLAIMS" {
		t.Errorf("TECHNES_CLAIMS: %v", m["claims"])
	}
}

func TestClaimsBesideAPointer(t *testing.T) {
	e, _ := repo(t)
	project := t.TempDir()
	write(t, filepath.Join(project, ".technes"), e.root+"\n")
	write(t, filepath.Join(project, ".dkf"), "knowledge\n")
	e.claims.Fail = 5
	e.save()
	t.Chdir(project)
	r := e.run("workspace", "--json")
	m := object(t, r.out)
	if r.exit != 0 || at(m, "claims", "given_by") != "none" || !strings.Contains(at(m, "claims", "note").(string), "found no workspace") {
		t.Errorf("%+v", r)
	}
	if looked := e.looked(); len(looked) != 1 || !strings.HasPrefix(looked[0], "practice ") {
		t.Errorf("particulars was run as %v, not in the workspace", looked)
	}
}

func TestWorkspaceWithoutParticulars(t *testing.T) {
	e, _ := repo(t)
	t.Setenv("PATH", t.TempDir())
	t.Chdir(e.root)
	r := e.run("workspace")
	if r.exit != 0 {
		t.Errorf("%+v", r)
	}
	has(t, r.out, "Claims:    none: the particulars command isn't installed")
}

// --- workspace: Writing a pointer ---

func TestAPointerIsWritten(t *testing.T) {
	e, top := repo(t)
	t.Chdir(top)
	m := object(t, e.ok("workspace", "pointer", "practice", "--json"))
	if m["target"] != "practice" || m["relative"] != true || !samePath(m["root"].(string), e.root) {
		t.Errorf("%v", m)
	}
	if got := read(t, filepath.Join(top, ".technes")); got != "practice\n" {
		t.Errorf(".technes holds %q", got)
	}
	src := filepath.Join(top, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(src)
	e.ok("list")

	// The same again changes nothing; with no dir, the workspace in use.
	t.Chdir(top)
	has(t, e.ok("workspace", "pointer"), "already names")
}

func TestAWorkspaceOutsideTheTree(t *testing.T) {
	e, _ := repo(t)
	elsewhere := t.TempDir()
	t.Chdir(elsewhere)
	m := object(t, e.ok("workspace", "pointer", e.root, "--json"))
	if m["relative"] != false || !filepath.IsAbs(m["target"].(string)) {
		t.Errorf("%v", m)
	}
	removeIfThere(t, filepath.Join(elsewhere, ".technes"))
	has(t, e.ok("workspace", "pointer", e.root), "works only on this machine")
}

func TestAPointerInsideASkillVersion(t *testing.T) {
	e, top := repo(t)
	e.draft("search-web", "Search.")
	version := e.path("skills/search-web/v1/search-web")
	digest := at(object(t, e.inOK("show", "search-web/v1", "--json")), "digest")
	for _, at := range []string{version, e.path("skills"), e.root} {
		e.refused([]string{"workspace", "pointer", "--at", at}, "pointer")
	}
	// The workspace isn't changed, and nor is anything outside it.
	before := snapshot(t, top)
	r := e.run("workspace", "pointer", e.root, "--at", filepath.Join(top, "no-such-dir"))
	if r.exit != 2 {
		t.Errorf("--at that isn't a directory: %+v", r)
	}
	same(t, before, snapshot(t, top))
	if after := at(object(t, e.inOK("show", "search-web/v1", "--json")), "digest"); after != digest {
		t.Errorf("digest %v, then %v", digest, after)
	}
}

func TestAPointerNamingAnotherWorkspace(t *testing.T) {
	e, top := repo(t)
	other := filepath.Join(t.TempDir(), "other")
	e.ok("init", other, "--person", ada)
	write(t, filepath.Join(top, ".technes"), other+"\n")
	t.Chdir(top)
	r := e.run("workspace", "pointer", "practice")
	if r.exit != 2 || !strings.Contains(r.err, "--force") {
		t.Errorf("%+v", r)
	}
	if got := read(t, filepath.Join(top, ".technes")); got != other+"\n" {
		t.Errorf("the pointer was changed to %q", got)
	}
	e.ok("workspace", "pointer", "practice", "--force")
	if got := read(t, filepath.Join(top, ".technes")); got != "practice\n" {
		t.Errorf("--force left %q", got)
	}
}
