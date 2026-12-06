//go:build js && wasm

package scene

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// The intervals scene, built by make test-wasm, plays in the browser's
// WebAssembly as it does through wazero: its plan, its layers and its synth.
func TestBrowserModulePlaysAScene(t *testing.T) {
	file := os.Getenv("CHAOSRACK_SCENE_WASM")
	if file == "" {
		t.Skip("CHAOSRACK_SCENE_WASM names no scene; make test-wasm builds scenes/intervals for it")
	}
	wasm, err := os.ReadFile(file) //nolint:gosec // the scene make test-wasm built
	if err != nil {
		t.Fatal(err)
	}
	m, err := LoadInBrowser(filepath.Base(file), wasm)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	c, err := NewConductor(ctx, m, Options{}, 48000, []string{"polar", "xy"})
	if err != nil {
		t.Fatal(err)
	}
	if p := c.Plan(); p.Title != "Intervals" || !p.Synth || c.LoopSamples() != 24*48000 {
		t.Fatalf("plan %q synth %v, loop %d samples", p.Title, p.Synth, c.LoopSamples())
	}
	var last Moment
	for range 90 { // 1.5 s, past the tones' half-second attack
		if last, err = c.Step(ctx, nil, nil, 800); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(last.Out.Layers); n != 2 || last.Out.Layers[1].Model != "xy" {
		t.Fatalf("layers %+v", last.Out.Layers)
	}
	var sum float64
	for _, x := range last.Heard[scenekit.SoundSynth][0] {
		sum += float64(x) * float64(x)
	}
	if rms := math.Sqrt(sum / 800); rms < 0.05 {
		t.Errorf("the synth is at rms %.3f, near silence", rms)
	}
}
