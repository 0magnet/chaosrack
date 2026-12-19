//go:build js && wasm

// Package canvasweb is the browser half of the canvas-only rack
// (pkg/canvasrack, docs/canvas-only.md): the one canvas the page hands over,
// its WebGL 2 context, its pointer and key events, requestAnimationFrame,
// localStorage, one function the page may call with audio and one it calls
// for the rack's sound. It is the only code of the canvas-only build that
// calls the browser, and it touches nothing of the page but the canvas: no
// document, no URL, no Web Audio.
package canvasweb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"syscall/js"
	"unsafe"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/canvasrack"
	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// The names the page and this package share on globalThis.
const (
	// canvasGlobal is the canvas the page hands over before the module runs.
	canvasGlobal = "chaosrackCanvas"
	// audioInGlobal is the function the page may call with a Float32Array
	// of interleaved stereo frames at audioRateGlobal.
	audioInGlobal   = "chaosrackAudioIn"
	audioRateGlobal = "chaosrackSampleRate"
	// audioOutGlobal is the function the page calls with a frame count n
	// for the rack's sound: a Float32Array of n interleaved stereo frames
	// at audioRateGlobal, silence while nothing plays.
	audioOutGlobal = "chaosrackAudioOut"
	// statsGlobal gives the canvas's frame statistics as JSON.
	statsGlobal = "chaosrackFrameStats"
)

// Run runs the rack on the page's canvas until ctx ends.
func Run(ctx context.Context) error {
	g := js.Global()
	canvas := g.Get(canvasGlobal)
	if !canvas.Truthy() {
		return fmt.Errorf("canvasweb: no canvas: set globalThis.%s before the module runs", canvasGlobal)
	}
	opts := g.Get("Object").New()
	opts.Set("alpha", false)
	opts.Set("antialias", false)
	opts.Set("depth", false)
	ctxGL := canvas.Call("getContext", "webgl2", opts)
	if !ctxGL.Truthy() {
		return errors.New("canvasweb: no WebGL 2")
	}
	var store canvasrack.Store
	if ls := g.Get("localStorage"); ls.Truthy() {
		store = localStore{ls}
	}
	r, err := canvasrack.New(&webGL{WebGL: linedraw.NewWebGL(ctxGL), gl: ctxGL}, store)
	if err != nil {
		return err
	}
	inputBind(canvas, r)
	audioBind(r)
	audioOutBind(r)
	g.Set(statsGlobal, js.FuncOf(func(js.Value, []js.Value) any {
		rep, drawMs := r.FrameStats()
		model := r.ModelFrameStats()
		b, _ := json.Marshal(struct { //nolint:errcheck // plain fields
			Frames      int     `json:"frames"`
			FPS         float64 `json:"fps"`
			MedianMs    float64 `json:"median_ms"`
			P99Ms       float64 `json:"p99_ms"`
			DrawMs      float64 `json:"draw_ms_mean"`
			ModelFrames int     `json:"model_frames"`
			ModelFPS    float64 `json:"model_fps"`
			ModelP99Ms  float64 `json:"model_p99_ms"`
		}{rep.Frames, rep.FPS, rep.MedianMs, rep.P99Ms, drawMs, model.Frames, model.FPS, model.P99Ms})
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
			r.Resize(canvasFit(canvas, g))
			r.Frame()
		}
	}()
	return r.Run(ctx)
}

// canvasFit sizes the canvas's pixels to its box on the screen, and gives
// that size and the pixels a CSS pixel.
func canvasFit(canvas, g js.Value) (image.Point, float32) {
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
	return image.Pt(w, h), float32(dpr)
}

// localStore is localStorage.
type localStore struct{ ls js.Value }

func (s localStore) Load(key string) (string, bool) {
	v := s.ls.Call("getItem", key)
	if v.IsNull() || v.IsUndefined() {
		return "", false
	}
	return v.String(), true
}

func (s localStore) Save(key, value string) { s.ls.Call("setItem", key, value) }

// audioBind gives the page chaosrackAudioIn: a Float32Array of interleaved
// stereo frames in, a []float32 to the rack.
func audioBind(r *canvasrack.Rack) {
	g := js.Global()
	g.Set(audioRateGlobal, r.SampleRate())
	g.Set(audioInGlobal, js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 || !args[0].Truthy() {
			return nil
		}
		f := args[0]
		n := f.Get("length").Int()
		if n == 0 {
			return nil
		}
		frames := make([]float32, n)
		view := g.Get("Uint8Array").New(f.Get("buffer"), f.Get("byteOffset"), 4*n)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&frames[0])), 4*n), view) //nolint:gosec // frames' own bytes, little-endian as wasm is
		r.AudioIn(frames)
		return nil
	}))
}

// webGL is linedraw's WebGL with the calls canvasrack.GL adds.
type webGL struct {
	*linedraw.WebGL
	gl    js.Value
	bytes js.Value // an upload's bytes, grown as needed
}

// The WebGL 2 enums used here, from its specification.
const (
	wglColorBufferBit   = 0x4000
	wglTexture2D        = 0x0DE1
	wglTexture0         = 0x84C0
	wglRGBA             = 0x1908
	wglRGBA8            = 0x8058
	wglUnsignedByte     = 0x1401
	wglNearest          = 0x2600
	wglClampToEdge      = 0x812F
	wglTextureMinFilter = 0x2801
	wglTextureMagFilter = 0x2800
	wglTextureWrapS     = 0x2802
	wglTextureWrapT     = 0x2803
	wglUnpackAlignment  = 0x0CF5
	wglFramebuffer      = 0x8D40
	wglColorAttachment0 = 0x8CE0
)

func (w *webGL) Viewport(x, y, width, height int) { w.gl.Call("viewport", x, y, width, height) }

func (w *webGL) Clear(r, g, b, a float32) {
	w.gl.Call("clearColor", r, g, b, a)
	w.gl.Call("clear", wglColorBufferBit)
}

func (w *webGL) TextureAlloc(t any, width, height int) {
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("texImage2D", wglTexture2D, 0, wglRGBA8, width, height, 0, wglRGBA, wglUnsignedByte, js.Null())
	gl.Call("texParameteri", wglTexture2D, wglTextureMinFilter, wglNearest)
	gl.Call("texParameteri", wglTexture2D, wglTextureMagFilter, wglNearest)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapS, wglClampToEdge)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapT, wglClampToEdge)
}

func (w *webGL) TextureSubUpload(t any, x, y, width, height int, rgba []byte) {
	n := 4 * width * height
	if n <= 0 || len(rgba) < n {
		return
	}
	if !w.bytes.Truthy() || w.bytes.Get("length").Int() < n {
		w.bytes = js.Global().Get("Uint8Array").New(max(n, 1<<20))
	}
	view := w.bytes.Call("subarray", 0, n)
	js.CopyBytesToJS(view, rgba[:n])
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("pixelStorei", wglUnpackAlignment, 4)
	gl.Call("texSubImage2D", wglTexture2D, 0, x, y, width, height, wglRGBA, wglUnsignedByte, view)
}

// The canvas's input: pointer and key events on the canvas alone, turned
// into the panel's own (glterm's).

// inputBind listens to the canvas's pointer, wheel and key events.
func inputBind(canvas js.Value, r *canvasrack.Rack) {
	canvas.Set("tabIndex", 0)
	on := func(name string, passive bool, f func(e js.Value)) {
		opt := js.Global().Get("Object").New()
		opt.Set("passive", passive)
		canvas.Call("addEventListener", name, js.FuncOf(func(_ js.Value, args []js.Value) any {
			f(args[0])
			return nil
		}), opt)
	}
	scale := func() float32 {
		dpr := float32(js.Global().Get("devicePixelRatio").Float())
		return max(dpr, 1e-3)
	}
	held := glterm.ButtonNone
	pointer := func(e js.Value, action glterm.Action, button glterm.Button) {
		s := scale()
		r.Event(glterm.TabSurfaceEvent{Kind: glterm.TabSurfacePointer, Mouse: glterm.MouseEvent{
			X: float32(e.Get("offsetX").Float()) * s, Y: float32(e.Get("offsetY").Float()) * s,
			Button: button, Action: action, Mods: modsOf(e),
		}})
	}
	// A finger is the rack's (Rack.Touch), which makes two of them a pinch.
	touch := func(e js.Value, phase canvasrack.TouchPhase) bool {
		if e.Get("pointerType").String() != "touch" {
			return false
		}
		s := scale()
		r.Touch(e.Get("pointerId").Int(), phase, float32(e.Get("offsetX").Float())*s, float32(e.Get("offsetY").Float())*s)
		return true
	}
	on("pointerdown", false, func(e js.Value) {
		canvas.Call("focus")
		canvas.Call("setPointerCapture", e.Get("pointerId"))
		if touch(e, canvasrack.TouchDown) {
			e.Call("preventDefault")
			return
		}
		held = buttonOf(e.Get("button").Int())
		pointer(e, glterm.Press, held)
		e.Call("preventDefault")
	})
	on("pointermove", true, func(e js.Value) {
		if !touch(e, canvasrack.TouchMove) {
			pointer(e, glterm.Move, held)
		}
	})
	on("pointerup", true, func(e js.Value) {
		if touch(e, canvasrack.TouchUp) {
			return
		}
		pointer(e, glterm.Release, buttonOf(e.Get("button").Int()))
		held = glterm.ButtonNone
	})
	on("pointercancel", true, func(e js.Value) { touch(e, canvasrack.TouchUp) })
	on("contextmenu", false, func(e js.Value) { e.Call("preventDefault") })
	on("wheel", false, func(e js.Value) {
		e.Call("preventDefault")
		dy := e.Get("deltaY").Float()
		if dy == 0 {
			return
		}
		button := glterm.WheelDown
		if dy < 0 {
			button = glterm.WheelUp
		}
		px := math.Abs(dy)
		switch e.Get("deltaMode").Int() {
		case 1: // lines
			px *= 16
		case 2: // pages
			px *= 400
		}
		s := scale()
		r.Event(glterm.TabSurfaceEvent{Kind: glterm.TabSurfacePointer, Mouse: glterm.MouseEvent{
			X: float32(e.Get("offsetX").Float()) * s, Y: float32(e.Get("offsetY").Float()) * s,
			Button: button, Action: glterm.Press, Mods: modsOf(e), Scroll: float32(px) * s,
		}})
	})
	on("keydown", false, func(e js.Value) {
		k, ok := keyOf(e)
		if !ok {
			return
		}
		if !e.Get("ctrlKey").Bool() && !e.Get("metaKey").Bool() {
			e.Call("preventDefault")
		}
		r.Event(glterm.TabSurfaceEvent{Kind: glterm.TabSurfaceKey, Key: k})
	})
	on("keyup", true, func(e js.Value) {
		if k, ok := keyOf(e); ok {
			r.Event(glterm.TabSurfaceEvent{Kind: glterm.TabSurfaceKeyRelease, Key: k})
		}
	})
}

// buttonOf is a PointerEvent's button.
func buttonOf(b int) glterm.Button {
	switch b {
	case 0:
		return glterm.ButtonLeft
	case 1:
		return glterm.ButtonMiddle
	case 2:
		return glterm.ButtonRight
	}
	return glterm.ButtonNone
}

// modsOf is the modifier keys an event says are held.
func modsOf(e js.Value) glterm.Mods {
	var m glterm.Mods
	if e.Get("shiftKey").Bool() {
		m |= glterm.Shift
	}
	if e.Get("ctrlKey").Bool() {
		m |= glterm.Ctrl
	}
	if e.Get("altKey").Bool() {
		m |= glterm.Alt
	}
	if e.Get("metaKey").Bool() {
		m |= glterm.Meta
	}
	return m
}

// namedKeys are KeyboardEvent.key's names for the keys glterm names.
var namedKeys = map[string]glterm.Key{
	"Enter": glterm.KeyEnter, "Escape": glterm.KeyEscape, "Backspace": glterm.KeyBackspace,
	"Tab": glterm.KeyTab, "Insert": glterm.KeyInsert, "Delete": glterm.KeyDelete,
	"Home": glterm.KeyHome, "End": glterm.KeyEnd, "PageUp": glterm.KeyPageUp, "PageDown": glterm.KeyPageDown,
	"ArrowLeft": glterm.KeyLeft, "ArrowUp": glterm.KeyUp, "ArrowRight": glterm.KeyRight, "ArrowDown": glterm.KeyDown,
	"F1": glterm.KeyF1, "F2": glterm.KeyF2, "F3": glterm.KeyF3, "F4": glterm.KeyF4,
	"F5": glterm.KeyF5, "F6": glterm.KeyF6, "F7": glterm.KeyF7, "F8": glterm.KeyF8,
	"F9": glterm.KeyF9, "F10": glterm.KeyF10, "F11": glterm.KeyF11, "F12": glterm.KeyF12,
}

// keyOf is a KeyboardEvent as glterm's key: a named key, or one character.
// With Alt, the key's character on the keyboard's own layout (code), as a
// native window gives it.
func keyOf(e js.Value) (glterm.KeyEvent, bool) {
	name := e.Get("key").String()
	mods := modsOf(e)
	if k, ok := namedKeys[name]; ok {
		return glterm.KeyEvent{Key: k, Mods: mods}, true
	}
	rs := []rune(name)
	if len(rs) != 1 {
		return glterm.KeyEvent{}, false
	}
	ch := rs[0]
	if mods&glterm.Alt != 0 {
		if code := e.Get("code").String(); len(code) == 4 && code[:3] == "Key" {
			ch = rune(code[3] + 'a' - 'A')
		} else if len(code) == 6 && code[:5] == "Digit" {
			ch = rune(code[5])
		}
	}
	return glterm.KeyEvent{Rune: ch, Mods: mods}, true
}

// audioOutMax is the most frames one call of audioOutGlobal gives, a
// second at 48 kHz.
const audioOutMax = 48000

// audioOutBind gives the page chaosrackAudioOut: n frames of the rack's
// sound out, as a Float32Array of interleaved stereo frames. The page plays
// them; this package never touches Web Audio.
func audioOutBind(r *canvasrack.Rack) {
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
		r.AudioOut(frames)
		view := g.Get("Uint8Array").New(out.Get("buffer"), 0, 8*n)
		js.CopyBytesToJS(view, unsafe.Slice((*byte)(unsafe.Pointer(&frames[0])), 8*n)) //nolint:gosec // frames' own bytes, little-endian as wasm is
		return out
	}))
}

func (w *webGL) FramebufferNew(t any) any {
	fb := w.gl.Call("createFramebuffer")
	w.gl.Call("bindFramebuffer", wglFramebuffer, fb)
	w.gl.Call("framebufferTexture2D", wglFramebuffer, wglColorAttachment0, wglTexture2D, t.(js.Value), 0)
	return fb
}

func (w *webGL) FramebufferBind(fb any) {
	if fb == nil {
		w.gl.Call("bindFramebuffer", wglFramebuffer, js.Null())
		return
	}
	w.gl.Call("bindFramebuffer", wglFramebuffer, fb.(js.Value))
}

func (w *webGL) Uniform2f(l any, a, b float32) { w.gl.Call("uniform2f", l.(js.Value), a, b) }
