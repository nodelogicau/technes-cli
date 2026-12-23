package practice

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/nodelogicau/technes-cli/internal/claims"
)

// Visible writes out control and formatting characters, so that text from a
// file can't move the cursor, hide a line or reverse its order on a terminal.
// Line feeds and tabs are kept.
func Visible(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t' || r == '‍': // the last joins emoji
			b.WriteRune(r)
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == ' ' || r == ' ' || r == unicode.ReplacementChar:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Line is text from elsewhere, on one line.
func Line(s string) string { return Visible(strings.Join(strings.Fields(s), " ")) }

// When gives a timestamp as a person reads one.
func When(at string) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return Line(at)
	}
	return t.UTC().Format("2006-01-02 15:04 UTC")
}

// Who names a source: the person, and the harness if there was one.
func Who(s claims.Source) string {
	switch {
	case s.Harness == "":
		return Line(s.Author)
	case s.Author == "":
		return Line(s.Harness)
	}
	return Line(s.Author) + " with " + Line(s.Harness)
}

var done = map[string]string{
	"drafted": "set it back to drafted", "trial": "put it on trial", "standing": "approved it", "retired": "retired it",
}

// Decided says whose decision an act is, when, and under which policy. A first
// act that gave the standing drafted isn't told as a return.
func Decided(d *Act) string {
	act := done[d.Standing]
	if d.Standing == "drafted" && d.First {
		act = "drafted it"
	}
	if d.Policy != "" {
		return fmt.Sprintf("%s %s on %s, under the policy %s", Who(d.By), act, When(d.At), Line(d.Policy))
	}
	return fmt.Sprintf("%s %s on %s", Who(d.By), act, When(d.At))
}

// Undecided says that the person hasn't decided, and who gave the standing.
func Undecided(person string, given *Act) string {
	s := Line(person) + " hasn't decided about it"
	if given == nil {
		return s
	}
	act := done[given.Standing]
	if given.Standing == "drafted" {
		act = "drafted it"
	}
	return fmt.Sprintf("%s. %s %s on %s", s, Who(given.By), act, When(given.At))
}

// Short is a skill path without the name repeated at its end.
func Short(skill string) string { return skill[:strings.LastIndex(skill, "/")] }

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Withdrawal says that a claim was withdrawn, when and why, on one line, and
// then what it said and what replaced it.
func Withdrawal(b *strings.Builder, r claims.Reason) {
	w := r.Withdrawal
	fmt.Fprintf(b, "%s was withdrawn", r.Ref)
	if w.At != "" {
		b.WriteString(" on " + When(w.At))
	}
	if w.Reason != "" {
		b.WriteString(": " + Line(w.Reason) + "\n")
	} else {
		b.WriteString(". The reason isn't available: " + w.Missing + ".\n")
	}
	if r.Statement != "" {
		fmt.Fprintf(b, "  It said: %s\n", Line(r.Statement))
	}
	if w.Kind != "" {
		fmt.Fprintf(b, "  Kind: %s\n", Line(w.Kind))
	}
	if w.ReplacedBy != "" {
		fmt.Fprintf(b, "  Replaced by: %s\n", Line(w.ReplacedBy))
	}
}

// Text is one stale version, the withdrawn reason first.
func (s StaleVersion) Text() string {
	var b strings.Builder
	for _, r := range s.Withdrawn {
		Withdrawal(&b, r)
	}
	those := "that " + claims.Kind(s.Withdrawn[0].Ref)
	if len(s.Withdrawn) > 1 {
		those = "those reasons"
		plural := map[string]string{"claim": "those claims", "synthesis": "those syntheses"}
		if k := claims.Kind(s.Withdrawn[0].Ref); allOf(s.Withdrawn, k) {
			those = plural[k]
		}
	}
	fmt.Fprintf(&b, "The skill %s rests on %s. ", Short(s.Skill), those)
	switch {
	case s.Reasons.Total == s.Reasons.Withdrawn && s.Reasons.Total == 1:
		b.WriteString("It was the only reason given.")
	default:
		fmt.Fprintf(&b, "Of its %s, %d still %s", count(s.Reasons.Total, "reason", "reasons"), s.Reasons.Stand, map[bool]string{true: "stands", false: "stand"}[s.Reasons.Stand == 1])
		if s.Reasons.Unchecked > 0 {
			fmt.Fprintf(&b, " and %d couldn't be checked", s.Reasons.Unchecked)
		}
		b.WriteString(".")
		for _, r := range s.Remaining {
			fmt.Fprintf(&b, "\n  %s: %s", map[string]string{claims.Stands: "Still stands", claims.Unresolved: "Not checked", claims.Unavailable: "Unavailable"}[r.Status], Line(r.Ref))
			if r.Statement != "" {
				b.WriteString(", " + Line(r.Statement))
			}
		}
	}
	b.WriteString("\n")
	if s.Decision != nil {
		b.WriteString(Decided(s.Decision))
		switch {
		case s.ApprovedAfter != nil && *s.ApprovedAfter && len(s.Withdrawn) > 1:
			b.WriteString(", after a reason had been withdrawn")
		case s.ApprovedAfter != nil && *s.ApprovedAfter:
			b.WriteString(", after the reason had been withdrawn")
		case s.ApprovedAfter == nil && s.Decision.Standing == "standing":
			b.WriteString(". Whether the reason had been withdrawn by then isn't known")
		}
		b.WriteString(".\n")
	} else {
		b.WriteString(Undecided(s.Whose, s.GivenBy) + ".\n")
	}
	fmt.Fprintf(&b, "Whether to keep, change or retire it is for %s to decide.\n", Line(s.Whose))
	return b.String()
}

// Text says how many reasons couldn't be checked and why, or nothing.
func (u Unchecked) Text() string {
	if u.Count == 0 {
		return ""
	}
	var whys []string
	counts := map[string]int{}
	for _, r := range u.Refs {
		if counts[r.Why] == 0 {
			whys = append(whys, r.Why)
		}
		counts[r.Why]++
	}
	for i, why := range whys {
		if len(whys) > 1 {
			whys[i] = fmt.Sprintf("%s (%d)", why, counts[why])
		}
	}
	return fmt.Sprintf("%s couldn't be checked: %s.\n", count(u.Count, "reason", "reasons"), strings.Join(whys, "; "))
}

// Text is the whole report.
func (r *Report) Text() string {
	var b strings.Builder
	for _, s := range r.Stale {
		b.WriteString(s.Text() + "\n")
	}
	if len(r.Stale) == 0 {
		b.WriteString("No reason was found withdrawn.\n")
	}
	b.WriteString(r.Unchecked.Text())
	return b.String()
}

// allOf reports whether every reason is of kind k.
func allOf(rs []claims.Reason, k string) bool {
	for _, r := range rs {
		if claims.Kind(r.Ref) != k {
			return false
		}
	}
	return true
}
