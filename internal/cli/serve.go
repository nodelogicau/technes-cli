package cli

import (
	"context"
	"io"
	"os/signal"
	"syscall"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/mcp"
)

func (a *app) serveCmd() *cobra.Command {
	var useMCP, trial bool
	cmd := &cobra.Command{
		Use:   "serve --mcp [--trial]",
		Short: "Serve the standing skills to an MCP client, and report withdrawn reasons",
		Long: `With --mcp, serves the workspace to an MCP client over standard input and
output, and writes nothing to it. --mcp is required, as it is for serve in
particulars, intentions and episodes.

The newest standing version of each skill is served through the MCP Skills
extension, at skill://standing/<name>/SKILL.md, byte for byte as it was approved.
The server's instructions open with any skill that rests on a withdrawn claim. The
staleness and show tools give the JSON of technes stale and technes show --history,
worked out when they are called. No tool approves a skill: that is technes decide.`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			if !useMCP {
				return apperr.Usage("serve needs --mcp")
			}
			if err := a.noJSON("serve"); err != nil {
				return err
			}
			root, err := a.findWorkspace()
			if err != nil {
				return err
			}
			s, err := mcp.New(mcp.Options{Root: root, Claims: a.claimsDir(), Trial: trial, Version: version, Now: a.Now})
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			err = s.Run(ctx, &sdk.IOTransport{Reader: io.NopCloser(a.Stdin), Writer: nopWriteCloser{a.Stdout}})
			if ctx.Err() != nil {
				return nil
			}
			return err
		}),
	}
	cmd.Flags().BoolVar(&useMCP, "mcp", false, "serve over the Model Context Protocol, on standard input and output")
	cmd.Flags().BoolVar(&trial, "trial", false, "also serve the versions on trial, at their own paths")
	a.claimsFlag(cmd)
	return cmd
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
