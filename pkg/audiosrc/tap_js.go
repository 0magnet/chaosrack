//go:build js && wasm && !canvasonly

package audiosrc

import "syscall/js"

// NewTap captures node, a stereo node in the audio context ctx, the way
// NewMic captures a microphone. What a rack built in Web Audio needs to hear
// its own instruments the way it hears the capture — the Mixer's return.
//
// The tap listens through a node of its own, so closing it lets go of node
// without disconnecting anything else from it.
func NewTap(ctx, node js.Value) Source {
	m := &micSource{opts: MicOptions{RingSize: DefaultRingSize}, ringL: newRing(DefaultRingSize)}
	m.audioCtx = ctx
	m.sampleRate = ctx.Get("sampleRate").Int()
	m.channels = 2
	m.src = ctx.Call("createGain")
	node.Call("connect", m.src)
	m.unpatch = func() { node.Call("disconnect", m.src) }
	m.capture()
	return m
}
