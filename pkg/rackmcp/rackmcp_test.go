package rackmcp

import (
	"bytes"
	"context"
	"image/png"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// connect is a client session on a server playing a rack of its own.
func connect(t *testing.T) (*mcp.ClientSession, *rackhost.Rack) {
	t.Helper()
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	r.SaveDirSet(t.TempDir())
	ctx := t.Context()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := ServerNew(r).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() }) //nolint:errcheck,gosec // test cleanup
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() }) //nolint:errcheck,gosec // test cleanup
	return cs, r
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res
}

// structured is a tool's structured answer, as a map.
func structured(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("the tool failed: %v", res.Content)
	}
	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("structured content %T", res.StructuredContent)
	}
	return m
}

func TestToolsPlayTheRack(t *testing.T) {
	cs, _ := connect(t)
	if got := cs.InitializeResult().ServerInfo.Name; got != "chaosrack" {
		t.Errorf("the server is %q", got)
	}
	var names []string
	for tool, err := range cs.Tools(t.Context(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	for _, want := range []string{"models_list", "model_set", "controls_list", "control_get", "control_set", "link_load", "scene_screenshot", "caption_set", "measures_read", "recording_start", "recording_stop"} {
		if !slices.Contains(names, want) {
			t.Errorf("no tool %s in %v", want, names)
		}
	}

	if v := structured(t, call(t, cs, "control_set", map[string]any{"id": "camera-zoom", "value": 12.5}))["value"]; v != "12.5" {
		t.Errorf("control_set answered %v", v)
	}
	if v := structured(t, call(t, cs, "control_get", map[string]any{"id": "camera-zoom"}))["value"]; v != "12.5" {
		t.Errorf("control_get read %v", v)
	}
	if res := call(t, cs, "control_set", map[string]any{"id": "no-such-control", "value": 1}); !res.IsError {
		t.Error("a control the rack does not have was set")
	}
	ctls := structured(t, call(t, cs, "controls_list", map[string]any{"filter": "camera-zoom"}))["controls"].([]any)
	if len(ctls) == 0 || ctls[0].(map[string]any)["kind"] != "dial" {
		t.Errorf("controls_list camera-zoom: %v", ctls)
	}
	models := structured(t, call(t, cs, "models_list", nil))
	if len(models["models"].([]any)) < 10 {
		t.Errorf("models_list: %v", models)
	}
	if v := structured(t, call(t, cs, "model_set", map[string]any{"model": "aizawa"}))["model"]; v != "aizawa" {
		t.Errorf("model_set answered %v", v)
	}
	loaded := structured(t, call(t, cs, "link_load", map[string]any{"link": "#lorenz&z=3"}))
	if len(loaded["applied"].([]any)) != 2 {
		t.Errorf("link_load: %v", loaded)
	}
	if _, ok := structured(t, call(t, cs, "measures_read", nil))["measures"].(map[string]any)["camera/x"]; !ok {
		t.Error("measures_read has no camera/x")
	}
}

func TestScreenshotIsAPNG(t *testing.T) {
	cs, _ := connect(t)
	res := call(t, cs, "scene_screenshot", map[string]any{"width": 320, "height": 200})
	if res.IsError || len(res.Content) != 1 {
		t.Fatalf("scene_screenshot: %v", res.Content)
	}
	img, ok := res.Content[0].(*mcp.ImageContent)
	if !ok || img.MIMEType != "image/png" {
		t.Fatalf("scene_screenshot gave %T", res.Content[0])
	}
	m, err := png.Decode(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatal(err)
	}
	if b := m.Bounds(); b.Dx() != 320 || b.Dy() != 200 {
		t.Errorf("the PNG is %v", b)
	}
}

func TestRecordingWritesATake(t *testing.T) {
	cs, r := connect(t)
	if err := r.Set("rec-gif-sw", "1"); err != nil { // a WebM takes ffmpeg
		t.Fatal(err)
	}
	call(t, cs, "recording_start", nil)
	for range 10 {
		if _, err := r.Scene(160, 90, 1); err != nil {
			t.Fatal(err)
		}
		time.Sleep(80 * time.Millisecond)
	}
	file, _ := structured(t, call(t, cs, "recording_stop", nil))["file"].(string)
	if file == "" {
		t.Error("recording_stop named no file")
	}
}

func TestResourcesAreTheManual(t *testing.T) {
	cs, _ := connect(t)
	res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: "chaosrack://manual/models"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Contents) != 1 || len(res.Contents[0].Text) < 100 {
		t.Errorf("the models page: %v", res.Contents)
	}
}

func TestListenAddrIsLoopbackOnly(t *testing.T) {
	for in, want := range map[string]string{"7400": "127.0.0.1:7400", ":7400": "127.0.0.1:7400", "[::1]:7400": "[::1]:7400", "localhost:7400": "localhost:7400"} {
		if got, err := ListenAddr(in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"0.0.0.0:7400", "192.168.1.5:7400", "example.com:7400"} {
		if _, err := ListenAddr(in); err == nil {
			t.Errorf("%q was taken", in)
		}
	}
}

// Over HTTP, and through chaosrack mcp --attach's proxy: the rack's server
// at http://ADDR/mcp, reached by a client on the proxy's other side.
func TestHTTPAndAttach(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ready, done := make(chan net.Addr, 1), make(chan error, 1)
	go func() { done <- HTTPServe(ctx, "127.0.0.1:0", ServerNew(r), func(a net.Addr) { ready <- a }) }()
	var addr net.Addr
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	st, ct := mcp.NewInMemoryTransports()
	go func() { _ = Proxy(ctx, AttachURL(addr.String()), st) }() //nolint:errcheck // ends with ctx
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close() //nolint:errcheck // test cleanup
	call(t, cs, "control_set", map[string]any{"id": "camera-zoom", "value": "-20"})
	if v := structured(t, call(t, cs, "control_get", map[string]any{"id": "camera-zoom"}))["value"]; v != "-20" {
		t.Errorf("through the proxy control_get read %v", v)
	}
	cancel()
	if err := <-done; err != nil {
		t.Error(err)
	}
}
