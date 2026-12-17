// Package claims looks up the claims that a skill rests on, by running the
// particulars command. It reads no claim file itself, and works without the
// command: a reference it can't look up is unresolved.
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

// EnvClaims names the particulars workspace when --claims doesn't.
const EnvClaims = "TECHNES_CLAIMS"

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
	// Dir is where particulars runs, and so looks for its workspace.
	Dir string
	// Claims is the particulars workspace, if it was given.
	Claims string

	command  string
	noShow   bool   // this particulars has no show verb
	sticky   string // why no claim can be looked up any more
	resolved map[string]Reason
}

// New makes a lookup for the technes workspace at root. The claims workspace is
// as it was given, relative to the current directory.
func New(root, claims string) (*Lookup, error) {
	l := &Lookup{Dir: root, resolved: map[string]Reason{}}
	if claims != "" {
		abs, err := filepath.Abs(claims)
		if err != nil {
			return nil, err
		}
		l.Claims = abs
	}
	command, err := exec.LookPath("particulars")
	if err != nil {
		l.sticky = "the particulars command isn't installed"
	} else if command, err = filepath.Abs(command); err != nil {
		return nil, err
	}
	l.command = command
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
	if !l.noShow {
		out, failure := l.run("show", ref)
		if failure == nil {
			return read(ref, out, true)
		}
		if !strings.Contains(failure.stderr, `unknown command "show"`) {
			return l.failed(failure)
		}
		l.noShow = true
	}
	out, failure := l.run("lineage", ref, "--depth", "1")
	if failure != nil {
		return l.failed(failure)
	}
	return read(ref, out, false)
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

// failure is a command that gave no answer.
type failure struct {
	code    int
	stderr  string
	message string
	timeout bool
}

func (l *Lookup) failed(f *failure) Reason {
	switch {
	case f.timeout:
		l.sticky = fmt.Sprintf("particulars gave no answer in %s", Timeout)
	case f.code == 5:
		l.sticky = "particulars found no workspace of claims; give one with --claims or " + EnvClaims
	case f.code == 3:
		return unresolved("particulars has no such claim in its workspace")
	default:
		return unresolved("particulars failed: %s", f.message)
	}
	return unresolved("%s", l.sticky)
}

// run runs one verb about one claim, without a shell.
func (l *Lookup) run(verb, id string, flags ...string) ([]byte, *failure) {
	args := append([]string{verb, id, "--json"}, flags...)
	if l.Claims != "" {
		args = append(args, "--workspace", l.Claims)
	}
	return invoke(l.command, l.Dir, args)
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
