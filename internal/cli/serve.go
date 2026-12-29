package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/nodelogicau/technes-cli/internal/api"
	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/mcp"
)

// blankClaims is what Claude Desktop gives as --claims when the bundle's claims
// setting is left blank: the placeholder in bundle/manifest.json.tmpl, unfilled.
const blankClaims = "${user_config.claims}"

func (a *app) serveCmd() *cobra.Command {
	var useMCP, useAPI, trial, readOnly, noAsk, askRemote bool
	var httpAddr, tokenFile, harness string
	cmd := &cobra.Command{
		Use:   "serve [--mcp [--read-only] [--no-ask] [--harness H]] [--api] [--trial] [--http ADDR [--http-token-file F] [--ask-over-http]]",
		Short: "Serve the standing skills to an MCP client, report withdrawn reasons, and let a harness draft",
		Long: `With --mcp, serves the workspace to an MCP client, over standard input and
output, or over Streamable HTTP with --http. --mcp or --api is required, as it is
for serve in particulars, intentions and episodes.

The newest standing version of each skill is served through the MCP Skills
extension, at skill://standing/<name>/SKILL.md, byte for byte as it was approved.
The server's instructions open with any skill that rests on a withdrawn claim,
worked out when each session starts. The staleness and show tools give the JSON
of technes stale and technes show --history, worked out when they are called.
For a client that doesn't declare the extension, the instructions and the skill
tool's description list the skills, the stale ones first and marked, in at most
2,000 characters each. The skill tool gives a served skill's files, and finds
skills by the words in a query; resources/list has each served SKILL.md.

The draft, trial and retire tools do what the verbs of those names do, for a
harness that has no shell. --read-only leaves them out. The author of what they
write is the workspace's person, and the harness is --harness, else
$TECHNES_HARNESS, else the name that the client gives; with none they refuse.
--harness is for a server with one client: on a shared one it makes every client
the same harness. The skill tool also loads a version on trial, by its full name.
No tool that the model can call approves a skill: that is technes decide.

decide_ask shows the person a view in the conversation, in a client on standard
input and output that declares MCP Apps, and their click there is the same act as
an answer to technes decide. The model isn't offered the tools that the view
calls. Elsewhere decide_ask refuses, and names technes decide. --no-ask turns
asking off for every client, and --read-only leaves these tools out.

--ask-over-http lets decide_ask show that view over HTTP too. It relies on each
client to keep the view's tools from its model: one that declares MCP Apps and
doesn't would let the model decide. It needs a token, on loopback too, and whoever
holds the token can decide as the workspace's person, so use it only for a server
that one person uses.

HTTP: --http ADDR (host:port; ":8080" means every interface) serves MCP at /mcp.
Each request must carry "Authorization: Bearer <token>", the token read from
--http-token-file (trimmed) or else $` + EnvHTTPToken + `; never from a flag value.
With no token, the server listens only on loopback (127.0.0.1, ::1 or localhost)
and refuses any other address. GET /healthz answers {"status":"ok","version":...}
without the token; every other path is 404. On SIGTERM or SIGINT the server stops
accepting connections, lets calls in flight finish for up to 30s, and exits 0.
TLS is left to a proxy in front.

REST: --api (which needs --http) also serves read-only views under /api/v1/ on
the same listener, behind the same token, each the JSON of a verb: skills (list),
skills/<name> and skills/<name>/v<n> (show --history), stale, validate and status
(workspace). all=true is --all for skills and stale. GET /api/v1/openapi.json
describes them. Without a token, /api/ answers only requests addressed to
loopback. A technes-cli extension, not part of technes/0.1.

  TECHNES_HTTP_TOKEN=... technes serve --mcp --api --http :8080 --workspace /data`,
		Args: cobra.NoArgs,
		RunE: run(func([]string) error {
			if a.claims == blankClaims {
				a.claims = ""
			}
			if !useMCP && !useAPI {
				return apperr.Usage("serve needs --mcp or --api")
			}
			if useAPI && httpAddr == "" {
				return apperr.Usage("--api needs --http")
			}
			if readOnly && !useMCP {
				return apperr.Usage("--read-only needs --mcp")
			}
			if noAsk && !useMCP {
				return apperr.Usage("--no-ask needs --mcp")
			}
			if askRemote {
				switch {
				case !useMCP:
					return apperr.Usage("--ask-over-http needs --mcp")
				case httpAddr == "":
					return apperr.Usage("--ask-over-http needs --http")
				case noAsk:
					return apperr.Usage("--ask-over-http and --no-ask can't be given together")
				case readOnly:
					return apperr.Usage("--ask-over-http and --read-only can't be given together")
				}
			}
			if tokenFile != "" && httpAddr == "" {
				return apperr.Usage("--http-token-file needs --http")
			}
			if err := a.noJSON("serve"); err != nil {
				return err
			}
			var token string
			if httpAddr != "" {
				var err error
				if token, err = a.httpToken(tokenFile); err != nil {
					return err
				}
				if err := checkHTTPAddr(httpAddr, token); err != nil {
					return err
				}
				if askRemote && token == "" {
					return apperr.Usage("--ask-over-http needs a token, on loopback too, because whoever can call the server could decide as the person; set $%s or --http-token-file", EnvHTTPToken)
				}
			}
			root, err := a.findWorkspace()
			if err != nil {
				return err
			}
			if _, _, err := claims.Parse(a.claimsDir()); err != nil {
				return err
			}
			if harness = strings.TrimSpace(harness); harness == "" {
				harness = strings.TrimSpace(a.Getenv(envHarness))
			}
			opts := mcp.Options{Root: root, Claims: a.claimsDir(), Token: a.Getenv(claims.EnvToken), Trial: trial, Version: version, Now: a.Now, ReadOnly: readOnly, Harness: harness, NoAsk: noAsk, AskRemote: askRemote}
			ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			if httpAddr == "" {
				s, err := mcp.New(opts)
				if err != nil {
					return err
				}
				err = s.Run(ctx, &sdk.IOTransport{Reader: io.NopCloser(a.Stdin), Writer: nopWriteCloser{a.Stdout}})
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
			return a.serveHTTP(ctx, opts, httpAddr, token, useMCP, useAPI)
		}),
	}
	cmd.Flags().BoolVar(&useMCP, "mcp", false, "serve over the Model Context Protocol: on standard input and output, or over HTTP with --http")
	cmd.Flags().BoolVar(&useAPI, "api", false, "serve the read-only REST views under /api/v1/ (needs --http)")
	cmd.Flags().BoolVar(&trial, "trial", false, "also serve the versions on trial, at their own paths")
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "leave out the tools that write, draft, trial and retire, and decide_ask (needs --mcp)")
	cmd.Flags().BoolVar(&noAsk, "no-ask", false, "never ask the person to decide through the client: decide_ask refuses, and names technes decide (needs --mcp)")
	cmd.Flags().BoolVar(&askRemote, "ask-over-http", false, "let decide_ask ask the person through the client over HTTP: whoever holds the token can then decide as them (needs --mcp, --http and a token)")
	cmd.Flags().StringVar(&harness, "harness", "", "the harness that the tools' acts are by, for a server with one client (default: $"+envHarness+", else the name the client gives)")
	cmd.Flags().StringVar(&httpAddr, "http", "", "serve over HTTP at host:port instead of standard input and output")
	cmd.Flags().StringVar(&tokenFile, "http-token-file", "", "a file holding the bearer token for --http (default: $"+EnvHTTPToken+")")
	a.claimsFlag(cmd)
	return cmd
}

// serveHTTP serves MCP, the REST views or both on one listener until ctx ends.
func (a *app) serveHTTP(ctx context.Context, opts mcp.Options, addr, token string, useMCP, useAPI bool) error {
	opts.Remote = true
	// Each session has a server of its own, and an answer may come in another
	// session than the one that asked.
	opts.StateKey = mcp.NewStateKey()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	var errMu sync.Mutex
	report := func(err error) {
		errMu.Lock()
		defer errMu.Unlock()
		fmt.Fprintf(a.Stderr, "technes serve: a session couldn't start: %v\n", err)
	}
	var ss *sessions
	var apiH http.Handler
	var paths []string
	if useMCP {
		ss = &sessions{report: report, make: func() (*sdk.Server, error) {
			s, err := mcp.New(opts)
			if err != nil {
				return nil, err
			}
			return s.SDK(), nil
		}}
		paths = append(paths, ln.Addr().String()+"/mcp")
	}
	if useAPI {
		apiH = api.Handler((&apiHandler{a: a, opts: opts}).run, token, version)
		paths = append(paths, ln.Addr().String()+"/api/v1/")
	}
	need := "a token is required"
	if token == "" {
		need = "no token (loopback only)"
	}
	fmt.Fprintf(a.Stderr, "technes %s serving %s over HTTP at %s; %s\n", version, opts.Root, strings.Join(paths, " and "), need)
	return serveHTTP(ctx, ln, ss, httpMux(ss, token, apiH))
}

// apiHandler runs the reading verbs in-process on the served workspace, with
// the claims the server was given.
type apiHandler struct {
	a    *app
	opts mcp.Options
}

func (h *apiHandler) run(flags, positional []string) (stdout, stderr []byte, exit int) {
	args := append(append([]string{}, flags...), "--json", "--workspace", h.opts.Root)
	if len(positional) > 0 {
		args = append(append(args, "--"), positional...)
	}
	getenv := h.a.Getenv
	var out, errs bytes.Buffer
	exit = Execute(args, Env{
		Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errs, Now: h.a.Now,
		Getenv: func(k string) string {
			switch k {
			case claims.EnvClaims:
				return h.opts.Claims
			case claims.EnvToken:
				return h.opts.Token
			}
			return getenv(k)
		},
		Terminal: func() bool { return false },
	})
	return out.Bytes(), errs.Bytes(), exit
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
