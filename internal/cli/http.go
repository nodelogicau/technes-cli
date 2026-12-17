// Origin: nodelogicau/episodes-cli internal/cli/cmd_serve.go @ 93ae1917f4db
// (httpToken, checkHTTPAddr, bearer, the mux and the shutdown; technes makes a
// server for each session, so it counts calls itself instead of draining one)

package cli

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/apperr"
)

// EnvHTTPToken is the bearer token a server on HTTP requires.
const EnvHTTPToken = "TECHNES_HTTP_TOKEN"

// shutdownGrace is how long calls in flight may run after SIGTERM.
const shutdownGrace = 30 * time.Second

// httpToken is the bearer token: the file's trimmed contents, else
// $TECHNES_HTTP_TOKEN. An empty token is none.
func (a *app) httpToken(file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", apperr.Usage("--http-token-file: %v", err)
		}
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
	}
	return strings.TrimSpace(a.Getenv(EnvHTTPToken)), nil
}

// checkHTTPAddr refuses a malformed address, and a tokenless one off loopback.
func checkHTTPAddr(addr, token string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return apperr.Usage("--http: %v", err)
	}
	if token != "" {
		return nil
	}
	if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	return apperr.Usage("--http %s: a token is required off loopback; set $%s or --http-token-file, or listen on 127.0.0.1", addr, EnvHTTPToken)
}

// bearer lets a request through only with Authorization: Bearer <token>,
// compared in constant time. An empty token lets every request through.
func bearer(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, cred, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(cred)), want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="technes"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sessions makes a server for each MCP session, so that each session's
// instructions are worked out when it starts, and keeps them to close.
type sessions struct {
	make    func() (*sdk.Server, error)
	report  func(error)
	mu      sync.Mutex
	servers []*sdk.Server
	calls   atomic.Int64 // requests to /mcp other than the event stream
}

func (s *sessions) server(*http.Request) *sdk.Server {
	srv, err := s.make()
	if err != nil {
		s.report(err)
		return nil
	}
	s.mu.Lock()
	s.servers = append(s.servers, srv)
	s.mu.Unlock()
	return srv
}

// counted counts the requests that carry calls. A GET is the event stream,
// which lasts as long as the session, so it isn't counted.
func (s *sessions) counted(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			s.calls.Add(1)
			defer s.calls.Add(-1)
		}
		next.ServeHTTP(w, r)
	})
}

// drain waits until no call is in flight, or ctx ends.
func (s *sessions) drain(ctx context.Context) {
	for s.calls.Load() > 0 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// close closes every session, so that no event stream holds a connection open.
func (s *sessions) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, srv := range s.servers {
		for ss := range srv.Sessions() {
			_ = ss.Close()
		}
	}
}

// httpMux routes /mcp when ss is set, the REST views under /api/ when apiH is
// set, both behind the token, and /healthz; anything else is 404.
func httpMux(ss *sessions, token string, apiH http.Handler) http.Handler {
	mux := http.NewServeMux()
	if ss != nil {
		mux.Handle("/mcp", bearer(token, ss.counted(sdk.NewStreamableHTTPHandler(ss.server, nil))))
	}
	if apiH != nil {
		mux.Handle("/api/", apiH)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
	})
	mux.Handle("/", http.NotFoundHandler())
	return mux
}

// serveHTTP serves on ln until ctx ends, then shuts down: no new connections,
// calls in flight finish within shutdownGrace, sessions are closed, and it
// returns nil.
func serveHTTP(ctx context.Context, ln net.Listener, ss *sessions, h http.Handler) error {
	hs := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- hs.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	hs.SetKeepAlivesEnabled(false)
	done := make(chan error, 1)
	go func() { done <- hs.Shutdown(sctx) }()
	if ss != nil {
		ss.drain(sctx)
		// Give the responses to drained calls a moment to be written before
		// closing the sessions whose streams would hold Shutdown open.
		select {
		case err := <-done:
			return shutdownErr(err)
		case <-time.After(250 * time.Millisecond):
		}
		ss.close()
	}
	if err := <-done; err != nil {
		_ = hs.Close()
	}
	return shutdownErr(<-errc)
}

func shutdownErr(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) || errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}
