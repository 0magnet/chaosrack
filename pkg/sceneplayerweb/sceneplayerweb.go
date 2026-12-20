//go:build js && wasm

// Package sceneplayerweb is the browser half of the standalone scene player
// (pkg/sceneplayer, docs/scenes.md "Standalone pages"): the one canvas the
// page hands over and its WebGL 2 context, requestAnimationFrame, the
// player's config and the link's query string as the page hands them,
// fetch for the scenes' files, and the functions the page calls to start
// the player and pull its sound and the one it gives for decoding a track.
// It touches nothing of the page but the canvas: no document, no URL, no
// Web Audio.
package sceneplayerweb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"path"
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/sceneplayer"
)

// The names the page and this package share on globalThis.
const (
	// canvasGlobal is the canvas the page hands over before the module runs.
	canvasGlobal = "chaosrackCanvas"
	// configGlobal is the player's config, JSON (sceneplayer.Config), and
	// queryGlobal the link's query string, which may change it.
	configGlobal = "chaosrackPlayerConfig"
	queryGlobal  = "chaosrackPlayerQuery"
	// startGlobal is the function the page calls on the first press or
	// key, true when it plays the sound by pulling audioOutGlobal.
	startGlobal = "chaosrackPlayerStart"
	// audioOutGlobal is the function the page calls with a frame count n
	// for the player's sound: a Float32Array of n interleaved stereo
	// frames at audioRateGlobal.
	audioOutGlobal  = "chaosrackAudioOut"
	audioRateGlobal = "chaosrackSampleRate"
	// trackDecodeGlobal is the page's function that decodes a scene's
	// track: given its bytes and a rate, a promise of two Float32Arrays.
	trackDecodeGlobal = "chaosrackTrackDecode"
	// statsGlobal gives the player's statistics as JSON (sceneplayer.Stats).
	statsGlobal = "chaosrackFrameStats"
)

// audioOutMax is the most frames one call of audioOutGlobal gives, a
// second at 48 kHz.
const audioOutMax = 48000

// Run plays the page's config on its canvas until ctx ends or a scene fails.
func Run(ctx context.Context) error { return run(ctx, sceneLoad) }

// RunLinked is Run for a player built with its scene compiled in (`scene
// export --bundle`): the config names that scene, and nothing is fetched.
func RunLinked(ctx context.Context) error {
	return run(ctx, func(_ context.Context, u string) (scene.Program, error) {
		return scene.LoadLinked(path.Base(u))
	})
}

func run(ctx context.Context, load func(context.Context, string) (scene.Program, error)) error {
	g := js.Global()
	canvas := g.Get(canvasGlobal)
	if !canvas.Truthy() {
		return fmt.Errorf("sceneplayerweb: no canvas: set globalThis.%s before the module runs", canvasGlobal)
	}
	query := ""
	if q := g.Get(queryGlobal); q.Type() == js.TypeString {
		query = q.String()
	}
	cfgText := g.Get(configGlobal)
	if cfgText.Type() != js.TypeString {
		return fmt.Errorf("sceneplayerweb: no config: set globalThis.%s to its JSON before the module runs", configGlobal)
	}
	cfg, err := sceneplayer.ConfigRead(cfgText.String(), query)
	if err != nil {
		return err
	}
	pl, err := cfg.Playlist()
	if err != nil {
		return err
	}
	opts := g.Get("Object").New()
	opts.Set("alpha", false)
	opts.Set("antialias", false)
	opts.Set("depth", false)
	ctxGL := canvas.Call("getContext", "webgl2", opts)
	if !ctxGL.Truthy() {
		return errors.New("sceneplayerweb: no WebGL 2")
	}
	size := canvasFit(canvas, g)
	p, err := sceneplayer.New(linedraw.NewWebGL(ctxGL), sceneplayer.Options{
		Playlist: pl, Controls: cfg.Controls, Load: load, DecodeTrack: trackDecode,
		Width: size.X, Height: size.Y,
	})
	if err != nil {
		return err
	}
	g.Set(audioRateGlobal, p.SampleRate())
	g.Set(startGlobal, js.FuncOf(func(_ js.Value, args []js.Value) any {
		p.Start(len(args) > 0 && args[0].Truthy())
		return nil
	}))
	audioOutBind(p)
	g.Set(statsGlobal, js.FuncOf(func(js.Value, []js.Value) any {
		b, _ := json.Marshal(p.Stats()) //nolint:errcheck // plain fields
		return string(b)
	}))

	ticks := make(chan struct{}, 1)
	var raf js.Func
	raf = js.FuncOf(func(js.Value, []js.Value) any {
		select {
		case ticks <- struct{}{}:
		default:
		}
		g.Call("requestAnimationFrame", raf)
		return nil
	})
	g.Call("requestAnimationFrame", raf)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks:
			}
			p.Frame(canvasFit(canvas, g))
		}
	}()
	return p.Run(ctx)
}

// canvasFit sizes the canvas's pixels to its box on the screen, and gives
// that size.
func canvasFit(canvas, g js.Value) image.Point {
	dpr := g.Get("devicePixelRatio").Float()
	if dpr <= 0 {
		dpr = 1
	}
	w := int(math.Round(canvas.Get("clientWidth").Float() * dpr))
	h := int(math.Round(canvas.Get("clientHeight").Float() * dpr))
	if w > 0 && h > 0 && (canvas.Get("width").Int() != w || canvas.Get("height").Int() != h) {
		canvas.Set("width", w)
		canvas.Set("height", h)
	}
	return image.Pt(w, h)
}

// sceneLoad fetches the scene at u, beside the page, and starts it in the
// browser's own WebAssembly.
func sceneLoad(_ context.Context, u string) (scene.Program, error) {
	resp, err := scene.Await(js.Global().Call("fetch", u))
	if err == nil && !resp.Get("ok").Bool() {
		err = fmt.Errorf("%s: %d %s", u, resp.Get("status").Int(), resp.Get("statusText").String())
	}
	if err != nil {
		return nil, err
	}
	ab, err := scene.Await(resp.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	u8 := js.Global().Get("Uint8Array").New(ab)
	b := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(b, u8)
	return scene.LoadInBrowser(path.Base(u), b)
}

// trackDecode decodes a scene's track with the page's decoder, at rate.
func trackDecode(b []byte, rate int) (l, r []float32, err error) {
	g := js.Global()
	dec := g.Get(trackDecodeGlobal)
	if dec.Type() != js.TypeFunction {
		return nil, nil, fmt.Errorf("the page gives no %s to decode a track with", trackDecodeGlobal)
	}
	u8 := g.Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(u8, b)
	chans, err := scene.Await(dec.Invoke(u8, rate))
	if err != nil {
		return nil, nil, err
	}
	channel := func(i int) []float32 {
		f32 := chans.Index(i)
		out := make([]float32, f32.Get("length").Int())
		if len(out) == 0 {
			return out
		}
		view := g.Get("Uint8Array").New(f32.Get("buffer"), f32.Get("byteOffset"), 4*len(out))
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), 4*len(out)), view) //nolint:gosec // out's own bytes, little-endian as wasm is
		return out
	}
	return channel(0), channel(1), nil
}

// audioOutBind gives the page audioOutGlobal: n frames of the player's
// sound, as a Float32Array of interleaved stereo frames. The page plays
// them; this package never touches Web Audio.
func audioOutBind(p *sceneplayer.Player) {
	g := js.Global()
	var frames []float32
	g.Set(audioOutGlobal, js.FuncOf(func(_ js.Value, args []js.Value) any {
		n := 0
		if len(args) > 0 && args[0].Type() == js.TypeNumber {
			n = min(max(args[0].Int(), 0), audioOutMax)
		}
		out := g.Get("Float32Array").New(2 * n)
		if n == 0 {
			return out
		}
		if cap(frames) < 2*n {
			frames = make([]float32, 2*n)
		}
		frames = frames[:2*n]
		p.AudioOut(frames)
		view := g.Get("Uint8Array").New(out.Get("buffer"), 0, 8*n)
		js.CopyBytesToJS(view, unsafe.Slice((*byte)(unsafe.Pointer(&frames[0])), 8*n)) //nolint:gosec // frames' own bytes, little-endian as wasm is
		return out
	}))
}
