//go:build !js

package scene

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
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
		if err := blend(dst, []byte{150, 150, 150}, c.mode, c.a, nil); err != nil {
			t.Fatal(err)
		}
		if dst[0] != c.want {
			t.Errorf("%s at %v over %d: %d, want %d", c.mode, c.a, c.dst, dst[0], c.want)
		}
	}
	if err := blend(make([]byte, 3), make([]byte, 3), "multiply", 1, nil); err == nil {
		t.Error("an unknown blend was taken")
	}
}

func TestControlValueIsWhatSetTakes(t *testing.T) {
	for v, want := range map[any]string{28.5: "28.5", "rk4": "rk4", true: "1", false: "0"} {
		if got, err := ControlValue(v); err != nil || got != want {
			t.Errorf("ControlValue(%v) = %q, %v, want %q", v, got, err, want)
		}
	}
	if _, err := ControlValue([]any{1}); err == nil {
		t.Error("a list was taken as a control's value")
	}
}

// sceneBuilt builds the scene in dir with Go for wasip1 and loads it.
func sceneBuilt(t *testing.T, dir string) *Module {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a wasm module")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go to build the scene with")
	}
	out := filepath.Join(t.TempDir(), "scene.wasm")
	build := exec.Command(gobin, "build", "-buildmode=c-shared", "-o", out, ".") //nolint:gosec // the go on PATH building a test scene
	build.Dir = dir
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", dir, err, b)
	}
	wasm, err := os.ReadFile(out) //nolint:gosec // a file this test just built
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	mod, err := Load(ctx, filepath.Base(dir), wasm)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mod.Close(ctx); err != nil {
			t.Log(err)
		}
	})
	return mod
}

// TestPlayerDrawsTheOrbitScene builds scenes/orbit with Go and draws it.
func TestPlayerDrawsTheOrbitScene(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/orbit")
	ctx := context.Background()
	const fps, w, h = 20, 64, 36
	p, err := NewPlayer(ctx, mod, Options{FPS: fps, Width: w, Height: h})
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

// loudness is the root mean square of s.
func loudness(s []float32) float64 {
	var sq float64
	for _, v := range s {
		sq += float64(v) * float64(v)
	}
	return math.Sqrt(sq / float64(max(len(s), 1)))
}

// TestPlayerPlaysTheSceneSynth plays scenes/nightdrive, whose music is its
// own, and checks the scene hears it and its controls hold their ranges.
func TestPlayerPlaysTheSceneSynth(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/nightdrive")
	ctx := context.Background()
	p, err := NewPlayer(ctx, mod, Options{FPS: 20, Width: 32, Height: 18, Controls: map[string]float64{"drive": 5}})
	if err != nil {
		t.Fatal(err)
	}
	if p.controls["drive"] != 1 || p.controls["hats"] != 1 {
		t.Errorf("drive 5 held to %v (want 1); hats defaults to %v (want 1)", p.controls["drive"], p.controls["hats"])
	}
	if err := p.SetControl("nope", 1); err == nil {
		t.Error("a control the scene has not got was taken")
	}
	var all []float32
	for range 40 {
		_, sl, _, err := p.Frame(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, sl...)
	}
	if rms := loudness(all); rms < 0.05 {
		t.Errorf("two seconds of the synth are %.3f rms", rms)
	}
	mix := p.listen[scenekit.SoundMix]
	if mix.Level() <= 0 {
		t.Error("the mix the scene hears is silent")
	}
}

// TestPlayerPlaysAnEmbeddedTrack plays testdata/track, which carries a
// looping second of tone, through ffmpeg.
func TestPlayerPlaysAnEmbeddedTrack(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg to decode the track")
	}
	mod := sceneBuilt(t, "testdata/track")
	ctx := context.Background()
	decode := func(b []byte) (l, r []float32, err error) {
		cmd := exec.Command(ff, "-loglevel", "error", "-i", "pipe:0", "-f", "f32le", "-ac", "2", "-ar", "48000", "-") //nolint:gosec // the ffmpeg on PATH
		cmd.Stdin = bytes.NewReader(b)
		out, err := cmd.Output()
		if err != nil {
			return nil, nil, err
		}
		n := len(out) / 8
		l, r = make([]float32, n), make([]float32, n)
		for i := range n {
			l[i] = math.Float32frombits(binary.LittleEndian.Uint32(out[i*8:]))
			r[i] = math.Float32frombits(binary.LittleEndian.Uint32(out[i*8+4:]))
		}
		return l, r, nil
	}
	if _, err := NewPlayer(ctx, mod, Options{FPS: 20, Width: 32, Height: 18}); err == nil {
		t.Error("a scene with a track played with nothing to decode it")
	}
	p, err := NewPlayer(ctx, mod, Options{FPS: 20, Width: 32, Height: 18, DecodeTrack: decode})
	if err != nil {
		t.Fatal(err)
	}
	if tl, _ := p.Track(); math.Abs(float64(len(tl))-48000) > 1000 {
		t.Errorf("the track decoded to %d samples, want about a second", len(tl))
	}
	// Three seconds: the one second track loops.
	var late []float32
	for f := range 60 {
		_, sl, _, err := p.Frame(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if f >= 40 {
			late = append(late, sl...)
		}
	}
	if rms := loudness(late); rms < 0.05 {
		t.Errorf("the track's third second is %.3f rms: it did not loop", rms)
	}
}

// TestPlayerAppliesTheSceneEffects plays scenes/tunnel, whose mirror folds
// the frame four ways, and checks the frame it draws is folded.
func TestPlayerAppliesTheSceneEffects(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/tunnel")
	ctx := context.Background()
	const w, h = 64, 36
	p, err := NewPlayer(ctx, mod, Options{FPS: 20, Width: w, Height: h})
	if err != nil {
		t.Fatal(err)
	}
	var px []byte
	for range 20 {
		if px, _, _, err = p.Frame(ctx, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	var lit int
	for y := range h {
		for x := range w {
			o, m, f := (y*w+x)*3, (y*w+w-1-x)*3, ((h-1-y)*w+x)*3
			if px[o] != px[m] || px[o] != px[f] {
				t.Fatalf("pixel %d,%d is %d, its mirrors %d and %d", x, y, px[o], px[m], px[f])
			}
			if px[o] > 0 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Error("the frame is black")
	}
}

// TestConductorFollowsTheSheet keys scenes/nightdrive's drive control and
// checks the scene is given the keyed value as the time is sought, again
// on the next time round its loop.
func TestConductorFollowsTheSheet(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/nightdrive")
	ctx := context.Background()
	p, err := NewPlayer(ctx, mod, Options{FPS: 20, Width: 32, Height: 18})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SetSheet(&scenekit.Sheet{Tracks: map[string][]scenekit.Key{"nope": {{At: 0, V: 1}}}}); err == nil {
		t.Error("keys for a control the scene has not got were taken")
	}
	sh := &scenekit.Sheet{Tracks: map[string][]scenekit.Key{"drive": {{At: 0, V: 0, Curve: scenekit.CurveLinear}, {At: 10, V: 1}}}}
	if err := p.SetSheet(sh); err != nil {
		t.Fatal(err)
	}
	loop := float64(p.LoopSamples()) / float64(p.rate)
	// A loop's keys play again each time round.
	for _, at := range []float64{5, 2.5, loop + 2.5} {
		p.Seek(at)
		m, err := p.Step(ctx, nil, nil, 2400)
		if err != nil {
			t.Fatal(err)
		}
		want := math.Mod(at, loop) / 10
		if got := m.In.Controls["drive"]; math.Abs(m.In.T-at) > 1e-9 || math.Abs(got-want) > 1e-9 {
			t.Errorf("sought %v: T %v, drive %v, want %v", at, m.In.T, got, want)
		}
	}
	if p.controls["drive"] == 0 {
		t.Error("the keys moved the knob itself")
	}
}

// TestTheRadioSceneTakesTurns plays scenes/radio on the timer alone: it
// answers the same two layers every frame, so each keeps its rack, and the
// model shown changes once hold has passed, to the next in turn.
func TestTheRadioSceneTakesTurns(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/radio")
	ctx := context.Background()
	p, err := NewPlayer(ctx, mod, Options{FPS: 10, Width: 32, Height: 18})
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]float64{"follow": 0, "hold": 6} {
		if err := p.SetControl(name, v); err != nil {
			t.Fatal(err)
		}
	}
	var shown []string
	for range 200 {
		m, err := p.Step(ctx, nil, nil, p.Samples())
		if err != nil {
			t.Fatal(err)
		}
		if n := len(m.Out.Layers); n != 2 {
			t.Fatalf("at %.1f s the scene answered %d layers, want 2", m.In.T, n)
		}
		model := m.Out.Layers[ShownLayer(m.Out.Layers)].Model
		if len(shown) == 0 || shown[len(shown)-1] != model {
			shown = append(shown, model)
		}
	}
	// 20 s at a 6 s hold, with a 2 s fade the shown layer turns over midway.
	want := []string{"takens", "spectrogram", "waterfall", "stereo"}
	if !slices.Equal(shown, want) {
		t.Errorf("shown in turn %v, want %v", shown, want)
	}
}

func TestBlendShowsAMaskedLayerOnlyWhereLit(t *testing.T) {
	dst := make([]byte, 6)
	if err := blend(dst, []byte{100, 100, 100, 100, 100, 100}, scenekit.BlendAdd, 1, []float32{1, 0}); err != nil {
		t.Fatal(err)
	}
	if dst[0] != 100 || dst[3] != 0 {
		t.Errorf("%v", dst)
	}
}
