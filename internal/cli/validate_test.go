package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSkill(t *testing.T, reasons string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "a")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"SKILL.md":     "---\nname: a\ndescription: Does it.\nmetadata:\n  technes: \"technes/0.1\"\n---\n",
		"technes.yaml": reasons,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestValidate(t *testing.T) {
	good, bad := writeSkill(t, "rests_on: []\ndrawn_from: []\n"), writeSkill(t, "rests_on: []\n")
	e := newEnv(t)
	for _, c := range []struct {
		args []string
		exit int
		out  string
	}{
		{[]string{"validate", good}, 0, "skill valid: 0 breaches"},
		{[]string{"validate", bad}, 4, "breach: technes.yaml: drawn_from is missing"},
		{[]string{"validate", good, "--json"}, 0, `"valid": true`},
		{[]string{"validate", "--json", bad}, 4, `"section": "technes.yaml"`},
		{[]string{"validate", filepath.Join(good, "gone")}, 1, "could not validate"},
		{[]string{"validate", t.TempDir()}, 1, "neither a skill nor a workspace"},
		{[]string{"validate", good, bad}, 2, "accepts at most 1 arg"},
		{[]string{"validate", "--fix"}, 2, "unknown flag: --fix"},
		{[]string{"nonsense"}, 2, "unknown command"},
		{[]string{"--help"}, 0, "Usage"},
	} {
		r := e.run(c.args...)
		if r.exit != c.exit {
			t.Errorf("%v: exit %d, want %d", c.args, r.exit, c.exit)
		}
		if !strings.Contains(r.out+r.err, c.out) {
			t.Errorf("%v: %q is not in:\n%s%s", c.args, c.out, r.out, r.err)
		}
	}
}

func TestValidateDefaultPathAndJSON(t *testing.T) {
	e := newEnv(t)
	t.Chdir(writeSkill(t, "rests_on: []\ndrawn_from: []\nadapted_from: https://example.com/a?b&c\n"))
	out := e.ok("validate", "--json")
	var r struct {
		Kind     string
		Versions []struct {
			Digest      string
			Standing    *string
			Supersedes  []string
			AdaptedFrom []string `json:"adapted_from"`
			IgnoredActs []any    `json:"ignored_acts"`
		}
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	v := r.Versions[0]
	if r.Kind != "skill" || !strings.HasPrefix(v.Digest, "sha256:") || v.Standing != nil || v.Supersedes == nil || v.IgnoredActs == nil || len(v.AdaptedFrom) != 1 {
		t.Error(out)
	}
}

func TestValidateFindsTheWorkspaceAbove(t *testing.T) {
	e := newEnv(t)
	e.init()
	t.Chdir(filepath.Join(e.root, "skills"))
	if out := e.ok("validate"); !strings.Contains(out, "workspace valid") {
		t.Error(out)
	}
}
