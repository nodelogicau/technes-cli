// Package practice says what a workspace holds in the terms a person needs:
// which version is standing practice, what it rests on, who decided, and what
// was withdrawn. The verbs and the MCP server both answer from here.
package practice

import (
	"slices"
	"strings"
	"time"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// A Reader answers from one reading of a workspace.
type Reader struct {
	*validate.Workspace
	Lookup *claims.Lookup
}

// Open reads a workspace. Claims are where claims.New says: given can be
// empty, a directory or a URL, and token is sent to a URL.
func Open(root, given, token string, now time.Time) (*Reader, error) {
	w, err := validate.Open(root, now, nil)
	if err != nil {
		return nil, err
	}
	l, err := claims.New(root, given, token)
	if err != nil {
		return nil, err
	}
	return &Reader{w, l}, nil
}

// An Act is one act, as it is reported.
type Act struct {
	ID       string        `json:"id"`
	Standing string        `json:"standing"`
	By       claims.Source `json:"by"`
	At       string        `json:"at"`
	Policy   string        `json:"policy,omitempty"`
	// First says that it is the first act about the version's files.
	First bool `json:"-"`
}

// decisionOf gives the person's latest decision about a version, or nil.
func decisionOf(v *validate.Version) *Act {
	d := actOf(v.Decision)
	if d != nil {
		d.First = v.Decision == First(v)
	}
	return d
}

func actOf(a *validate.Act) *Act {
	if a == nil {
		return nil
	}
	return &Act{ID: a.ID, Standing: a.Standing, By: claims.Source{Author: a.Author, Harness: a.Harness, Model: a.Model}, At: a.Timestamp, Policy: a.Policy}
}

// reasons looks up each claim that a version rests on, once each.
func (r *Reader) reasons(v *validate.Version) []claims.Reason {
	out := []claims.Reason{}
	var seen []string
	for _, ref := range v.RestsOn {
		if !slices.Contains(seen, ref) {
			seen = append(seen, ref)
			out = append(out, r.Lookup.Reason(ref))
		}
	}
	return out
}

func with(reasons []claims.Reason, status string) []claims.Reason {
	return slices.DeleteFunc(slices.Clone(reasons), func(r claims.Reason) bool { return r.Status != status })
}

// changed gives the latest decision about the files that a version had, when
// those aren't its files now.
func changed(v *validate.Version) *Act {
	if v.Decision != nil {
		return nil
	}
	var last *validate.Act
	for _, a := range v.Acts {
		if a.OtherFiles && a.Decision {
			last = a
		}
	}
	return actOf(last)
}

// Unchecked is the references that couldn't be checked, over a whole report.
type Unchecked struct {
	Count int           `json:"count"`
	Refs  []Uncheckable `json:"refs"`
}

// An Uncheckable is a reference that isn't resolved, or whose content is gone.
type Uncheckable struct {
	Ref    string `json:"ref"`
	Status string `json:"status"`
	Why    string `json:"why"`
}

func (u *Unchecked) add(reasons []claims.Reason) {
	if u.Refs == nil {
		u.Refs = []Uncheckable{}
	}
	for _, r := range reasons {
		if (r.Status == claims.Unresolved || r.Status == claims.Unavailable) &&
			!slices.ContainsFunc(u.Refs, func(x Uncheckable) bool { return x.Ref == r.Ref }) {
			u.Refs = append(u.Refs, Uncheckable{r.Ref, r.Status, r.Why})
		}
	}
	u.Count = len(u.Refs)
}

// A Listing is the result of list.
type Listing struct {
	// Person is whose practice the workspace records.
	Person    string        `json:"person"`
	Skills    []ListedSkill `json:"skills"`
	Unchecked Unchecked     `json:"unchecked"`
}

// A ListedSkill is one skill with the versions that are listed.
type ListedSkill struct {
	Name string `json:"name"`
	// Standing is the version that is standing practice, or null.
	Standing *string         `json:"standing_version"`
	Versions []ListedVersion `json:"versions"`
}

// A ListedVersion is one version in a listing.
type ListedVersion struct {
	Skill    string  `json:"skill"`
	Version  int     `json:"version"`
	Profile  string  `json:"profile"`
	Standing *string `json:"standing"`
	Stale    bool    `json:"stale"`
	// ChangedSince is the decision that was about other files than these.
	ChangedSince *Act `json:"changed_since_decision,omitempty"`
}

// List gives each skill's newest standing version and any newer, or all of
// them. A skill with no standing version has every version listed.
func (r *Reader) List(all bool) *Listing {
	out := &Listing{Person: r.Person, Skills: []ListedSkill{}}
	out.Unchecked.add(nil)
	for _, name := range r.Names() {
		s := ListedSkill{Name: name, Versions: []ListedVersion{}}
		versions := r.Skill(name)
		if v := r.Standing(name); v != nil {
			short := v.Short()
			s.Standing = &short
			if !all {
				versions = versions[slices.Index(versions, v):]
			}
		}
		for _, v := range versions {
			reasons := r.reasons(v)
			out.Unchecked.add(reasons)
			s.Versions = append(s.Versions, ListedVersion{
				Skill: v.Skill, Version: v.Number(), Profile: v.Profile, Standing: v.Standing,
				Stale: len(with(reasons, claims.Withdrawn)) > 0, ChangedSince: changed(v),
			})
		}
		out.Skills = append(out.Skills, s)
	}
	return out
}

// Standing gives the standing version of a skill with the highest number, or
// nil.
func (r *Reader) Standing(name string) *validate.Version {
	for _, v := range slices.Backward(r.Skill(name)) {
		if v.Is("standing") {
			return v
		}
	}
	return nil
}

// Named gives the version that a person named: <name>/v<n>, or <name> for its
// newest standing version, or for its newest when none is standing.
func (r *Reader) Named(s string) (*validate.Version, error) {
	s = strings.TrimSuffix(s, "/")
	if versions := r.Skill(s); len(versions) > 0 {
		if v := r.Standing(s); v != nil {
			return v, nil
		}
		return versions[len(versions)-1], nil
	}
	if v := r.Find(s); v != nil {
		return v, nil
	}
	return nil, apperr.NotFound("no skill or version %q in the workspace", s)
}

// Shown is the result of show. The reasons and the decision are apart, because
// who found a reason isn't who approved the skill.
type Shown struct {
	Skill     string          `json:"skill"`
	Version   int             `json:"version"`
	Profile   string          `json:"profile"`
	Digest    *string         `json:"digest"`
	Standing  *string         `json:"standing"`
	Stale     bool            `json:"stale"`
	Person    string          `json:"person"`
	Reasons   []claims.Reason `json:"reasons"`
	DrawnFrom []claims.Reason `json:"drawn_from"`
	// Decision is the person's, and null when they haven't decided.
	Decision *Act `json:"decision"`
	// GivenBy is the act that gave the standing. It can be a harness's.
	GivenBy *Act `json:"standing_given_by"`
	// Drafted is the first act about these files, which says who wrote them.
	Drafted      *Act     `json:"drafted"`
	ChangedSince *Act     `json:"changed_since_decision,omitempty"`
	Supersedes   []string `json:"supersedes"`
	AdaptedFrom  []string `json:"adapted_from"`
	Newer        []Newer  `json:"newer"`
	History      *History `json:"history,omitempty"`
}

// Newer is a later version of the same skill.
type Newer struct {
	Skill    string  `json:"skill"`
	Standing *string `json:"standing"`
}

// Show gives one version, with its history when that is asked for.
func (r *Reader) Show(v *validate.Version, history bool) *Shown {
	reasons := r.reasons(v)
	s := &Shown{
		Skill: v.Skill, Version: v.Number(), Profile: v.Profile, Digest: v.Digest, Standing: v.Standing,
		Stale: len(with(reasons, claims.Withdrawn)) > 0, Person: r.Person,
		Reasons: reasons, DrawnFrom: []claims.Reason{},
		Decision: decisionOf(v), GivenBy: actOf(v.Latest), Drafted: actOf(First(v)), ChangedSince: changed(v),
		Supersedes: v.Supersedes, AdaptedFrom: v.AdaptedFrom, Newer: []Newer{},
	}
	for _, ref := range v.DrawnFrom {
		s.DrawnFrom = append(s.DrawnFrom, claims.Reason{Ref: ref, Status: claims.Unresolved, Why: "this tool doesn't look up what a skill was drawn from"})
	}
	versions := r.Skill(v.Name())
	for _, n := range versions[slices.Index(versions, v)+1:] {
		s.Newer = append(s.Newer, Newer{n.Skill, n.Standing})
	}
	if history {
		s.History = r.history(v)
	}
	return s
}

// First gives the first act about a version's files as they are, or nil.
func First(v *validate.Version) *validate.Act {
	for _, a := range v.Acts {
		if !a.OtherFiles {
			return a
		}
	}
	return nil
}

// A History is every act about a version, and the versions it came from.
type History struct {
	Acts    []HistoryAct `json:"acts"`
	Lineage []Ancestor   `json:"lineage"`
	// Stopped is the references that couldn't be followed.
	Stopped []Stop `json:"stopped"`
}

// A HistoryAct is an act with what became of it.
type HistoryAct struct {
	Act
	Digest     string `json:"digest"`
	Decision   bool   `json:"decision"`
	Valid      bool   `json:"valid"`
	OtherFiles bool   `json:"other_files"`
	Why        string `json:"why,omitempty"` // why it doesn't count
}

// An Ancestor is a version that this one replaced, at any remove.
type Ancestor struct {
	Skill       string   `json:"skill"`
	Digest      *string  `json:"digest"`
	Standing    *string  `json:"standing"`
	AdaptedFrom []string `json:"adapted_from"`
}

// A Stop is a reference in supersedes that the lineage can't follow.
type Stop struct {
	From string `json:"from"`
	Ref  string `json:"ref"`
	Why  string `json:"why"`
}

func (r *Reader) history(v *validate.Version) *History {
	h := &History{Acts: []HistoryAct{}, Lineage: []Ancestor{}, Stopped: []Stop{}}
	for _, a := range v.Acts {
		h.Acts = append(h.Acts, HistoryAct{Act: *actOf(a), Digest: a.Digest(), Decision: a.Decision, Valid: a.Ignored == "", OtherFiles: a.OtherFiles, Why: a.Ignored})
	}
	seen := []*validate.Version{v}
	for i := 0; i < len(seen); i++ {
		for _, p := range r.Predecessors(seen[i]) {
			if p.Version == nil {
				h.Stopped = append(h.Stopped, Stop{seen[i].Skill, p.Ref, p.Problem})
			} else if !slices.Contains(seen, p.Version) {
				seen = append(seen, p.Version)
				h.Lineage = append(h.Lineage, Ancestor{p.Version.Skill, p.Version.Digest, p.Version.Standing, p.Version.AdaptedFrom})
			}
		}
	}
	return h
}

// A Report is the result of stale.
type Report struct {
	Stale     []StaleVersion `json:"stale"`
	Unchecked Unchecked      `json:"unchecked"`
}

// A StaleVersion is a version that rests on a withdrawn claim. Its fields are in
// the order in which a person should hear them (design D6).
type StaleVersion struct {
	Withdrawn []claims.Reason `json:"withdrawn"`
	Skill     string          `json:"skill"`
	Standing  *string         `json:"standing"`
	Reasons   Tally           `json:"reasons"`
	Remaining []claims.Reason `json:"remaining"`
	Decision  *Act            `json:"decision"`
	GivenBy   *Act            `json:"standing_given_by"`
	// ApprovedAfter says whether a reason had been withdrawn when the person made
	// the version standing. It is null when they didn't, or when it isn't known.
	ApprovedAfter *bool `json:"approved_after_withdrawal"`
	// Whose is the person who decides what happens now.
	Whose string `json:"to_be_decided_by"`
}

// A Tally counts a version's reasons.
type Tally struct {
	Total     int `json:"total"`
	Stand     int `json:"stand"`
	Withdrawn int `json:"withdrawn"`
	Unchecked int `json:"unchecked"`
}

// Stale reports the versions in use that rest on a withdrawn claim, or all that
// do.
func (r *Reader) Stale(all bool) *Report {
	var versions []*validate.Version
	for _, v := range r.Versions {
		if all || v.Is("standing") || v.Is("trial") {
			versions = append(versions, v)
		}
	}
	return r.StaleAmong(versions)
}

// StaleAmong reports on some versions only.
func (r *Reader) StaleAmong(versions []*validate.Version) *Report {
	out := &Report{Stale: []StaleVersion{}}
	out.Unchecked.add(nil)
	for _, v := range versions {
		reasons := r.reasons(v)
		out.Unchecked.add(reasons)
		withdrawn := with(reasons, claims.Withdrawn)
		if len(withdrawn) == 0 {
			continue
		}
		s := StaleVersion{
			Withdrawn: withdrawn, Skill: v.Skill, Standing: v.Standing,
			Remaining: slices.DeleteFunc(slices.Clone(reasons), func(r claims.Reason) bool { return r.Status == claims.Withdrawn }),
			Decision:  decisionOf(v), GivenBy: actOf(v.Latest), Whose: r.Person,
		}
		stand := len(with(reasons, claims.Stands))
		s.Reasons = Tally{len(reasons), stand, len(withdrawn), len(reasons) - stand - len(withdrawn)}
		if d := v.Decision; d != nil && d.Standing == "standing" {
			s.ApprovedAfter = approvedAfter(withdrawn, d.Timestamp)
		}
		out.Stale = append(out.Stale, s)
	}
	return out
}

// approvedAfter says whether any of the claims had been withdrawn by a time, or
// nil when no known date settles it.
func approvedAfter(withdrawn []claims.Reason, approved string) *bool {
	after, known := false, true
	at, err := time.Parse(time.RFC3339, approved)
	for _, w := range withdrawn {
		t, err2 := time.Parse(time.RFC3339, w.Withdrawal.At)
		if err != nil || err2 != nil {
			known = false
		} else if t.Before(at) {
			after = true
		}
	}
	if !after && !known {
		return nil
	}
	return &after
}
