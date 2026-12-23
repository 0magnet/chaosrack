//go:build js && wasm && !canvasonly

package audiosrc

// The two sends to modulation, MOD A and B, sample for sample with the rack's
// signal. Modulation itself only reads their latest window (ModWindow), which
// keeps no clock; the Quad Embedding draws them as axes beside RACK L and R,
// and an observation keeps them (busrecord_js.go).

// busSends is the sends as last drained, and what their return has delivered
// that is still to be used.
type busSends struct {
	l, r   []float32 // the last drain's, mixed
	fl, fr []float32
}

// busSendsSlack is how many samples of the return may wait: one frame's
// jitter. What piled up while nothing took it would delay all that follows.
const busSendsSlack = 2048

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
	retOn := false
	if ret := ready(b.ModReturn); ret != nil && b.ModReturnOn {
		b.tmpL, b.tmpR = grow(b.tmpL, busSendsSlack), grow(b.tmpR, busSendsSlack)
		for {
			got := ret.DrainStereo(b.tmpL, b.tmpR)
			s.fl = append(s.fl, b.tmpL[:got]...)
			s.fr = append(s.fr, b.tmpR[:got]...)
			if got < len(b.tmpL) || len(s.fl) > 1<<16 {
				break
			}
		}
		m := max(1, int(float64(n)*b.returnRate(ret)+0.5))
		drop := max(len(s.fl)-m-busSendsSlack, 0)
		if drop > 0 {
			drop = len(s.fl) - m
		}
		take := min(m, len(s.fl)-drop)
		b.mrtL, b.mrtR = grow(b.mrtL, n), grow(b.mrtR, n)
		resample(b.mrtL, s.fl[drop:drop+take], m)
		resample(b.mrtR, s.fr[drop:drop+take], m)
		s.fl = append(s.fl[:0], s.fl[drop+take:]...)
		s.fr = append(s.fr[:0], s.fr[drop+take:]...)
		retOn = true
	}
	s.l, s.r = grow(s.l, n), grow(s.r, n)
	b.mixInto(s.l, s.r, n, &b.ModMix, b.mrtL, b.mrtR, retOn)
}
