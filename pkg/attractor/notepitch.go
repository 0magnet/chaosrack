package attractor

import "math"

// The note source: which pitch class is sounding along the trail, C at the
// bottom of the ramp and round to C again at the top.
//
// The pitch source beside it folds the spectral centroid, which is where the
// energy sits. That follows the timbre, and two instruments on one note are
// two colors. This one finds the period the sound repeats at, so a C is the
// color of C whoever plays it and in whatever octave.
//
// The period is found by the normalized square difference (P. McLeod and
// G. Wyvill, "A smarter way to find pitch", ICMC 2005). A chord repeats at
// the period its notes share, so it takes one color as well, its own but not
// always its root's.

const (
	// noteRate is about the rate the window is thinned to before the search,
	// whose cost goes with its square. Four samples of the highest note.
	noteRate = 8000
	// noteLowHz and noteHighHz are the range searched.
	noteLowHz, noteHighHz = 60, 2000
	// noteFrameSec is the stretch one reading is taken over: two and a half
	// cycles of the lowest note.
	noteFrameSec = 0.042
	// noteReadings is the most readings taken along a trail. The notes under
	// a trail change a few times across it at most.
	noteReadings = 6
	// noteClear is how nearly one cycle must repeat the last to be a note
	// rather than a noise, and notePick what share of the best repeat the
	// first good one needs: McLeod's k, which takes the note and not the
	// octave under it.
	noteClear, notePick = 0.6, 0.9
)

// notePitch is the detector: its scratch, and the last note it was sure of,
// which stands while there is none.
type notePitch struct {
	thin  []float32
	repet []float64
	held  float32
	heard bool
}

// fill writes the pitch class, 0..1 from C to C, under each slot of the
// trail w at rate sr.
func (p *notePitch) fill(w []float32, sr int, out []float32) {
	if len(out) == 0 {
		return
	}
	x, rate := p.thinned(w, sr)
	frame := int(noteFrameSec * rate)
	count := 1
	if len(x) > frame && frame > 0 {
		// Readings half a frame apart, as far as the budget goes.
		count = min(noteReadings, 1+2*(len(x)-frame)/frame)
	} else {
		frame = len(x)
	}
	var classes [noteReadings]float32
	for i := range count {
		from := 0
		if count > 1 {
			from = (len(x) - frame) * i / (count - 1)
		}
		if hz, ok := p.pitchOf(x[from:from+frame], rate); ok {
			c := math.Log2(hz / 440 * math.Pow(2, 9.0/12)) // octaves above C4
			p.held, p.heard = float32(c-math.Floor(c)), true
		}
		classes[i] = 0.5
		if p.heard {
			classes[i] = p.held
		}
	}
	for i := range out {
		// Each slot takes the reading centered nearest it.
		at := (float64(i) + 0.5) / float64(len(out)) * float64(len(x))
		k := 0
		if count > 1 {
			k = int(math.Round((at - float64(frame)/2) / float64(len(x)-frame) * float64(count-1)))
		}
		out[i] = classes[min(max(k, 0), count-1)]
	}
}

// thinned is w brought down to about noteRate, and the rate that is. Each
// sample is a triangle's worth, which keeps the overtones past the new rate
// from folding back onto the note.
func (p *notePitch) thinned(w []float32, sr int) ([]float32, float64) {
	by := max(sr/noteRate, 1)
	p.thin = p.thin[:0]
	for i := 0; i+2*by-1 <= len(w); i += by {
		sum := float32(0)
		for k := range by {
			sum += float32(k+1) * w[i+k]
		}
		for k := range by - 1 {
			sum += float32(by-1-k) * w[i+by+k]
		}
		p.thin = append(p.thin, sum/float32(by*by))
	}
	return p.thin, float64(sr) / float64(by)
}

// pitchOf is the frequency x repeats at, false for silence and noise.
func (p *notePitch) pitchOf(x []float32, rate float64) (float64, bool) {
	most := min(int(rate/noteLowHz)+2, len(x)/2)
	least := max(int(rate/noteHighHz), 2)
	if most <= least+2 {
		return 0, false
	}
	energy := 0.0
	for _, v := range x {
		energy += float64(v) * float64(v)
	}
	if energy < 1e-7*float64(len(x)) { // −70 dB
		return 0, false
	}
	// repet[lag] is 1 where the sound repeats exactly, −1 where it is upside
	// down.
	p.repet = p.repet[:0]
	both := 2 * energy
	for lag := range most + 1 {
		if lag > 0 {
			a, b := float64(x[lag-1]), float64(x[len(x)-lag])
			both -= a*a + b*b
		}
		var same float32
		ahead := x[lag:]
		for i, v := range ahead {
			same += v * x[i]
		}
		p.repet = append(p.repet, 2*float64(same)/max(both, 1e-12))
	}
	// The peaks after the curve has first gone below zero, one a hump.
	lag := 1
	for lag < most && p.repet[lag] > 0 {
		lag++
	}
	best := 0.0
	for l := max(lag, least); l < most; l++ {
		if p.repet[l] > p.repet[l-1] && p.repet[l] >= p.repet[l+1] {
			best = max(best, p.repet[l])
		}
	}
	if best < noteClear {
		return 0, false
	}
	for l := max(lag, least); l < most; l++ {
		if p.repet[l] <= p.repet[l-1] || p.repet[l] < p.repet[l+1] || p.repet[l] < notePick*best {
			continue
		}
		period := p.peakNear(l)
		// A short period is a few samples and its peak is read to a fraction
		// of one, so it is read again across as many cycles as fit.
		for cycles := 2; ; cycles++ {
			c := int(period*float64(cycles) + 0.5)
			if c+1 >= most || p.repet[c] < noteClear {
				break
			}
			for _, n := range []int{c - 1, c + 1} {
				if p.repet[n] > p.repet[c] {
					c = n
				}
			}
			if c+1 >= most {
				break
			}
			period = p.peakNear(c) / float64(cycles)
		}
		return rate / period, true
	}
	return 0, false
}

// peakNear is the lag of the peak at l, between samples: the top of the
// parabola through it and its neighbors.
func (p *notePitch) peakNear(l int) float64 {
	a, b, c := p.repet[l-1], p.repet[l], p.repet[l+1]
	d := a - 2*b + c
	if d >= 0 {
		return float64(l)
	}
	return float64(l) + max(-0.5, min(0.5, 0.5*(a-c)/d))
}
