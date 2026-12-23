package cli

// Origin: nodelogicau/episodes-cli internal/cli/skill_test.go @ 93ae1917f4db
// (TestSkillShowAndInstall; the tests after it are technes')

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/store"
	skill "github.com/nodelogicau/technes-cli/skills"
)

type skillResult struct {
	code     int
	out, err string
}

func (r skillResult) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.out), &m); err != nil {
		t.Fatalf("%v: %s", err, r.out)
	}
	return m
}

// execute runs the tool in the process's own environment, with no workspace.
func execute(t *testing.T, stdin string, args ...string) skillResult {
	t.Helper()
	var out, errs bytes.Buffer
	code := Execute(args, Env{
		Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errs, Getenv: os.Getenv, Now: time.Now,
		Terminal: func() bool { return false },
	})
	return skillResult{code, out.String(), errs.String()}
}

// skill-distribution: show, install, presets, ownership and --check.
// Ported from episodes-cli, where intentions-cli's was ported for a set of one.
func TestSkillShowAndInstall(t *testing.T) {
	work := t.TempDir()
	t.Setenv(store.EnvWorkspace, "")
	cwd, _ := os.Getwd()
	_ = os.Chdir(work)
	defer func() { _ = os.Chdir(cwd) }()
	t.Setenv("HOME", filepath.Join(work, "home"))
	t.Setenv("USERPROFILE", filepath.Join(work, "home")) // os.UserHomeDir on Windows

	js := func(args ...string) (map[string]any, int) {
		t.Helper()
		r := execute(t, "", append(args, "--json")...)
		if r.out == "" {
			return nil, r.code
		}
		return r.json(t), r.code
	}
	errOf := func(args ...string) (string, int) {
		t.Helper()
		r := execute(t, "", append(args, "--json")...)
		return r.err, r.code
	}

	// show needs no workspace and renders the embedded skill.
	show := execute(t, "", "skill", "show")
	if show.code != 0 || !strings.HasPrefix(show.out, "---\n") || !strings.Contains(show.out, "name: technes") {
		t.Fatalf("show: %d %q", show.code, show.out)
	}
	if sj, _ := js("skill", "show"); sj["content"] != show.out || sj["version"] != "dev" {
		t.Errorf("show json: %v", sj["version"])
	}

	// Fresh install; idempotent reinstall; check.
	target := filepath.Join(work, ".claude", "skills", "technes", "SKILL.md")
	r, code := js("skill", "install")
	if code != 0 || r["created"] != true || !samePath(r["path"].(string), target) || r["harness"] != "claude" {
		t.Fatalf("install: %d %v", code, r)
	}
	if b, _ := os.ReadFile(target); string(b) != show.out {
		t.Error("installed content differs from show")
	}
	if r, code = js("skill", "install"); code != 0 || r["unchanged"] != true {
		t.Errorf("reinstall: %v", r)
	}
	if r, code = js("skill", "install", "--check"); code != 0 || r["status"] != "ok" {
		t.Errorf("check: %d %v", code, r)
	}
	// Installed by an older binary whose skill text was the same: ok, and updated
	// in place without --force.
	_ = os.WriteFile(target, skill.Core().Render("0.0.1"), 0o644)
	if r, code = js("skill", "install", "--check"); code != 0 || r["status"] != "ok" {
		t.Errorf("check an older install: %d %v", code, r)
	}
	if r, code = js("skill", "install"); code != 0 || r["updated"] != true {
		t.Errorf("update an older install: %v", r)
	}

	// A foreign file is protected; --force replaces it; a drifted own file is updated.
	_ = os.WriteFile(target, []byte("# mine\n"), 0o644)
	if msg, code := errOf("skill", "install"); code != 2 || !strings.Contains(msg, "--force") {
		t.Errorf("foreign: %d %s", code, msg)
	}
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "foreign" {
		t.Errorf("check foreign: %d %v", code, r)
	}
	if r, code = js("skill", "install", "--force"); code != 0 || r["updated"] != true {
		t.Errorf("force: %v", r)
	}
	b, _ := os.ReadFile(target)
	_ = os.WriteFile(target, []byte(strings.Replace(string(b), "## The loop", "## The loop!", 1)), 0o644)
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "differs" {
		t.Errorf("check differs: %d %v", code, r)
	}
	if r, code = js("skill", "install"); code != 0 || r["updated"] != true {
		t.Errorf("update own: %v", r)
	}
	_ = os.Remove(target)
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "missing" {
		t.Errorf("check missing: %d %v", code, r)
	}
	js("skill", "install")

	// Presets: copilot, agents (user), cursor, agents-md, several at once, --dir.
	if _, code = js("skill", "install", "--harness", "copilot"); code != 0 {
		t.Error("copilot")
	}
	if b, err := os.ReadFile(filepath.Join(work, ".github", "skills", "technes", "SKILL.md")); err != nil || string(b) != show.out {
		t.Error("copilot target missing or different from the claude preset's")
	}
	js("skill", "install", "--harness", "agents", "--user")
	if _, err := os.Stat(filepath.Join(work, "home", ".agents", "skills", "technes", "SKILL.md")); err != nil {
		t.Error("agents user target missing")
	}
	js("skill", "install", "--harness", "cursor")
	c, _ := os.ReadFile(filepath.Join(work, ".cursor", "rules", "technes.mdc"))
	if !strings.Contains(string(c), "alwaysApply: false") || !strings.Contains(string(c), "regenerate with: technes skill install --harness cursor -->") {
		t.Errorf("cursor rule shape:\n%s", c)
	}
	_ = os.WriteFile(filepath.Join(work, "AGENTS.md"), []byte("# Project\n\nBuild with make.\n"), 0o644)
	js("skill", "install", "--harness", "agents-md")
	am, _ := os.ReadFile(filepath.Join(work, "AGENTS.md"))
	if !strings.HasPrefix(string(am), "# Project\n\nBuild with make.\n\n<!-- technes:skill:start") ||
		!strings.Contains(string(am), "\n## technes — keeping skills with their reasons\n") ||
		!strings.HasSuffix(string(am), "<!-- technes:skill:end -->\n") {
		t.Errorf("agents-md splice:\n%s", am)
	}
	if sec := execute(t, "", "skill", "show", "--harness", "agents-md"); !strings.HasPrefix(sec.out, "<!-- technes:skill:start") || !strings.HasSuffix(sec.out, "<!-- technes:skill:end -->\n") {
		t.Errorf("show agents-md: %q", sec.out)
	}
	js("skill", "install", "--harness", "agents-md", "--file", "GEMINI.md")
	if _, err := os.Stat(filepath.Join(work, "GEMINI.md")); err != nil {
		t.Error("--file target missing")
	}
	_ = os.WriteFile(filepath.Join(work, "BROKEN.md"), []byte("<!-- technes:skill:start — installed by technes dev; regenerate with: technes skill install --harness agents-md -->\nhalf\n"), 0o644)
	if _, code := errOf("skill", "install", "--harness", "agents-md", "--file", "BROKEN.md"); code != 1 {
		t.Errorf("broken markers: exit %d", code)
	}
	if multi, _ := js("skill", "install", "--harness", "claude", "--harness", "cursor"); len(multi["targets"].([]any)) != 2 {
		t.Errorf("multi targets: %v", multi["targets"])
	}
	js("skill", "install", "--dir", filepath.Join(work, "tmp", "skills"))
	if _, err := os.Stat(filepath.Join(work, "tmp", "skills", "SKILL.md")); err != nil {
		t.Error("dir target missing")
	}

	// Conflicting flags write nothing.
	for _, args := range [][]string{
		{"--user", "--dir", "x"},
		{"--harness", "cursor", "--user"},
		{"--file", "AGENTS.md"},
		{"--harness", "nope"},
		{"--skill", "technes"},
	} {
		if _, code := errOf(append([]string{"skill", "install"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if _, err := os.Stat(filepath.Join(work, "x")); err == nil {
		t.Error("a refused install wrote x")
	}

	// Copilot duplicate warning: .claude and .github already hold the skill.
	w, _ := js("skill", "install", "--harness", "agents")
	if ws, _ := w["warnings"].([]any); len(ws) == 0 {
		t.Error("expected a duplicate-location warning")
	}
}

// samePath compares two paths after resolving symlinks (macOS temp dirs live
// under /private).
func samePath(a, b string) bool {
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	return ra != "" && ra == rb
}

// skillCode gives the commands and the inline code of the skill, one logical
// line each: a fenced line, joined to the next when it ends with a backslash,
// or a span between backticks.
func skillCode(body string) []string {
	var out []string
	fenced, joined := false, ""
	for _, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			joined += " " + strings.TrimSuffix(t, "\\")
			if !strings.HasSuffix(t, "\\") {
				out = append(out, joined)
				joined = ""
			}
			continue
		}
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(l, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// skill-distribution: the skill says what is true of the tool.
func TestSkillNamesWhatExists(t *testing.T) {
	body := string(skill.Core().Body())
	root := (&app{Env: System()}).root()
	verbs := map[string]*cobra.Command{}
	for _, c := range root.Commands() {
		verbs[c.Name()] = c
	}
	known := func(c *cobra.Command, flag string) bool {
		return c.Flags().Lookup(flag) != nil || c.InheritedFlags().Lookup(flag) != nil || root.PersistentFlags().Lookup(flag) != nil
	}
	call := regexp.MustCompile(`technes ([a-z]+)\b([^#]*)`)
	flag := regexp.MustCompile(`(?:^|\s)--([a-z][a-z-]*)`)
	calls := 0
	for _, code := range skillCode(body) {
		for _, m := range call.FindAllStringSubmatch(code, -1) {
			c, ok := verbs[m[1]]
			if !ok {
				t.Errorf("the skill names technes %s, which isn't a verb: %q", m[1], code)
				continue
			}
			calls++
			for _, f := range flag.FindAllStringSubmatch(m[2], -1) {
				if !known(c, f[1]) {
					t.Errorf("technes %s has no --%s: %q", m[1], f[1], code)
				}
			}
		}
		if !call.MatchString(code) {
			for _, f := range flag.FindAllStringSubmatch(code, -1) {
				if !slices.ContainsFunc(root.Commands(), func(c *cobra.Command) bool { return known(c, f[1]) }) {
					t.Errorf("no verb has --%s: %q", f[1], code)
				}
			}
		}
	}
	if calls < 10 {
		t.Errorf("only %d commands were found in the skill; is the parsing broken?", calls)
	}
	vars := []string{store.EnvWorkspace, claims.EnvClaims, envAuthor, envHarness, envModel}
	for _, v := range regexp.MustCompile(`TECHNES_[A-Z_]+`).FindAllString(body, -1) {
		if !slices.Contains(vars, v) {
			t.Errorf("the skill names %s, which the tool doesn't read", v)
		}
	}
	for _, v := range vars {
		if !strings.Contains(body, v) {
			t.Errorf("the skill doesn't name %s", v)
		}
	}
	// The exit codes are the root help's, in the same order.
	codes := regexp.MustCompile("`([0-5])` ").FindAllStringSubmatch(body[strings.Index(body, "Exit codes:"):], -1)
	if len(codes) != 6 {
		t.Fatalf("the skill gives %d exit codes, not 6", len(codes))
	}
	for i, c := range codes {
		if c[1] != string(rune('0'+i)) {
			t.Errorf("exit code %d is out of order", i)
		}
	}
}

// skill-distribution: decide is only ever something the person runs.
func TestSkillLeavesDecideToThePerson(t *testing.T) {
	for _, code := range skillCode(string(skill.Core().Body())) {
		// A command with a path is one the person is given, for a skill they wrote.
		if strings.HasPrefix(strings.TrimSpace(code), "technes decide") && !strings.Contains(code, "never yours") && strings.Contains(code, "--") &&
			!strings.HasPrefix(strings.TrimSpace(code), "technes decide ./") {
			t.Errorf("the skill runs decide: %q", code)
		}
	}
	body := string(skill.Core().Body())
	fenced := false
	for _, l := range strings.Split(body, "\n") {
		t2 := strings.TrimSpace(l)
		if strings.HasPrefix(t2, "```") {
			fenced = !fenced
			continue
		}
		if fenced && strings.HasPrefix(t2, "technes decide") {
			t.Errorf("a command block runs decide: %q", l)
		}
	}
	// Each mention is in a line, or follows one, that says the person runs it.
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		if !strings.Contains(l, "technes decide") {
			continue
		}
		near := l
		if i > 0 {
			near = lines[i-1] + " " + l
		}
		if !regexp.MustCompile(`\brun\b|their act|never yours`).MatchString(near) {
			t.Errorf("technes decide is named without saying that the person runs it: %q", near)
		}
	}
}

// reading: list --json gives the person, also in an empty workspace.
func TestListGivesThePerson(t *testing.T) {
	e := newEnv(t)
	e.init()
	if m := object(t, e.inOK("list", "--json")); at(m, "person") != ada {
		t.Error(m)
	}
}
