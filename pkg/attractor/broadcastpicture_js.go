//go:build js && wasm && !canvasonly

package attractor

import (
	"maps"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/ntsc"
)

// The Broadcast on the page: what the effects' script is told to send and receive
// before it puts the effects on (pictureeffects_js.go).

// broadcastRack is the module, and the broadcast as it runs.
type broadcastRack struct {
	numbers map[string]*float32
	decoder string
	on      bool

	air  ntsc.Air
	step js.Value // a Step on its way to the script
}

var broadcasts = func() broadcastRack {
	out := broadcastRack{numbers: map[string]*float32{}}
	for d := range moduleBroadcast.Controls {
		v := float32(d.Def)
		out.numbers[d.ID] = &v
	}
	return out
}()

// broadcastScript is the broadcast as a function of the effects' context.
func broadcastScript() js.Value { return js.Global().Get("Function").New("gl", ntsc.Script) }

// page is what the module does.
func (b *broadcastRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){}}
	for d := range moduleBroadcast.Controls {
		out.turned[d.ID] = func(v float64) {
			*b.numbers[d.ID] = float32(v)
			b.follow()
		}
	}
	out.picked[BroadcastDecoder] = func(v string) {
		b.decoder = v
		b.follow()
	}
	return out
}

// follow has the Mod matrix have rows for it while it is on.
func (b *broadcastRack) follow() {
	on := BroadcastUp(func(id string) string {
		if id == BroadcastDecoder {
			return b.decoder
		}
		return controlValue(offRound(float64(*b.numbers[id])))
	})
	if on != b.on {
		b.on, b.air = on, ntsc.Air{}
		modMxDestsFollow()
		video.barredSay()
	}
}

// next has a frame go by if it is time for one, with since how long it is after the one
// before it, and is the script's Step for it.
func (b *broadcastRack) next() (step js.Value, since float64, another bool) {
	if since, another = b.air.Next(frameNowMs / 1000); !another {
		return b.step, 0, false
	}
	over := maps.Collect(broadcastRouting.routed)
	s := BroadcastSettingsFrom(func(id string) float64 {
		if v, ok := over[id]; ok {
			return float64(v)
		}
		return float64(*b.numbers[id])
	}, b.decoder)
	numbers := s.Step(b.air.Frame)
	if !b.step.Truthy() {
		b.step = js.Global().Get("Float32Array").New(ntsc.StepCount)
	}
	b.step.Call("set", glctx.SliceToTypedArray(numbers[:]))
	return b.step, since, true
}
