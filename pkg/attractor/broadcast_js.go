//go:build js && wasm && !canvasonly

package attractor

// ?broadcast=PATH sends the picture and the speakers' sound to the server
// that served the page, as WebM over a WebSocket at PATH, for chaosrack stream
// to encode and push to an RTMP server (pkg/server/broadcast.go). It is the
// Record module's MediaRecorder take, sent as it is made instead of saved.
//
// The socket is the session. When the server closes it, because its encoder
// or the RTMP connection stopped, the recorder stops too, and the next socket
// starts a new one, so every session begins with a WebM header.

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// broadcastRetry is how long the page waits to open the socket again after
// it closes. The server paces the retries itself, by refusing them.
const broadcastRetry = 1000

// broadcastSlice is how many milliseconds of the take each message carries.
const broadcastSlice = 100

// broadcaster is the page's side of a broadcast: its own recorder, socket
// and the callbacks they hold.
type broadcaster struct {
	path     string
	fps      int
	rec      canvasRecorder // for its sound
	socket   js.Value
	recorder js.Value
	funcs    []js.Func // the socket's and the recorder's, freed with them
	retry    js.Func

	// The feed is a canvas of the broadcast's own that the model's canvas
	// is copied into every frame. Captured directly, the model's canvas
	// gave no more frames after the page switched to the XY scope, so the
	// stream froze; the copy gives one every frame whatever the model does.
	feed    js.Value
	feedCtx js.Value
	feedFn  js.Func
	feedOn  bool
	feedDue bool // a frame is asked for
}

var broadcast broadcaster

// broadcastBoot starts a broadcast when the page was opened with ?broadcast.
func broadcastBoot() {
	broadcast.path = queryParam("broadcast")
	if broadcast.path == "" {
		return
	}
	broadcast.fps = 60
	if n, err := strconv.Atoi(queryParam("broadcast-fps")); err == nil && n > 0 && n <= 60 {
		broadcast.fps = n
	}
	broadcast.connect()
}

// broadcastURL is the socket's address on the page's own server.
func broadcastURL(path string) string {
	loc := js.Global().Get("location")
	scheme := "ws://"
	if loc.Get("protocol").String() == "https:" {
		scheme = "wss://"
	}
	return scheme + loc.Get("host").String() + path
}

func (b *broadcaster) funcOf(fn func(js.Value, []js.Value) any) js.Func {
	f := js.FuncOf(fn)
	b.funcs = append(b.funcs, f)
	return f
}

func (b *broadcaster) connect() {
	ws := js.Global().Get("WebSocket").New(broadcastURL(b.path))
	ws.Set("binaryType", "arraybuffer")
	b.socket = ws
	ws.Set("onopen", b.funcOf(func(js.Value, []js.Value) any {
		b.start(ws)
		return nil
	}))
	ws.Set("onclose", b.funcOf(func(js.Value, []js.Value) any {
		b.stop()
		if !b.retry.Truthy() {
			b.retry = js.FuncOf(func(js.Value, []js.Value) any {
				b.release()
				b.connect()
				return nil
			})
		}
		js.Global().Call("setTimeout", b.retry, broadcastRetry)
		return nil
	}))
}

// feedStart sizes the feed to the model's canvas and copies that canvas,
// with the near half when the model is split, into it every frame.
func (b *broadcaster) feedStart(canvas js.Value) js.Value {
	if !b.feed.Truthy() {
		b.feed = dom.Doc.Call("createElement", "canvas")
		b.feedCtx = b.feed.Call("getContext", "2d", map[string]any{"alpha": false})
		b.feedFn = js.FuncOf(func(js.Value, []js.Value) any {
			b.feedDue = false
			if !b.feedOn {
				return nil
			}
			main := modelCanvas()
			w, h := b.feed.Get("width").Float(), b.feed.Get("height").Float()
			b.feedCtx.Set("fillStyle", "#000000")
			b.feedCtx.Call("fillRect", 0, 0, w, h)
			if mw, mh := main.Get("width").Float(), main.Get("height").Float(); mw > 0 && mh > 0 {
				b.feedCtx.Call("drawImage", near.captureCanvas(main), 0, 0, mw, mh, 0, 0, w, h)
			}
			// The caption is DOM over the stage, which a canvas does not hold.
			captionPaint(b.feedCtx, w, h)
			b.feedAsk()
			return nil
		})
	}
	b.feed.Set("width", max(2, canvas.Get("width").Int()))
	b.feed.Set("height", max(2, canvas.Get("height").Int()))
	b.feedOn = true
	b.feedAsk()
	return b.feed
}

// feedAsk asks for the next frame, unless one is already asked for.
func (b *broadcaster) feedAsk() {
	if !b.feedDue {
		b.feedDue = true
		js.Global().Call("requestAnimationFrame", b.feedFn)
	}
}

// start records the picture and the sound and sends each slice to ws.
func (b *broadcaster) start(ws js.Value) {
	canvas := modelCanvas()
	mr := js.Global().Get("MediaRecorder")
	if !canvas.Truthy() || !mr.Truthy() {
		ws.Call("close", 4000, "no canvas or no MediaRecorder")
		return
	}
	feed := b.feedStart(canvas)
	stream := feed.Call("captureStream", b.fps)
	b.rec.audioAttach(stream)
	opts := js.Global().Get("Object").New()
	// VP8 costs the page the least to encode, and the server encodes again
	// for the RTMP server anyway.
	for _, mime := range []string{"video/webm;codecs=vp8,opus", "video/webm;codecs=vp9,opus", "video/webm"} {
		if mr.Call("isTypeSupported", mime).Truthy() {
			opts.Set("mimeType", mime)
			break
		}
	}
	// Generous, because it only crosses loopback: the server's encoder
	// should not be handed the artifacts of a starved first encode.
	opts.Set("videoBitsPerSecond", 2*recBitrate(feed, b.fps))
	opts.Set("audioBitsPerSecond", 192_000)
	b.recorder = mr.New(stream, opts)
	b.recorder.Set("ondataavailable", b.funcOf(func(_ js.Value, a []js.Value) any {
		if d := a[0].Get("data"); d.Get("size").Int() > 0 && ws.Get("readyState").Int() == 1 {
			ws.Call("send", d)
		}
		return nil
	}))
	b.recorder.Call("start", broadcastSlice)
}

func (b *broadcaster) stop() {
	if b.recorder.Truthy() && b.recorder.Get("state").String() != "inactive" {
		// The last slice would come after its callback is freed.
		b.recorder.Set("ondataavailable", js.Null())
		b.recorder.Call("stop")
	}
	b.recorder = js.Undefined()
	// feedFn is kept: a frame it asked for may still be due.
	b.feedOn = false
	b.rec.audioDetach()
}

// release frees the callbacks of the socket that closed. It runs from the
// retry's timer, after the last of them has been called.
func (b *broadcaster) release() {
	for _, f := range b.funcs {
		f.Release()
	}
	b.funcs = nil
}
