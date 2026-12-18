// Package rackmcp is the rack as a Model Context Protocol server, so an AI
// agent can play it: list and turn its controls, choose a model, load a
// permalink, look at the scene, read what it hears and sees, and record
// (docs/mcp.md). It is built on the official Go SDK,
// github.com/modelcontextprotocol/go-sdk.
//
// No tool takes a path. The only files a tool writes are the Record
// module's takes, in the directory the rack was given (rackhost.SaveDirSet),
// audio_capture's WAV files (CapturesDir) and scene_write's scenes.
package rackmcp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackmodel"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Rack is the rack as the server plays it. *rackhost.Rack is one.
type Rack interface {
	Controls() ([]racktui.Control, error)
	Set(id, value string) error
	ModelControl() string
	Measures() map[string]float64
	Scene(w, h int, shape float64) (*rackpic.Image, error)
	LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error)
	RecordStart() error
	RecordStop(ctx context.Context) (string, error)
}

// Version is what the server calls its version.
var Version = "dev"

// The screenshot's default and largest sizes.
const (
	shotWidthDefault  = 960
	shotHeightDefault = 540
	shotWidthMax      = 3840
	shotHeightMax     = 2160
)

// ServerNew is an MCP server playing r.
func ServerNew(r Rack) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "chaosrack", Title: "chaosrack", Version: Version}, &mcp.ServerOptions{
		Instructions: "chaosrack is a rack of instruments for dynamical systems and sound. " +
			"controls_list says what can be turned; control_set turns it by its id. " +
			"model_set chooses what is drawn; scene_screenshot shows it. " +
			"notes_play, midi_play and drum_hit play music on the Keys and the Drums.",
	})
	p := player{r: r, heard: &noteHeard{}}
	mcp.AddTool(s, &mcp.Tool{Name: "models_list", Description: "List every model the rack can draw, with its label and group, and the one chosen now."}, p.modelsList)
	mcp.AddTool(s, &mcp.Tool{Name: "model_set", Description: "Choose the model the rack draws, by its name from models_list."}, p.modelSet)
	mcp.AddTool(s, &mcp.Tool{Name: "controls_list", Description: "List the rack's controls: id, label, module, kind (dial, switch, select, text), range, step, options and value now. filter keeps those whose id, label or module holds it, or the name of the model a parameter belongs to. Of the model bank, only the chosen model's parameters are listed unless all is true."}, p.controlsList)
	mcp.AddTool(s, &mcp.Tool{Name: "control_get", Description: "Read one control's value by its id."}, p.controlGet)
	mcp.AddTool(s, &mcp.Tool{Name: "control_set", Description: "Set one control by its id: a number within a dial's range, 1 or 0 for a switch, an option's text for a select. Says the value it took."}, p.controlSet)
	mcp.AddTool(s, &mcp.Tool{Name: "link_load", Description: "Set the rack as a chaosrack permalink says, such as https://chaosrack.magnetosphere.net/#lorenz&z=12. Like opening the link, every control the link does not carry goes back to its default, such as the Mixer's pins on the page; merge sets only the link's keys. Says which keys were taken, which were skipped and which controls were reset."}, p.linkLoad)
	mcp.AddTool(s, &mcp.Tool{Name: "scene_screenshot", Description: "A PNG of the scene as the rack draws it now, width by height pixels (960 by 540 unless given). Right after notes_play it waits, up to 2 s, until the first note sent is heard. A page that has not drawn for over half a second (a hidden tab or a background window, where the browser stops drawing) answers its last frame with a note saying so and how old it is."}, p.sceneScreenshot)
	mcp.AddTool(s, &mcp.Tool{Name: "measures_read", Description: "What the rack hears and sees now: the sound (sound/level, left, right, bass under 250 Hz, mid to 2 kHz, treble above, and band0 to band7, log-spaced from 30 Hz, each an RMS level 0 to 1 on the samples' scale, a sine of amplitude A reading A/√2; centroid, the spectrum's center over Nyquist, 0 to 1), the camera's brightness, motion and where it moved, " +
		"and its recent frames: frame/ms_mean and frame/ms_max in ms, and frame/dropped, the vsyncs they missed; on a page playing Model Out, modelout/lead_ms, how far its queue runs ahead of the audio clock."}, p.measuresRead)
	mcp.AddTool(s, &mcp.Tool{Name: "recording_start", Description: "Start a take of the scene, as the Record module's RECORD does. It runs until recording_stop, or 60 seconds."}, p.recordingStart)
	mcp.AddTool(s, &mcp.Tool{Name: "recording_stop", Description: "End the take. A native rack writes it as a GIF in its recordings directory, a page tab downloads it. Says where it went."}, p.recordingStop)
	musicTools(s, p)
	observeTools(s, p)
	latencyTools(s, p)
	smoothnessTools(s, p)
	renderTools(s, p)
	reactionTools(s, p)
	sceneTools(s, p)
	captionTools(s, p)
	chatTools(s)
	for _, name := range manual.Files() {
		s.AddResource(&mcp.Resource{
			URI:         "chaosrack://manual/" + name,
			Name:        "manual/" + name,
			Description: "The chaosrack manual's " + name + " page",
			MIMEType:    "text/markdown",
		}, manualPage)
	}
	return s
}

func manualPage(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	name := strings.TrimPrefix(req.Params.URI, "chaosrack://manual/")
	src, ok := manual.Sources()[name]
	if !ok {
		return nil, mcp.ResourceNotFoundError(req.Params.URI)
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "text/markdown", Text: src}}}, nil
}

// player carries out the tools on a rack.
type player struct {
	r     Rack
	heard *noteHeard
}

// None is a tool's input that takes nothing.
type None struct{}

// Model is one model: its name, as model_set takes it, its label and its
// group, as the model selector's knobs group them.
type Model struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
	Group string `json:"group"`
}

// ModelsList is models_list's answer.
type ModelsList struct {
	Models []Model `json:"models"`
	Chosen string  `json:"chosen"`
}

func (p player) modelsList(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, ModelsList, error) {
	id, err := p.modelControl()
	if err != nil {
		return nil, ModelsList{}, err
	}
	ctls, err := p.r.Controls()
	if err != nil {
		return nil, ModelsList{}, err
	}
	out := ModelsList{Chosen: rackmodel.Chosen(ctls, id)}
	for _, m := range rackmodel.List(ctls, id) {
		mo := Model{Name: m.Key, Group: m.Group}
		if m.Label != m.Key {
			mo.Label = m.Label
		}
		out.Models = append(out.Models, mo)
	}
	return nil, out, nil
}

// ModelChoice is model_set's input.
type ModelChoice struct {
	Model string `json:"model" jsonschema:"the model's name, from models_list"`
}

func (p player) modelSet(_ context.Context, _ *mcp.CallToolRequest, in ModelChoice) (*mcp.CallToolResult, ModelChoice, error) {
	id, err := p.modelControl()
	if err != nil {
		return nil, ModelChoice{}, err
	}
	ctls, err := p.r.Controls()
	if err != nil {
		return nil, ModelChoice{}, err
	}
	sets, err := rackmodel.Choice(ctls, id, in.Model)
	if err != nil {
		return nil, ModelChoice{}, err
	}
	for _, s := range sets {
		if err := p.r.Set(s.ID, s.Value); err != nil {
			return nil, ModelChoice{}, err
		}
	}
	if ctls, err = p.r.Controls(); err != nil {
		return nil, ModelChoice{}, err
	}
	return nil, ModelChoice{Model: rackmodel.Chosen(ctls, id)}, nil
}

// ControlFilter is controls_list's input.
type ControlFilter struct {
	Filter string `json:"filter,omitempty" jsonschema:"keep only the controls whose id, label or module holds this text"`
	All    bool   `json:"all,omitempty" jsonschema:"list every model's parameters, not only the chosen model's"`
}

// Control is one control as the tools describe it.
type Control struct {
	ID      string   `json:"id"`
	Label   string   `json:"label,omitempty"`
	Module  string   `json:"module,omitempty"`
	Kind    string   `json:"kind"`
	Min     float64  `json:"min,omitempty"`
	Max     float64  `json:"max,omitempty"`
	Step    float64  `json:"step,omitempty"`
	Options []string `json:"options,omitempty"`
	Value   string   `json:"value"`
}

// ControlsList is controls_list's answer.
type ControlsList struct {
	Controls []Control `json:"controls"`
}

func (p player) controlsList(_ context.Context, _ *mcp.CallToolRequest, in ControlFilter) (*mcp.CallToolResult, ControlsList, error) {
	ctls, err := p.r.Controls()
	if err != nil {
		return nil, ControlsList{}, err
	}
	var others map[string]bool
	if !in.All {
		others = p.otherModelsParams(ctls)
	}
	f := strings.ToLower(in.Filter)
	out := ControlsList{Controls: []Control{}}
	for _, c := range ctls {
		if others[c.ID] {
			continue
		}
		if f != "" && !strings.Contains(strings.ToLower(c.ID+"\x00"+c.Label+"\x00"+c.Module+"\x00"+paramOwners()[c.ID]), f) {
			continue
		}
		out.Controls = append(out.Controls, controlOf(c))
	}
	return nil, out, nil
}

// otherModelsParams are the ids of the parameters of every model but the
// chosen one, which a list of the rack's controls leaves out unless all are
// asked for: the model bank holds every model's knobs (rossler-dt,
// lorenz-dt and the rest) and only the chosen model's do anything. A knob
// two models share stays, and so do the knobs of the model drawn behind or
// as the skin. Nothing is left out when the rack cannot say
// which model is chosen.
func (p player) otherModelsParams(ctls []racktui.Control) map[string]bool {
	sel, err := p.modelControl()
	if err != nil {
		return nil
	}
	chosen := rackmodel.Chosen(ctls, sel)
	if chosen == "" {
		return nil
	}
	// The models drawn behind and as the skin are in use too: the Shader's
	// knobs set the shader BEHIND draws.
	shown := []string{chosen}
	for _, c := range ctls {
		if (c.ID == "bg-visual" || c.ID == "skin-visual") && c.Value != "" {
			shown = append(shown, c.Value)
		}
	}
	own := map[string]bool{}
	for _, m := range shown {
		for _, pr := range attractor.ModelParams(m) {
			own[pr.ID] = true
		}
	}
	out := map[string]bool{}
	for _, m := range rackmodel.List(ctls, sel) {
		for _, pr := range attractor.ModelParams(m.Key) {
			if !own[pr.ID] {
				out[pr.ID] = true
			}
		}
	}
	// And another model's knobs named for it that are not among its
	// parameters: rossler-intg, stlfile-builtin, turtle-grav.
	var prefixes []string
	for _, m := range rackmodel.List(ctls, sel) {
		if !slices.Contains(shown, m.Key) {
			prefixes = append(prefixes, m.Key+"-")
		}
	}
	for _, c := range ctls {
		if own[c.ID] {
			continue
		}
		for _, pre := range prefixes {
			if strings.HasPrefix(c.ID, pre) {
				out[c.ID] = true
				break
			}
		}
	}
	return out
}

func controlOf(c racktui.Control) Control {
	k := "dial"
	switch {
	case c.IsSelect:
		k = "select"
	case c.IsSwitch:
		k = "switch"
	case c.IsText:
		k = "text"
	}
	out := Control{ID: c.ID, Label: c.Label, Module: c.Module, Kind: k, Value: valueAtStep(c), Options: c.Options}
	if k == "dial" {
		out.Min, out.Max, out.Step = c.Min, c.Max, c.Step
	}
	return out
}

// ControlID is control_get's input.
type ControlID struct {
	ID string `json:"id" jsonschema:"the control's id, from controls_list"`
}

// ControlValue is a control and its value.
type ControlValue struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

func (p player) controlGet(_ context.Context, _ *mcp.CallToolRequest, in ControlID) (*mcp.CallToolResult, ControlValue, error) {
	c, err := p.control(in.ID)
	return nil, ControlValue{ID: c.ID, Value: valueAtStep(c)}, err
}

// ControlSetting is control_set's input.
type ControlSetting struct {
	ID    string `json:"id" jsonschema:"the control's id, from controls_list"`
	Value any    `json:"value" jsonschema:"a number for a dial, 1 or 0 (or true or false) for a switch, an option's text for a select"`
}

func (p player) controlSet(_ context.Context, _ *mcp.CallToolRequest, in ControlSetting) (*mcp.CallToolResult, ControlValue, error) {
	v, err := valueText(in.Value)
	if err != nil {
		return nil, ControlValue{}, err
	}
	if err := p.r.Set(in.ID, v); err != nil {
		return nil, ControlValue{}, err
	}
	c, err := p.control(in.ID)
	return nil, ControlValue{ID: c.ID, Value: valueAtStep(c)}, err
}

func valueText(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case nil:
		return "", errors.New("a value is wanted")
	}
	return fmt.Sprint(v), nil
}

// Link is link_load's input.
type Link struct {
	Link  string `json:"link" jsonschema:"a chaosrack permalink, the whole URL or its #fragment"`
	Merge bool   `json:"merge,omitempty" jsonschema:"set only the link's keys and leave the rest of the rack as it is; without it every control the link does not carry goes back to its default, as opening the link does"`
}

// LinkLoaded is link_load's answer.
type LinkLoaded struct {
	Applied []string `json:"applied"`
	Skipped []string `json:"skipped"`
	// Reset is the controls the load put back to their defaults because the
	// link does not carry them.
	Reset []string `json:"reset"`
}

func (p player) linkLoad(_ context.Context, _ *mcp.CallToolRequest, in Link) (*mcp.CallToolResult, LinkLoaded, error) {
	applied, skipped, reset, err := p.r.LinkLoad(in.Link, in.Merge)
	orEmpty := func(s []string) []string {
		if s == nil {
			return []string{}
		}
		return s
	}
	return nil, LinkLoaded{Applied: orEmpty(applied), Skipped: orEmpty(skipped), Reset: orEmpty(reset)}, err
}

// ShotSize is scene_screenshot's input.
type ShotSize struct {
	Width  int `json:"width,omitempty" jsonschema:"pixels across, 960 unless given, at most 3840"`
	Height int `json:"height,omitempty" jsonschema:"pixels down, 540 unless given, at most 2160"`
}

func (p player) sceneScreenshot(ctx context.Context, _ *mcp.CallToolRequest, in ShotSize) (*mcp.CallToolResult, any, error) {
	p.heard.wait(ctx)
	w, h := in.Width, in.Height
	if w <= 0 {
		w = shotWidthDefault
	}
	if h <= 0 {
		h = shotHeightDefault
	}
	w, h = min(w, shotWidthMax), min(h, shotHeightMax)
	m, err := p.r.Scene(w, h, 1)
	if err != nil {
		return nil, nil, err
	}
	if m == nil {
		return nil, nil, errors.New("the scene drew nothing")
	}
	b, err := pngOf(m)
	if err != nil {
		return nil, nil, err
	}
	content := []mcp.Content{&mcp.ImageContent{Data: b, MIMEType: "image/png"}}
	note := m.Stale()
	if note != "" {
		// Only a stale picture asks why, so a fresh one costs no measures.
		m.FrameMS = p.frameMSMean()
		note = m.Stale()
	}
	if note != "" {
		content = append(content, &mcp.TextContent{Text: note})
	}
	return &mcp.CallToolResult{Content: content}, nil, nil
}

// pngOf is m, three bytes a pixel, as a PNG.
func pngOf(m *rackpic.Image) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, m.W, m.H))
	for i := range m.W * m.H {
		copy(img.Pix[4*i:4*i+3], m.Px[3*i:3*i+3])
		img.Pix[4*i+3] = 255
	}
	var b bytes.Buffer
	err := png.Encode(&b, img)
	return b.Bytes(), err
}

// Measures is measures_read's answer.
type Measures struct {
	Measures map[string]float64 `json:"measures"`
}

func (p player) measuresRead(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, Measures, error) {
	if mr, ok := p.r.(measuresReader); ok {
		m, err := mr.MeasuresRead()
		return nil, Measures{Measures: m}, err
	}
	return nil, Measures{Measures: p.r.Measures()}, nil
}

// frameMSMean is the page's recent mean frame interval (frame/ms_mean), or
// 0 when it cannot be read.
func (p player) frameMSMean() float64 {
	var m map[string]float64
	if mr, ok := p.r.(measuresReader); ok {
		m, _ = mr.MeasuresRead() //nolint:errcheck // unknown is 0, which keeps the paused note
	} else {
		m = p.r.Measures()
	}
	return m["frame/ms_mean"]
}

// modelControl is the id of the control that chooses the model.
func (p player) modelControl() (string, error) {
	if mr, ok := p.r.(modelControlReader); ok {
		return mr.ModelControlRead()
	}
	if id := p.r.ModelControl(); id != "" {
		return id, nil
	}
	return "", errors.New("the rack has no model selector")
}

// Recording is what the recording tools answer.
type Recording struct {
	Recording bool   `json:"recording"`
	File      string `json:"file,omitempty"`
}

func (p player) recordingStart(context.Context, *mcp.CallToolRequest, None) (*mcp.CallToolResult, Recording, error) {
	return nil, Recording{Recording: true}, p.r.RecordStart()
}

func (p player) recordingStop(ctx context.Context, _ *mcp.CallToolRequest, _ None) (*mcp.CallToolResult, Recording, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	file, err := p.r.RecordStop(ctx)
	return nil, Recording{File: file}, err
}

func (p player) control(id string) (racktui.Control, error) {
	ctls, err := p.r.Controls()
	if err != nil {
		return racktui.Control{}, err
	}
	if i := slices.IndexFunc(ctls, func(c racktui.Control) bool { return c.ID == id }); i >= 0 {
		return ctls[i], nil
	}
	return racktui.Control{}, fmt.Errorf("the rack has no control %q", id)
}

// ListenAddr is where --mcp listens: a bare port or :port on loopback. It
// refuses any address that is not loopback: the tools play the rack and
// write takes, and HTTP here has no authentication.
func ListenAddr(addr string) (string, error) {
	if _, err := strconv.Atoi(addr); err == nil {
		addr = ":" + addr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	if host == "" {
		host = "127.0.0.1"
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", fmt.Errorf("%s is not a loopback address: the MCP server serves this machine only", host)
		}
	}
	return net.JoinHostPort(host, port), nil
}

// HTTPServe serves s over MCP's streamable HTTP at http://addr/mcp until
// ctx ends. ready, when not nil, is told the address it listens on.
func HTTPServe(ctx context.Context, addr string, s *mcp.Server, ready func(net.Addr)) error {
	addr, err := ListenAddr(addr)
	if err != nil {
		return err
	}
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil))
	hs := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx) //nolint:errcheck // the server is going either way
	}()
	if ready != nil {
		ready(ln.Addr())
	}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Proxy serves, on t, the tools and resources of the MCP server at url,
// passing each call on: chaosrack mcp --attach, for a rack that runs
// with --mcp.
func Proxy(ctx context.Context, url string, t mcp.Transport) error {
	client := mcp.NewClient(&mcp.Implementation{Name: "chaosrack-mcp-attach", Version: Version}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: url}, nil)
	if err != nil {
		return fmt.Errorf("reaching the rack's MCP server at %s: %w (is the rack running with --mcp?)", url, err)
	}
	defer cs.Close() //nolint:errcheck // on the way out
	hello := cs.InitializeResult()
	s := mcp.NewServer(&mcp.Implementation{Name: "chaosrack", Title: "chaosrack", Version: Version}, &mcp.ServerOptions{Instructions: hello.Instructions})
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return err
		}
		s.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return cs.CallTool(ctx, &mcp.CallToolParams{Name: req.Params.Name, Arguments: req.Params.Arguments})
		})
	}
	for res, err := range cs.Resources(ctx, nil) {
		if err != nil {
			return err
		}
		s.AddResource(res, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: req.Params.URI})
		})
	}
	return s.Run(ctx, t)
}

// AttachURL is --attach's rack as an MCP endpoint: a bare port, host:port
// or a whole URL.
func AttachURL(attach string) string {
	if strings.Contains(attach, "://") {
		return attach
	}
	if _, err := strconv.Atoi(attach); err == nil {
		attach = "127.0.0.1:" + attach
	}
	if strings.HasPrefix(attach, ":") {
		attach = "127.0.0.1" + attach
	}
	return "http://" + attach + "/mcp"
}

// valueAtStep is a dial's value to its step's decimals, so float noise in how
// it was written (turtle-spin read 0.999999999999996) does not reach the
// answer: as many decimals as the step has, trailing zeros dropped. Any
// other control's value, or one that is not a number, is as it is.
func valueAtStep(c racktui.Control) string {
	if c.IsSelect || c.IsSwitch || c.IsText || c.Step <= 0 {
		return c.Value
	}
	v, err := strconv.ParseFloat(c.Value, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return c.Value
	}
	dec := 0
	for s := c.Step; dec < 9 && math.Abs(s-math.Round(s)) > 1e-9*math.Max(1, s); s *= 10 {
		dec++
	}
	out := strconv.FormatFloat(v, 'f', dec, 64)
	if dec > 0 {
		out = strings.TrimRight(strings.TrimRight(out, "0"), ".")
	}
	if out == "-0" {
		out = "0"
	}
	return out
}

// paramOwners is, by parameter id, the keys and names of the models it
// belongs to, so a filter on a model's name lists all of its knobs:
// rabinovich's are rab-alpha, rab-gamma and rab-dt.
var paramOwners = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for _, g := range attractor.Catalog() {
		for _, m := range g.Models {
			for _, pr := range attractor.ModelParams(m.Key) {
				out[pr.ID] += "\x00" + m.Key + "\x00" + m.Label
			}
		}
	}
	return out
})
