// Origin: nodelogicau/episodes-cli internal/cli/root.go @ 93ae1917f4db
// (Execute, run, printError and emit; the verbs are technes')

// Package cli is the command line: the verbs, their JSON and their exit codes.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// version is set by the Makefile with -ldflags.
var version = "dev"

func init() { claims.Agent = "technes/" + version }

// Env is what the tool runs in. Tests give their own.
type Env struct {
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	Now            func() time.Time
	// Terminal says whether a person can be asked: whether standard input and
	// standard output are both a terminal.
	Terminal func() bool
}

// System is the process's own environment.
func System() Env {
	return Env{
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv, Now: time.Now,
		Terminal: func() bool { return isTerminal(os.Stdin) && isTerminal(os.Stdout) },
	}
}

type app struct {
	Env
	json      bool
	workspace string
	claims    string
}

// errReported is the cause of a failed check whose report says what failed.
var errReported = errors.New("the check failed; the report is on standard output")

// Execute runs the tool and gives its exit code.
func Execute(args []string, env Env) int {
	a := &app{Env: env}
	root := a.root()
	root.SetArgs(args)
	root.SetIn(env.Stdin)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)
	err := root.Execute()
	if err == nil {
		return apperr.ExitOK
	}
	// Cobra's own errors, such as an unknown verb, are the caller's. Every other
	// has been given a type by run. Cobra may have stopped before --json.
	var e *apperr.Error
	if !errors.As(err, &e) {
		e = &apperr.Error{Code: apperr.ExitUsage, ErrCode: "usage", Err: err}
	}
	if end := slices.Index(args, "--"); end >= 0 {
		args = args[:end]
	}
	if a.json || slices.Contains(args, "--json") {
		a.encode(env.Stderr, map[string]any{"error": map[string]string{"code": e.ErrCode, "message": e.Error()}}, "")
	} else if !errors.Is(err, errReported) {
		fmt.Fprintf(env.Stderr, "error: %s\n", practice.Visible(strings.TrimSpace(e.Error())))
	}
	return e.Code
}

func run(f func(args []string) error) func(*cobra.Command, []string) error {
	return func(_ *cobra.Command, args []string) error {
		if err := f(args); err != nil {
			return apperr.Classify(err)
		}
		return nil
	}
}

func (a *app) encode(w io.Writer, v any, indent string) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	_ = enc.Encode(v)
}

// emit writes a result: one JSON object, or its text.
func (a *app) emit(v any, text string) error {
	if a.json {
		a.encode(a.Stdout, v, "  ")
		return nil
	}
	_, err := io.WriteString(a.Stdout, text)
	return err
}

// findWorkspace finds the workspace, and refuses one of another version.
func (a *app) findWorkspace() (string, error) {
	root, err := store.Find(a.workspace, a.Getenv(store.EnvWorkspace), ".")
	if err != nil {
		return "", err
	}
	return root, store.CheckFormat(root)
}

// reader opens the workspace for a verb that reads.
func (a *app) reader() (*practice.Reader, error) {
	root, err := a.findWorkspace()
	if err != nil {
		return nil, err
	}
	return practice.Open(root, a.claimsDir(), a.Getenv(claims.EnvToken), a.Now())
}

func (a *app) claimsDir() string {
	if a.claims != "" {
		return a.claims
	}
	return a.Getenv(claims.EnvClaims)
}

// noJSON refuses --json for a verb that isn't run by a program.
func (a *app) noJSON(verb string) error {
	if a.json {
		return apperr.Usage("%s has no --json", verb)
	}
	return nil
}

func (a *app) claimsFlag(cmd *cobra.Command) {
	cmd.Flags().StringVar(&a.claims, "claims", "", "the particulars workspace that holds the claims, or the URL of a particulars server with its REST views, sent the token in $"+claims.EnvToken+" (default: $"+claims.EnvClaims+", else the workspace particulars finds from the technes workspace)")
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:   "technes",
		Short: "Keep skills with their reasons, and say who decided that they are how things are done",
		Long: `technes keeps Agent Skills in a workspace that follows technes/0.1. Each version
of a skill names the claims it rests on. A harness drafts and tries versions;
only the person makes one standing practice, with technes decide.

Every verb but decide and serve takes --json, and no verb runs git. Exit codes:

  0  success, also when stale finds something
  1  runtime error, or validate can give no verdict
  2  usage error or a refused write
  3  the skill or version isn't there
  4  validate or index --check failed
  5  no workspace`,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.PersistentFlags().BoolVar(&a.json, "json", false, "write one JSON object to standard output, and errors as JSON to standard error")
	root.PersistentFlags().StringVar(&a.workspace, "workspace", "", "the technes workspace, or a directory with a .technes pointer to it (default: $"+store.EnvWorkspace+", else the nearest workspace or pointer at or above the current directory)")
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(
		a.initCmd(), a.draftCmd(), a.standingCmd("trial"), a.standingCmd("retire"), a.decideCmd(),
		a.listCmd(), a.showCmd(), a.staleCmd(), a.indexCmd(), a.validateCmd(), a.serveCmd(), a.workspaceCmd(), a.skillCmd(),
		&cobra.Command{
			Use: "version", Short: "Print the tool's version and the profile it implements", Args: cobra.NoArgs,
			RunE: run(func([]string) error {
				return a.emit(map[string]string{"version": version, "format": validate.Profile}, fmt.Sprintf("technes %s (%s)\n", version, validate.Profile))
			}),
		},
	)
	return root
}
