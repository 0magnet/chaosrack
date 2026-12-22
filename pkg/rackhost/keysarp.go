package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// keyArp is the arpeggiator at work on the Keys, as the page's is
// (keysarp_js.go): the keys held for it, and its clock.
type keyArp struct {
	held map[int]bool
	next float64 // the bank's sample of its next note, less than 0 before the first
	step int     // which note of the round that is
	// The Matrix's clock, which it keeps: the tempo, the swing, and while
	// the loop runs, the bank's sample of a beat of it.
	bpm, swing, beat float64
	running          bool
}

// arpClock gives the arpeggiator the Matrix's clock, before either renders.
func (k *keyBank) arpClock(m *matrix) {
	a := &k.arp
	a.bpm, a.swing, a.running = m.bpm, m.swing, m.playing()
	stepLen := m.stepSeconds() * sampleRate
	a.beat = float64(k.clock) + m.until - float64(m.step%rhythm.GridPerBeat)*stepLen
}

// arpSet takes a setting of the arpeggiator's. Its mode lets go of what is
// held, since the keys held for it make no sound of their own.
func (k *keyBank) arpSet(a keysynth.Arp) {
	if a.On() != k.p.Arp.On() {
		for m := range k.held {
			k.up(m)
		}
		clear(k.arp.held)
		k.edits++
	}
	k.p.Arp = a
}

// arpRun strikes the held keys' notes that fall in the n samples about to
// be made.
func (k *keyBank) arpRun(n int) {
	a := &k.arp
	if !k.p.Arp.On() || len(a.held) == 0 {
		a.next, a.step = -1, 0
		return
	}
	held := make([]int, 0, len(a.held))
	for m := range a.held {
		held = append(held, m)
	}
	notes := k.p.Arp.Notes(held)
	dur := k.p.Arp.StepSeconds(a.bpm) * sampleRate
	if a.next < 0 {
		a.next = float64(k.clock)
		if a.running {
			a.next += dur / 2 // the next step of its grid, not the last
		}
	}
	for a.next < float64(k.clock+n) {
		at, k16 := a.next, a.step
		if a.running {
			at, k16 = keysynth.ArpAlign(a.next, a.beat, dur)
			a.next = at
		}
		if k.p.Arp.Rate == keysynth.ArpRateSixteenths {
			at += rhythm.SwingDelay(k16, a.swing, dur)
		}
		k.strike(notes[a.step%len(notes)], max(int(math.Round(at)), k.clock), 1, int(dur*keysynth.ArpGate))
		a.next += dur
		a.step++
	}
}
