package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const ada = "https://example.com/ada"

// Claim ids for the stand-in.
var (
	c1 = claim(1)
	c2 = claim(2)
	c3 = claim(3)
)

func claim(n int) string { return fmt.Sprintf("clm_01a27400-0000-7000-8000-%012d", n) }

func synthesis(n int) string { return fmt.Sprintf("syn_01a27400-0000-7000-8000-%012d", n) }

// TestMain lets the test binary stand in for the particulars command, or be the
// tool itself in a process of its own.
func TestMain(m *testing.M) {
	switch {
	case strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "particulars":
		os.Exit(standIn(os.Args[1:]))
	case os.Getenv("TECHNES_TEST_TOOL") != "":
		os.Exit(Execute(os.Args[1:], System()))
	}
	dir, err := installStandIn()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	standInDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// standInDir holds the particulars command that every test runs.
var standInDir string

// installStandIn copies the test binary to a new directory as particulars. It is
// a copy because Windows doesn't delete a link to a program that is running.
func installStandIn() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "technes-stand-in-")
	if err != nil {
		return "", err
	}
	name := "particulars"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return dir, os.WriteFile(filepath.Join(dir, name), data, 0o755)
}

// store is what the stand-in holds, in the JSON of particulars show, by id.
type claimStore struct {
	NoShow bool   // an older particulars
	Fail   int    // an exit code for everything
	Root   string // what particulars workspace gives; the directory it runs in, if empty
	Delay  int    // milliseconds to wait before answering about a claim
	Claims map[string]map[string]any
}

// standIn answers as particulars 0.25.0 does, and as the show verb after it.
func standIn(args []string) int {
	log, err := os.OpenFile(os.Getenv("STAND_IN")+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		cwd, _ := os.Getwd()
		fmt.Fprintln(log, filepath.Base(cwd), args)
		_ = log.Close()
	}
	data, err := os.ReadFile(os.Getenv("STAND_IN"))
	var s claimStore
	if err != nil || json.Unmarshal(data, &s) != nil {
		return 1
	}
	fail := func(code int, kind, message string) int {
		fmt.Fprintf(os.Stderr, `{"error":{"code":%q,"message":%q}}`+"\n", kind, message)
		return code
	}
	if s.Fail != 0 {
		return fail(s.Fail, "no_workspace", "no workspace found")
	}
	if args[0] == "workspace" {
		root := s.Root
		if root == "" {
			root, _ = os.Getwd()
		}
		out, _ := json.Marshal(map[string]string{"root": root, "via": "marker"})
		fmt.Println(string(out))
		return 0
	}
	verb, id := args[0], args[1]
	time.Sleep(time.Duration(s.Delay) * time.Millisecond)
	if verb == "show" && s.NoShow {
		fmt.Fprintln(os.Stderr, `error: unknown command "show" for "particulars"`)
		return 2
	}
	c := s.Claims[id]
	if c == nil {
		return fail(3, "not_found", id+": not found")
	}
	if verb == "lineage" {
		if r, ok := c["retraction"].(map[string]any); ok {
			c["superseded_by"] = r["superseded_by"]
		}
		delete(c, "retraction")
		delete(c, "source")
	}
	out, _ := json.Marshal(c)
	fmt.Println(string(out))
	return 0
}

type env struct {
	t        *testing.T
	root     string
	now      time.Time
	vars     map[string]string
	terminal bool
	stdin    io.Reader
	claims   claimStore
	client   string // the name that an MCP client gives
	extended bool   // whether it declares the Skills extension
	views    bool   // whether it declares MCP Apps with HTML views
	protocol string // the version of the protocol it asks for, by default the latest
}

// newEnv has a workspace path that nothing is at yet, and a stand-in with three
// claims that Ada's harness recorded.
func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{
		t: t, root: filepath.Join(t.TempDir(), "practice"), now: time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC),
		vars: map[string]string{"TECHNES_AUTHOR": ada, "TECHNES_HARNESS": "claude", "TECHNES_MODEL": "a-model"}, stdin: strings.NewReader(""), client: "test",
		claims: claimStore{Claims: map[string]map[string]any{}},
	}
	for i, id := range []string{c1, c2, c3} {
		e.claims.Claims[id] = map[string]any{
			"id": id, "type": "claim", "content": fmt.Sprintf("Statement %d.", i+1), "timestamp": "2026-12-01T00:00:00Z",
			"source": map[string]any{"author": ada, "harness": "claude"}, "retracted": false,
		}
	}
	t.Setenv("PATH", standInDir)
	t.Setenv("STAND_IN", filepath.Join(t.TempDir(), "claims.json"))
	e.save()
	return e
}

func (e *env) save() {
	e.t.Helper()
	data, err := json.Marshal(e.claims)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("STAND_IN"), data, 0o644); err != nil {
		e.t.Fatal(err)
	}
}

// retract withdraws a claim at a time.
func (e *env) retract(id, at, reason string) {
	e.claims.Claims[id]["retracted"] = true
	e.claims.Claims[id]["retraction"] = map[string]any{
		"timestamp": at, "reason": reason, "kind": "supersession", "superseded_by": c3, "source": map[string]any{"author": "Grace"},
	}
	e.save()
}

// looked gives the commands the stand-in was given.
func (e *env) looked() []string {
	data, _ := os.ReadFile(os.Getenv("STAND_IN") + ".log")
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

type result struct {
	exit     int
	out, err string
}

func (e *env) env(out, errs io.Writer) Env {
	return Env{
		Stdin: e.stdin, Stdout: out, Stderr: errs,
		Getenv: func(k string) string { return e.vars[k] }, Now: func() time.Time { return e.now },
		Terminal: func() bool { return e.terminal },
	}
}

func (e *env) run(args ...string) result {
	e.t.Helper()
	var out, errs bytes.Buffer
	return result{Execute(args, e.env(&out, &errs)), out.String(), errs.String()}
}

// in runs a verb in the workspace, whatever the current directory is.
func (e *env) in(args ...string) result {
	e.t.Helper()
	return e.run(append(args, "--workspace", e.root)...)
}

func (e *env) ok(args ...string) string {
	e.t.Helper()
	r := e.run(args...)
	if r.exit != 0 {
		e.t.Fatalf("technes %v: exit %d\n%s%s", args, r.exit, r.out, r.err)
	}
	return r.out
}

func (e *env) inOK(args ...string) string {
	e.t.Helper()
	return e.ok(append(args, "--workspace", e.root)...)
}

// refused fails unless a verb exits 2, says each part, and changes no file.
func (e *env) refused(args []string, parts ...string) {
	e.t.Helper()
	before := snapshot(e.t, e.root)
	r := e.in(args...)
	if r.exit != 2 {
		e.t.Errorf("technes %v: exit %d, want 2\n%s%s", args, r.exit, r.out, r.err)
	}
	has(e.t, r.err, parts...)
	same(e.t, before, snapshot(e.t, e.root))
}

func (e *env) init() {
	e.t.Helper()
	e.ok("init", e.root, "--person", ada)
}

// tick moves the clock on.
func (e *env) tick() { e.now = e.now.Add(time.Minute) }

// source writes an ordinary skill somewhere else, with files as path and text.
func (e *env) source(name, body string, files ...string) string {
	e.t.Helper()
	dir := filepath.Join(e.t.TempDir(), "source")
	files = append(files, "SKILL.md", "---\nname: "+name+"\ndescription: Does it.\nmetadata:\n  technes: \"technes/0.1\"\n---\n\n"+body+"\n")
	for i := 0; i < len(files); i += 2 {
		write(e.t, filepath.Join(dir, filepath.FromSlash(files[i])), files[i+1])
	}
	return dir
}

// draft drafts a version that rests on some claims, and moves the clock on.
func (e *env) draft(name, body string, claims ...string) {
	e.t.Helper()
	args := []string{"draft", e.source(name, body), "--no-episodes"}
	for _, c := range claims {
		args = append(args, "--rests-on", c)
	}
	if len(claims) == 0 {
		args = append(args, "--no-claims")
	}
	e.inOK(args...)
	e.tick()
}

// decide answers as the person, and moves the clock on.
func (e *env) decide(answer string, args ...string) string {
	e.t.Helper()
	e.terminal, e.stdin = true, strings.NewReader(answer)
	defer func() { e.terminal, e.stdin = false, strings.NewReader("") }()
	out := e.inOK(append([]string{"decide"}, args...)...)
	e.tick()
	return out
}

// clean fails unless the workspace is valid with no warning.
func (e *env) clean() {
	e.t.Helper()
	if out := e.ok("validate", e.root); !strings.Contains(out, "0 breaches, 0 warnings") {
		e.t.Errorf("the validator says:\n%s", out)
	}
	if out := e.inOK("index", "--check"); !strings.Contains(out, "up to date") {
		e.t.Error(out)
	}
}

func (e *env) path(p string) string { return filepath.Join(e.root, filepath.FromSlash(p)) }

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// snapshot gives every file under a directory with what it holds.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}

func same(t *testing.T, before, after map[string]string) {
	t.Helper()
	for p, text := range after {
		if was, ok := before[p]; !ok {
			t.Errorf("%s was added", p)
		} else if was != text {
			t.Errorf("%s was changed", p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			t.Errorf("%s was removed", p)
		}
	}
}

func added(before, after map[string]string) []string {
	var out []string
	for p := range after {
		if _, ok := before[p]; !ok {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("%q is not in:\n%s", p, text)
		}
	}
}

func hasNot(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(text, p) {
			t.Errorf("%q is in:\n%s", p, text)
		}
	}
}

// inOrder fails unless the parts come one after the other.
func inOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	at := 0
	for _, p := range parts {
		i := strings.Index(text[at:], p)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", p, text)
		}
		at += i + len(p)
	}
}

// object reads a JSON object into nested maps.
func object(t *testing.T, text string) map[string]any {
	t.Helper()
	var m map[string]any
	dec := json.NewDecoder(strings.NewReader(text))
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("%v in:\n%s", err, text)
	}
	if dec.More() {
		t.Fatalf("more than one JSON value in:\n%s", text)
	}
	return m
}

// at follows keys and list places into a JSON value.
func at(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			l, _ := v.([]any)
			if k >= len(l) {
				return nil
			}
			v = l[k]
		}
	}
	return v
}

func removeIfThere(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}
