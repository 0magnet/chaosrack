//go:build js && wasm

package sceneplayerweb

import (
	"context"
	"strings"
	"syscall/js"
	"testing"
)

// Node has no canvas, so these cover what is reached before one is
// needed, and the page's decoder as the player calls it.

func TestRunSaysWhatThePageMustGive(t *testing.T) {
	g := js.Global()
	t.Cleanup(func() {
		g.Delete(canvasGlobal)
		g.Delete(configGlobal)
	})
	g.Delete(canvasGlobal)
	if err := Run(context.Background()); err == nil || !strings.Contains(err.Error(), canvasGlobal) {
		t.Errorf("no canvas: %v", err)
	}
	g.Set(canvasGlobal, g.Get("Object").New())
	g.Delete(configGlobal)
	if err := Run(context.Background()); err == nil || !strings.Contains(err.Error(), configGlobal) {
		t.Errorf("no config: %v", err)
	}
	g.Set(configGlobal, `{"scenes":[]}`)
	if err := Run(context.Background()); err == nil || !strings.Contains(err.Error(), "no scene") {
		t.Errorf("no scenes: %v", err)
	}
	g.Set(configGlobal, `{"scenes":["a.wasm"],"transition":"spin"}`)
	if err := Run(context.Background()); err == nil || !strings.Contains(err.Error(), "spin") {
		t.Errorf("a transition that is none: %v", err)
	}
}

func TestTrackDecodeUsesThePagesDecoder(t *testing.T) {
	g := js.Global()
	t.Cleanup(func() { g.Delete(trackDecodeGlobal) })
	g.Delete(trackDecodeGlobal)
	if _, _, err := trackDecode([]byte{1}, 48000); err == nil {
		t.Error("decoded with no decoder on the page")
	}
	// A decoder that answers the bytes' count and the rate, left and right.
	g.Set(trackDecodeGlobal, g.Call("eval", `(async (b, rate) => [new Float32Array([b.length, rate]), new Float32Array([-1, 0.5])])`))
	l, r, err := trackDecode([]byte{1, 2, 3}, 44100)
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 2 || l[0] != 3 || l[1] != 44100 || len(r) != 2 || r[0] != -1 || r[1] != 0.5 {
		t.Errorf("decoded %v %v", l, r)
	}
	g.Set(trackDecodeGlobal, g.Call("eval", `(async () => { throw new Error("not audio"); })`))
	if _, _, err := trackDecode([]byte{1}, 48000); err == nil || !strings.Contains(err.Error(), "not audio") {
		t.Errorf("a failing decoder: %v", err)
	}
}
