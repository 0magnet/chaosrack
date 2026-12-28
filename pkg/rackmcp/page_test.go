package rackmcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// oldPage is a page built before the agent's calls: the panel's alone.
type oldPage struct {
	mu     sync.Mutex
	model  string
	zoom   string
	shotAt [2]int
}

func (f *oldPage) Modules() ([]racksurface.Item, int, error) { return nil, 12, nil }

func (f *oldPage) Controls() ([]racktui.Control, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []racktui.Control{
		{ControlInfo: controlspec.ControlInfo{ID: "bay-1-sel-all", IsSelect: true}, Options: []string{"lorenz", "thomas"}, Value: f.model, Labels: []string{"Lorenz", "Thomas"}},
		{ControlInfo: controlspec.ControlInfo{ID: "camera-zoom", Min: 1, Max: 40, Step: 0.5}, Value: f.zoom},
	}, nil
}

func (f *oldPage) Set(id, v string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch id {
	case "bay-1-sel-all":
		f.model = v
	case "camera-zoom":
		f.zoom = v
	default:
		return fmt.Errorf("the rack has no control %q", id)
	}
	return nil
}

func (f *oldPage) Manual(int) (racktui.ManualPage, error)                { return racktui.ManualPage{}, nil }
func (f *oldPage) PictureJSON() string                                   { return `{}` }
func (f *oldPage) WithinJSON([4]float64) string                          { return `{}` }
func (f *oldPage) ChangesJSON(int) string                                { return `{}` }
func (f *oldPage) ActJSON(int, float64, float64, string, float64) string { return `{}` }
func (f *oldPage) SceneActJSON(int, int, float64, float64, float64, string, float64) string {
	return `{}`
}
func (f *oldPage) CanvasesJSON(int, []rackpic.CanvasWant) string { return `{}` }

// SceneJSON is a red picture of the size asked for.
func (f *oldPage) SceneJSON(w, h int, _ float64) string {
	f.mu.Lock()
	f.shotAt = [2]int{w, h}
	f.mu.Unlock()
	px := make([]byte, 3*w*h)
	for i := 0; i < len(px); i += 3 {
		px[i] = 200
	}
	b, _ := json.Marshal(rackpic.Image{W: w, H: h, Px: px}) //nolint:errcheck // made here
	return string(b)
}

// playPage is a page of now, which an agent can play.
type playPage struct {
	oldPage
	link      string
	recording bool
	notes     []notesched.Note
	played    []string
	drums     [][2]int
	born      time.Time
	anchor    float64
	observed  []notesched.Note
	snaps     []string
	tap       string
}

func (f *playPage) Measures() map[string]float64 {
	return map[string]float64{"sound/level": 0.25, "camera/x": 0.5}
}

func (f *playPage) ModelControl() string { return "bay-1-sel-all" }

func (f *playPage) LinkLoad(link string, _ bool) (applied, skipped, reset []string, err error) {
	f.mu.Lock()
	f.link = link
	f.mu.Unlock()
	return []string{"model=thomas", "z=12"}, []string{"zz=1 (the page does not read this key)"}, []string{"mix-lvl"}, nil
}

func (f *playPage) RecordStart() error { f.recording = true; return nil }

func (f *playPage) RecordStop() (string, error) {
	f.recording = false
	return "downloaded by the tab", nil
}

// connectPage is an MCP client on a server playing page through a hub, as
// chaosrack serve --mcp has it.
func connectPage(t *testing.T, page racklink.PageRack) *mcp.ClientSession {
	t.Helper()
	hub := racklink.NewHub()
	pa, pb := net.Pipe()
	go hub.ServePage(racklink.LineConn(pa))
	pc := racklink.LineConn(pb)
	go func() {
		for {
			req, err := pc.Read()
			if err != nil {
				return
			}
			_ = pc.Write(racklink.Answer(page, req)) //nolint:errcheck // a test page
		}
	}()
	t.Cleanup(func() { _ = pc.Close() }) //nolint:errcheck // test cleanup
	ta, tb := net.Pipe()
	go hub.ServeTerminal(racklink.LineConn(ta))
	cl := racklink.NewClient(racklink.LineConn(tb), "pipe")
	t.Cleanup(func() { _ = cl.Close() }) //nolint:errcheck // test cleanup
	for hub.Pages() == 0 {
		select {
		case <-t.Context().Done():
			t.Fatal("no page")
		case <-time.After(time.Millisecond):
		}
	}

	ctx := t.Context()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := ServerNew(PageRack{Link: cl}).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() }) //nolint:errcheck,gosec // test cleanup
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() }) //nolint:errcheck,gosec // test cleanup
	return cs
}

func TestToolsPlayAPage(t *testing.T) {
	page := &playPage{oldPage: oldPage{model: "lorenz", zoom: "8"}}
	cs := connectPage(t, page)

	if v := structured(t, call(t, cs, "model_set", map[string]any{"model": "thomas"}))["model"]; v != "thomas" {
		t.Errorf("model_set took %v", v)
	}
	ml := structured(t, call(t, cs, "models_list", nil))
	if ml["chosen"] != "thomas" || len(ml["models"].([]any)) != 2 {
		t.Errorf("models_list %v", ml)
	}
	if v := structured(t, call(t, cs, "control_set", map[string]any{"id": "camera-zoom", "value": 12.5}))["value"]; v != "12.5" {
		t.Errorf("control_set took %v", v)
	}
	m := structured(t, call(t, cs, "measures_read", nil))["measures"].(map[string]any)
	if fmt.Sprint(m["sound/level"]) != "0.25" {
		t.Errorf("measures %v", m)
	}
	ll := structured(t, call(t, cs, "link_load", map[string]any{"link": "https://chaosrack.magnetosphere.net/#thomas&z=12&zz=1"}))
	if len(ll["applied"].([]any)) != 2 || len(ll["skipped"].([]any)) != 1 || !strings.Contains(page.link, "#thomas&z=12") {
		t.Errorf("link_load %v, the page was given %q", ll, page.link)
	}
	structured(t, call(t, cs, "recording_start", nil))
	if !page.recording {
		t.Error("recording_start did not start the page's take")
	}
	if f := structured(t, call(t, cs, "recording_stop", nil))["file"]; f != "downloaded by the tab" {
		t.Errorf("recording_stop said %v", f)
	}
}

// The screenshot is the page's picture at the size asked for, or, past what
// the page reads back, the nearest it can give of the same shape.
func TestPageScreenshotIsThePagesPicture(t *testing.T) {
	page := &playPage{}
	cs := connectPage(t, page)
	for _, c := range []struct{ w, h, gotW, gotH int }{
		{320, 180, 320, 180},
		{3840, 2160, 2048, 1152},
	} {
		res := call(t, cs, "scene_screenshot", map[string]any{"width": c.w, "height": c.h})
		if res.IsError || len(res.Content) != 1 {
			t.Fatalf("screenshot: %v", res.Content)
		}
		img, err := png.Decode(bytes.NewReader(res.Content[0].(*mcp.ImageContent).Data))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != c.gotW || b.Dy() != c.gotH {
			t.Errorf("asked %dx%d, got %v", c.w, c.h, b)
		}
		if r, g, _, _ := img.At(5, 5).RGBA(); r>>8 != 200 || g != 0 {
			t.Errorf("the picture is not the page's: %v", img.At(5, 5))
		}
	}
}

// A page built before the agent's calls still plays what it can, and says
// plainly what it cannot.
func TestAnOldPageSaysToReload(t *testing.T) {
	cs := connectPage(t, &oldPage{model: "lorenz", zoom: "8"})
	if v := structured(t, call(t, cs, "control_set", map[string]any{"id": "camera-zoom", "value": 3}))["value"]; v != "3" {
		t.Errorf("control_set took %v", v)
	}
	for _, tool := range []string{"measures_read", "models_list", "link_load", "recording_start"} {
		var args map[string]any
		if tool == "link_load" {
			args = map[string]any{"link": "#lorenz"}
		}
		res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		if !res.IsError || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, "older chaosrack") {
			t.Errorf("%s on an old page: %v", tool, res.Content[0].(*mcp.TextContent).Text)
		}
	}
}
