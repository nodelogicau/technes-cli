package practice

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// A Message is what a person is shown before they decide about a version, at a
// terminal and in the app view alike. It is built from the workspace's files
// and what particulars gives, and from nothing that a model said.
//
// What was withdrawn comes first. Reasons are "recorded by" somebody with a
// tool, and decisions are "by you": a harness is named with a decision's lines
// only as the one that drafted a version or put it on trial. Nothing is
// recommended.
type Message struct {
	Skill    string    `json:"skill"` // as <name>/v<n>
	Sections []Section `json:"sections"`
	Choices  []Choice  `json:"choices"`
	NotNow   string    `json:"not_now"` // what choosing nothing does
	// Binding says what any answer means, when that needs saying.
	Binding string `json:"binding,omitempty"`
}

// A Section is one part of a message. Text from a record is in quotation marks
// or on a line that begins with a mark, so that it can't pass for the tool's.
type Section struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	Text  string `json:"text"`
}

// The sections of a message, in order. Withdrawn is left out when nothing was.
const (
	SectionWithdrawn = "withdrawn"
	SectionQuestion  = "question"
	SectionChanges   = "changes" // the instructions, or how the files differ
	SectionFiles     = "files"
	SectionReasons   = "reasons"
	SectionDecided   = "decided"
)

// A Choice is a standing that the person can give, and what giving it does.
type Choice struct {
	Standing string `json:"standing"`
	Label    string `json:"label"`
	Does     string `json:"does"`
}

// Text is the message as a terminal shows it.
func (m *Message) Text() string {
	var b strings.Builder
	for i, s := range m.Sections {
		if i > 0 {
			b.WriteString("\n")
		}
		if s.Title != "" {
			b.WriteString("--- " + s.Title + " ---\n\n")
		}
		b.WriteString(s.Text)
	}
	b.WriteString("\n--- What each answer does ---\n\n")
	for _, c := range m.Choices {
		fmt.Fprintf(&b, "  %s (%s): %s\n", c.Label, c.Standing, c.Does)
	}
	fmt.Fprintf(&b, "  Not now: %s\n", m.NotNow)
	if m.Binding != "" {
		b.WriteString("\n" + m.Binding + "\n")
	}
	return b.String()
}

// Message builds what the person is shown about a version. It refuses one whose
// files aren't those that an act could be about.
func (r *Reader) Message(v *validate.Version) (*Message, error) {
	files, err := r.files(v)
	if err != nil {
		return nil, err
	}
	return r.message(v, files, "")
}

// OwnMessage builds what the person is shown about a skill they wrote, before it
// is a version. r reads the workspace with the version in place and no act about
// it, as store.Preview gives it, and files are the version's, technes.yaml
// included. from is the directory that the person named.
func (r *Reader) OwnMessage(v *validate.Version, files []validate.File, from string) (*Message, error) {
	if v.Digest == nil || validate.Digest(files) != *v.Digest || len(v.Acts) > 0 {
		return nil, apperr.Refused("%s isn't a version that is yet to be written", v.Short())
	}
	return r.message(v, files, from)
}

// files gives a version's files, if they are those its digest covers.
func (r *Reader) files(v *validate.Version) ([]validate.File, error) {
	if err := store.Unchanged(v); err != nil {
		return nil, err
	}
	files, problems, _, err := validate.Files(r.Dir(v))
	if err != nil {
		return nil, err
	}
	// What is shown is what the digest covers.
	if len(problems) > 0 || validate.Digest(files) != *v.Digest {
		return nil, apperr.Refused("the files of %s changed while they were read; try again", v.Short())
	}
	return files, nil
}

// message builds a message from a version and its files. from is the directory
// of a skill the person wrote, or empty for a version in place.
func (r *Reader) message(v *validate.Version, files []validate.File, from string) (*Message, error) {
	before, err := r.seenBefore(v)
	if err != nil {
		return nil, err
	}

	d := &deciding{r: r, v: v, from: from, reasons: r.reasons(v), used: r.Standing(v.Name())}
	if d.used != nil && d.used != v {
		if report := r.StaleAmong([]*validate.Version{d.used}); len(report.Stale) > 0 {
			d.usedStale = &report.Stale[0]
		}
	}
	m := &Message{Skill: v.Short()}
	add := func(name, title, text string) { m.Sections = append(m.Sections, Section{name, title, text}) }
	if text := d.withdrawn(); text != "" {
		add(SectionWithdrawn, "", text)
	}
	add(SectionQuestion, "", d.question())
	if before != nil {
		add(SectionChanges, "What changed since "+before.version.Short()+", which you have decided about",
			diffFiles(before.files, files)+d.reasonsChanged(before.version))
	} else {
		for _, f := range files {
			if f.Path == "SKILL.md" {
				// The bar keeps a skill from showing lines that look like this tool's.
				add(SectionChanges, "SKILL.md", "| "+strings.ReplaceAll(Visible(strings.TrimRight(string(f.Data), "\n")), "\n", "\n| ")+"\n")
			}
		}
	}
	add(SectionFiles, "Other files", d.files(files))
	add(SectionReasons, "Why it is done this way", d.why())
	add(SectionDecided, "Who decided", d.decided())
	m.Choices, m.NotNow = d.choices(), d.notNow()
	if from != "" {
		m.Binding = "Each of these answers is your decision, drafted included. After it, no harness can put " +
			d.v.Short() + " on trial, retire it or set it back, though one can still draft the next version."
	}
	return m, nil
}

type seen struct {
	version *validate.Version
	files   []validate.File
}

// seenBefore gives the version that this one supersedes, when the person has
// decided about it. A difference from files they never saw would tell them
// little, so without one they are shown the whole.
func (r *Reader) seenBefore(v *validate.Version) (*seen, error) {
	for _, p := range r.Predecessors(v) {
		if p.Version == nil || p.Version.Decision == nil {
			continue
		}
		files, _, _, err := validate.Files(r.Dir(p.Version))
		if err != nil {
			return nil, err
		}
		if validate.Digest(files) == *p.Version.Digest {
			return &seen{p.Version, files}, nil
		}
	}
	return nil, nil
}

// deciding is what the parts of one message are worked out from.
type deciding struct {
	r       *Reader
	v       *validate.Version
	from    string // the directory of a skill the person wrote, which isn't yet v
	reasons []claims.Reason
	// used is the skill's version in use, the newest standing one, or nil. It
	// can be v.
	used *validate.Version
	// usedStale is what was withdrawn of used, when that isn't v.
	usedStale *StaleVersion
}

func (d *deciding) stale() bool { return len(with(d.reasons, claims.Withdrawn)) > 0 }

// withdrawn says what was withdrawn of this version, and of the one in use,
// whose place this one may take.
func (d *deciding) withdrawn() string {
	var b strings.Builder
	var said []string
	say := func(withdrawn []claims.Reason) {
		for _, w := range withdrawn {
			if slices.Contains(said, w.Ref) {
				fmt.Fprintf(&b, "\n  %s, as above.\n", w.Ref)
				continue
			}
			said = append(said, w.Ref)
			d.withdrawal(&b, w)
		}
	}
	if gone := with(d.reasons, claims.Withdrawn); len(gone) > 0 {
		b.WriteString(goneOf(len(gone), len(d.reasons), d.v.Short()) + "\n")
		say(gone)
	}
	if s := d.usedStale; s != nil {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(goneOf(s.Reasons.Withdrawn, s.Reasons.Total, d.used.Short()) + "\n")
		say(s.Withdrawn)
		fmt.Fprintf(&b, "\n%s is your standing practice: %s.\n", d.used.Short(), byYou(s.Decision))
	}
	return b.String()
}

func goneOf(gone, total int, short string) string {
	if total == 1 {
		return "The only reason for " + short + " was withdrawn"
	}
	return fmt.Sprintf("%d of %d reasons %s withdrawn, for %s", gone, total, wasWere(gone), short)
}

func wasWere(n int) string {
	if n == 1 {
		return "was"
	}
	return "were"
}

var kinds = map[string]string{
	"supersession": "as superseded", "defect": "as a defect", "provenance-failure": "because its source failed",
}

func (d *deciding) withdrawal(b *strings.Builder, c claims.Reason) {
	w := c.Withdrawal
	b.WriteString("\n  " + stated(c) + "\n  was withdrawn")
	if w.At != "" {
		b.WriteString(" on " + When(w.At))
	}
	if w.By != nil && Who(*w.By) != "" {
		b.WriteString(" by " + Who(*w.By))
	}
	if k := kinds[w.Kind]; k != "" {
		b.WriteString(", " + k)
	} else if w.Kind != "" {
		b.WriteString(", with the kind " + quote(w.Kind))
	}
	if w.Reason != "" {
		b.WriteString(":\n    " + quote(w.Reason) + "\n")
	} else {
		b.WriteString(".\n  Why isn't available: " + Line(w.Missing) + ".\n")
	}
	if w.ReplacedBy == "" {
		b.WriteString("  Nothing is recorded as replacing it.\n")
		return
	}
	by := d.r.Lookup.Reason(w.ReplacedBy)
	b.WriteString("  Replaced by " + stated(by) + "\n")
	switch by.Status {
	case claims.Withdrawn:
		b.WriteString("    which was itself withdrawn\n")
	case claims.Stands:
	default:
		b.WriteString("    which couldn't be checked: " + Line(by.Why) + "\n")
	}
	recorded(b, by)
}

// quote gives text from a record, on one line and in quotation marks.
func quote(s string) string { return `"` + Line(s) + `"` }

// stated gives what a reference says, if that is known, and the reference.
func stated(c claims.Reason) string {
	if c.Statement == "" {
		return Line(c.Ref)
	}
	return quote(c.Statement) + " (" + Line(c.Ref) + ")"
}

func recorded(b *strings.Builder, c claims.Reason) {
	if c.RecordedBy == nil || Who(*c.RecordedBy) == "" {
		return
	}
	b.WriteString("    recorded by " + Who(*c.RecordedBy))
	if c.RecordedAt != "" {
		b.WriteString(" on " + When(c.RecordedAt))
	}
	b.WriteString("\n")
}

func (d *deciding) question() string {
	short := d.v.Short()
	ask := "make " + short + " your standing practice?"
	switch {
	case d.v.Is("standing"):
		ask = "keep " + short + " as it is, standing?"
		if d.used == d.v {
			ask = "keep " + short + " as your standing practice?"
		}
	case d.used != nil && d.used.Number() > d.v.Number():
		ask = "make " + short + " standing, though " + d.used.Short() + " is newer?"
	}
	return "You are asked: " + ask + "\nThis records the decision of " + Line(d.r.Person) + ".\n"
}

// reasonsChanged gives the reasons that one version has and the other hasn't.
func (d *deciding) reasonsChanged(before *validate.Version) string {
	old := d.r.reasons(before)
	var b strings.Builder
	only := func(mark string, of, in []claims.Reason) {
		for _, c := range of {
			if !slices.ContainsFunc(in, func(o claims.Reason) bool { return o.Ref == c.Ref }) {
				fmt.Fprintf(&b, "%s %s\n", mark, stated(c))
			}
		}
	}
	only("-", old, d.reasons)
	only("+", d.reasons, old)
	if b.Len() == 0 {
		return "Reasons: the same.\n"
	}
	return "Reasons:\n" + b.String()
}

func (d *deciding) files(files []validate.File) string {
	var b strings.Builder
	for _, f := range files {
		if f.Path != "SKILL.md" && f.Path != store.Marker {
			fmt.Fprintf(&b, "  %s (%d bytes)\n", Line(f.Path), len(f.Data))
		}
	}
	if b.Len() == 0 {
		return "  None.\n"
	}
	if d.from != "" {
		return b.String() + "  They are in your directory " + Line(d.from) + "\n"
	}
	return b.String() + "  They are in " + Line(d.r.Dir(d.v)) + "\n"
}

var states = map[string]string{
	claims.Stands: "Stands", claims.Withdrawn: "Withdrawn", claims.Unresolved: "Not checked", claims.Unavailable: "Unavailable",
}

func (d *deciding) why() string {
	var b strings.Builder
	total, stand, gone := len(d.reasons), len(with(d.reasons, claims.Stands)), len(with(d.reasons, claims.Withdrawn))
	if total == 0 {
		b.WriteString("  No reason is recorded.\n")
	} else {
		tally := []string{fmt.Sprintf("%d %s", stand, map[bool]string{true: "stands", false: "stand"}[stand == 1])}
		if gone > 0 {
			tally = append(tally, fmt.Sprintf("%d %s withdrawn", gone, wasWere(gone)))
		}
		if n := total - stand - gone; n > 0 {
			tally = append(tally, fmt.Sprintf("%d couldn't be checked", n))
		}
		fmt.Fprintf(&b, "  %s: %s.\n", count(total, "reason", "reasons"), strings.Join(tally, ", "))
	}
	for _, c := range d.reasons {
		fmt.Fprintf(&b, "\n  %s: %s\n", states[c.Status], stated(c))
		if c.Status == claims.Withdrawn {
			b.WriteString("    as said at the top\n")
		}
		recorded(&b, c)
	}
	var unchecked Unchecked
	unchecked.add(d.reasons)
	if text := unchecked.Text(); text != "" {
		b.WriteString("\n  " + Line(text) + " That isn't a sign that " + map[bool]string{true: "it was", false: "they were"}[unchecked.Count == 1] + " wrong.\n")
	}
	if len(d.v.DrawnFrom) > 0 {
		b.WriteString("\n  Drawn from (not looked up):\n")
		for _, ref := range d.v.DrawnFrom {
			b.WriteString("    " + Line(ref) + "\n")
		}
	}
	return b.String()
}

var decidedAs = map[string]string{
	"drafted": "set back to drafted", "trial": "put on trial", "standing": "approved", "retired": "retired",
}

// byYou says what a person decided. It names nobody else, because nobody else
// did.
func byYou(a *Act) string {
	if a.Policy != "" {
		return fmt.Sprintf("%s under the policy %s on %s", decidedAs[a.Standing], quote(a.Policy), When(a.At))
	}
	return fmt.Sprintf("%s by you on %s", decidedAs[a.Standing], When(a.At))
}

// decided says who drafted each version, who put it on trial, and what the
// person decided: about the version in use, and then about this one.
func (d *deciding) decided() string {
	var b strings.Builder
	if d.used != nil && d.used != d.v {
		d.history(&b, d.used, d.usedStale)
		b.WriteString("\n")
	}
	if d.from != "" {
		// Nobody has acted about it, so there is no history to tell.
		fmt.Fprintf(&b, "  %s: It would be the next version of %s, from %s.\n", d.v.Short(), Line(d.v.Name()), Line(d.from))
		b.WriteString("    It records you as having written it, with no harness.\n")
		b.WriteString("    If a harness wrote it, have the harness draft it instead: a version's first act says who wrote it.\n")
		return b.String()
	}
	var own *StaleVersion
	if report := d.r.StaleAmong([]*validate.Version{d.v}); len(report.Stale) > 0 {
		own = &report.Stale[0]
	}
	d.history(&b, d.v, own)
	return b.String()
}

func (d *deciding) history(b *strings.Builder, v *validate.Version, stale *StaleVersion) {
	standing := "It has no standing."
	if v.Standing != nil {
		standing = map[string]string{
			"drafted": "It is a draft.", "trial": "It is on trial.", "standing": "It is standing.", "retired": "It is retired.",
		}[*v.Standing]
	}
	fmt.Fprintf(b, "  %s: %s\n", v.Short(), standing)
	line := func(format string, args ...any) { fmt.Fprintf(b, "    "+format+"\n", args...) }
	first := First(v)
	// The person's own first act drafted the version and decided about it.
	ownDraft := first != nil && first == v.Decision && first.Standing == "drafted" && first.Policy == ""
	switch {
	case first == nil:
		line("No act says who drafted it.")
	case ownDraft:
		line("Drafted by you on %s, as your decision.", When(first.Timestamp))
	default:
		line("Drafted by %s on %s.", d.harness(first), When(first.Timestamp))
	}
	if last := v.Latest; last != nil && !last.Decision {
		switch last.Standing {
		case "trial":
			line("Put on trial by %s on %s.", d.harness(last), When(last.Timestamp))
		case "retired", "drafted":
			if last != First(v) {
				line("%s on %s, and not by you: technes show --history says by whom.", capital(decidedAs[last.Standing]), When(last.Timestamp))
			}
		}
	}
	if v.Decision == nil {
		line("You haven't decided about it.")
		return
	}
	if ownDraft {
		return
	}
	text := capital(byYou(actOf(v.Decision)))
	if stale != nil && v.Is("standing") {
		switch after := stale.ApprovedAfter; {
		case after == nil:
			text += "; whether a reason had been withdrawn by then isn't known"
		case *after:
			text += ", after a reason had been withdrawn"
		default:
			text += ", before the withdrawal"
		}
	}
	line("%s.", text)
}

// harness names who drafted a version or put it on trial.
func (d *deciding) harness(a *validate.Act) string {
	switch {
	case a.Harness == "" && a.Author == d.r.Person:
		return "you"
	case a.Harness == "":
		return Line(a.Author)
	case a.Author == d.r.Person:
		return Line(a.Harness) + " on your behalf"
	case a.Author == "":
		return Line(a.Harness)
	}
	return Line(a.Harness) + " on behalf of " + Line(a.Author)
}

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// inUse gives the version that would be in use if this one had a standing.
func (d *deciding) inUse(standing string) *validate.Version {
	var use *validate.Version
	for _, o := range d.r.Skill(d.v.Name()) { // the lowest number first
		if o == d.v && standing == "standing" || o != d.v && o.Is("standing") {
			use = o
		}
	}
	return use
}

// choices gives each standing the person can choose, and what it does. More
// than one version can be standing, and the newest is the one in use, so what a
// choice does depends on the others.
func (d *deciding) choices() []Choice {
	n := d.v.Short()[strings.LastIndex(d.v.Short(), "/")+1:]
	labels := map[string][2]string{
		"standing": {"Make " + n + " standing", "Keep " + n + " standing"},
		"trial":    {"Put " + n + " on trial", "Keep " + n + " on trial"},
		"retired":  {"Retire " + n, "Keep " + n + " retired"},
		"drafted":  {"Set " + n + " back to a draft", "Keep " + n + " as a draft"},
	}
	answers := Answers
	if d.from != "" {
		labels["drafted"] = [2]string{"Add " + n + " as a draft"}
		answers = OwnAnswers
	}
	var out []Choice
	for _, standing := range answers {
		keep := d.v.Is(standing)
		out = append(out, Choice{standing, labels[standing][map[bool]int{true: 1}[keep]], d.does(standing, keep)})
	}
	return out
}

func (d *deciding) does(standing string, keep bool) string {
	var parts []string
	say := func(format string, args ...any) { parts = append(parts, fmt.Sprintf(format, args...)) }
	short := d.v.Short()
	switch standing {
	case "standing":
		if keep && d.stale() {
			say("records that you approved %s knowing that a reason was withdrawn.", short)
		} else if keep {
			say("records again that you approved %s.", short)
		} else {
			say("records that you approved %s, by your act alone.", short)
		}
	case "trial":
		say("%s can be tried, and isn't approved.", short)
	case "retired":
		say("%s is set aside. Its files and its history are kept.", short)
	case "drafted":
		if d.from != "" {
			say("%s is added as a draft, and isn't approved.", short)
		} else {
			say("%s is a draft, and isn't approved.", short)
		}
	}
	switch use := d.inUse(standing); {
	case use == d.used && use == nil, keep && use == d.used:
	case use == nil:
		say("The skill then has no standing version.")
	case d.used == nil:
		say("It becomes your standing practice.")
	case use != d.used:
		say("%s is then your standing practice in place of %s, and nothing is deleted.", use.Short(), d.used.Short())
	case use != d.v:
		say("%s stays your standing practice.", use.Short())
	}
	if d.stale() {
		if standing == "standing" || standing == "trial" {
			say("%s still rests on a withdrawn reason, so it is still reported.", short)
		} else {
			say("It is then reported only by technes stale --all.")
		}
	}
	if standing == "standing" && d.usedStale != nil {
		say("%s keeps its own standing, so technes stale reports it until you retire it.", d.used.Short())
	}
	return strings.Join(parts, " ")
}

func (d *deciding) notNow() string {
	s := "nothing is written, and nothing changes."
	if d.from != "" {
		s = "nothing is written, and " + d.v.Short() + " isn't added."
	}
	if d.stale() && (d.v.Is("standing") || d.v.Is("trial")) {
		s += " " + d.v.Short() + " is still reported."
	}
	if d.usedStale != nil {
		s += " " + d.used.Short() + " stays standing and is still reported."
	}
	return s
}
