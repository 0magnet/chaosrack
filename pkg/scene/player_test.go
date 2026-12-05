//go:build !js

package scene

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBlendLaysALayerOnWhatIsBelow(t *testing.T) {
	for _, c := range []struct {
		mode      string
		a         float64
		dst, want byte
	}{
		{"add", 1, 100, 250},
		{"add", 1, 200, 255}, // held to white
		{"add", 0.5, 100, 175},
		{"screen", 1, 100, 191},
		{"over", 1, 100, 191}, // 150 + 100 * (1 - 150/255): src is premultiplied
		{"add", 0, 100, 100},
	} {
		dst := []byte{c.dst, c.dst, c.dst}
		if err := blend(dst, []byte{150, 150, 150}, c.mode, c.a); err != nil {
			t.Fatal(err)
		}
		if dst[0] != c.want {
			t.Errorf("%s at %v over %d: %d, want %d", c.mode, c.a, c.dst, dst[0], c.want)
		}
	}
	if err := blend(make([]byte, 3), make([]byte, 3), "multiply", 1); err == nil {
		t.Error("an unknown blend was taken")
	}
}

func TestControlValueIsWhatSetTakes(t *testing.T) {
	for v, want := range map[any]string{28.5: "28.5", "rk4": "rk4", true: "1", false: "0"} {
		if got, err := controlValue(v); err != nil || got != want {
			t.Errorf("controlValue(%v) = %q, %v, want %q", v, got, err, want)
		}
	}
	if _, err := controlValue([]any{1}); err == nil {
		t.Error("a list was taken as a control's value")
	}
}

// TestPlayerDrawsTheOrbitScene builds scenes/orbit with Go and draws it.
func TestPlayerDrawsTheOrbitScene(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a wasm module")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go to build the scene with")
	}
	out := filepath.Join(t.TempDir(), "orbit.wasm")
	build := exec.Command(gobin, "build", "-buildmode=c-shared", "-o", out, ".") //nolint:gosec // the go on PATH building the example scene
	build.Dir = "../../scenes/orbit"
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the scene: %v\n%s", err, b)
	}
	wasm, err := os.ReadFile(out) //nolint:gosec // a file this test just built
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	mod, err := Load(ctx, "orbit.wasm", wasm)
	if err != nil {
		t.Fatal(err)
	}
	defer mod.Close(ctx) //nolint:errcheck // a test
	const fps, w, h = 20, 64, 36
	p, err := NewPlayer(ctx, mod, fps, w, h, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.LoopFrames() != 12*fps {
		t.Errorf("a 12 second loop at %d fps is %d frames, want %d", fps, p.LoopFrames(), 12*fps)
	}
	var lit int
	for range 10 {
		px, _, _, err := p.Frame(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(px) != w*h*3 {
			t.Fatalf("%d bytes, want %d", len(px), w*h*3)
		}
		lit = 0
		for _, b := range px {
			if b > 0 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Error("ten frames drawn and the last is black")
	}
	if len(p.layers) != 2 {
		t.Errorf("%d racks for a two layer scene", len(p.layers))
	}
}
