//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The first wave restarting the second, and the two multiplied
// (keysynth/wavepair.go), in the page's oscillators.

// keyCycles keeps the last waves made, one ctx's.
type keyCycles struct {
	ctx  js.Value
	made map[keyCycle]js.Value
}

type keyCycle struct {
	shape     string
	ratio     float64
	harmonics int
}

const keyCyclesFew = 24

var cycles keyCycles

// osc is an oscillator at hz, not started, whose wave goes round ratio times
// a turn. times is WaveHarmonics'.
func (c *keyCycles) osc(ctx js.Value, shape string, hz, ratio, times float64) js.Value {
	if !c.ctx.Equal(ctx) || len(c.made) == keyCyclesFew {
		c.ctx, c.made = ctx, map[keyCycle]js.Value{}
	}
	key := keyCycle{shape, ratio, keysynth.WaveHarmonics(hz, ctx.Get("sampleRate").Float(), times)}
	wave, ok := c.made[key]
	if !ok {
		cosines, sines := keysynth.WaveCycle(shape, ratio, key.harmonics)
		wave = ctx.Call("createPeriodicWave", float32sOf(cosines), float32sOf(sines), map[string]any{"disableNormalization": true})
		c.made[key] = wave
	}
	o := ctx.Call("createOscillator")
	o.Call("setPeriodicWave", wave)
	o.Get("frequency").Set("value", hz)
	return o
}

func float32sOf(x []float64) js.Value {
	out := make([]float32, len(x))
	for i, v := range x {
		out[i] = float32(v)
	}
	return float32ArrayOf(out)
}

// ringStart sounds a new note's two waves multiplied into to, from t0, the
// level as env has it.
func (v *keyVoice) ringStart(ctx js.Value, s *keysynth.Params, hz float64, env keysynth.Envelope, to js.Value) {
	times, level := ctx.Call("createGain"), ctx.Call("createGain")
	times.Get("gain").Set("value", 0)
	v.layer(level.Get("gain"), env)
	block := ctx.Call("createBiquadFilter")
	block.Set("type", "highpass")
	block.Get("frequency").Set("value", keysynth.FMBlockHz)
	block.Get("Q").Set("value", keysynth.FMBlockQ)
	waves := s.Waves(hz)
	first := cycles.osc(ctx, s.Shape, waves[0].Hz, 1, 2)
	second := cycles.osc(ctx, s.Shape, waves[1].Hz, max(s.SyncRatio(), 1), 2)
	first.Call("connect", times)
	second.Call("connect", times.Get("gain"))
	times.Call("connect", level)
	level.Call("connect", block)
	block.Call("connect", to)
	for _, o := range []js.Value{first, second} {
		o.Call("start", env.At)
		v.srcs = append(v.srcs, o)
	}
}
