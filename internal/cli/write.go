package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

func (a *app) initCmd() *cobra.Command {
	var person string
	var pointer bool
	cmd := &cobra.Command{
		Use:   "init [dir] --person <reference> [--pointer]",
		Short: "Make a workspace for one person",
		Long: `Makes a workspace: technes.yaml, an empty index, skills/, acts/, and a
.gitattributes that keeps git from converting the skills' files.

--person is a reference to the one person whose practice it records, such as a
URL. It is compared character for character, and can't be changed once there is
an act.

--pointer also writes a .technes pointer here naming the new workspace, so that
verbs run here and below find it. It needs a dir other than this one.`,
		Args: cobra.MaximumNArgs(1),
		RunE: run(func(args []string) error {
			if person = strings.TrimSpace(person); person == "" {
				return apperr.Usage("--person is required: whose standing practice is this? It can't be changed once there is an act")
			}
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			var p *store.Pointer
			if pointer {
				if len(args) == 0 || sameDir(dir, ".") {
					return apperr.Usage("--pointer needs a dir other than this one: the pointer goes here, and names the workspace made there")
				}
				var err error
				if p, err = store.PlanPointer(".", dir, false); err != nil {
					return err
				}
			}
			made, err := store.Init(dir, person)
			if err != nil {
				return err
			}
			text := fmt.Sprintf("Made a technes workspace at %s for %s.\n", made.Root, person)
			if p != nil {
				if err := p.Write(); err != nil {
					return err
				}
				made.Pointer = p
				text += pointerText(p)
			}
			if made.AddAttributes != "" {
				text += fmt.Sprintf("There is a .gitattributes already. Add this line to it, or git can change the skills' digests:\n\n%s\n", made.AddAttributes)
			}
			return a.emit(made, text)
		}),
	}
	cmd.Flags().StringVar(&person, "person", "", "the person whose standing practice the workspace records")
	cmd.Flags().BoolVar(&pointer, "pointer", false, "also write a .technes pointer here naming the new workspace")
	return cmd
}

// Environment variables for who an act is by.
const (
	envAuthor  = "TECHNES_AUTHOR"
	envHarness = "TECHNES_HARNESS"
	envModel   = "TECHNES_MODEL"
)

// sourceFlags adds the flags for who a harness's act is by.
func (a *app) sourceFlags(cmd *cobra.Command) func() (store.Source, error) {
	var s store.Source
	cmd.Flags().StringVar(&s.Author, "author", "", "on whose behalf (default: $"+envAuthor+")")
	cmd.Flags().StringVar(&s.Harness, "harness", "", "the software that performs the act; required (default: $"+envHarness+")")
	cmd.Flags().StringVar(&s.Model, "model", "", "the model, if one took part (default: $"+envModel+")")
	return func() (store.Source, error) {
		for env, field := range map[string]*string{envAuthor: &s.Author, envHarness: &s.Harness, envModel: &s.Model} {
			if *field = strings.TrimSpace(*field); *field == "" {
				*field = strings.TrimSpace(a.Getenv(env))
			}
		}
		if s.Harness == "" {
			return s, apperr.Usage("no harness is given, and an act without one could be taken for the person's own. Set --harness or %s. A person acts with technes decide", envHarness)
		}
		return s, nil
	}
}

// written is the result of a verb that wrote an act.
type written struct {
	Act      *validateAct       `json:"act"`
	Skill    string             `json:"skill"`
	Digest   string             `json:"digest"`
	Standing string             `json:"standing"`
	Index    []string           `json:"index"`
	Warnings []validate.Finding `json:"warnings"`
}

type validateAct struct {
	ID   string `json:"id"`
	File string `json:"file"`
}

func (a *app) emitWritten(w *store.Written, text string) error {
	out := written{
		Act: &validateAct{w.Act.ID, w.Act.File}, Skill: w.Version.Skill, Digest: *w.Version.Digest,
		Standing: *w.Version.Standing, Index: w.Index, Warnings: w.Warnings,
	}
	if out.Warnings == nil {
		out.Warnings = []validate.Finding{}
	}
	for _, f := range out.Warnings {
		text += fmt.Sprintf("warning: %s: %s\n", practice.Line(f.File), practice.Line(f.Message))
	}
	return a.emit(out, text)
}

func (a *app) draftCmd() *cobra.Command {
	var restsOn, drawnFrom, adaptedFrom []string
	var noClaims, noEpisodes bool
	cmd := &cobra.Command{
		Use:   "draft <dir> (--rests-on <ref>... | --no-claims) (--drawn-from <ref>... | --no-episodes)",
		Short: "Write a skill as the next version of its name, with its reasons",
		Long: `Copies the skill in <dir> to skills/<name>/v<n>/<name>/, writes its technes.yaml,
and writes a drafted act by the harness. <dir> is an ordinary skill directory
whose SKILL.md declares technes/0.1. It isn't changed.

Every reason is a reference, never a copy of what it says. --rests-on names a
claim the skill relies on, and --drawn-from a record of something that happened.
An empty list has to be asked for, with --no-claims or --no-episodes.`,
		Args: cobra.ExactArgs(1),
	}
	source := a.sourceFlags(cmd)
	cmd.RunE = run(func(args []string) error {
		by, err := source()
		if err != nil {
			return err
		}
		if err := given("--rests-on", "--no-claims", &restsOn, noClaims); err != nil {
			return err
		}
		if err := given("--drawn-from", "--no-episodes", &drawnFrom, noEpisodes); err != nil {
			return err
		}
		if err := references("--adapted-from", &adaptedFrom); err != nil {
			return err
		}
		root, err := a.findWorkspace()
		if err != nil {
			return err
		}
		w, err := store.Draft(root, a.Now, store.DraftRequest{Dir: args[0], RestsOn: restsOn, DrawnFrom: drawnFrom, AdaptedFrom: adaptedFrom, Source: by})
		if err != nil {
			return err
		}
		return a.emitWritten(w, fmt.Sprintf("Drafted %s at skills/%s.\n", w.Version.Short(), w.Version.Skill))
	})
	f := cmd.Flags()
	f.StringArrayVar(&restsOn, "rests-on", nil, "a claim the skill relies on; repeat for more")
	f.BoolVar(&noClaims, "no-claims", false, "the skill rests on no recorded claim")
	f.StringArrayVar(&drawnFrom, "drawn-from", nil, "a record of something that happened, that the skill was learned from; repeat for more")
	f.BoolVar(&noEpisodes, "no-episodes", false, "the skill was drawn from nothing that was recorded")
	f.StringArrayVar(&adaptedFrom, "adapted-from", nil, "a skill this was made from and doesn't replace; repeat for more")
	return cmd
}

// given checks that a list of reasons was given or declined, and not both.
func given(flag, none string, refs *[]string, declined bool) error {
	if declined == (len(*refs) > 0) {
		if declined {
			return apperr.Usage("%s and %s can't both be given", flag, none)
		}
		return apperr.Usage("give %s, or %s if there are none: an empty list has to be asked for", flag, none)
	}
	return references(flag, refs)
}

// references refuses what must not be written as a reference, and drops repeats.
func references(flag string, refs *[]string) error {
	var out []string
	for i, r := range *refs {
		r = strings.TrimSpace(r)
		if r == "" {
			return apperr.Usage("%s is empty", flag)
		}
		if validate.GrantsAccess(r) {
			// The message doesn't repeat it: what is printed is often kept.
			return apperr.Refused("%s number %d looks as if it gives access to what it names, such as a URL with a token in it. A version's files never change, so it couldn't be taken out again. Name the record without opening it", flag, i+1)
		}
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	*refs = out
	return nil
}

// standingCmd is trial or retire.
func (a *app) standingCmd(verb string) *cobra.Command {
	standing, short, text := "trial", "Put a version this harness drafted on trial", "%s is on trial.\n"
	if verb == "retire" {
		standing, short, text = "retired", "Set aside a version this harness drafted", "%s is retired. Its files and acts are kept.\n"
	}
	var onRequest bool
	cmd := &cobra.Command{
		Use:   verb + " <name>/v<n>",
		Short: short,
		Long: short + `, if the person hasn't decided about it.

A version that the person has decided about is theirs to change, with technes
decide. One that another harness or author wrote needs --on-request, which says
that the person asked for this.`,
		Args: cobra.ExactArgs(1),
	}
	source := a.sourceFlags(cmd)
	cmd.Flags().BoolVar(&onRequest, "on-request", false, "the person asked for this, so the version can be one that somebody else wrote")
	cmd.RunE = run(func(args []string) error {
		by, err := source()
		if err != nil {
			return err
		}
		if !strings.Contains(args[0], "/v") {
			return apperr.Usage("name one version, such as %s/v1", args[0])
		}
		root, err := a.findWorkspace()
		if err != nil {
			return err
		}
		w, err := store.WriteAct(root, a.Now, store.ActRequest{
			Skill: args[0], Standing: standing, Source: by,
			Check: func(w *validate.Workspace, v *validate.Version) error { return mayAct(w, v, by, onRequest) },
		})
		if err != nil {
			return err
		}
		return a.emitWritten(w, fmt.Sprintf(text, w.Version.Short()))
	})
	return cmd
}

// mayAct refuses what a harness must not do, though some of it would be valid
// (the README's "Whose act it is").
func mayAct(w *validate.Workspace, v *validate.Version, by store.Source, onRequest bool) error {
	if d := v.Decision; d != nil {
		return apperr.Refused("%s has decided about %s, in %s (%s, %s), and only they change that. They can run technes decide %s", w.Person, v.Short(), d.ID, d.Standing, d.Timestamp, v.Short())
	}
	first := practice.First(v)
	switch {
	case onRequest:
		return nil
	case first == nil:
		return apperr.Refused("no act says who wrote %s, so it can't be taken to be this harness's own. If the person asked for this, add --on-request", v.Short())
	case first.Harness != by.Harness || first.Author != by.Author:
		return apperr.Refused("%s was written by %s, and this act would be by %s. If the person asked for it, add --on-request", v.Short(), describe(first.Author, first.Harness), describe(by.Author, by.Harness))
	}
	return nil
}

func describe(author, harness string) string {
	if author == "" {
		author = "no author"
	}
	if harness == "" {
		harness = "no harness"
	}
	return author + " with " + harness
}

func (a *app) indexCmd() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "index",
		Short: "Rebuild the index from the acts, or check it",
		Long: `Writes index.yaml, and the segment of any sealed month that has none. A segment
that is there is never changed: when it disagrees with its month the rebuild
fails, and names the files.`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			root, err := a.findWorkspace()
			if err != nil {
				return err
			}
			files, err := store.Rebuild(root, a.Now(), check)
			report := map[string]any{"up_to_date": err == nil && len(files) == 0, "check": check, "files": files}
			if !check {
				if err != nil {
					return err
				}
				text := "The index was up to date.\n"
				if len(files) > 0 {
					text = "Wrote " + strings.Join(files, ", ") + ".\n"
				}
				report["up_to_date"] = true
				return a.emit(report, text)
			}
			if err == nil && len(files) == 0 {
				return a.emit(report, "The index is up to date.\n")
			}
			text := "A rebuild would write " + strings.Join(files, ", ") + ".\n"
			if err != nil {
				if apperr.Classify(err).Code != apperr.ExitCheckFailed {
					return err
				}
				text, report["files"], report["problem"] = practice.Visible(err.Error())+"\n", []string{}, err.Error()
			}
			if err := a.emit(report, text); err != nil {
				return err
			}
			return apperr.CheckFailed("%w", errReported)
		}),
	}
	cmd.Flags().BoolVar(&check, "check", false, "write nothing, and exit 4 when a rebuild would change something or fail")
	return cmd
}

// sameDir says whether two paths name one directory.
func sameDir(a, b string) bool {
	x, err1 := filepath.Abs(a)
	y, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && x == y
}
