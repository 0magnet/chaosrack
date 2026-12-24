//go:build !js

package server

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackmcp"
)

// rackMCP is --mcp, where the rack's MCP server listens over HTTP, and
// rackRecordings --recordings, where its takes and exports are written
// (pkg/rackmcp, docs/mcp.md).
var (
	rackMCP        string
	rackRecordings string
)

// savesStart points r's takes and exports at --recordings.
func savesStart(r *rackhost.Rack) error {
	if rackRecordings == "" {
		return nil
	}
	dir, err := filepath.Abs(rackRecordings)
	if err != nil {
		return fmt.Errorf("--recordings: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a directory for the user's takes
		return fmt.Errorf("--recordings: %w", err)
	}
	r.SaveDirSet(dir)
	return nil
}

// mcpStart serves r over MCP's streamable HTTP while ctx lasts, when --mcp
// asks, and says where on stderr.
func mcpStart(ctx context.Context, r *rackhost.Rack) error {
	if rackMCP == "" {
		return nil
	}
	rackmcp.OfflineNew = offlineNew
	return mcpServe(ctx, r)
}

// pageMCPStart serves, when serve's --mcp asks, the page newest linked to
// hub over MCP's streamable HTTP while ctx lasts: a tab of this server's,
// or of the --pair-page site paired with it.
func pageMCPStart(ctx context.Context, hub *racklink.Hub) error {
	if rackMCP == "" {
		return nil
	}
	if hub == nil {
		return errors.New("--mcp plays a page over the rack link, which --rack-link=false turns off")
	}
	a, b := net.Pipe()
	go hub.ServeTerminal(racklink.LineConn(a))
	cl := racklink.NewClient(racklink.LineConn(b), "in-process")
	context.AfterFunc(ctx, func() { _ = cl.Close() }) //nolint:errcheck // on the way out
	return mcpServe(ctx, rackmcp.PageRack{Link: cl})
}

// mcpServe serves r at --mcp while ctx lasts, and says where on stderr.
func mcpServe(ctx context.Context, r rackmcp.Rack) error {
	if err := scenesStart(); err != nil {
		return err
	}
	rackmcp.Version = buildstamp.Version()
	s := rackmcp.ServerNew(r)
	ready, failed := make(chan net.Addr, 1), make(chan error, 1)
	go func() {
		failed <- rackmcp.HTTPServe(ctx, rackMCP, s, func(a net.Addr) { ready <- a })
	}()
	select {
	case a := <-ready:
		fmt.Fprintf(os.Stderr, "chaosrack: MCP at http://%s/mcp\n", a) //nolint:errcheck // stderr
		return nil
	case err := <-failed:
		return fmt.Errorf("--mcp: %w", err)
	}
}

// MCPCommand is chaosrack mcp: the rack as an MCP server on standard input
// and output, for an AI agent to play.
func MCPCommand() *cobra.Command {
	var attach, page, call, callArgs, callOut string
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "an MCP server on standard input and output, for an AI agent to play the rack",
		Long: `mcp serves the Model Context Protocol on standard input and output, so an
AI agent can play the rack: list and set its controls, choose a model, load
a permalink, take a screenshot, read the sound and camera measures, and
record. It runs a rack of its own, with no window, unless --attach names a
rack already running with --mcp, or --page a chaosrack serve whose page (or
paired tab) is to be played. docs/mcp.md has the tools.

  claude mcp add chaosrack -- chaosrack mcp
  chaosrack gio start --mcp 7400 & claude mcp add chaosrack -- chaosrack mcp --attach 7400
  chaosrack serve --audio --pair & claude mcp add chaosrack -- chaosrack mcp --page

With --call it calls one tool, writes the answer's pictures to files and its
text to standard output, and ends. A rack of its own is then silent:

  chaosrack mcp --call slow_motion --args '{"model":"takens","notes":[{"note":60}]}' --out /tmp/look`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			serve := func(ctx context.Context, t mcp.Transport) error {
				if page != "" {
					return pageMCPServe(ctx, page, t)
				}
				return mcpRackServe(ctx, attach, t, call != "")
			}
			if call != "" {
				return rackmcp.CallOnce(cmd.Context(), serve, call, callArgs, callOut, cmd.InOrStdin(), cmd.OutOrStdout())
			}
			return serve(cmd.Context(), &mcp.StdioTransport{})
		},
	}
	cmd.Flags().StringVar(&attach, "attach", "", "pass the tools on to a rack running with --mcp, at this port, host:port or URL, rather than run one")
	cmd.Flags().StringVar(&page, "page", "", "play the newest page linked to the chaosrack serve at --page=PORT, host:port or URL (--page alone: 127.0.0.1:8080), rather than run a rack")
	cmd.Flags().Lookup("page").NoOptDefVal = "127.0.0.1:8080"
	cmd.Flags().StringVar(&call, "call", "", "call this one tool, print its answer and end, for a shell with no MCP client")
	cmd.Flags().StringVar(&callArgs, "args", "", "the tool's input for --call: a JSON object, @FILE, or - for standard input")
	cmd.Flags().StringVar(&callOut, "out", ".", "where --call writes the answer's pictures and sounds")
	rackFlags(cmd.Flags())
	return cmd
}

// pageMCPServe plays the newest page linked to the chaosrack serve at addr,
// over the rack link, for the agent on t. A link
// that drops, as when the server restarts, is made again.
func pageMCPServe(ctx context.Context, addr string, t mcp.Transport) error {
	rackmcp.Version = buildstamp.Version()
	if _, err := strconv.Atoi(addr); err == nil {
		addr = "127.0.0.1:" + addr
	}
	cl, err := racklink.DialKeeping(ctx, addr, racklink.ViaAuto)
	if err != nil {
		return fmt.Errorf("--page: %w", err)
	}
	defer cl.Close() //nolint:errcheck // on the way out
	if err := scenesStart(); err != nil {
		return err
	}
	return rackmcp.ServerNew(rackmcp.PageRack{Link: cl}).Run(ctx, t)
}

// mcpSceneEvery is how often the rack mcp runs draws its scene, which keeps
// the model moving, the Mod matrix routing and a take recording with no
// window to draw it.
const mcpSceneEvery = time.Second / 15

// mcpRackServe serves on t a rack of its own, or the one at attach. silent
// keeps its sound off this machine's speakers.
func mcpRackServe(ctx context.Context, attach string, t mcp.Transport, silent bool) error {
	rackmcp.Version = buildstamp.Version()
	if attach != "" {
		return rackmcp.Proxy(ctx, rackmcp.AttachURL(attach), t)
	}
	rackmcp.OfflineNew = offlineNew
	if rackVideoOut == "-" {
		return errors.New("--video-out - would write into the MCP messages on standard output: name a file, a device or pipewire")
	}
	servePprof()
	r, err := rackhost.New()
	if err != nil {
		return err
	}
	r.SetAudioSource(audioSource)
	// The page draws its model on black, as the window does (TabRack).
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	if err := shaderStart(r); err != nil {
		return err
	}
	videoStop, err := videoOutStart(r)
	if err != nil {
		return err
	}
	defer videoStop()
	for _, start := range []func(*rackhost.Rack) error{cameraStart, controlsStart} {
		if err := start(r); err != nil {
			return err
		}
	}
	defer r.CameraClose()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if err := remoteControlStart(ctx, r); err != nil {
		return err
	}
	var sp hostSpeaker = speakerNone{}
	if !silent {
		sp = hostaudio.New(r.Fill, r.SampleRate())
	}
	defer sp.Close()
	// Paced when there is no speaker to play on, so an agent can still hear
	// the rack (perform_observe, listen) on a machine with no sound.
	r.SetSpeaker(&speakerPaced{host: sp, fill: r.Fill, rate: r.SampleRate()})
	go func() {
		t := time.NewTicker(mcpSceneEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_, _ = r.Scene(640, 360, 1) //nolint:errcheck // a model only a browser draws draws nothing here
			}
		}
	}()
	if err := scenesStart(); err != nil {
		return err
	}
	return rackmcp.ServerNew(r).Run(ctx, t)
}

// remoteControlStart puts r's takes where --recordings says and serves it
// over OSC and MCP as --osc and --mcp ask, while ctx lasts.
func remoteControlStart(ctx context.Context, r *rackhost.Rack) error {
	if err := savesStart(r); err != nil {
		return err
	}
	if err := oscStart(ctx, r); err != nil {
		return err
	}
	return mcpStart(ctx, r)
}

// offlineNew is a rack to render a passage on, for render_passage and
// compare_passages.
func offlineNew(fps int) (rackmcp.OfflineRack, error) {
	o, err := rackhost.NewOffline(fps)
	if err != nil {
		return nil, err
	}
	return o, nil
}

// hostSpeaker is this machine's speaker, or none.
type hostSpeaker interface {
	rackhost.Speaker
	Close()
}

// speakerNone is no speaker: the rack's sound is made and not heard.
type speakerNone struct{}

func (speakerNone) Play() error { return errors.New("no speaker") }
func (speakerNone) Pause()      {}
func (speakerNone) Close()      {}
