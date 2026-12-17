package claims

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/nodelogicau/technes-cli/internal/apperr"
)

// maxBody is the most of an answer that is read.
const maxBody = 1 << 20

// Parse says whether given names a particulars server, and gives its base URL
// without a trailing slash. Anything that doesn't start with https:// or
// http:// is a directory. http:// is only for loopback, so a token is never
// sent in the clear.
func Parse(given string) (base string, isURL bool, err error) {
	lower := strings.ToLower(given)
	if !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "http://") {
		return "", false, nil
	}
	u, err := url.Parse(given)
	switch {
	case err != nil:
		return "", true, apperr.Usage("the claims URL can't be read: %v", err)
	case u.Host == "":
		return "", true, apperr.Usage("the claims URL %s names no host", given)
	case u.User != nil, u.RawQuery != "", u.Fragment != "":
		return "", true, apperr.Usage("the claims URL is a server's base, with no user, query or fragment")
	case u.Scheme == "http" && !loopback(u.Hostname()):
		return "", true, apperr.Usage("an http:// claims URL is only for loopback; use https:// for %s", u.Hostname())
	}
	return strings.TrimRight(u.String(), "/"), true, nil
}

func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// A server looks claims up with GET <base>/api/v1/objects/{id}.
type server struct {
	base   string
	token  string
	client *http.Client
}

func newServer(base, token string) *server {
	return &server{base: base, token: strings.TrimSpace(token), client: &http.Client{
		Timeout: Timeout,
		// A redirect isn't followed, so the token goes only where it was given.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (s *server) show(id string) answer {
	req, err := http.NewRequest(http.MethodGet, s.base+"/api/v1/objects/"+url.PathEscape(id), nil)
	if err != nil {
		return answer{why: "the claims server can't be asked: " + err.Error(), sticky: true}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", Agent)
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) && ue.Timeout() {
			return answer{why: fmt.Sprintf("the claims server gave no answer in %s", Timeout), sticky: true}
		}
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return answer{why: "the claims server gave no answer: " + err.Error(), sticky: true}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return answer{why: "the claims server's answer was cut short: " + err.Error(), sticky: true}
	}
	switch resp.StatusCode {
	case http.StatusOK:
		if len(body) > maxBody {
			return answer{why: "the claims server's answer is longer than 1 MiB"}
		}
		return answer{out: body, whole: true}
	case http.StatusNotFound:
		return answer{why: "the claims server has no such claim"}
	case http.StatusUnauthorized, http.StatusForbidden:
		if s.token == "" {
			return answer{why: "the claims server needs a token; set " + EnvToken, sticky: true}
		}
		return answer{why: "the claims server refused the token in " + EnvToken, sticky: true}
	}
	why := "the claims server answered " + resp.Status
	var envelope struct {
		Error struct{ Message string }
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Error.Message != "" {
		why += ": " + envelope.Error.Message
	}
	return answer{why: why}
}
