//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// The single shared AudioContext. Before this file, five features each built
// (and tore down) a private context: Model Out, the replayed capture, the
// test tone, the function generators, and microphone capture. Browsers cap
// concurrent AudioContexts (each costs an audio thread), and the per-feature
// close/recreate churn made the autoplay policy a per-feature battle. Now:
// one lazily-created context that is never closed. A feature acquires a
// named lease and builds its own subgraph; the context suspends only while
// nobody holds a lease.

var (
	sharedAudioCtx js.Value
	audioCtxUsers  = map[string]bool{}
)

// audioCtxRef returns the shared context, creating it on first use.
// Undefined when Web Audio is unavailable.
func audioCtxRef() js.Value {
	if !sharedAudioCtx.Truthy() {
		if !rackPowered() {
			return js.Undefined() // a new one would run
		}
		ctor := js.Global().Get("AudioContext")
		if !ctor.Truthy() {
			ctor = js.Global().Get("webkitAudioContext")
		}
		if !ctor.Truthy() {
			return js.Undefined()
		}
		own.say(audiosrc.OwnStarting) // it runs by itself after a click
		sharedAudioCtx = ctor.New()
		own.watch(sharedAudioCtx)
	}
	return sharedAudioCtx
}

// acquireAudioCtx registers user as an active subgraph and returns the
// (resumed) shared context. First call should happen inside a user-gesture
// handler so the autoplay policy lets the context start. A rack without power
// has no sound, as a browser without Web Audio has none.
func acquireAudioCtx(user string) js.Value {
	if !rackPowered() {
		return js.Undefined()
	}
	ctx := audioCtxRef()
	if ctx.Truthy() {
		audioCtxUsers[user] = true
		if s := ctx.Get("state"); s.Type() == js.TypeString && s.String() != "running" {
			own.say(audiosrc.OwnStarting)
		}
		ctx.Call("resume")
	}
	return ctx
}

// releaseAudioCtx drops user's lease; when the last lease goes, the context
// suspends (never closes — subgraphs stay valid for the next resume).
func releaseAudioCtx(user string) {
	delete(audioCtxUsers, user)
	if len(audioCtxUsers) == 0 && sharedAudioCtx.Truthy() {
		own.say(audiosrc.OwnStopping)
		sharedAudioCtx.Call("suspend")
	}
}
