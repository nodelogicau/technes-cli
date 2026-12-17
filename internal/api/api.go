// Origin: nodelogicau/episodes-cli internal/api/api.go @ 93ae1917f4db
// (Guard, strict parameters, errors, ETags, GET and HEAD only, the OpenAPI
// document; technes' views run its verbs instead of calling tools)

// Package api serves the read-only REST views under /api/v1/: the JSON of
// technes' reading verbs as plain GET resources, for a client that needs no
// model. Each view runs its verb in-process, so its value is the verb's --json
// output. It is a technes-cli extension, not part of technes/0.1.
//
// Conventions, shared with the other memory stores' servers: bodies are the
// verbs' JSON; errors are {"error": {"code", "message"}} with the CLI's codes;
// each response carries an ETag hashed from its body and revalidates with
// If-None-Match; only GET and HEAD are allowed; query parameters are strict;
// /api/v1/openapi.json describes the routes.
package api

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed openapi.json
var openapiDoc []byte

// Runner runs a verb with --json on the served workspace: flags before the
// positional arguments, which follow --. It gives the verb's standard output,
// standard error and exit code.
type Runner func(flags, positional []string) (stdout, stderr []byte, exit int)

// param is one boolean query parameter and the flag it sets.
type param struct{ name, flag string }

// route is one view: a path pattern, and the verb it runs.
type route struct {
	pattern string
	params  []param
	// verb gives the verb and its flags, and its positional arguments, from the
	// path; ok false is a path that names nothing.
	verb func(path func(string) string) (flags, positional []string, ok bool)
	// findings is the exit code at which the verb's output is still the answer:
	// validate's 4.
	findings int
}

var version = regexp.MustCompile(`^v[1-9][0-9]*$`)

var routes = []route{
	{pattern: "/api/v1/skills", params: []param{{"all", "--all"}}, verb: fixed("list")},
	{pattern: "/api/v1/skills/{name}", verb: func(p func(string) string) ([]string, []string, bool) {
		return []string{"show", "--history"}, []string{p("name")}, true
	}},
	{pattern: "/api/v1/skills/{name}/{version}", verb: func(p func(string) string) ([]string, []string, bool) {
		if !version.MatchString(p("version")) {
			return nil, nil, false
		}
		return []string{"show", "--history"}, []string{p("name") + "/" + p("version")}, true
	}},
	{pattern: "/api/v1/stale", params: []param{{"all", "--all"}}, verb: fixed("stale")},
	{pattern: "/api/v1/validate", verb: fixed("validate"), findings: 4},
	{pattern: "/api/v1/status", verb: fixed("workspace")},
}

func fixed(verb string) func(func(string) string) ([]string, []string, bool) {
	return func(func(string) string) ([]string, []string, bool) { return []string{verb}, nil, true }
}

// openapiPath is served from the embedded document, not the route table.
const openapiPath = "/api/v1/openapi.json"

// Handler serves every route under /api/, running verbs through run, behind
// Guard. version fills in the document's info.version.
func Handler(run Runner, token, version string) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range routes {
		mux.HandleFunc(rt.pattern, func(w http.ResponseWriter, r *http.Request) {
			if !allowed(w, r) {
				return
			}
			q, err := strict(r.URL.RawQuery, rt.params)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "usage", err.Error())
				return
			}
			flags, positional, ok := rt.verb(r.PathValue)
			if !ok {
				writeErr(w, http.StatusNotFound, "not_found", "no such view: "+r.URL.Path)
				return
			}
			for _, p := range rt.params {
				if q.Get(p.name) == "true" {
					flags = append(flags, p.flag)
				}
			}
			out, errOut, exit := run(flags, positional)
			if exit == 0 || (rt.findings != 0 && exit == rt.findings && len(out) > 0) {
				writeBody(w, r, out)
				return
			}
			code, msg := errorOf(errOut)
			writeErr(w, statusOf(code), code, msg)
		})
	}
	doc := document(version)
	mux.HandleFunc(openapiPath, func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		if _, err := strict(r.URL.RawQuery, nil); err != nil {
			writeErr(w, http.StatusBadRequest, "usage", err.Error())
			return
		}
		writeBody(w, r, doc)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "not_found", "no such view: "+r.URL.Path)
	})
	return Guard(token, mux)
}

// errorOf reads the error a verb wrote with --json; anything else is a runtime
// fault.
func errorOf(stderr []byte) (code, message string) {
	var v struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	if err := json.Unmarshal(stderr, &v); err != nil || v.Error.Code == "" {
		return "runtime", strings.TrimSpace(string(stderr))
	}
	return v.Error.Code, v.Error.Message
}

// statusOf maps an error code to its HTTP status.
func statusOf(code string) int {
	switch code {
	case "usage", "refused":
		return http.StatusBadRequest
	case "not_found":
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// writeErr writes the JSON error body every view uses.
func writeErr(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}

// Guard puts h behind the server's token. With a token, a request without
// "Authorization: Bearer <token>" gets a JSON 401, compared in constant time
// over hashes so the lengths leak nothing. Without one, the server listens
// only on loopback, so a request whose Host is not loopback was steered there
// by DNS rebinding, and gets 403.
func Guard(token string, h http.Handler) http.Handler {
	if token == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host := r.Host
			if hh, _, err := net.SplitHostPort(host); err == nil {
				host = hh
			}
			switch strings.ToLower(strings.Trim(host, "[]")) {
			case "127.0.0.1", "::1", "localhost":
				h.ServeHTTP(w, r)
				return
			}
			writeErr(w, http.StatusForbidden, "forbidden", "a server without a token answers only requests addressed to loopback")
		})
	}
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := ""
		if scheme, cred, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			got = strings.TrimSpace(cred)
		}
		sum := sha256.Sum256([]byte(got))
		if got == "" || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="technes"`)
			writeErr(w, http.StatusUnauthorized, "unauthorized", "a bearer token is required")
			return
		}
		h.ServeHTTP(w, r)
	})
}

// document is the embedded OpenAPI document with info.version filled in.
func document(version string) []byte {
	var doc map[string]any
	if err := json.Unmarshal(openapiDoc, &doc); err != nil {
		panic(fmt.Sprintf("api: embedded openapi.json: %v", err))
	}
	if info, ok := doc["info"].(map[string]any); ok && version != "" {
		info["version"] = version
	}
	b, err := json.Marshal(doc)
	if err != nil {
		panic(fmt.Sprintf("api: openapi.json: %v", err))
	}
	return b
}

func allowed(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", r.Method+" is not allowed; the API is read-only")
	return false
}

// strict parses raw against the declared parameters, all of them booleans: an
// unknown name, one given twice, or a value other than true or false is
// refused.
func strict(raw string, params []param) (url.Values, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("malformed query: %v", err)
	}
	names := make([]string, 0, len(q))
	for n := range q {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if !slices.ContainsFunc(params, func(p param) bool { return p.name == n }) {
			return nil, fmt.Errorf("unknown parameter %q", n)
		}
		if vs := q[n]; len(vs) > 1 {
			return nil, fmt.Errorf("parameter %q given %d times; it takes one value", n, len(vs))
		} else if vs[0] != "true" && vs[0] != "false" {
			return nil, fmt.Errorf("parameter %q must be true or false, got %q", n, vs[0])
		}
	}
	return q, nil
}

// writeBody serves JSON compactly with an ETag hashed from the body, answering
// a matching If-None-Match with 304.
func writeBody(w http.ResponseWriter, r *http.Request, body []byte) {
	var b bytes.Buffer
	if err := json.Compact(&b, body); err != nil {
		writeErr(w, http.StatusInternalServerError, "runtime", "the verb wrote output that isn't JSON")
		return
	}
	b.WriteByte('\n')
	sum := sha256.Sum256(b.Bytes())
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "no-cache")
	if matches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(b.Len()))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b.Bytes())
	}
}

// matches reports whether an If-None-Match header names etag. Comparison is
// weak, as RFC 9110 requires for If-None-Match.
func matches(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == "*" || t == etag {
			return true
		}
	}
	return false
}

// Routes lists every path the API serves, for checking the document.
func Routes() []string {
	out := []string{openapiPath}
	for _, rt := range routes {
		out = append(out, rt.pattern)
	}
	return out
}
