package outline

import (
	"math"

	"github.com/0magnet/go-dsp/fft"
)

// Wave is a cycle ready to be read at any pitch: tables of it with fewer and
// fewer harmonics, half an octave apart, so that a note reads one whose
// highest is still under half the sample rate. Between two of them it fades,
// so that a pitch that bends does not step.
type Wave struct {
	loud  Loudness
	note  float64
	bands []waveBand
	// to is what MORPH goes to, nil for one outline alone, and pair the loudness
	// on the way.
	to   *Wave
	pair *PairLoudness
}

// waveBand is the cycle with its first harmonics, that many of them.
type waveBand struct {
	harmonics float64
	at        [][3]float32 // one place more at each end than it has round, for the curve between
}

const (
	waveFiner = 16  // places to a turn of the highest harmonic
	waveLeast = 256 // places in the smallest table
	waveUnder = 0.98
)

// NewWave is c's.
func NewWave(c *Cycle) *Wave {
	w := &Wave{loud: c.Loudness(), note: float64(max(c.Note, 1))}
	for k := float64(len(c.Harmonics)); ; k /= math.Sqrt2 {
		n := int(math.Round(k))
		if n < 1 {
			return w
		}
		if len(w.bands) > 0 && w.bands[len(w.bands)-1].harmonics == float64(n) {
			continue
		}
		w.bands = append(w.bands, waveBandOf(c, n))
	}
}

// NewWavePair is from's wave with to's, as Toward has it, for MORPH to go to.
func NewWavePair(from, to *Cycle) *Wave {
	w := NewWave(from)
	w.to, w.pair = NewWave(to), NewPairLoudness(from, to)
	return w
}

func (w *Wave) paired() bool { return w != nil && w.to != nil }

// reaches is where a note at hz reads w, and the outline MORPH goes to.
func (w *Wave) reaches(hz, rate float64) (from, to waveReach) {
	from = w.reach(hz, rate)
	if w.to != nil {
		to = w.to.reach(hz, rate)
	}
	return from, to
}

// read is the wave where the note's own pitch has gone round turns times, way
// being how much there is of each of a wave that is two.
func (w *Wave) read(from, to *waveReach, m *Mix, way *[2]float64, turns float64) (l, r float64) {
	x := turns / w.note
	l, r = from.read(m, x-math.Floor(x))
	if w.to == nil {
		return l, r
	}
	x = turns / w.to.note
	l1, r1 := to.read(m, x-math.Floor(x))
	return l*way[0] + l1*way[1], r*way[0] + r1*way[1]
}

func waveBandOf(c *Cycle, harmonics int) waveBand {
	n := waveLeast
	for n < waveFiner*harmonics {
		n *= 2
	}
	// Two real series to a transform: x beside y, then z alone.
	var out [2][]complex128
	for i, pair := range [2][2]int{{0, 1}, {2, 2}} {
		bins := make([]complex128, n)
		for k, h := range c.Harmonics[:harmonics] {
			a, b := h[pair[0]], h[pair[1]]
			if i == 1 {
				b = 0
			}
			conj := func(x complex128) complex128 { return complex(real(x), -imag(x)) }
			bins[k+1] = (a + 1i*b) * complex(float64(n)/2, 0)
			bins[n-k-1] = (conj(a) + 1i*conj(b)) * complex(float64(n)/2, 0)
		}
		out[i] = fft.IFFT(bins)
	}
	b := waveBand{harmonics: float64(harmonics), at: make([][3]float32, n+3)}
	for i := range b.at {
		j := (i - 1 + n) % n
		b.at[i] = [3]float32{float32(real(out[0][j])), float32(imag(out[0][j])), float32(real(out[1][j]))}
	}
	return b
}

// read is the band at turn, 0 to 1, on a cubic through the four places round
// it, once across and once up as m has it.
func (b *waveBand) read(m *Mix, turn float64) (l, r float64) {
	x := turn * float64(len(b.at)-3)
	i := min(int(x), len(b.at)-4)
	f := x - float64(i)
	f1, f2, f3 := f+1, f-1, f-2
	w := [4]float64{-f * f2 * f3 / 6, f1 * f2 * f3 / 2, -f1 * f * f3 / 2, f1 * f * f2 / 6}
	var p Point
	for k, y := range b.at[i : i+4] {
		p[0] += w[k] * float64(y[0])
		p[1] += w[k] * float64(y[1])
		p[2] += w[k] * float64(y[2])
	}
	return m.Of(p)
}

// waveReach is where a note reads a wave: a band, and how much of the next one
// down is in it.
type waveReach struct {
	band, next *waveBand
	fade       float64
}

// reach is where a note at hz reads w, at rate samples a second.
func (w *Wave) reach(hz, rate float64) waveReach {
	room := waveUnder * rate / 2 / max(hz/w.note, 1e-9)
	for i := range w.bands {
		b := &w.bands[i]
		if b.harmonics > room {
			continue
		}
		if i == 0 || i == len(w.bands)-1 {
			return waveReach{band: b, next: b}
		}
		up := w.bands[i-1].harmonics
		return waveReach{b, &w.bands[i+1], math.Log(up/room) / math.Log(up/b.harmonics)}
	}
	return waveReach{} // higher than anything heard
}

func (a *waveReach) read(m *Mix, turn float64) (l, r float64) {
	if a.band == nil {
		return 0, 0
	}
	l, r = a.band.read(m, turn)
	if a.fade > 0 {
		l1, r1 := a.next.read(m, turn)
		l += (l1 - l) * a.fade
		r += (r1 - r) * a.fade
	}
	return l, r
}
