package keysynth

import (
	"math"
	"math/cmplx"
	"slices"
)

// What the wave layer's two oscillators do to each other: the first restarts
// the second every time it comes round, and the two multiplied.

const (
	// ringFull is the peak of the ring at RING's top, as WAVE's is 0.8.
	ringFull = 0.8
	// wavePairMost is how many harmonics such a wave has at most, and
	// wavePairTop how high they go, which leaves the note room to bend.
	wavePairMost = 1024
	wavePairTop  = 0.42
)

// WavePlain reports whether shape is one the two oscillators can be a pair in.
func WavePlain(shape string) bool {
	return shape == "sine" || shape == "triangle" || shape == "square" || shape == "sawtooth"
}

// SyncRatio is how many times the second oscillator goes round for each of the
// first, SYNC and DET2 up from it, or 0 when it runs free.
func (p *Params) SyncRatio() float64 {
	if p.Voicing.Sync <= 0 || !WavePlain(p.Shape) {
		return 0
	}
	return CentsRatio(100*p.Voicing.Sync + p.Det2)
}

// RingPeak is the level of the two multiplied.
func (p *Params) RingPeak() float64 {
	if !WavePlain(p.Shape) {
		return 0
	}
	return ringFull * p.Voicing.Ring
}

// WaveHarmonics is how many harmonics a wave at hz has at sr samples a second,
// and of times 2 one that is multiplied by another, whose sums must fit too: in
// quarter octaves, for the notes near each other to share a wave.
func WaveHarmonics(hz, sr, times float64) int {
	n := max(wavePairTop*sr/times/hz, 1)
	return min(int(math.Exp2(math.Floor(4*math.Log2(n))/4)), wavePairMost)
}

// WaveCycle is one turn of the first oscillator as the harmonics of shape gone
// round ratio times in it and cut off there: the cosines and the sines, whose
// first are the 0th. It has no offset. (Each is the integral of the wave, which
// is of straight pieces, by parts.)
func WaveCycle(shape string, ratio float64, harmonics int) (cosines, sines []float64) {
	cosines, sines = make([]float64, harmonics+1), make([]float64, harmonics+1)
	pieces := wavePieces(shape, ratio)
	type turning struct{ from, to, fromStep, toStep complex128 }
	turned := make([]turning, len(pieces))
	for i, p := range pieces {
		from, to := cmplx.Rect(1, -2*math.Pi*p.from), cmplx.Rect(1, -2*math.Pi*p.to)
		turned[i] = turning{from, to, from, to}
	}
	for k := 1; k <= harmonics; k++ {
		w := 2 * math.Pi * float64(k)
		var c complex128
		if shape == "sine" {
			c = (waveTurned(2*math.Pi*ratio-w) - waveTurned(-2*math.Pi*ratio-w)) / 2i
		}
		for i, p := range pieces {
			t := &turned[i]
			c += complex(0, 1/w)*(complex(p.end, 0)*t.to-complex(p.start, 0)*t.from) +
				complex((p.end-p.start)/(p.to-p.from)/(w*w), 0)*(t.to-t.from)
			t.from, t.to = t.from*t.fromStep, t.to*t.toStep
		}
		cosines[k], sines[k] = 2*real(c), -2*imag(c)
	}
	return cosines, sines
}

// waveTurned is the integral of e^(i·w·x) for x from 0 to 1.
func waveTurned(w float64) complex128 {
	if math.Abs(w) < 1e-9 {
		return 1
	}
	return (cmplx.Rect(1, w) - 1) / complex(0, w)
}

// wavePiece is a straight piece of a wave, from and to in turns of the first
// oscillator.
type wavePiece struct{ from, to, start, end float64 }

// wavePieces is shape gone round ratio times, as the plain waves are
// (rackhost's osc): none for the sine.
func wavePieces(shape string, ratio float64) (out []wavePiece) {
	var one []wavePiece
	switch shape {
	case "triangle":
		one = []wavePiece{{0, 0.25, 0, 1}, {0.25, 0.75, 1, -1}, {0.75, 1, -1, 0}}
	case "square":
		one = []wavePiece{{0, 0.5, 1, 1}, {0.5, 1, -1, -1}}
	case "sawtooth":
		one = []wavePiece{{0, 1, -1, 1}}
	default:
		return nil
	}
	for turn := 0.0; turn < ratio; turn++ {
		for _, p := range one {
			from, to := (turn+p.from)/ratio, (turn+p.to)/ratio
			if from >= 1 {
				break
			}
			if to > 1 {
				p.end = p.start + (p.end-p.start)*(1-from)/(to-from)
				to = 1
			}
			if to > from {
				out = append(out, wavePiece{from, to, p.start, p.end})
			}
		}
	}
	return out
}

// WaveTables makes and keeps the last cycles asked for as samples.
type WaveTables struct {
	made []waveTable
}

type waveTable struct {
	shape     string
	ratio     float64
	harmonics int
	cycle     []float32
}

const (
	waveTableSize = 4096
	waveTablesFew = 24
)

// Cycle is WaveCycle drawn, a turn with its first sample again at the end.
func (t *WaveTables) Cycle(shape string, ratio float64, harmonics int) []float32 {
	for _, m := range t.made {
		if m.shape == shape && m.ratio == ratio && m.harmonics == harmonics {
			return m.cycle
		}
	}
	cosines, sines := WaveCycle(shape, ratio, harmonics)
	x := make([]complex128, waveTableSize)
	for k := range cosines {
		x[k] = complex(cosines[k], -sines[k])
	}
	waveSpin(x)
	cycle := make([]float32, waveTableSize+1)
	for i := range cycle {
		cycle[i] = float32(real(x[i%waveTableSize]))
	}
	if len(t.made) == waveTablesFew {
		t.made = slices.Delete(t.made, 0, 1)
	}
	t.made = append(t.made, waveTable{shape, ratio, harmonics, cycle})
	return cycle
}

// waveSpin is the sum of x's e^(2πi·k·n/len) at every n, in place of it: an
// inverse Fourier transform of a power of two.
func waveSpin(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		if j ^= bit; i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	turns := make([]complex128, n/2)
	for k := range turns {
		turns[k] = cmplx.Rect(1, 2*math.Pi*float64(k)/float64(n))
	}
	for half := 1; half < n; half *= 2 {
		for k := range half {
			w := turns[k*n/(2*half)]
			for i := k; i < n; i += 2 * half {
				a, b := x[i], w*x[i+half]
				x[i], x[i+half] = a+b, a-b
			}
		}
	}
}

// WaveCycleAt is a cycle's level at phase ph, from 0 to 1.
func WaveCycleAt(cycle []float32, ph float64) float64 {
	at := ph * waveTableSize
	i := min(int(at), waveTableSize-1)
	a, b := float64(cycle[i]), float64(cycle[i+1])
	return a + (b-a)*(at-float64(i))
}
