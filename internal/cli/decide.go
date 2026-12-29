package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

func (a *app) decideCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "decide [<name>/v<n> | <dir> (--rests-on <ref>... | --no-claims) (--drawn-from <ref>... | --no-episodes)]",
		Short: "Decide about a skill, as the person whose workspace it is",
		Long: `Shows the person a version, with its reasons and any that were withdrawn, and asks
what its standing should be. The answer is written as the person's own act, which
no harness can change.

It needs a terminal, and no option gives the answer. That makes it unlikely that a
harness decides by a slip. It doesn't prove who typed: a program can fake a
terminal, and no file can show that an act was really the person's.

Without a version it goes through those with no decision, and those that are
standing on a withdrawn reason. Any answer but a standing typed in full writes
nothing.

With <dir>, a skill the person wrote, it shows the skill as the next version of its
name and asks for its standing: standing, trial or drafted. The answer writes the
version, as draft does, with one act by the person, who is recorded as having
written it. Every answer is a decision, drafted included, so no harness can change
that version's standing afterwards. Nothing is put in the workspace before the
answer. <dir> is written as a path, such as ./renew-cert, and its reasons are given
or declined as they are for draft.`,
		Args: cobra.MaximumNArgs(1),
	}
	reasons := addReasons(cmd)
	cmd.RunE = run(func(args []string) error {
		if err := a.noJSON("decide"); err != nil {
			return err
		}
		if !a.Terminal() {
			return apperr.Refused("decide is for the person at a terminal, and there is none here. A harness can ask them to run technes decide")
		}
		in := bufio.NewReader(a.Stdin)
		if len(args) == 1 && isPath(args[0], runtime.GOOS == "windows") {
			return a.decideOwn(args[0], reasons, in)
		}
		if reasons.given() {
			return apperr.Usage("--rests-on, --drawn-from and the other reason flags are for a skill you wrote, named as a path such as ./<dir>: a version's reasons never change")
		}
		r, err := a.reader()
		if err != nil {
			return err
		}
		if len(args) == 1 {
			v := r.Find(args[0])
			if v == nil {
				if info, err := os.Stat(args[0]); err == nil && info.IsDir() {
					return apperr.NotFound("there is no version %s. If you mean the directory, write it as a path: technes decide ./%s", args[0], args[0])
				}
				return apperr.NotFound("there is no version %s; name one as <name>/v<n>", args[0])
			}
			_, err = a.decide(r, v, in, "")
			return err
		}
		return a.decideAll(r, in)
	})
	a.claimsFlag(cmd)
	return cmd
}

// isPath says whether an argument names a directory rather than a version: it
// is absolute, is . or .., or begins with ./ or ../, or on Windows the same
// with a backslash.
func isPath(arg string, windows bool) bool {
	if windows {
		arg = strings.ReplaceAll(arg, `\`, "/")
		if len(arg) >= 2 && arg[1] == ':' || strings.HasPrefix(arg, "/") {
			return true // C:/x, C:x and /x are all outside a version's name
		}
	}
	return strings.HasPrefix(arg, "/") || arg == "." || arg == ".." || strings.HasPrefix(arg, "./") || strings.HasPrefix(arg, "../")
}

// decideOwn shows a skill the person wrote as the version it would become, and
// writes it with their answer.
func (a *app) decideOwn(dir string, reasons *reasons, in *bufio.Reader) error {
	req, err := reasons.check(dir)
	if err != nil {
		return err
	}
	r, err := a.reader()
	if err != nil {
		return err
	}
	person := r.Person
	req.Source, req.Standing = store.Source{Author: person}, "drafted"
	p, err := store.Preview(r.Root, a.Now, req)
	if err != nil {
		return err
	}
	if len(p.Breaches) > 0 {
		var breaches []string
		for _, f := range p.Breaches {
			breaches = append(breaches, practice.Line(fmt.Sprintf("%s: %s [%s]", strings.TrimPrefix(f.File, "skills/"+p.Skill+"/"), f.Message, f.Section)))
		}
		return apperr.Refused("nothing was asked or written, because the skill would not be a valid version:\n%s", strings.Join(breaches, "\n"))
	}
	m, err := (&practice.Reader{Workspace: p.Workspace, Lookup: r.Lookup}).OwnMessage(p.Version, p.Files, filepath.Clean(dir))
	if err != nil {
		return err
	}
	short := p.Version.Short()
	text := m.Text() + fmt.Sprintf("\nWhat is the standing of %s? Type %s in full,\nor press return to write nothing: ",
		short, strings.Join(practice.OwnAnswers[:2], ", ")+" or "+practice.OwnAnswers[2])
	if _, err := io.WriteString(a.Stdout, text); err != nil {
		return err
	}

	line, err := in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	answer := strings.TrimSpace(line)
	if err != nil || !slices.Contains(practice.OwnAnswers, answer) {
		if answer != "" {
			fmt.Fprint(a.Stdout, "That is not one of the standings typed in full. ")
		}
		_, err := fmt.Fprintf(a.Stdout, "Nothing was written, and %s isn't added.\n", short)
		return err
	}

	req.Standing = answer
	req.Check = func(w *validate.Workspace, skill, digest string) error {
		switch {
		case w.Person != person:
			return apperr.Refused("nothing was written: the workspace now names another person")
		case skill != p.Skill:
			return apperr.Refused("nothing was written: another version of %s was added after you were shown it, so this one would take the place of a version you weren't told of. Run it again", p.Version.Name())
		case digest != p.Digest:
			return apperr.Refused("nothing was written: the files in %s changed after they were shown. Run it again", dir)
		}
		return nil
	}
	w, err := store.Draft(r.Root, a.Now, req)
	if err != nil {
		return err
	}
	text = fmt.Sprintf("%s is now %s, by your own act %s. You are recorded as having written it.\n", short, answer, w.Act.ID)
	if answer == "drafted" {
		text += fmt.Sprintf("No harness can change its standing. To decide about it later, run technes decide %s\n", short)
	}
	for _, f := range w.Warnings {
		text += fmt.Sprintf("warning: %s: %s\n", practice.Line(f.File), practice.Line(f.Message))
	}
	_, err = io.WriteString(a.Stdout, text)
	return err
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
