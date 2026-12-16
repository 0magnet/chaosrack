package listen

import (
	"math"
	"sort"
	"strconv"
)

// pitchNames are the pitch classes, C first.
var pitchNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// NoteName is MIDI key k's name, with 60 as C4.
func NoteName(k int) string {
	return pitchNames[((k%12)+12)%12] + strconv.Itoa(k/12-1)
}

// keyHz is MIDI key k's frequency, with A4 (69) at 440 Hz.
func keyHz(k float64) float64 { return 440 * math.Pow(2, (k-69)/12) }

// hzKey is the MIDI key, fractional, of frequency f.
func hzKey(f float64) float64 { return 69 + 12*math.Log2(f/440) }

// pitchSettle is how long after an onset the pitch is read, past the
// attack's noise.
const pitchSettle = 0.02

// pitches reads the fundamentals of each stretch of x between onsets, and
// the chroma of the whole.
func pitches(x []float64, rate int, start float64, onsets []Onset) ([]Note, [12]float64) {
	notes := []Note{}
	var chroma [12]float64
	bounds := []int{0}
	for _, o := range onsets {
		s := int(math.Round((o.At - start) * float64(rate)))
		if s > bounds[len(bounds)-1] {
			bounds = append(bounds, s)
		}
	}
	bounds = append(bounds, len(x))
	n := pitchFrameSize
	if rate < 32000 {
		n /= 2
	}
	win := hann(n)
	re, im := make([]float64, n), make([]float64, n)
	mag := make([]float64, n/2)
	settle := int(pitchSettle * float64(rate))
	for b := 0; b+1 < len(bounds); b++ {
		from, to := bounds[b]+settle, bounds[b+1]
		if to-from < n/4 {
			continue
		}
		seg := x[from:min(to, from+n)]
		var energy float64
		for _, v := range seg {
			energy += v * v
		}
		if math.Sqrt(energy/float64(len(seg))) < 3*silenceLevel {
			continue
		}
		// The window fits the stretch, and the rest is zero.
		w := win
		if len(seg) < n {
			w = hann(len(seg))
		}
		for i := range n {
			re[i], im[i] = 0, 0
			if i < len(seg) {
				re[i] = seg[i] * w[i]
			}
		}
		fft(re, im)
		for k := range mag {
			mag[k] = math.Hypot(re[k], im[k])
		}
		chromaAdd(&chroma, mag, rate, n)
		at := start + float64(bounds[b])/float64(rate)
		secs := float64(to-bounds[b]) / float64(rate)
		for _, f := range fundamentals(mag, rate, n) {
			notes = append(notes, Note{Key: f.key, Name: NoteName(f.key), Hz: f.hz, At: at, Seconds: secs, Salience: f.salience})
		}
	}
	top := 0.0
	for _, v := range chroma {
		top = max(top, v)
	}
	if top > 0 {
		for i := range chroma {
			chroma[i] /= top
		}
	}
	return notes, chroma
}

// chromaAdd adds the energy of the spectrum mag, from 50 Hz to 5 kHz, into
// its pitch classes.
func chromaAdd(chroma *[12]float64, mag []float64, rate, n int) {
	for k := 1; k < len(mag); k++ {
		f := float64(k) * float64(rate) / float64(n)
		if f < 50 || f > 5000 {
			continue
		}
		pc := ((int(math.Round(hzKey(f))) % 12) + 12) % 12
		chroma[pc] += mag[k] * mag[k]
	}
}

// fundamental is a pitch found in a spectrum.
type fundamental struct {
	key      int
	hz       float64
	salience float64
}

// fundamentals finds up to pitchesMax pitches in the spectrum mag by
// harmonic summation: the key whose harmonics hold the most, then, with
// those harmonics taken out, the next, while each holds at least
// pitchSalience of the first.
func fundamentals(mag []float64, rate, n int) []fundamental {
	m := append([]float64(nil), mag...)
	binHz := float64(rate) / float64(n)
	peakNear := func(f float64) (float64, int) {
		lo := max(int(math.Floor(f*0.97/binHz)), 1)
		hi := min(int(math.Ceil(f*1.03/binHz)), len(m)-1)
		best, at := 0.0, -1
		for k := lo; k <= hi; k++ {
			if m[k] > best {
				best, at = m[k], k
			}
		}
		return best, at
	}
	var out []fundamental
	first := 0.0
	lo, hi := int(math.Ceil(hzKey(pitchMinHz))), int(math.Floor(hzKey(pitchMaxHz)))
	for range pitchesMax {
		bestS, bestK := 0.0, -1
		for k := lo; k <= hi; k++ {
			f0 := keyHz(float64(k))
			base, _ := peakNear(f0)
			s, top := 0.0, base
			for h := 1; h <= 8; h++ {
				if f0*float64(h) >= float64(rate)/2 {
					break
				}
				v, _ := peakNear(f0 * float64(h))
				s += v * math.Pow(0.85, float64(h-1))
				top = max(top, v)
			}
			// A fundamental with nothing at it is a subharmonic of
			// something else.
			if base < 0.15*top {
				continue
			}
			if s > bestS {
				bestS, bestK = s, k
			}
		}
		if bestK < 0 || bestS <= 0 {
			break
		}
		if first == 0 {
			first = bestS
		} else if bestS < pitchSalience*first {
			break
		}
		f0 := keyHz(float64(bestK))
		_, at := peakNear(f0)
		hz := f0
		if at > 0 && at+1 < len(mag) {
			// The peak's own frequency, between bins.
			a, b, c := mag[at-1], mag[at], mag[at+1]
			d := 0.0
			if den := a - 2*b + c; den != 0 {
				d = 0.5 * (a - c) / den
			}
			hz = (float64(at) + d) * binHz
		}
		out = append(out, fundamental{key: bestK, hz: math.Round(hz*10) / 10, salience: bestS / first})
		for h := 1; h <= 8; h++ {
			_, k := peakNear(f0 * float64(h))
			for j := max(k-2, 0); k >= 0 && j <= min(k+2, len(m)-1); j++ {
				m[j] = 0
			}
		}
	}
	return out
}

// The chords ChordName knows: a suffix and the pitch classes above the root.
var chordShapes = []struct {
	suffix string
	tones  []int
}{
	{"", []int{0, 4, 7}},
	{"m", []int{0, 3, 7}},
	{"7", []int{0, 4, 7, 10}},
	{"maj7", []int{0, 4, 7, 11}},
	{"m7", []int{0, 3, 7, 10}},
	{"dim", []int{0, 3, 6}},
	{"aug", []int{0, 4, 8}},
	{"sus4", []int{0, 5, 7}},
	{"sus2", []int{0, 2, 7}},
	{"5", []int{0, 7}},
}

// ChordName is the chord whose pitch classes are nearest chroma, by the
// cosine of the angle between them, such as "C", "Am" or "G7"; a single
// pitch class's name when one holds nearly all of it; "" when nothing is
// near.
func ChordName(chroma [12]float64) string {
	var sum, sq float64
	for _, v := range chroma {
		sum += v
		sq += v * v
	}
	if sum <= 0 {
		return ""
	}
	order := make([]int, 12)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return chroma[order[a]] > chroma[order[b]] })
	if chroma[order[1]] < 0.25*chroma[order[0]] {
		return pitchNames[order[0]]
	}
	best, name := 0.0, ""
	for _, sh := range chordShapes {
		for root := range 12 {
			var dot float64
			for _, t := range sh.tones {
				dot += chroma[(root+t)%12]
			}
			cos := dot / (math.Sqrt(sq) * math.Sqrt(float64(len(sh.tones))))
			if cos > best+1e-9 {
				best, name = cos, pitchNames[root]+sh.suffix
			}
		}
	}
	if best < 0.6 {
		return ""
	}
	return name
}
