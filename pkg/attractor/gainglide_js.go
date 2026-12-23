//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// gainGlideMark is where a node's parameter keeps the value it was last sent
// to.
const gainGlideMark = "chaosrackGlidesTo"

// gainGlide sends an audio parameter of a node to v within seconds: a level
// that jumps is heard as a click, and a knob being turned as a rasp. The
// first value is there at once.
func gainGlide(node js.Value, param string, v, seconds float64) {
	p := node.Get(param)
	was := p.Get(gainGlideMark)
	p.Set(gainGlideMark, v)
	switch {
	case was.IsUndefined():
		p.Set("value", v)
	case was.Float() != v:
		p.Call("setTargetAtTime", v, node.Get("context").Get("currentTime"), seconds)
	}
}

// gainSet is gainGlide of a gain node's level.
func gainSet(node js.Value, v float64) { gainGlide(node, "gain", v, keysynth.LevelGlideSeconds) }
