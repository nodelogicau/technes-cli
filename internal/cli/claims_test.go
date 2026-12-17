package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

const claimsToken = "s3cret-claims-token"

// claimsServer serves /particulars/api/v1/objects/{id} from the stand-in's
// claims, as particulars serve --api does, and keeps what it was asked.
type claimsServer struct {
	*httptest.Server
	mu       sync.Mutex
	asked    []*http.Request
	status   int    // answered to everything when set
	redirect string // answered with a redirect to it when set
}

func newClaimsServer(t *testing.T) *claimsServer {
	t.Helper()
	s := &claimsServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.asked = append(s.asked, r)
		status, redirect := s.status, s.redirect
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fail := func(code int, kind, message string) {
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"error":{"code":%q,"message":%q}}`+"\n", kind, message)
		}
		id, ok := strings.CutPrefix(r.URL.Path, "/particulars/api/v1/objects/")
		switch {
		case redirect != "":
			http.Redirect(w, r, redirect, http.StatusFound)
			return
		case status == http.StatusUnauthorized:
			fail(status, "unauthorized", "a token is needed")
			return
		case status != 0:
			fail(status, "runtime", "the store is being moved")
			return
		case !ok || r.Method != http.MethodGet:
			fail(http.StatusNotFound, "not_found", "no such view")
			return
		}
		var store claimStore
		data, err := os.ReadFile(os.Getenv("STAND_IN"))
		if err != nil || json.Unmarshal(data, &store) != nil {
			fail(http.StatusInternalServerError, "runtime", "no store")
			return
		}
		c := store.Claims[id]
		if c == nil {
			fail(http.StatusNotFound, "not_found", id+": not found")
			return
		}
		_ = json.NewEncoder(w).Encode(c)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *claimsServer) base() string { return s.URL + "/particulars" }

func (s *claimsServer) requests() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*http.Request(nil), s.asked...)
}

// overHTTP looks claims up from the server, with no particulars command.
func (e *env) overHTTP(s *claimsServer, token string) {
	e.t.Setenv("PATH", e.t.TempDir())
	e.vars["TECHNES_CLAIMS"] = s.base()
	e.vars["TECHNES_CLAIMS_TOKEN"] = token
}

// noToken fails if the token is in any output.
func noToken(t *testing.T, texts ...string) {
	t.Helper()
	for _, text := range texts {
		hasNot(t, text, claimsToken)
	}
}

// --- staleness: Claims are looked up through particulars ---

func TestClaimsFromAHostedParticulars(t *testing.T) {
	e := approved(t, "edit-doc-tables", c1, c2)
	e.retract(c2, "2026-12-14T10:00:00Z", "The cause was a page width.")
	fromCommand := []string{e.inOK("stale", "--json"), e.inOK("show", "edit-doc-tables", "--json"), e.inOK("stale")}

	s := newClaimsServer(t)
	e.overHTTP(s, claimsToken+"\n")
	fromServer := []string{e.inOK("stale", "--json"), e.inOK("show", "edit-doc-tables", "--json"), e.inOK("stale")}
	for i := range fromCommand {
		if fromCommand[i] != fromServer[i] {
			t.Errorf("from particulars:\n%s\nfrom the server:\n%s", fromCommand[i], fromServer[i])
		}
	}
	has(t, fromServer[2], c2+" was withdrawn on 2026-12-14 10:00 UTC: The cause was a page width.")
	noToken(t, fromServer...)

	asked := s.requests()
	if len(asked) == 0 {
		t.Fatal("the server wasn't asked")
	}
	r := asked[0]
	if r.URL.Path != "/particulars/api/v1/objects/"+c1 || r.Header.Get("Authorization") != "Bearer "+claimsToken ||
		r.Header.Get("Accept") != "application/json" || !strings.HasPrefix(r.Header.Get("User-Agent"), "technes/") {
		t.Errorf("asked %s with %v", r.URL.Path, r.Header)
	}
	if len(asked) != 6 { // each of the three reports asks about each claim once
		t.Errorf("asked %d times, want 6", len(asked))
	}
}

func TestTheTokenIsRefused(t *testing.T) {
	e := approved(t, "a", c1, c2)
	s := newClaimsServer(t)
	s.status = http.StatusUnauthorized
	e.overHTTP(s, claimsToken)
	r := e.in("stale")
	if r.exit != 0 {
		t.Fatalf("%+v", r)
	}
	has(t, r.out, "2 reasons couldn't be checked: the claims server refused the token in TECHNES_CLAIMS_TOKEN.")
	noToken(t, r.out, r.err, e.inOK("stale", "--json"), e.inOK("show", "a", "--json"))
	if n := len(s.requests()); n != 3 { // once for each report
		t.Errorf("asked %d times, want 3", n)
	}

	e.vars["TECHNES_CLAIMS_TOKEN"] = ""
	has(t, e.inOK("stale"), "2 reasons couldn't be checked: the claims server needs a token; set TECHNES_CLAIMS_TOKEN.")
	if got := s.requests(); got[len(got)-1].Header.Get("Authorization") != "" {
		t.Error("an Authorization header was sent without a token")
	}
}

func TestAClaimTheServerDoesntHave(t *testing.T) {
	e := approved(t, "a", claim(99), c1, c2)
	e.retract(c2, "2026-12-14T10:00:00Z", "Gone.")
	s := newClaimsServer(t)
	e.overHTTP(s, claimsToken)
	out := e.inOK("stale")
	has(t, out, c2+" was withdrawn", "1 reason couldn't be checked: the claims server has no such claim.")
	m := object(t, e.inOK("show", "a", "--json"))
	has(t, fmt.Sprint(m), "stands")
}

func TestAnotherAnswer(t *testing.T) {
	e := approved(t, "a", c1, c2)
	s := newClaimsServer(t)
	s.status = http.StatusServiceUnavailable
	e.overHTTP(s, claimsToken)
	has(t, e.inOK("stale"), "2 reasons couldn't be checked: the claims server answered 503 Service Unavailable: the store is being moved.")
	if n := len(s.requests()); n != 2 { // not sticky: each claim is asked about
		t.Errorf("asked %d times, want 2", n)
	}
}

func TestAServerThatIsntThere(t *testing.T) {
	e := approved(t, "a", c1, c2)
	s := newClaimsServer(t)
	e.overHTTP(s, claimsToken)
	s.Close()
	out := e.inOK("stale")
	has(t, out, "2 reasons couldn't be checked: the claims server gave no answer")
	noToken(t, out)
}

func TestARedirectIsntFollowed(t *testing.T) {
	e := approved(t, "a", c1)
	elsewhere := newClaimsServer(t)
	s := newClaimsServer(t)
	s.redirect = elsewhere.base() + "/api/v1/objects/" + c1
	e.overHTTP(s, claimsToken)
	has(t, e.inOK("stale"), "1 reason couldn't be checked: the claims server answered 302 Found.")
	if n := len(elsewhere.requests()); n != 0 {
		t.Errorf("the redirect was followed %d times", n)
	}
}

func TestATokenOverPlainHTTP(t *testing.T) {
	e := approved(t, "a", c1)
	t.Setenv("PATH", t.TempDir())
	e.vars["TECHNES_CLAIMS_TOKEN"] = claimsToken
	for _, args := range [][]string{
		{"stale", "--claims", "http://claims.example/particulars"},
		{"show", "a", "--claims", "http://claims.example/particulars"},
		{"workspace", "--claims", "http://claims.example/particulars"},
		{"serve", "--mcp", "--claims", "http://claims.example/particulars"},
		{"stale", "--claims", "https://ada@claims.example/particulars"},
		{"stale", "--claims", "https://"},
	} {
		e.refused(args, "claims URL")
	}
	e.refused([]string{"stale", "--claims", "http://10.0.0.1:8484"}, "only for loopback")
	e.vars["TECHNES_CLAIMS"] = "http://claims.example"
	e.refused([]string{"stale"}, "only for loopback")

	// Loopback is allowed.
	for _, base := range []string{"http://127.0.0.1:1", "http://localhost:1/", "http://[::1]:1"} {
		e.vars["TECHNES_CLAIMS"] = base
		has(t, e.inOK("stale"), "1 reason couldn't be checked: the claims server gave no answer")
	}
}

// --- workspace: Saying which workspace is used ---

func TestClaimsOverHTTP(t *testing.T) {
	e, _ := repo(t)
	t.Chdir(e.root)
	e.vars["TECHNES_CLAIMS"] = "https://host/particulars/"
	e.vars["TECHNES_CLAIMS_TOKEN"] = claimsToken
	out := e.ok("workspace", "--json")
	noToken(t, out)
	claims, _ := json.Marshal(object(t, out)["claims"])
	if string(claims) != `{"given_by":"TECHNES_CLAIMS","token":true,"url":"https://host/particulars"}` {
		t.Errorf("claims: %s", claims)
	}
	text := e.ok("workspace")
	has(t, text, "Claims:    https://host/particulars (given by TECHNES_CLAIMS, a token from TECHNES_CLAIMS_TOKEN)")
	noToken(t, text)
	if looked := e.looked(); len(looked) != 1 || looked[0] != "" {
		t.Errorf("particulars was run as %v", looked)
	}

	e.vars["TECHNES_CLAIMS_TOKEN"] = ""
	if m := object(t, e.ok("workspace", "--json", "--claims", "https://other")); at(m, "claims", "given_by") != "--claims" || at(m, "claims", "token") != false {
		t.Errorf("--claims: %v", m["claims"])
	}
	has(t, e.ok("workspace"), "(given by TECHNES_CLAIMS, no token)")
}
