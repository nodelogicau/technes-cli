package validate

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// now is after every time in the README's examples.
var now = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

const (
	person = "https://github.com/benfortuna"
	empty  = "rests_on: []\ndrawn_from: []\n"
)

// readme gives an example copied from the README.
func readme(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "readme", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// tree is a set of files, by path.
type tree map[string]string

func (f tree) write(t *testing.T) string {
	t.Helper()
	return f.writeAs(t, "root")
}

func (f tree) writeAs(t *testing.T, name string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for p, data := range f {
		p = filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// skillMD is a small SKILL.md that declares the profile.
func skillMD(name string) string {
	return "---\nname: " + name + "\ndescription: Does it.\nmetadata:\n  technes: \"technes/0.1\"\n---\n\nDo it.\n"
}

// put adds a version and gives the reference to it.
func (f tree) put(name string, n int, reasons string) string {
	skillPath := fmt.Sprintf("%s/v%d/%s", name, n, name)
	dir := "skills/" + skillPath + "/"
	f[dir+"SKILL.md"], f[dir+"technes.yaml"] = skillMD(name), reasons
	return f.ref(skillPath)
}

// ref works out a version reference, apart from the code under test.
func (f tree) ref(skillPath string) string {
	dir := "skills/" + skillPath + "/"
	var paths []string
	for p := range f {
		if strings.HasPrefix(p, dir) {
			paths = append(paths, strings.TrimPrefix(p, dir))
		}
	}
	slices.Sort(paths)
	var lines string
	for _, p := range paths {
		lines += fmt.Sprintf("sha256:%x %s\n", sha256.Sum256([]byte(f[dir+p])), p)
	}
	return fmt.Sprintf("%s@sha256:%x", skillPath, sha256.Sum256([]byte(lines)))
}

// actID gives an id minted at a time, told apart by n.
func actID(at string, n int) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		panic(err)
	}
	ms := fmt.Sprintf("%012x", t.UnixMilli())
	return fmt.Sprintf("act_%s-%s-7000-8000-%012x", ms[:8], ms[8:], n)
}

const (
	byPerson  = "\n  author: " + person
	byHarness = "\n  author: " + person + "\n  harness: claude"
	byOther   = "\n  author: https://example.com/colleague"
)

// act adds an act where its id puts it, and gives its path.
func (f tree) act(at string, n int, ref, standing, source, policy string) string {
	id := actID(at, n)
	if policy != "" {
		policy = "policy: " + policy + "\n"
	}
	p := "acts/" + at[:7] + "/" + id + ".yaml"
	f[p] = fmt.Sprintf("id: %s\ntype: act\nskill: %s\nstanding: %s\n%ssource:%s\ntimestamp: %s\n", id, ref, standing, policy, source, at)
	return p
}

// entryOf gives an act's entry in the index.
func (f tree) entryOf(file string) string {
	var out []string
	for _, l := range strings.Split(f[file], "\n") {
		for _, k := range entryFields {
			if strings.HasPrefix(l, k+":") {
				out = append(out, l)
			}
		}
	}
	return "  - " + strings.Join(out, "\n    ") + "\n"
}

// workspace starts a workspace with the README's technes.yaml.
func workspace(t *testing.T) tree {
	return tree{"technes.yaml": readme(t, "workspace.yaml")}
}

func check(t *testing.T, path string) *Report {
	t.Helper()
	r, err := Path(path, now)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// noVerdict fails unless a path gets no verdict, for a reason that names part.
func noVerdict(t *testing.T, path, part string) {
	t.Helper()
	if _, err := Path(path, now); err == nil || !strings.Contains(err.Error(), "no verdict") || !strings.Contains(err.Error(), part) {
		t.Errorf("want no verdict for %s, got %v", part, err)
	}
}

// list gives the findings of a level as "file [section] message".
func list(r *Report, level string) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Level == level {
			out = append(out, fmt.Sprintf("%s [%s] %s", f.File, f.Section, f.Message))
		}
	}
	return out
}

// only fails unless there is exactly one finding of the level and it holds
// every part; with no parts there must be none.
func only(t *testing.T, r *Report, level string, parts ...string) {
	t.Helper()
	got := list(r, level)
	if len(parts) == 0 {
		if len(got) > 0 {
			t.Errorf("want no %s, got:\n%s", level, strings.Join(got, "\n"))
		}
		return
	}
	if len(got) != 1 {
		t.Errorf("want one %s, got %d:\n%s", level, len(got), strings.Join(got, "\n"))
		return
	}
	for _, p := range parts {
		if !strings.Contains(got[0], p) {
			t.Errorf("%s %q does not hold %q", level, got[0], p)
		}
	}
}

// invalid gives the warnings about invalid acts.
func invalid(r *Report) []string {
	return slices.DeleteFunc(list(r, Warning), func(s string) bool { return !strings.Contains(s, "invalid act: ") })
}

// onlyInvalid fails unless one act is reported as invalid, with every part, or
// none is when there are no parts.
func onlyInvalid(t *testing.T, r *Report, parts ...string) {
	t.Helper()
	want := min(len(parts), 1)
	if got := invalid(r); len(got) != want {
		t.Errorf("want %d invalid acts, got:\n%s", want, strings.Join(got, "\n"))
	} else if want == 1 {
		has(t, r, Warning, append(parts, "invalid act: ")...)
	}
}

// has fails unless some finding of the level holds every part.
func has(t *testing.T, r *Report, level string, parts ...string) {
	t.Helper()
	for _, g := range list(r, level) {
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(g, p) }) {
			return
		}
	}
	t.Errorf("no %s holds %q in:\n%s", level, parts, strings.Join(list(r, level), "\n"))
}

func version(t *testing.T, r *Report, skill string) *Version {
	t.Helper()
	for _, v := range r.Versions {
		if v.Skill == skill {
			return v
		}
	}
	t.Fatalf("no version %s", skill)
	return nil
}

func wantStanding(t *testing.T, v *Version, want string) {
	t.Helper()
	got := ""
	if v.Standing != nil {
		got = *v.Standing
	}
	if got != want {
		t.Errorf("standing of %s is %q, want %q", v.Skill, got, want)
	}
}
