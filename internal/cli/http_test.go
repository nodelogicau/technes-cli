package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/api"
	"github.com/nodelogicau/technes-cli/internal/mcp"
)

// lockedBuffer is standard error for a server running in another goroutine.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// server is technes serve --mcp --api --http on a free loopback port.
type server struct {
	base     string
	token    string
	stop     context.CancelFunc
	done     chan error
	stderr   *lockedBuffer
	client   string
	extended bool
	views    bool
}

var listening = regexp.MustCompile(`at (127\.0\.0\.1:\d+)/mcp`)

// serve starts a server on the workspace, and stops it when the test ends.
func (e *env) serve(token string) *server {
	e.t.Helper()
	return e.serveWith(token, mcp.Options{})
}

// serveWith is serve with options beside those that every server here has.
func (e *env) serveWith(token string, opts mcp.Options) *server {
	e.t.Helper()
	s := &server{token: token, done: make(chan error, 1), stderr: &lockedBuffer{}, client: e.client}
	a := &app{Env: e.env(io.Discard, s.stderr)}
	ctx, stop := context.WithCancel(context.Background())
	s.stop = stop
	opts.Root, opts.Version, opts.Now = e.root, version, a.Now
	go func() { s.done <- a.serveHTTP(ctx, opts, "127.0.0.1:0", token, true, true) }()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if m := listening.FindStringSubmatch(s.stderr.String()); m != nil {
			s.base = "http://" + m[1]
			break
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("the server didn't start: %s", s.stderr.String())
		}
	}
	e.t.Cleanup(func() {
		stop()
		if err := <-s.done; err != nil {
			e.t.Errorf("serve: %v", err)
		}
	})
	return s
}

// shutdown stops the server and waits for it to return.
func (s *server) shutdown(t *testing.T) error {
	t.Helper()
	s.stop()
	select {
	case err := <-s.done:
		s.done <- nil // for the cleanup
		return err
	case <-time.After(shutdownGrace):
		t.Fatal("the server didn't stop")
		return nil
	}
}

// authorized adds a bearer token to every request.
type authorized struct{ token string }

func (a authorized) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if a.token != "" {
		r.Header.Set("Authorization", "Bearer "+a.token)
	}
	return http.DefaultTransport.RoundTrip(r)
}

// connect starts an MCP session over HTTP with a token.
func (s *server) connect(t *testing.T, token string) (*sdk.ClientSession, error) {
	t.Helper()
	c := sdk.NewClient(&sdk.Implementation{Name: s.client, Version: "1"}, declaring(s.extended, s.views))
	cs, err := c.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint: s.base + "/mcp", HTTPClient: &http.Client{Transport: authorized{token}},
	}, nil)
	if err == nil {
		t.Cleanup(func() { _ = cs.Close() })
	}
	return cs, err
}

func (s *server) session(t *testing.T) *sdk.ClientSession {
	t.Helper()
	cs, err := s.connect(t, s.token)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

type answer struct {
	status int
	header http.Header
	body   string
}

// request sends a request with the server's token, and any headers given as
// name and value.
func (s *server) request(t *testing.T, method, path string, headers ...string) answer {
	t.Helper()
	req, err := http.NewRequest(method, s.base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	for i := 0; i < len(headers); i += 2 {
		if headers[i] == "Host" {
			req.Host = headers[i+1]
		} else {
			req.Header.Set(headers[i], headers[i+1])
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return answer{resp.StatusCode, resp.Header, string(body)}
}

func (s *server) get(t *testing.T, path string) answer {
	t.Helper()
	return s.request(t, http.MethodGet, path)
}

// compact is a verb's JSON as a view serves it.
func compact(t *testing.T, text string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(text)); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	return b.String() + "\n"
}

func errorCode(t *testing.T, a answer) string {
	t.Helper()
	code, _ := at(object(t, a.body), "error", "code").(string)
	return code
}

// --- http-serving: Serving MCP over HTTP ---

func TestAClientWithoutTheToken(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	for _, token := range []string{"", "wrong"} {
		req, _ := http.NewRequest(http.MethodPost, s.base+"/mcp", strings.NewReader(`{}`))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("WWW-Authenticate") != `Bearer realm="technes"` {
			t.Errorf("token %q: %d %v", token, resp.StatusCode, resp.Header)
		}
	}
	if _, err := s.connect(t, "wrong"); err == nil {
		t.Error("a client with the wrong token connected")
	}
	cs := s.session(t)
	if got, isErr := call(t, cs, "show", map[string]any{"skill": "a"}); isErr || got != e.inOK("show", "a", "--history", "--json") {
		t.Error(got)
	}
}

func TestASessionStartsAfterAClaimWasRetracted(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	first := s.session(t).InitializeResult().Instructions
	has(t, first, "No reason of a skill served here was found withdrawn")

	e.retract(c1, "2026-12-14T10:00:00Z", "It has a cursor now.")
	second := s.session(t).InitializeResult().Instructions
	if !strings.HasPrefix(second, c1+" was withdrawn on 2026-12-14 10:00 UTC: It has a cursor now.\n") {
		t.Errorf("it doesn't begin with the reason:\n%s", second)
	}
}

func TestAFileToken(t *testing.T) {
	e := newEnv(t)
	file := filepath.Join(t.TempDir(), "token")
	write(t, file, "s3cret\n")
	e.vars[EnvHTTPToken] = "from-the-environment"
	a := &app{Env: e.env(io.Discard, io.Discard)}
	if got, err := a.httpToken(file); err != nil || got != "s3cret" {
		t.Errorf("%q %v", got, err)
	}
	if got, _ := a.httpToken(""); got != "from-the-environment" {
		t.Errorf("%q", got)
	}
	if _, err := a.httpToken(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a missing token file was taken")
	}
}

// --- http-serving: No token only on loopback ---

func TestEveryInterfaceWithoutAToken(t *testing.T) {
	e := newEnv(t)
	e.init()
	r := e.in("serve", "--mcp", "--http", ":8080")
	if r.exit != 2 || r.out != "" {
		t.Errorf("%+v", r)
	}
	has(t, r.err, ":8080", EnvHTTPToken, "--http-token-file")
}

func TestLoopbackWithoutAToken(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("")
	if _, err := s.connect(t, ""); err != nil {
		t.Errorf("a client on loopback without a token: %v", err)
	}
}

// --- http-serving: Asking over HTTP needs a token ---

func TestAskingOnLoopbackWithoutAToken(t *testing.T) {
	e := newEnv(t) // with no workspace, so it is refused before one is looked for
	for _, addr := range []string{"127.0.0.1:0", "localhost:0", ":0"} {
		r := e.in("serve", "--mcp", "--http", addr, "--ask-over-http")
		if r.exit != 2 || r.out != "" || strings.Contains(r.err, "serving") {
			t.Errorf("%s: %+v", addr, r)
		}
		has(t, r.err, EnvHTTPToken, "--http-token-file")
	}
	has(t, e.ok("serve", "--help"), "holds the token can decide as the workspace's person")
}

func TestAnAnswerWithoutTheToken(t *testing.T) {
	e := newEnv(t)
	e.init()
	e.draft("a", "Do it.", c1)
	s := e.asking()
	state := open(t, s.session(t), "a/v1").State
	before := snapshot(t, e.root)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"decide_ask_answer","arguments":{"state":"` + state + `","standing":"standing"}}}`
	for _, token := range []string{"", "wrong"} {
		req, err := http.NewRequest(http.MethodPost, s.base+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("token %q: %d", token, resp.StatusCode)
		}
	}
	same(t, before, snapshot(t, e.root))
}

// --- http-serving: Readiness and other paths ---

func TestAReadinessProbe(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	s.token = ""
	a := s.get(t, "/healthz")
	if a.status != http.StatusOK || compact(t, a.body) != compact(t, `{"status":"ok","version":"`+version+`"}`) {
		t.Errorf("%+v", a)
	}
	for _, path := range []string{"/", "/skills", "/mcp/other"} {
		if a := s.get(t, path); a.status != http.StatusNotFound {
			t.Errorf("%s: %d", path, a.status)
		}
	}
}

// --- http-serving: Shutting down ---

func TestAContainerIsStopped(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	cs := s.session(t)
	e.claims.Delay = 500
	e.save()
	got := make(chan string, 1)
	go func() {
		r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "staleness"})
		if err != nil {
			got <- "error: " + err.Error()
			return
		}
		got <- r.Content[0].(*sdk.TextContent).Text
	}()
	time.Sleep(200 * time.Millisecond) // the call is waiting on particulars
	if err := s.shutdown(t); err != nil {
		t.Errorf("serve: %v", err)
	}
	if text := <-got; !strings.Contains(text, `"stale"`) {
		t.Errorf("the call in flight didn't finish: %s", text)
	}
}

// --- http-serving: Read-only REST views ---

func TestListingSkills(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	a := s.get(t, "/api/v1/skills")
	if a.status != http.StatusOK || a.body != compact(t, e.inOK("list", "--json")) {
		t.Errorf("%+v", a)
	}
	if a.header.Get("Content-Type") != "application/json; charset=utf-8" || a.header.Get("Cache-Control") != "no-cache" {
		t.Errorf("%v", a.header)
	}
}

// Each view has the value of its verb's --json output.
func TestEachViewIsItsVerb(t *testing.T) {
	e := approved(t, "a", c1)
	e.draft("a", "Better.", c2)
	e.retract(c1, "2026-12-14T10:00:00Z", "Gone.")
	s := e.serve("s3cret")
	for path, verb := range map[string][]string{
		"/api/v1/skills":          {"list"},
		"/api/v1/skills?all=true": {"list", "--all"},
		"/api/v1/skills/a":        {"show", "a", "--history"},
		"/api/v1/skills/a/v2":     {"show", "a/v2", "--history"},
		"/api/v1/stale":           {"stale"},
		"/api/v1/stale?all=false": {"stale"},
		"/api/v1/stale?all=true":  {"stale", "--all"},
		"/api/v1/validate":        {"validate"},
		"/api/v1/status":          {"workspace"},
	} {
		a := s.get(t, path)
		if want := compact(t, e.inOK(append(verb, "--json")...)); a.status != http.StatusOK || a.body != want {
			t.Errorf("%s: %d\n%s\nwant\n%s", path, a.status, a.body, want)
		}
	}
	if a := s.get(t, "/api/v1/openapi.json"); a.status != http.StatusOK || at(object(t, a.body), "info", "version") != version {
		t.Errorf("%+v", a)
	}
}

// The document describes every route.
func TestTheDocumentNamesEveryView(t *testing.T) {
	e := approved(t, "a", c1)
	paths, _ := at(object(t, e.serve("s3cret").get(t, "/api/v1/openapi.json").body), "paths").(map[string]any)
	for _, route := range api.Routes() {
		if paths[route] == nil {
			t.Errorf("%s isn't described", route)
		}
	}
	if len(paths) != len(api.Routes()) {
		t.Errorf("%d paths described, %d served", len(paths), len(api.Routes()))
	}
}

func TestAnUnknownSkill(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	for _, path := range []string{"/api/v1/skills/no-such-skill", "/api/v1/skills/a/v9", "/api/v1/skills/a/latest", "/api/v1/nothing"} {
		if a := s.get(t, path); a.status != http.StatusNotFound || errorCode(t, a) != "not_found" {
			t.Errorf("%s: %+v", path, a)
		}
	}
	// A name that looks like a flag is a name.
	if a := s.get(t, "/api/v1/skills/--all"); a.status != http.StatusNotFound {
		t.Errorf("%+v", a)
	}
}

func TestAMisspeltParameter(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	for path, part := range map[string]string{
		"/api/v1/stale?al=true":           `"al"`,
		"/api/v1/stale?all=yes":           `"all"`,
		"/api/v1/stale?all=true&all=true": `"all"`,
		"/api/v1/status?all=true":         `"all"`,
	} {
		a := s.get(t, path)
		if a.status != http.StatusBadRequest || errorCode(t, a) != "usage" {
			t.Errorf("%s: %+v", path, a)
		}
		has(t, errorMessage(t, a), part)
	}
}

func errorMessage(t *testing.T, a answer) string {
	t.Helper()
	msg, _ := at(object(t, a.body), "error", "message").(string)
	return msg
}

func TestAWrite(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	before := snapshot(t, e.root)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		a := s.request(t, method, "/api/v1/skills")
		if a.status != http.StatusMethodNotAllowed || a.header.Get("Allow") != "GET, HEAD" || errorCode(t, a) != "method_not_allowed" {
			t.Errorf("%s: %+v", method, a)
		}
	}
	same(t, before, snapshot(t, e.root))
}

func TestAWorkspaceWithErrors(t *testing.T) {
	e := approved(t, "a", c1)
	write(t, e.path("skills/a/v1/a/SKILL.md"), "changed\n")
	want := e.in("validate", "--json")
	if want.exit != 4 {
		t.Fatalf("the workspace has no error: %+v", want)
	}
	s := e.serve("s3cret")
	if a := s.get(t, "/api/v1/validate"); a.status != http.StatusOK || a.body != compact(t, want.out) {
		t.Errorf("%+v", a)
	}
}

func TestViewsAreCached(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	a := s.get(t, "/api/v1/skills")
	etag := a.header.Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	if b := s.request(t, http.MethodGet, "/api/v1/skills", "If-None-Match", etag); b.status != http.StatusNotModified || b.body != "" {
		t.Errorf("%+v", b)
	}
	if b := s.request(t, http.MethodHead, "/api/v1/skills"); b.status != http.StatusOK || b.body != "" || b.header.Get("ETag") != etag {
		t.Errorf("%+v", b)
	}
}

func TestViewsBehindTheToken(t *testing.T) {
	e := approved(t, "a", c1)
	s := e.serve("s3cret")
	s.token = ""
	if a := s.get(t, "/api/v1/skills"); a.status != http.StatusUnauthorized || errorCode(t, a) != "unauthorized" {
		t.Errorf("%+v", a)
	}

	// Without a token, only requests addressed to loopback are answered.
	open := e.serve("")
	if a := open.get(t, "/api/v1/skills"); a.status != http.StatusOK {
		t.Errorf("%+v", a)
	}
	if a := open.request(t, http.MethodGet, "/api/v1/skills", "Host", "attacker.example"); a.status != http.StatusForbidden || errorCode(t, a) != "forbidden" {
		t.Errorf("%+v", a)
	}
}

// The REST views alone, without MCP.
func TestViewsWithoutMCP(t *testing.T) {
	e := approved(t, "a", c1)
	s := &server{token: "", done: make(chan error, 1), stderr: &lockedBuffer{}, client: e.client}
	a := &app{Env: e.env(io.Discard, s.stderr)}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		s.done <- a.serveHTTP(ctx, mcp.Options{Root: e.root, Version: version, Now: a.Now}, "127.0.0.1:0", "", false, true)
	}()
	m := regexp.MustCompile(`at (127\.0\.0\.1:\d+)/api/v1/`)
	for deadline := time.Now().Add(5 * time.Second); s.base == ""; time.Sleep(10 * time.Millisecond) {
		if found := m.FindStringSubmatch(s.stderr.String()); found != nil {
			s.base = "http://" + found[1]
		} else if time.Now().After(deadline) {
			t.Fatal(s.stderr.String())
		}
	}
	if r := s.get(t, "/api/v1/skills"); r.status != http.StatusOK {
		t.Errorf("%+v", r)
	}
	if r := s.request(t, http.MethodPost, "/mcp"); r.status != http.StatusNotFound {
		t.Errorf("/mcp without --mcp: %+v", r)
	}
	stop()
	if err := <-s.done; err != nil {
		t.Error(err)
	}
}

// --- mcp-server: Serving needs --mcp ---

func TestRESTOnStdio(t *testing.T) {
	e := newEnv(t)
	e.init()
	for args, part := range map[string]string{
		"serve --api":                        "--http",
		"serve --mcp --http-token-file nope": "--http",
	} {
		r := e.in(strings.Fields(args)...)
		if r.exit != 2 || r.out != "" {
			t.Errorf("%s: %+v", args, r)
		}
		has(t, r.err, part)
	}
}

func TestAskingOverHTTPWithTheWrongFlags(t *testing.T) {
	e := newEnv(t) // with no workspace, so each is refused before one is looked for
	e.vars[EnvHTTPToken] = "s3cret"
	for args, parts := range map[string][]string{
		"serve --mcp --ask-over-http":                                {"--ask-over-http", "--http"},
		"serve --api --http 127.0.0.1:0 --ask-over-http":             {"--ask-over-http", "--mcp"},
		"serve --mcp --http 127.0.0.1:0 --ask-over-http --no-ask":    {"--ask-over-http", "--no-ask"},
		"serve --mcp --http 127.0.0.1:0 --ask-over-http --read-only": {"--ask-over-http", "--read-only"},
	} {
		r := e.in(strings.Fields(args)...)
		if r.exit != 2 || r.out != "" {
			t.Errorf("%s: %+v", args, r)
		}
		has(t, r.err, parts...)
	}
}
