package main

import (
	"bytes"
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

func TestRun(t *testing.T) {
	good, bad := writeSkill(t, "rests_on: []\ndrawn_from: []\n"), writeSkill(t, "rests_on: []\n")
	for _, c := range []struct {
		args []string
		exit int
		out  string
	}{
		{[]string{"validate", good}, exitValid, "skill valid: 0 breaches"},
		{[]string{"validate", bad}, exitBreach, "breach: technes.yaml: drawn_from is missing"},
		{[]string{"validate", good, "--json"}, exitValid, `"valid": true`},
		{[]string{"validate", "--json", bad}, exitBreach, `"section": "technes.yaml"`},
		{[]string{"validate", filepath.Join(good, "gone")}, exitNotRun, "could not validate"},
		{[]string{"validate", t.TempDir()}, exitNotRun, "neither a skill nor a workspace"},
		{[]string{"validate", good, bad}, exitNotRun, "usage"},
		{[]string{"validate", "--fix"}, exitNotRun, "unknown option --fix"},
		{nil, exitNotRun, "usage"},
		{[]string{"--help"}, exitValid, "usage"},
	} {
		var out, errs bytes.Buffer
		if exit := run(c.args, &out, &errs); exit != c.exit {
			t.Errorf("%v: exit %d, want %d", c.args, exit, c.exit)
		}
		if !strings.Contains(out.String()+errs.String(), c.out) {
			t.Errorf("%v: %q is not in:\n%s%s", c.args, c.out, &out, &errs)
		}
	}
}

func TestDefaultPathAndJSON(t *testing.T) {
	t.Chdir(writeSkill(t, "rests_on: []\ndrawn_from: []\nadapted_from: https://example.com/a?b&c\n"))
	var out, errs bytes.Buffer
	if exit := run([]string{"validate", "--json"}, &out, &errs); exit != exitValid {
		t.Fatal(exit, errs.String())
	}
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
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	v := r.Versions[0]
	if r.Kind != "skill" || !strings.HasPrefix(v.Digest, "sha256:") || v.Standing != nil || v.Supersedes == nil || v.IgnoredActs == nil || len(v.AdaptedFrom) != 1 {
		t.Errorf("%s", &out)
	}
}
