//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// The Mixer's rows as they are with the capture hearing the page's own
// speakers, made in Web Audio as one signal (audiosrc.Bus.Whole). A source
// with a pin of its own on a row is there by that pin alone, and any other is
// there as the capture's pins have what the speakers play of it. It is made
// when a source would first be on a row twice.

// mixWhole is the pairs of rows, RACK's and MOD's.
var mixWhole struct {
	pair [2]js.Value
	tap  [2]audiosrc.Source
	// send is each source's gains on each row, from its left and its right,
	// made when first above 0.
	send [mixRows][][2]js.Value
	// stream is the radio's node, which only the capture carries, its two
	// sides, and their gains.
	stream, streamSides js.Value
	streamSend          [mixRows][2]js.Value
}

// mixCapturePins are row's pins to the capture's two sides.
func mixCapturePins(row int) [2]float32 {
	return [2]float32{mixer.pin[row][mixSrcIndex("cl")], mixer.pin[row][mixSrcIndex("cr")]}
}

// mixPairRepeats reports whether some source would be twice on either row of
// a pair, RACK's 0 and MOD's 1.
func mixPairRepeats(pair int) bool {
	for r := mixRackL + 2*pair; r < mixRackL+2*pair+2; r++ {
		capture := mixCapturePins(r)
		for s := range mixSources {
			if !mixSources[s].noSpk && MixRepeats(mixer.pin[r][s], [2]float32{mixer.pin[mixSpkL][s], mixer.pin[mixSpkR][s]}, capture) {
				return true
			}
		}
	}
	return false
}

// mixWholeGain is source s's gain on row r from its side c.
func mixWholeGain(r, s, c int) float32 {
	own := mixer.pin[r][s]
	if own == 0 {
		return mixCapturePins(r)[c] * mixer.pin[mixSpkL+c][s]
	}
	dealt := mixSpread.on && mixSources[s].key == "ky" // the buses bring it
	if c != r%2 || mixSources[s].in >= 0 || dealt {
		return 0
	}
	return own
}

// mixWholeSync has the bus read the rows made whole while a source would be on
// one twice, and sets their gains.
func mixWholeSync() {
	if !mixOut.ctx.Truthy() {
		return
	}
	b := aud.rackBus()
	b.WholeOn, b.ModWholeOn = mixPairRepeats(0), mixPairRepeats(1)
	for pair, on := range [2]bool{b.WholeOn, b.ModWholeOn} {
		if on && !mixWhole.pair[pair].Truthy() {
			mixWholeBuild(pair)
		}
		if !mixWhole.pair[pair].Truthy() {
			continue
		}
		for r := mixRackL + 2*pair; r < mixRackL+2*pair+2; r++ {
			for s := range mixWhole.send[r] {
				if !mixOut.sides[s].Truthy() {
					continue
				}
				for c := range 2 {
					mixWholeSend(&mixWhole.send[r][s][c], mixOut.sides[s], c*(mixChannels(s)-1), r, mixWholeGain(r, s, c))
				}
			}
		}
	}
	b.Whole = func() audiosrc.Source { return mixWhole.tap[0] }
	b.ModWhole = func() audiosrc.Source { return mixWhole.tap[1] }
	mixWholeStream()
}

// mixWholeSend sets the gain at g, from output out of from to row r, making it
// if it has to be heard.
func mixWholeSend(g *js.Value, from js.Value, out, r int, gain float32) {
	if !g.Truthy() {
		if gain == 0 {
			return
		}
		*g = mixOut.ctx.Call("createGain")
		from.Call("connect", *g, out)
		g.Call("connect", mixWhole.pair[(r-mixRackL)/2], 0, r%2)
	}
	g.Get("gain").Set("value", gain)
}

// mixWholeBuild makes a pair and what the bus reads it with.
func mixWholeBuild(pair int) {
	at := mixOut.ctx.Call("createChannelMerger", 2)
	mixWhole.pair[pair] = at
	for r := mixRackL + 2*pair; r < mixRackL+2*pair+2; r++ {
		mixWhole.send[r] = make([][2]js.Value, len(mixSources))
	}
	mixWhole.tap[pair] = audiosrc.NewTap(mixOut.ctx, at)
	for c, send := range mixSpread.send {
		mixWholeSpread(c, send)
	}
}

// mixWholeSpread sends SPREAD's bus c to the row it goes to.
func mixWholeSpread(c int, send js.Value) {
	row := mixSpreadRow(c)
	if at := mixWhole.pair[(row-mixRackL)/2]; at.Truthy() && send.Truthy() {
		send.Call("connect", at, 0, row%2) // again is no second connection
	}
}

// mixWholeStream sends the radio's stream where the capture's pins say.
func mixWholeStream() {
	w := &mixWhole
	if n := audiosrc.StreamNode(aud.source); !n.Equal(w.stream) {
		w.stream, w.streamSides, w.streamSend = n, js.Undefined(), [mixRows][2]js.Value{}
	}
	if !w.stream.Truthy() {
		return
	}
	for r := mixRackL; r < mixRows; r++ {
		if !w.pair[(r-mixRackL)/2].Truthy() {
			continue
		}
		if !w.streamSides.Truthy() {
			w.streamSides = mixOut.ctx.Call("createChannelSplitter", 2)
			w.stream.Call("connect", w.streamSides)
		}
		for c, g := range mixCapturePins(r) {
			mixWholeSend(&w.streamSend[r][c], w.streamSides, c, r, g)
		}
	}
}
