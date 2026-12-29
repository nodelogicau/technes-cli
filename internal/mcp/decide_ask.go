// Origin: nodelogicau/intentions-cli internal/mcp/tools_terminus_ask.go
// @ 01eb432a2fee (the capability check, the tools' metadata and leaving the
// app-only tools out of tools/list; what is asked and written is technes')

package mcp

import (
	"context"
	_ "embed"
	"fmt"
	"slices"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/technes-cli/internal/apperr"
	"github.com/nodelogicau/technes-cli/internal/claims"
	"github.com/nodelogicau/technes-cli/internal/practice"
	"github.com/nodelogicau/technes-cli/internal/store"
	"github.com/nodelogicau/technes-cli/internal/validate"
)

// MCP Apps: a host that declares this extension shows a tool's ui:// resource
// as a view in the conversation, and keeps a tool whose visibility is ["app"]
// from the model.
const (
	uiExtension   = "io.modelcontextprotocol/ui"
	appMIME       = "text/html;profile=mcp-app"
	decideViewURI = "ui://technes/decide.html"
)

// The view calls the last two, and the model never sees them.
const (
	toolAsk       = "decide_ask"
	toolAskOpen   = "decide_ask_open"
	toolAskAnswer = "decide_ask_answer"
)

//go:embed decide.html
var decideHTML string

// decideView is the view as a resource. Only a session that can show it has it
// in resources/list, because it is of no use to attach.
var decideView = &sdk.Resource{
	URI: decideViewURI, Name: "decide", Title: "Decide about a skill", MIMEType: appMIME,
	Description: "The view in which the person decides about a version of a skill. decide_ask shows it.",
}

// capabilities gives what the client that sent a request declares, or nil.
func capabilities(req sdk.Request) *sdk.ClientCapabilities {
	if r, ok := req.(interface {
		ClientCapabilities() *sdk.ClientCapabilities
	}); ok {
		return r.ClientCapabilities()
	}
	return nil
}

// declaresAppUI says whether a client declares MCP Apps with HTML views.
func declaresAppUI(c *sdk.ClientCapabilities) bool {
	if c == nil {
		return false
	}
	ext, _ := c.Extensions[uiExtension].(map[string]any)
	switch types := ext["mimeTypes"].(type) {
	case []any:
		return slices.Contains(types, any(appMIME))
	case []string:
		return slices.Contains(types, appMIME)
	}
	return false
}

// canShowView says whether the person can be asked in this session. Only the
// host keeps the app-only tools from its model, so over HTTP, where a server may
// be shared, whoever runs it has to have chosen that with AskRemote.
func (s *Server) canShowView(req sdk.Request) bool {
	return !s.o.ReadOnly && !s.o.NoAsk && (!s.o.Remote || s.o.AskRemote) && declaresAppUI(capabilities(req))
}

// notByView refuses in a session that can't ask, and says what the person does
// instead.
func (s *Server) notByView(version string) error {
	command := "technes decide"
	if version != "" {
		command += " " + version
	}
	why := "this client can't show the view with which " + toolAsk + " asks the person"
	switch {
	case s.o.NoAsk:
		why = "this server doesn't ask the person through the client (--no-ask)"
	case s.o.Remote && !s.o.AskRemote:
		why = "this server, which is over HTTP, doesn't ask the person through the client"
	}
	return apperr.Refused("%s. They decide by running %s %s, so ask them to. Nothing was written", why, command, s.terminal())
}

type askInput struct {
	Version string `json:"version" jsonschema:"one version, as <name>/v<n>"`
}

type answerInput struct {
	State    string `json:"state" jsonschema:"the state that decide_ask_open gave"`
	Standing string `json:"standing" jsonschema:"the standing that the person chose"`
}

// asked is what the model is told. It holds no state.
type asked struct {
	Version string `json:"version"`
	Asked   string `json:"asked"`
}

// question is what the view shows.
type question struct {
	Version string            `json:"version"`
	Message *practice.Message `json:"message"`
	State   string            `json:"state"`
}

// answered is what the view says once the act is written.
type answered struct {
	practice.Written
	Version string `json:"version"`
	// Outcome is the sentence for the model.
	Outcome string `json:"outcome"`
}

// registerAsking adds the decision view and its tools.
func (s *Server) registerAsking() {
	s.srv.AddResource(decideView, func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{URI: decideViewURI, MIMEType: appMIME, Text: decideHTML}}}, nil
	})
	no := false
	reads := &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no}
	sdk.AddTool(s.srv, &sdk.Tool{
		Name: toolAsk, Annotations: reads,
		Meta:        sdk.Meta{"ui": map[string]any{"resourceUri": decideViewURI}, "ui/resourceUri": decideViewURI},
		Description: "Show the person a view in the conversation in which they decide about one version of a skill: make it standing practice, keep it, put it on trial or retire it. It writes nothing. Only their click in the view does, as their own act, and you can't give the answer for them. Call it only when the person asks to approve, keep or retire a skill, or to decide about one, and never because they sound sure. Then wait for their answer: you may be told it, and show gives it. Where the client can't show the view it refuses, and the person runs technes decide in a terminal.",
	}, func(_ context.Context, req *sdk.CallToolRequest, in askInput) (*sdk.CallToolResult, any, error) {
		return s.ask(req, in.Version, func(_ *practice.Reader, v *validate.Version, _ *practice.Message) (string, any) {
			// Only the client knows whether the view appeared.
			return fmt.Sprintf("The client was asked to show the person a view in which they decide about %s. Nothing is written yet. This doesn't say that the view appeared, so don't tell them that it's open: if they don't see it, they can run technes decide %s %s. Wait for their answer: you may be told it, and show gives it.", v.Short(), v.Short(), s.terminal()), asked{v.Short(), purposeView}
		})
	})
	app := func() sdk.Meta {
		return sdk.Meta{"ui": map[string]any{"resourceUri": decideViewURI, "visibility": []string{"app"}}}
	}
	sdk.AddTool(s.srv, &sdk.Tool{
		Name: toolAskOpen, Annotations: reads, Meta: app(),
		Description: "For the view of decide_ask only: what to show the person, and the state to answer with.",
	}, func(_ context.Context, req *sdk.CallToolRequest, in askInput) (*sdk.CallToolResult, any, error) {
		return s.ask(req, in.Version, func(r *practice.Reader, v *validate.Version, m *practice.Message) (string, any) {
			return "Asking the person.", question{v.Short(), m, s.signState(askState{r.Seen(v), messageDigest(m), purposeView})}
		})
	})
	sdk.AddTool(s.srv, &sdk.Tool{
		Name: toolAskAnswer, Annotations: &sdk.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no}, Meta: app(),
		Description: "For the view of decide_ask only: the person's answer.",
	}, func(_ context.Context, req *sdk.CallToolRequest, in answerInput) (*sdk.CallToolResult, any, error) {
		out, err := s.answerAsked(req, in)
		if err != nil {
			return refusal(hide(err, s.o.Root, "the workspace")), nil, nil
		}
		return said(out.Outcome), out, nil
	})
}

func said(text string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}
}

// ask finds a version and builds its message, so that a version which can't be
// decided about is refused before the view opens.
func (s *Server) ask(req *sdk.CallToolRequest, version string, tell func(*practice.Reader, *validate.Version, *practice.Message) (string, any)) (*sdk.CallToolResult, any, error) {
	r, v, m, err := s.message(req, version)
	if err != nil {
		return refusal(hide(err, s.o.Root, "the workspace")), nil, nil
	}
	text, out := tell(r, v, m)
	return said(text), out, nil
}

func (s *Server) message(req *sdk.CallToolRequest, version string) (*practice.Reader, *validate.Version, *practice.Message, error) {
	r, err := s.reader()
	if err != nil {
		return nil, nil, nil, err
	}
	v := r.Find(version)
	if !s.canShowView(req) {
		if v != nil {
			return nil, nil, nil, s.notByView(v.Short())
		}
		return nil, nil, nil, s.notByView("")
	}
	if v == nil {
		return nil, nil, nil, apperr.NotFound("there is no version %s; name one as <name>/v<n>", version)
	}
	m, err := r.Message(v)
	return r, v, m, err
}

// answerAsked writes the person's answer, if what they were shown is still so.
func (s *Server) answerAsked(req *sdk.CallToolRequest, in answerInput) (*answered, error) {
	if !s.canShowView(req) {
		return nil, s.notByView("")
	}
	st, ok := s.openState(in.State)
	if !ok || st.Purpose != purposeView {
		return nil, apperr.Refused("nothing was written: this doesn't answer a question that this server asked. Look again")
	}
	done, err := practice.Decide(s.o.Root, s.o.Now, st.Seen, in.Standing, func(w *validate.Workspace, v *validate.Version) error {
		// A claim can be withdrawn while the view is open, so the message is
		// built again, with the claims looked up again.
		l, err := claims.New(s.o.Root, s.o.Claims, s.o.Token)
		if err != nil {
			return err
		}
		m, err := (&practice.Reader{Workspace: w, Lookup: l}).Message(v)
		if err != nil {
			return err
		}
		if messageDigest(m) != st.Message {
			return apperr.Refused("nothing was written: what you were shown about %s has changed. Look again", v.Short())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &answered{practice.WrittenOf(done), done.Version.Short(), outcome(done)}, nil
}

// outcome says what the person did, for the model.
func outcome(w *store.Written) string {
	short := w.Version.Short()
	switch *w.Version.Standing {
	case "standing":
		return "The person made " + short + " standing."
	case "trial":
		return "The person put " + short + " on trial."
	case "retired":
		return "The person retired " + short + "."
	}
	return "The person set " + short + " back to a draft."
}
