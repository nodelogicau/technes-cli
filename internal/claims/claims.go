// Package claims looks up the claims that a skill rests on, by running the
// particulars command or by asking a particulars server over HTTP. It reads no
// claim file itself, and works without either: a reference it can't look up is
// unresolved.
package claims

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// EnvClaims names the particulars workspace, or the URL of a particulars
// server, when --claims doesn't.
const EnvClaims = "TECHNES_CLAIMS"

// EnvToken holds the token sent to a particulars server.
const EnvToken = "TECHNES_CLAIMS_TOKEN"

// Agent is the User-Agent sent to a particulars server.
var Agent = "technes"

// What can be said of a reference.
const (
	Stands      = "stands"      // found, and not withdrawn
	Withdrawn   = "withdrawn"   // whoever keeps it withdrew it
	Unresolved  = "unresolved"  // it couldn't be looked up
	Unavailable = "unavailable" // there is a record, and its content is gone
)

// A Source is who recorded or withdrew a claim.
type Source struct {
	Author  string `json:"author,omitempty"`
	Harness string `json:"harness,omitempty"`
	Model   string `json:"model,omitempty"`
}

// A Reason is one reference of a skill, and what is known of it.
type Reason struct {
	Ref        string      `json:"ref"`
	Status     string      `json:"status"`
	Why        string      `json:"why,omitempty"` // why it is unresolved or unavailable
	Withdrawal *Withdrawal `json:"withdrawal,omitempty"`
	Statement  string      `json:"statement,omitempty"`
	RecordedBy *Source     `json:"recorded_by,omitempty"`
	RecordedAt string      `json:"recorded_at,omitempty"`
}

// A Withdrawal is how a claim was withdrawn.
type Withdrawal struct {
	At         string  `json:"at,omitempty"`
	Reason     string  `json:"reason,omitempty"`
	Kind       string  `json:"kind,omitempty"`
	ReplacedBy string  `json:"replaced_by,omitempty"`
	By         *Source `json:"by,omitempty"`
	// Missing says why there is no reason.
	Missing string `json:"reason_unavailable,omitempty"`
}

// claimID is the exact form of a particulars claim or synthesis id. Nothing
// else is passed to a command.
var claimID = regexp.MustCompile(`^(clm|syn)_[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// Timeout is how long one lookup may take.
const Timeout = 10 * time.Second

// A Lookup looks claims up for one report, each of them once.
type Lookup struct {
	src      source
	sticky   string // why no claim can be looked up any more
	resolved map[string]Reason
}

// A source gives what particulars show gives for an id, or says why it can't.
type source interface {
	show(id string) answer
}

// An answer is a source's: the JSON, and whether it is all of show's, or why
// there is none, and whether that holds for every other claim too.
type answer struct {
	out    []byte
	whole  bool
	why    string
	sticky bool
}

// New makes a lookup for the technes workspace at root. Claims are where
// given says: a particulars workspace, relative to the current directory, or
// the URL of a particulars server, which is sent token when it isn't empty.
// With nothing given, particulars finds its workspace from root. An http://
// URL to a host other than loopback is a usage error.
func New(root, given, token string) (*Lookup, error) {
	l := &Lookup{resolved: map[string]Reason{}}
	base, isURL, err := Parse(given)
	if err != nil {
		return nil, err
	}
	if isURL {
		l.src = newServer(base, token)
		return l, nil
	}
	c := &command{dir: root}
	if given != "" {
		if c.claims, err = filepath.Abs(given); err != nil {
			return nil, err
		}
	}
	if c.path, err = exec.LookPath("particulars"); err != nil {
		l.sticky = "the particulars command isn't installed"
	} else if c.path, err = filepath.Abs(c.path); err != nil {
		return nil, err
	}
	l.src = c
	return l, nil
}

// Kind is "synthesis" for a synthesis id, and "claim" for anything else.
func Kind(ref string) string {
	if strings.HasPrefix(ref, "syn_") {
		return "synthesis"
	}
	return "claim"
}

// Reason says what is known of a reference.
func (l *Lookup) Reason(ref string) Reason {
	if r, ok := l.resolved[ref]; ok {
		return r
	}
	r := l.look(ref)
	r.Ref = ref
	l.resolved[ref] = r
	return r
}

func unresolved(format string, args ...any) Reason {
	return Reason{Status: Unresolved, Why: fmt.Sprintf(format, args...)}
}

// shown is the output of particulars show and of lineage, which has less.
type shown struct {
	ID         string          `json:"id"`
	Content    string          `json:"content"`
	Timestamp  string          `json:"timestamp"`
	Source     *Source         `json:"source"`
	Retracted  bool            `json:"retracted"`
	Redacted   json.RawMessage `json:"redacted"`
	Superseded string          `json:"superseded_by"` // lineage
	Retraction *struct {
		Timestamp    string  `json:"timestamp"`
		Reason       string  `json:"reason"`
		Kind         string  `json:"kind"`
		SupersededBy string  `json:"superseded_by"`
		Source       *Source `json:"source"`
	} `json:"retraction"`
}

func (l *Lookup) look(ref string) Reason {
	if !claimID.MatchString(ref) {
		return unresolved("it isn't a particulars claim or synthesis id, and only those are looked up")
	}
	if l.sticky != "" {
		return unresolved("%s", l.sticky)
	}
	a := l.src.show(ref)
	if a.why != "" {
		if a.sticky {
			l.sticky = a.why
		}
		return unresolved("%s", a.why)
	}
	return read(ref, a.out, a.whole)
}

func read(ref string, out []byte, whole bool) Reason {
	var s shown
	if err := json.Unmarshal(out, &s); err != nil || s.ID != ref {
		return unresolved("particulars gave an answer that can't be read")
	}
	r := Reason{Status: Stands, Statement: s.Content, RecordedBy: s.Source, RecordedAt: s.Timestamp}
	redacted := len(s.Redacted) > 0 && string(s.Redacted) != "null" && string(s.Redacted) != "false"
	switch {
	case s.Retracted:
		r.Status = Withdrawn
		r.Withdrawal = &Withdrawal{ReplacedBy: s.Superseded}
		if t := s.Retraction; t != nil {
			r.Withdrawal = &Withdrawal{At: t.Timestamp, Reason: t.Reason, Kind: t.Kind, ReplacedBy: t.SupersededBy, By: t.Source}
		}
		if r.Withdrawal.Reason == "" {
			r.Withdrawal.Missing = "none was recorded"
			if !whole {
				r.Withdrawal.Missing = "the installed particulars doesn't give it; a version with the show verb does"
			}
		}
	case redacted:
		r.Status, r.Why = Unavailable, "its content was redacted"
	}
	return r
}

// A command looks claims up by running particulars, in the technes
// workspace's root.
type command struct {
	path   string
	dir    string
	claims string // the particulars workspace, if it was given
	noShow bool   // this particulars has no show verb
}

func (c *command) show(id string) answer {
	if !c.noShow {
		out, f := c.run("show", id)
		if f == nil {
			return answer{out: out, whole: true}
		}
		if !strings.Contains(f.stderr, `unknown command "show"`) {
			return f.answer()
		}
		c.noShow = true
	}
	out, f := c.run("lineage", id, "--depth", "1")
	if f != nil {
		return f.answer()
	}
	return answer{out: out}
}

// failure is a command that gave no answer.
type failure struct {
	code    int
	stderr  string
	message string
	timeout bool
}

func (f *failure) answer() answer {
	switch {
	case f.timeout:
		return answer{why: fmt.Sprintf("particulars gave no answer in %s", Timeout), sticky: true}
	case f.code == 5:
		return answer{why: "particulars found no workspace of claims; give one with --claims or " + EnvClaims, sticky: true}
	case f.code == 3:
		return answer{why: "particulars has no such claim in its workspace"}
	default:
		return answer{why: "particulars failed: " + f.message}
	}
}

// run runs one verb about one claim, without a shell.
func (c *command) run(verb, id string, flags ...string) ([]byte, *failure) {
	args := append([]string{verb, id, "--json"}, flags...)
	if c.claims != "" {
		args = append(args, "--workspace", c.claims)
	}
	return invoke(c.path, c.dir, args)
}

// invoke runs particulars in a directory, without a shell.
func invoke(command, dir string, args []string) ([]byte, *failure) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second // a child that holds the pipes open can't hang a report
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.Bytes(), nil
	}
	f := &failure{stderr: stderr.String(), message: err.Error(), timeout: ctx.Err() != nil}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		f.code = exit.ExitCode()
	}
	var envelope struct {
		Error struct{ Message string }
	}
	if json.Unmarshal(stderr.Bytes(), &envelope) == nil && envelope.Error.Message != "" {
		f.message = envelope.Error.Message
	}
	return nil, f
}
