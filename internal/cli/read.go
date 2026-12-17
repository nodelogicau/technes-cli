package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

func (a *app) listCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List skills with their standing, and whether a reason was withdrawn",
		Long: `Lists each skill's newest standing version and any newer version. A skill with
no standing version has all of its versions listed.`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			r, err := a.reader()
			if err != nil {
				return err
			}
			l := r.List(all)
			return a.emit(l, listText(l))
		}),
	}
	cmd.Flags().BoolVar(&all, "all", false, "list every version")
	a.claimsFlag(cmd)
	return cmd
}

func standingText(s *string) string {
	if s == nil {
		return "no standing"
	}
	return *s
}

func listText(l *practice.Listing) string {
	var b strings.Builder
	if len(l.Skills) == 0 {
		b.WriteString("There are no skills.\n")
	}
	for _, s := range l.Skills {
		fmt.Fprintf(&b, "%s\n", s.Name)
		for _, v := range s.Versions {
			fmt.Fprintf(&b, "  v%-3d %s", v.Version, standingText(v.Standing))
			if s.Standing != nil && *s.Standing == practice.Short(v.Skill) {
				b.WriteString(" (standing practice)")
			}
			if v.Stale {
				b.WriteString(", stale: a reason was withdrawn")
			}
			if c := v.ChangedSince; c != nil {
				fmt.Fprintf(&b, ", files changed since %s", practice.Decided(c))
			}
			if v.Profile != validate.Profile {
				fmt.Fprintf(&b, ", declares %q, which this tool doesn't implement", v.Profile)
			}
			b.WriteString("\n")
		}
	}
	return b.String() + l.Unchecked.Text()
}

func (a *app) showCmd() *cobra.Command {
	var history bool
	cmd := &cobra.Command{
		Use:   "show <name> | <name>/v<n>",
		Short: "Show what a version rests on and, apart from that, who decided about it",
		Long: `Shows one version: the claims it rests on with who recorded each, and then the
person's decision about the skill, if there is one. A name alone gives the newest
standing version, or the newest when none is standing.`,
		Args: cobra.ExactArgs(1),
		RunE: run(func(args []string) error {
			r, err := a.reader()
			if err != nil {
				return err
			}
			v, err := r.Named(args[0])
			if err != nil {
				return err
			}
			s := r.Show(v, history)
			return a.emit(s, showText(s))
		}),
	}
	cmd.Flags().BoolVar(&history, "history", false, "add every act about the version, and the versions it came from")
	a.claimsFlag(cmd)
	return cmd
}

func showText(s *practice.Shown) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", practice.Short(s.Skill), standingText(s.Standing))
	if s.Profile != validate.Profile {
		fmt.Fprintf(&b, "It declares %q, which this tool doesn't implement, so its reasons weren't read.\n", s.Profile)
	}
	for _, n := range s.Newer {
		fmt.Fprintf(&b, "There is a newer version, %s: %s\n", practice.Short(n.Skill), standingText(n.Standing))
	}
	b.WriteString("\nReasons\n")
	b.WriteString(indent(reasonsText(s.Reasons)))
	if len(s.DrawnFrom) > 0 {
		b.WriteString("\nDrawn from (not looked up)\n")
		for _, r := range s.DrawnFrom {
			fmt.Fprintf(&b, "  %s\n", practice.Line(r.Ref))
		}
	}
	b.WriteString("\nDecision\n")
	switch {
	case s.Decision != nil:
		fmt.Fprintf(&b, "  %s.\n", practice.Decided(s.Decision))
	case s.ChangedSince != nil:
		fmt.Fprintf(&b, "  The files have changed since %s. That was about other files, so %s hasn't decided about these.\n", practice.Decided(s.ChangedSince), practice.Line(s.Person))
	default:
		fmt.Fprintf(&b, "  %s.\n", practice.Undecided(s.Person, s.GivenBy))
	}
	for _, f := range []struct {
		title string
		refs  []string
	}{{"Supersedes", s.Supersedes}, {"Adapted from", s.AdaptedFrom}} {
		if len(f.refs) > 0 {
			fmt.Fprintf(&b, "\n%s\n", f.title)
			for _, r := range f.refs {
				fmt.Fprintf(&b, "  %s\n", practice.Line(r))
			}
		}
	}
	if s.History != nil {
		b.WriteString(historyText(s.History))
	}
	return b.String()
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n  ") + "\n"
}

// reasonsText gives each claim with who recorded it. It says nothing of who
// decided about the skill.
func reasonsText(reasons []claims.Reason) string {
	if len(reasons) == 0 {
		return "None was recorded."
	}
	var b strings.Builder
	for _, r := range reasons {
		switch r.Status {
		case claims.Withdrawn:
			practice.Withdrawal(&b, r)
		case claims.Stands:
			fmt.Fprintf(&b, "%s still stands.\n", r.Ref)
			if r.Statement != "" {
				fmt.Fprintf(&b, "  It says: %s\n", practice.Line(r.Statement))
			}
		default:
			fmt.Fprintf(&b, "%s is %s: %s.\n", practice.Line(r.Ref), r.Status, practice.Line(r.Why))
		}
		switch {
		case r.RecordedBy != nil && practice.Who(*r.RecordedBy) != "":
			fmt.Fprintf(&b, "  %s recorded by %s on %s\n", capital(claims.Kind(r.Ref)), practice.Who(*r.RecordedBy), practice.When(r.RecordedAt))
		case r.Status == claims.Stands || r.Status == claims.Withdrawn:
			fmt.Fprintf(&b, "  Who recorded the %s isn't known: the installed particulars doesn't give it.\n", claims.Kind(r.Ref))
		}
	}
	return b.String()
}

func historyText(h *practice.History) string {
	var b strings.Builder
	b.WriteString("\nHistory\n")
	if len(h.Acts) == 0 {
		b.WriteString("  There is no act about it.\n")
	}
	for _, act := range h.Acts {
		fmt.Fprintf(&b, "  %s  %-8s by %s", practice.When(act.At), act.Standing, practice.Who(act.By))
		if act.Policy != "" {
			fmt.Fprintf(&b, ", under the policy %s", practice.Line(act.Policy))
		}
		switch {
		case act.OtherFiles:
			b.WriteString(" [about other files]")
		case !act.Valid:
			b.WriteString(" [invalid: " + practice.Line(act.Why) + "]")
		case act.Decision:
			b.WriteString(" [decision]")
		}
		fmt.Fprintf(&b, "  %s\n", act.ID)
	}
	if len(h.Lineage)+len(h.Stopped) > 0 {
		b.WriteString("\nCame from\n")
	}
	for _, l := range h.Lineage {
		fmt.Fprintf(&b, "  %s: %s\n", practice.Short(l.Skill), standingText(l.Standing))
		for _, from := range l.AdaptedFrom {
			fmt.Fprintf(&b, "    adapted from %s\n", practice.Line(from))
		}
	}
	for _, s := range h.Stopped {
		fmt.Fprintf(&b, "  Stopped at %s, which %s names: %s\n", practice.Line(s.Ref), practice.Short(s.From), s.Why)
	}
	return b.String()
}

func (a *app) staleCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "stale",
		Short: "Report the skills that rest on a withdrawn claim",
		Long: `Reports each version that is standing or on trial and rests on a claim that was
withdrawn, and the withdrawn claim first. It changes nothing: what to do about the
skill is the person's decision. It exits 0 whatever it finds.

Claims are looked up with the particulars command. What can't be looked up is
counted, and is never called withdrawn.`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			r, err := a.reader()
			if err != nil {
				return err
			}
			report := r.Stale(all)
			return a.emit(report, report.Text())
		}),
	}
	cmd.Flags().BoolVar(&all, "all", false, "include versions that are drafted, retired or have no standing")
	a.claimsFlag(cmd)
	return cmd
}

func (a *app) validateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [path]",
		Short: "Check a skill, or a workspace and every skill in it, against the profile",
		Long: `Checks a skill's directory or a workspace, and changes nothing. Without a path it
checks the workspace given by --workspace or $` + store.EnvWorkspace + `, else the current
directory, else the nearest workspace above it.`,
		Args: cobra.MaximumNArgs(1),
		RunE: run(func(args []string) error {
			path, err := a.validatePath(args)
			if err != nil {
				return err
			}
			report, err := validate.Path(path, a.Now())
			if err != nil {
				return apperr.NoVerdict("could not validate %s: %w", path, err)
			}
			if err := a.emit(report, validateText(report)); err != nil {
				return err
			}
			if !report.Valid {
				return apperr.CheckFailed("%w", errReported)
			}
			return nil
		}),
	}
}

func (a *app) validatePath(args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	env := a.Getenv(store.EnvWorkspace)
	if a.workspace == "" && env == "" {
		for _, name := range []string{"SKILL.md", store.Marker} {
			if _, err := os.Stat(filepath.Join(".", name)); err == nil {
				return ".", nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return "", err
			}
		}
	}
	return store.Find(a.workspace, env, ".")
}

func validateText(r *validate.Report) string {
	var b strings.Builder
	breaches := 0
	for _, f := range r.Findings {
		if f.Level == validate.Breach {
			breaches++
		}
		fmt.Fprintf(&b, "%s: %s: %s [%s]\n", f.Level, f.File, f.Message, f.Section)
	}
	for _, v := range r.Versions {
		standing := "no standing"
		switch {
		case r.Kind == "skill" && v.Profile == "":
			standing = "an ordinary Agent Skill; no technes rule was applied"
		case r.Kind == "skill":
			standing = "standing not known outside a workspace"
		case v.Standing != nil:
			standing = *v.Standing
		}
		fmt.Fprintf(&b, "%s: %s\n", v.Skill, standing)
	}
	verdict := "valid"
	if !r.Valid {
		verdict = "not valid"
	}
	fmt.Fprintf(&b, "%s %s: %d breaches, %d warnings\n", r.Kind, verdict, breaches, len(r.Findings)-breaches)
	return practice.Visible(b.String())
}

// capital puts a word's first letter in upper case.
func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
