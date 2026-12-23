//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// keyArp is the arpeggiator at work: the keys held for it, and its clock.
type keyArp struct {
	held map[int]bool
	next float64 // audio time of its next note, 0 before the first
	step int     // which note of the round that is
}

// arpSet takes a setting of the arpeggiator's. Its mode lets go of what is
// held, since the keys held for it make no sound of their own.
func (k *keyboard) arpSet(a keysynth.Arp) {
	if a.On() != synth.Arp.On() {
		k.allOff()
	}
	synth.Arp = a
}

// arpHold holds midi for the arpeggiator, and arpDrop lets it go.
func (k *keyboard) arpHold(midi int) {
	if k.arp.held == nil {
		k.arp.held = map[int]bool{}
	}
	k.arp.held[midi] = true
}

func (k *keyboard) arpDrop(midi int) { delete(k.arp.held, midi) }

// arpTick runs every frame from the render loop: it starts the held keys'
// notes a moment ahead on the audio clock. While the Matrix runs they fall
// on its beat, and sixteenths swing as its do.
func (k *keyboard) arpTick() {
	a := &k.arp
	if !synth.Arp.On() || len(a.held) == 0 || !k.ctx.Truthy() {
		a.next, a.step = 0, 0
		return
	}
	held := make([]int, 0, len(a.held))
	for m := range a.held {
		held = append(held, m)
	}
	notes := synth.Arp.Notes(held)
	now := k.ctx.Get("currentTime").Float()
	dur := synth.Arp.StepSeconds(tm.bpm())
	beat, running := tm.beat(now)
	if a.next < now-0.5 {
		a.next = now + 0.01
		if running {
			a.next += dur / 2 // the next step of its grid, not the last
		}
	}
	for a.next < now+tmLookah {
		at, k16 := a.next, a.step
		if running {
			at, k16 = keysynth.ArpAlign(a.next, beat, dur)
			a.next = at
		}
		if synth.Arp.Rate == keysynth.ArpRateSixteenths {
			at += rhythm.SwingDelay(k16, dom.Num(dom.Doc.Call("getElementById", "tm-swing")), dur)
		}
		at = max(at, now)
		m := notes[a.step%len(notes)]
		k.strike(k.ctx, m, at, 1).release(at+dur*keysynth.ArpGate, false)
		k.timedAdd(m, at, dur*keysynth.ArpGate)
		loops.passed(m, at, dur*keysynth.ArpGate, 1)

		a.next += dur
		a.step++
	}
}
