//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/listen"
)

// wavRecorder is the Record module's sound take: what the speakers play, as it
// is, in a WAV file.
type wavRecorder struct {
	on    bool
	tap   js.Value // a tap like an observation's, of its own (observe_js.go)
	stop  js.Value // the timer that ends a long take, and what it calls
	ended js.Func
}

var wavRec wavRecorder

// press starts a take, or ends the one running.
func (w *wavRecorder) press() {
	if w.on {
		w.end()
		return
	}
	ctx := mixAcquire()
	if !ctx.Truthy() || !ctx.Get("audioWorklet").Truthy() {
		if ctx.Truthy() {
			mixRelease()
		}
		dom.Doc.Call("getElementById", "rec-log").Set("textContent", "no sound here")
		return
	}
	if !w.tap.Truthy() {
		w.tap = observeObject().Call("another")
	}
	w.tap.Call("start", ctx, speakers.into(ctx))
	recmod.noteTakeStart()
	w.show(true)
	if !w.ended.Truthy() {
		w.ended = js.FuncOf(func(js.Value, []js.Value) any {
			w.end()
			return nil
		})
	}
	w.stop = js.Global().Call("setTimeout", w.ended, RecWAVSecondsMost*1000)
}

// end saves the take, if one runs.
func (w *wavRecorder) end() {
	if !w.on {
		return
	}
	w.show(false)
	js.Global().Call("clearTimeout", w.stop)
	take := w.tap.Call("stop")
	mixRelease()
	pcm := take.Get("pcm")
	size := pcm.Get("length").Int()
	if size == 0 {
		dom.Doc.Call("getElementById", "rec-log").Set("textContent", take.Get("err"))
		return
	}
	head := js.Global().Get("Uint8Array").New(44)
	js.CopyBytesToJS(head, listen.WAVHead(size/4, 2, take.Get("rate").Int()))
	saveBlob(js.Global().Get("Blob").New([]any{head, pcm}, map[string]any{"type": "audio/wav"}), "wav")
}

func (w *wavRecorder) show(on bool) {
	w.on = on
	dom.Doc.Call("getElementById", "rec-wav-btn").Get("classList").Call("toggle", "armed", on)
}
