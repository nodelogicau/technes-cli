// Command technes checks skills and workspaces against the technes profile.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/nodelogicau/technes/cli/internal/validate"
)

const usage = "usage: technes validate [path] [--json]"

// Exit codes.
const (
	exitValid  = 0
	exitBreach = 1
	exitNotRun = 2
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage)
		return exitValid
	}
	if len(args) == 0 || args[0] != "validate" {
		fmt.Fprintln(stderr, usage)
		return exitNotRun
	}
	asJSON := false
	var paths []string
	for _, a := range args[1:] {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "technes: unknown option %s\n%s\n", a, usage)
			return exitNotRun
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) > 1 {
		fmt.Fprintln(stderr, usage)
		return exitNotRun
	}
	path := "."
	if len(paths) == 1 {
		path = paths[0]
	}

	report, err := validate.Path(path, time.Now())
	if err == nil {
		if asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			err = enc.Encode(report)
		} else {
			err = writeText(stdout, report)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "technes: could not validate %s: %v\n", path, err)
		return exitNotRun
	}
	if !report.Valid {
		return exitBreach
	}
	return exitValid
}

func writeText(w io.Writer, r *validate.Report) error {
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
	_, err := io.WriteString(w, b.String())
	return err
}
