package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/practice"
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

// decide shows one version and asks. It says whether there can be another
// answer, which there can't once the input has ended. The place, such as
// " (1 of 3)", is in the question, so that nothing comes before a withdrawal.
func (a *app) decide(r *practice.Reader, v *validate.Version, in *bufio.Reader, place string) (more bool, err error) {
	m, err := r.Message(v)
	if err != nil {
		return true, err
	}
	text := m.Text() + fmt.Sprintf("\nWhat is the standing of %s%s? Type %s in full,\nor press return to write nothing: ",
		v.Short(), place, strings.Join(practice.Answers[:3], ", ")+" or "+practice.Answers[3])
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
	if !more || !slices.Contains(practice.Answers, answer) {
		if answer != "" {
			fmt.Fprint(a.Stdout, "That is not one of the standings typed in full. ")
		}
		fmt.Fprintf(a.Stdout, "Nothing was written about %s.\n", v.Short())
		return more, nil
	}

	w, err := practice.Decide(r.Root, a.Now, r.Seen(v), answer, nil)
	if err != nil {
		return more, err
	}
	_, err = fmt.Fprintf(a.Stdout, "%s is now %s, by your own act %s.\n", v.Short(), answer, w.Act.ID)
	return more, err
}
