//go:build js && wasm && !canvasonly

package audiosrc

// The two sends to modulation, MOD A and B, sample for sample with the rack's
// signal. Modulation itself only reads their latest window (ModWindow), which
// keeps no clock; the Quad Embedding draws them as axes beside RACK L and R,
// and an observation keeps them (busrecord_js.go).

// busSends is the sends as last drained, and what their return has delivered
// that is still to be used.
type busSends struct {
	l, r        []float32 // the last drain's, mixed
	back, whole busReturn
}

// sendsWanted reports whether the sends are to be made with every drain.
func (b *Bus) sendsWanted() bool { return b.SendsKept || b.rec.point == BusPointMod }

// Sends is MOD A and B over the samples the last DrainStereo gave, none
// unless SendsKept.
func (b *Bus) Sends() (l, r []float32) { return b.sends.l, b.sends.r }

// sendsMake makes the sends' n samples beside the rack's n just drained.
func (b *Bus) sendsMake(n int) {
	s := &b.sends
	if !b.sendsWanted() || n <= 0 {
		s.l, s.r = s.l[:0], s.r[:0]
		return
	}
	ret, mix := b.sendSources(ready(b.Capture))
	if ret != nil {
		q := &s.back
		if mix == &b.modWholeMix {
			q = &s.whole
		}
		q.take(ret, n, b.SampleRate(), &b.mrtL, &b.mrtR, &b.tmpL, &b.tmpR)
	}
	s.l, s.r = grow(s.l, n), grow(s.r, n)
	b.mixInto(s.l, s.r, n, mix, b.mrtL, b.mrtR, ret != nil)
}
