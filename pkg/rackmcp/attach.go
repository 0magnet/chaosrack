package rackmcp

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// Proxy serves, on t, the tools and resources of the MCP server at address,
// passing each call on: chaosrack mcp --attach, for a rack that runs
// with --mcp. When that rack goes away it is looked for again, and calls
// answer meanwhile that it is not connected.
func Proxy(ctx context.Context, address string, t mcp.Transport) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	p := &proxy{url: address, offered: map[string]bool{}}
	cs, err := p.connect(ctx)
	if err != nil {
		return fmt.Errorf("reaching the rack's MCP server at %s: %w (is the rack running with --mcp?)", address, err)
	}
	p.server = mcp.NewServer(&mcp.Implementation{Name: "chaosrack", Title: "chaosrack", Version: Version}, &mcp.ServerOptions{Instructions: cs.InitializeResult().Instructions})
	if err := p.offer(ctx, cs); err != nil {
		_ = cs.Close() //nolint:errcheck // the listing's error is the one to report
		return err
	}
	p.sessionSet(cs)
	kept := make(chan struct{})
	go func() {
		defer close(kept)
		p.keep(ctx, cs)
	}()
	err = p.server.Run(ctx, t)
	stop()
	<-kept
	return err
}

// proxy is a Proxy that runs.
type proxy struct {
	url     string
	server  *mcp.Server
	offered map[string]bool // the tools and resources server has

	mu      sync.Mutex
	session *mcp.ClientSession // nil while the rack is away
}

func (p *proxy) sessionSet(cs *mcp.ClientSession) {
	p.mu.Lock()
	p.session = cs
	p.mu.Unlock()
}

func (p *proxy) sessionNow() *mcp.ClientSession {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.session
}

func (p *proxy) connect(ctx context.Context) (*mcp.ClientSession, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "chaosrack-mcp-attach", Version: Version}, nil)
	return client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: p.url}, nil)
}

// keep connects again each time the session ends, until ctx does.
func (p *proxy) keep(ctx context.Context, cs *mcp.ClientSession) {
	for {
		end := context.AfterFunc(ctx, func() { _ = cs.Close() }) //nolint:errcheck // on the way out
		_ = cs.Wait()                                            //nolint:errcheck // it ended, whatever the reason
		end()
		p.sessionSet(nil)
		next, err := racklink.DialAgain(ctx, func(ctx context.Context) (*mcp.ClientSession, error) {
			cs, err := p.connect(ctx)
			if err != nil {
				return nil, err
			}
			if err := p.offer(ctx, cs); err != nil {
				_ = cs.Close() //nolint:errcheck // tried again
				return nil, err
			}
			return cs, nil
		})
		if err != nil {
			return
		}
		cs = next
		p.sessionSet(cs)
	}
}

// offer gives the server the rack's tools and resources it does not have.
func (p *proxy) offer(ctx context.Context, cs *mcp.ClientSession) error {
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return err
		}
		if p.offered[tool.Name] {
			continue
		}
		p.offered[tool.Name] = true
		p.server.AddTool(tool, p.toolCall)
	}
	for res, err := range cs.Resources(ctx, nil) {
		if err != nil {
			return err
		}
		if p.offered[res.URI] {
			continue
		}
		p.offered[res.URI] = true
		p.server.AddResource(res, p.resourceRead)
	}
	return nil
}

func (p *proxy) toolCall(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cs := p.sessionNow()
	if cs == nil {
		return awayResult(), nil
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: req.Params.Name, Arguments: req.Params.Arguments})
	if p.lost(ctx, cs, err) {
		return awayResult(), nil
	}
	return res, err
}

func (p *proxy) resourceRead(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	cs := p.sessionNow()
	if cs == nil {
		return nil, errRackAway
	}
	res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: req.Params.URI})
	if p.lost(ctx, cs, err) {
		return nil, errRackAway
	}
	return res, err
}

var errRackAway = errors.New("the rack is not connected; chaosrack is trying again")

func awayResult() *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: errRackAway.Error()}}}
}

// lost reports whether err is the rack having gone rather than its answer,
// and ends cs then, which has keep connect again.
func (p *proxy) lost(ctx context.Context, cs *mcp.ClientSession, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}
	var unreached *url.Error // from the HTTP client, when a request got no answer
	if !errors.As(err, &unreached) && !errors.Is(err, mcp.ErrSessionMissing) && !errors.Is(err, mcp.ErrConnectionClosed) {
		return false
	}
	p.mu.Lock()
	if p.session == cs {
		p.session = nil
	}
	p.mu.Unlock()
	go cs.Close() //nolint:errcheck // it is gone
	return true
}
