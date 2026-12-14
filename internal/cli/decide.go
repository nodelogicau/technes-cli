package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

func (a *app) decideCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "decide [<name>/v<n>]",
		Short: "Decide about a skill, as the person whose workspace it is",
		Long: `Shows the person a version, with its reasons and any that were withdrawn, and asks
what its standing should be. The answer is written as the person's own act, which
no harness can change.

It needs a terminal, and no option gives the answer. That makes it unlikely that a
harness decides by a slip. It doesn't prove who typed: a program can fake a
terminal, and no file can show that an act was really the person's.

Without a version it goes through those with no decision, and those that are
standing on a withdrawn reason. Any answer but a standing typed in full writes
nothing.`,
		Args: cobra.MaximumNArgs(1),
		RunE: run(func(args []string) error {
			if err := a.noJSON("decide"); err != nil {
				return err
			}
			if !a.Terminal() {
				return apperr.Refused("decide is for the person at a terminal, and there is none here. A harness can ask them to run technes decide")
			}
			r, err := a.reader()
			if err != nil {
				return err
			}
			in := bufio.NewReader(a.Stdin)
			if len(args) == 1 {
				v := r.Find(args[0])
				if v == nil {
					return apperr.NotFound("there is no version %s; name one as <name>/v<n>", args[0])
				}
				_, err = a.decide(r, v, in, "")
				return err
			}
			return a.decideAll(r, in)
		}),
	}
	a.claimsFlag(cmd)
	return cmd
}

// decideAll goes through the versions that wait for a decision.
func (a *app) decideAll(r *practice.Reader, in *bufio.Reader) error {
	var waiting []string
	for _, v := range r.Versions {
		if v.Decision == nil || v.Is("standing") && len(r.StaleAmong([]*validate.Version{v}).Stale) > 0 {
			waiting = append(waiting, v.Skill)
		}
	}
	if len(waiting) == 0 {
		_, err := fmt.Fprintln(a.Stdout, "Nothing is waiting for a decision.")
		return err
	}
	for i, skill := range waiting {
		if i > 0 {
			fmt.Fprintln(a.Stdout)
		}
		r, err := a.reader() // as it is now, and not when the first was shown
		if err != nil {
			return err
		}
		v := r.Find(skill)
		if v == nil {
			continue
		}
		more, err := a.decide(r, v, in, fmt.Sprintf(" (%d of %d)", i+1, len(waiting)))
		var e *apperr.Error
		if errors.As(err, &e) && e.ErrCode == "refused" {
			fmt.Fprintf(a.Stdout, "%s\n", practice.Visible(e.Error()))
		} else if err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
	return nil
}

var answers = []string{"standing", "trial", "retired", "drafted"}

// decide shows one version and asks. It says whether there can be another
// answer, which there can't once the input has ended. The place, such as
// " (1 of 3)", is in the question, so that nothing comes before a withdrawal.
func (a *app) decide(r *practice.Reader, v *validate.Version, in *bufio.Reader, place string) (more bool, err error) {
	if err := store.Unchanged(v); err != nil {
		return true, err
	}
	files, problems, _, err := validate.Files(r.Dir(v))
	if err != nil {
		return true, err
	}
	// What is shown is what the digest covers.
	if len(problems) > 0 || validate.Digest(files) != *v.Digest {
		return true, apperr.Refused("the files of %s changed while they were read; try again", v.Short())
	}
	text, err := decisionText(r, v, files, place)
	if err != nil {
		return true, err
	}
	if _, err := io.WriteString(a.Stdout, text); err != nil {
		return true, err
	}

	line, err := in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	// A line that the input ended in the middle of wasn't given.
	more = err == nil
	answer := strings.TrimSpace(line)
	if !more || !slices.Contains(answers, answer) {
		if answer != "" {
			fmt.Fprint(a.Stdout, "That is not one of the standings typed in full. ")
		}
		fmt.Fprintf(a.Stdout, "Nothing was written about %s.\n", v.Short())
		return more, nil
	}

	shown, latest := *v.Digest, v.Latest
	w, err := store.WriteAct(r.Root, a.Now, store.ActRequest{
		Skill: v.Skill, Standing: answer, Source: store.Source{Author: r.Person},
		Check: func(w *validate.Workspace, now *validate.Version) error {
			switch {
			case w.Person != r.Person:
				return apperr.Refused("nothing was written: the workspace now names another person")
			case *now.Digest != shown:
				return apperr.Refused("nothing was written: the files of %s changed after they were shown", v.Short())
			case (latest == nil) != (now.Latest == nil) || latest != nil && latest.ID != now.Latest.ID:
				return apperr.Refused("nothing was written: the standing of %s changed after it was shown", v.Short())
			}
			return nil
		},
	})
	if err != nil {
		return more, err
	}
	_, err = fmt.Fprintf(a.Stdout, "%s is now %s, by your own act %s.\n", v.Short(), answer, w.Act.ID)
	return more, err
}

// decisionText is what the person sees before they are asked. A withdrawn
// reason comes before anything else.
func decisionText(r *practice.Reader, v *validate.Version, files []validate.File, place string) (string, error) {
	report := r.StaleAmong([]*validate.Version{v})
	s := r.Show(v, false)
	var b strings.Builder
	for _, st := range report.Stale {
		b.WriteString(st.Text() + "\n")
	}
	b.WriteString(report.Unchecked.Text())
	if report.Unchecked.Count > 0 {
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "This records the decision of %s.\n\n", practice.Line(r.Person))
	fmt.Fprintf(&b, "%s: %s\n", v.Short(), standingText(v.Standing))
	if s.Drafted != nil {
		fmt.Fprintf(&b, "Drafted by %s on %s.\n", practice.Who(s.Drafted.By), practice.When(s.Drafted.At))
	} else {
		b.WriteString("No act says who drafted it.\n")
	}
	if s.Decision != nil {
		b.WriteString(practice.Decided(s.Decision) + ".\n")
	} else {
		b.WriteString(practice.Undecided(s.Person, s.GivenBy) + ".\n")
	}

	before, err := seenBefore(r, v)
	if err != nil {
		return "", err
	}
	if before != nil {
		fmt.Fprintf(&b, "\n--- What changed since %s, which %s has decided about ---\n\n", before.version.Short(), practice.Line(r.Person))
		b.WriteString(practice.Visible(diffFiles(before.files, files)))
	} else {
		for _, f := range files {
			if f.Path == "SKILL.md" {
				// The bar keeps a skill from showing lines that look like this tool's.
				b.WriteString("\n--- SKILL.md ---\n\n")
				b.WriteString("| " + strings.ReplaceAll(practice.Visible(strings.TrimRight(string(f.Data), "\n")), "\n", "\n| ") + "\n")
			}
		}
	}
	b.WriteString("\n--- Other files ---\n\n")
	others := 0
	for _, f := range files {
		if f.Path != "SKILL.md" && f.Path != store.Marker {
			others++
			fmt.Fprintf(&b, "  %s (%d bytes)\n", practice.Visible(f.Path), len(f.Data))
		}
	}
	if others == 0 {
		b.WriteString("  None.\n")
	} else {
		fmt.Fprintf(&b, "  They are in %s\n", practice.Visible(r.Dir(v)))
	}
	b.WriteString("\n--- Reasons ---\n\n" + indent(reasonsText(s.Reasons)))
	for _, d := range s.DrawnFrom {
		fmt.Fprintf(&b, "  Drawn from %s\n", practice.Line(d.Ref))
	}

	b.WriteString("\n")
	if n := len(s.Reasons); s.Stale { // it may have scrolled out of sight
		withdrawn := 0
		for _, reason := range s.Reasons {
			if reason.Status == claims.Withdrawn {
				withdrawn++
			}
		}
		fmt.Fprintf(&b, "Reasons withdrawn: %d of %d, as said at the top.\n", withdrawn, n)
	}
	fmt.Fprintf(&b, "What is the standing of %s%s? Type %s in full,\nor press return to write nothing: ", v.Short(), place, strings.Join(answers[:3], ", ")+" or "+answers[3])
	return b.String(), nil
}

type seen struct {
	version *validate.Version
	files   []validate.File
}

// seenBefore gives the version that this one supersedes, when the person has
// decided about it. A difference from files they never saw would tell them
// little, so without one they are shown the whole.
func seenBefore(r *practice.Reader, v *validate.Version) (*seen, error) {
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

// diffFiles gives how the files of one version differ from another's. The
// reasons are shown apart from it.
func diffFiles(before, after []validate.File) string {
	old, paths := map[string][]byte{}, []string{}
	now := map[string][]byte{}
	for _, f := range before {
		old[f.Path] = f.Data
		paths = append(paths, f.Path)
	}
	for _, f := range after {
		now[f.Path] = f.Data
		paths = append(paths, f.Path)
	}
	slices.Sort(paths)
	var b strings.Builder
	for _, p := range slices.Compact(paths) {
		was, had := old[p]
		is, has := now[p]
		switch {
		case p == store.Marker || had && has && string(was) == string(is):
			continue
		case !has:
			fmt.Fprintf(&b, "%s was removed.\n\n", p)
			continue
		case !had:
			fmt.Fprintf(&b, "%s is new:\n", p)
		default:
			fmt.Fprintf(&b, "%s:\n", p)
		}
		if !utf8.Valid(was) || !utf8.Valid(is) {
			b.WriteString("  it isn't text, so the change can't be shown here\n\n")
			continue
		}
		b.WriteString(diffLines(string(was), string(is)) + "\n")
	}
	if b.Len() == 0 {
		return "No file but the reasons.\n"
	}
	return b.String()
}
