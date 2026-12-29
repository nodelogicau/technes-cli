package practice

import (
	"slices"
	"time"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// Answers are the standings that a person can give a version.
var Answers = []string{"standing", "trial", "retired", "drafted"}

// OwnAnswers are the standings that a person can give a skill they wrote, as it
// becomes a version. One set aside at once needn't be written.
var OwnAnswers = []string{"standing", "trial", "drafted"}

// Seen is what a version was when the person was shown it. Their answer is
// about that, and nothing else.
type Seen struct {
	Skill  string `json:"skill"`
	Digest string `json:"digest"`
	Latest string `json:"latest"` // the act that gave its standing, or empty
	Person string `json:"person"`
}

// Seen gives what an answer about a version has to match. The version has a
// digest, or there would be no message about it.
func (r *Reader) Seen(v *validate.Version) Seen {
	return Seen{Skill: v.Skill, Digest: *v.Digest, Latest: latest(v), Person: r.Person}
}

func latest(v *validate.Version) string {
	if v.Latest == nil {
		return ""
	}
	return v.Latest.ID
}

// Decide writes the person's own act: their name, and no harness, model or
// policy. It writes nothing if the version isn't as they saw it, or if check,
// which may be nil and runs under the workspace's lock, refuses.
func Decide(root string, now func() time.Time, seen Seen, standing string, check func(*validate.Workspace, *validate.Version) error) (*store.Written, error) {
	if !slices.Contains(Answers, standing) {
		return nil, apperr.Usage("%q is not a standing, so nothing was written", standing)
	}
	return store.WriteAct(root, now, store.ActRequest{
		Skill: seen.Skill, Standing: standing, Source: store.Source{Author: seen.Person},
		Check: func(w *validate.Workspace, v *validate.Version) error {
			switch {
			case w.Person != seen.Person:
				return apperr.Refused("nothing was written: the workspace now names another person")
			case *v.Digest != seen.Digest:
				return apperr.Refused("nothing was written: the files of %s changed after they were shown", v.Short())
			case latest(v) != seen.Latest:
				return apperr.Refused("nothing was written: the standing of %s changed after it was shown", v.Short())
			case check != nil:
				return check(w, v)
			}
			return nil
		},
	})
}
