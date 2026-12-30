package rackmcp

import (
	"context"
	"errors"
	"math"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// Reactor is a rack whose watcher can react to what an agent plays, through a reaction
// strip: a page, or a rack in a window.
type Reactor interface {
	ReactionsRead(since float64) (racklink.Reactions, error)
}

// AgentNoter is a rack that shows its reaction strip once it hears an agent plays it. A
// page hears it from the link itself.
type AgentNoter interface {
	AgentCalled()
}

func reactionTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "reactions_read", Description: "What the person watching thought: each press of the rack's reaction strip " +
		"(up for 👍, down for 👎, more for \"more of this\", note for a note alone), with its note, its time on the rack's audio clock (at; -1 before a page had sound) " +
		"and the wall clock in ms (wall), and the audio clock now. since keeps those at or after that audio clock time; perform_observe's anchor and seconds give a window's. " +
		"The strip shows on a page or in the Gio window while an agent plays it, or always with ?reactions in the page's address or gio start's --reactions. A rack with no window has none."}, p.reactionsRead)
	noter, ok := p.r.(AgentNoter)
	if !ok {
		return
	}
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "tools/call" {
				noter.AgentCalled()
			}
			return next(ctx, method, req)
		}
	})
}

// ReactionsArgs is reactions_read's input.
type ReactionsArgs struct {
	Since *float64 `json:"since,omitempty" jsonschema:"the audio clock time to read from; every reaction kept unless given"`
}

func (p player) reactionsRead(_ context.Context, _ *mcp.CallToolRequest, a ReactionsArgs) (*mcp.CallToolResult, racklink.Reactions, error) {
	rr, ok := p.r.(Reactor)
	if !ok {
		return nil, racklink.Reactions{}, errors.New("reactions come from a reaction strip: play a page tab, with chaosrack serve --mcp or chaosrack mcp --page, or a window, with chaosrack gio start --mcp")
	}
	since := -math.MaxFloat64
	if a.Since != nil {
		since = *a.Since
	}
	out, err := rr.ReactionsRead(since)
	if out.Reactions == nil {
		out.Reactions = []racklink.Reaction{}
	}
	return nil, out, err
}

// ReactionsRead are the page's reactions at or after since.
func (p PageRack) ReactionsRead(since float64) (racklink.Reactions, error) {
	return p.Link.Reactions(since)
}
