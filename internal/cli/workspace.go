package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// workspaceReport is what technes workspace says.
type workspaceReport struct {
	store.Found
	Format string       `json:"format"`
	Person string       `json:"person"`
	Claims claims.Where `json:"claims"`
}

func (a *app) workspaceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace",
		Short: "Say which workspace a verb would use, how it was found, and where its claims are",
		Long: `Says which workspace a verb run here would use: the one named by --workspace,
then by TECHNES_WORKSPACE, then the nearest at or above this directory. In each
directory a workspace's technes.yaml comes before a .technes pointer.

It also says where the claims that skills rest on would be looked up: given by
--claims or TECHNES_CLAIMS, as a directory or the URL of a particulars server,
or found by particulars from the workspace, not from this directory. A URL isn't
contacted, and only whether TECHNES_CLAIMS_TOKEN is set is said, never the
token. Not finding claims isn't an error.`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			found, err := store.Locate(a.workspace, a.Getenv(store.EnvWorkspace), ".")
			if err != nil {
				return err
			}
			if err := store.CheckFormat(found.Root); err != nil {
				return err
			}
			person, err := store.Person(found.Root)
			if err != nil {
				return err
			}
			where, err := claims.Locate(found.Root, a.claims, a.Getenv(claims.EnvClaims), a.Getenv(claims.EnvToken))
			if err != nil {
				return err
			}
			r := workspaceReport{Found: *found, Format: validate.Profile, Person: person, Claims: where}
			var b strings.Builder
			fmt.Fprintf(&b, "Workspace: %s\n", r.Root)
			switch r.By {
			case store.ByFlag:
				b.WriteString("Found by:  --workspace\n")
			case store.ByEnv:
				fmt.Fprintf(&b, "Found by:  %s\n", store.EnvWorkspace)
			case store.ByMarker:
				b.WriteString("Found by:  searching up from here\n")
			case store.ByPointer:
				fmt.Fprintf(&b, "Found by:  the pointer %s\n", r.Pointer)
			}
			fmt.Fprintf(&b, "Person:    %s\n", r.Person)
			switch {
			case r.Claims.URL != "":
				token := "no token"
				if *r.Claims.Token {
					token = "a token from " + claims.EnvToken
				}
				fmt.Fprintf(&b, "Claims:    %s (given by %s, %s)\n", r.Claims.URL, r.Claims.GivenBy, token)
			case r.Claims.Root != "":
				fmt.Fprintf(&b, "Claims:    %s (given by %s)\n", r.Claims.Root, r.Claims.GivenBy)
			default:
				fmt.Fprintf(&b, "Claims:    none: %s\n", r.Claims.Note)
			}
			return a.emit(r, b.String())
		}),
	}
	a.claimsFlag(cmd)
	cmd.AddCommand(a.pointerCmd())
	return cmd
}

func (a *app) pointerCmd() *cobra.Command {
	var at string
	var force bool
	cmd := &cobra.Command{
		Use:   "pointer [dir] [--at <dir>] [--force]",
		Short: "Write a .technes pointer, so a directory and those below it find a workspace",
		Long: `Writes a .technes pointer in --at (default: this directory) naming the workspace
at dir, or, with no dir, the one a verb would use now. The path is relative when
the workspace is at or below the pointer's directory, so the pointer can be
committed. Otherwise it is absolute, and works only on this machine.

A pointer isn't written beside a technes.yaml or anywhere inside a workspace,
where it could change a skill version's digest. One that names another workspace
is replaced only with --force.`,
		Args: cobra.MaximumNArgs(1),
		RunE: run(func(args []string) error {
			var root string
			if len(args) == 1 {
				root = args[0]
			} else {
				found, err := a.findWorkspace()
				if err != nil {
					return err
				}
				root = found
			}
			p, err := store.WritePointer(at, root, force)
			if err != nil {
				return err
			}
			return a.emit(p, pointerText(p))
		}),
	}
	cmd.Flags().StringVar(&at, "at", ".", "the directory to write the pointer in")
	cmd.Flags().BoolVar(&force, "force", false, "replace a pointer that names another workspace")
	return cmd
}

func pointerText(p *store.Pointer) string {
	if p.Unchanged {
		return fmt.Sprintf("%s already names %s.\n", p.Pointer, p.Root)
	}
	text := fmt.Sprintf("Wrote %s, naming %s.\n", p.Pointer, p.Target)
	if !p.Relative {
		text += "The path is absolute, so the pointer works only on this machine: keep it out of git.\n"
	}
	return text
}
