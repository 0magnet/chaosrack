package acoustics

import (
	"math"
	"sync"
)

// A constant-Q spectrum: one level for every note, or every third of a
// semitone, each read through a window of the same number of cycles.
//
// An FFT's bins are a fixed number of hertz wide. At the bottom of the piano
// one bin holds several notes and at the top one note holds dozens of bins,
// so a chord drawn from one is legible in the middle and nowhere else. The
// constant-Q transform (J. C. Brown, "Calculation of a constant Q spectral
// transform", JASA 89, 1991) gives every note a window as long as it needs:
// noteCycles of it, which is what tells a note from the semitone beside it.
//
// Computed as Brown wrote it, by summing against windowed sinusoids, the
// bottom notes' windows are tens of thousands of samples. So the signal is
// halved in rate an octave at a time, and each octave is read from the
// slowest copy that still holds it (Schörkhuber and Klapuri, "Constant-Q
// transform toolbox for music processing", 2010). Every octave then costs
// the same, and the whole is about the work of one 16k FFT.

const (
	// NoteLow is the MIDI key of the lowest note, C1 at 32.7 Hz.
	NoteLow = 24
	// NoteOctaves is how many octaves up from it are read, to B8 at 7.9 kHz.
	NoteOctaves = 8
	// NoteSteps is how many levels a semitone gets: the note, and a third of
	// a semitone either side.
	NoteSteps = 3
	// NoteBins is how many levels there are.
	NoteBins = NoteOctaves * 12 * NoteSteps

	// noteCycles is each window's length in cycles of its own note. A Hann
	// window's first null is two over its length away, and at this length
	// that is the neighboring semitone.
	noteCycles = 34
	// noteWindowMax holds the lowest windows to a length in seconds, past
	// which they would show a note long after it stopped. Below about 68 Hz
	// this costs resolution, a semitone's worth at C1.
	noteWindowMax = 0.5
	// noteStageOver is how many times a stage's sample rate must be over the
	// top note read from it, which keeps every note inside the part of the
	// band the halving filter passes whole.
	noteStageOver = 5
)

// NoteFloorDB is the level read for silence.
const NoteFloorDB = -120.0

// NoteHz is the frequency of bin i.
func NoteHz(i int) float64 {
	return 440 * math.Pow(2, (NoteLow-69+float64(i)/NoteSteps)/12)
}

// noteStage is the signal at one rate, a half of the one before it.
type noteStage struct {
	x    []float32 // the newest samples, oldest first
	keep int       // how many of them the windows and the filter reach back
	odd  bool      // whether the next halved sample is one input away
	half []float32 // the block being passed on
}

// noteKernel reads one bin: its window times a cosine and a sine.
type noteKernel struct {
	stage    int
	cos, sin []float32
}

// NoteAnalyzer is a running constant-Q spectrum: samples go in with Push and
// Levels reads the bins as of the last of them.
type NoteAnalyzer struct {
	rate    int
	stages  []noteStage
	kernels []noteKernel
}

// halfband is a 23-tap low pass at a quarter of the sample rate, whose every
// second tap but the middle one is zero: the windowed sinc.
var halfband = func() (h [23]float32) {
	const mid = 11
	sum := 0.0
	var f [23]float64
	for i := range f {
		n := float64(i - mid)
		v := 0.5
		if n != 0 {
			v = math.Sin(math.Pi*n/2) / (math.Pi * n)
		}
		// Blackman, across a span one past each end so no tap is wasted.
		t := float64(i+1) / 24
		f[i] = v * (0.42 - 0.5*math.Cos(2*math.Pi*t) + 0.08*math.Cos(4*math.Pi*t))
		sum += f[i]
	}
	for i := range f {
		h[i] = float32(f[i] / sum)
	}
	return h
}()

// noteKernels holds the kernels of each rate asked for. An analyzer only reads
// them, and working them out takes longer than most frames.
var noteKernels struct {
	sync.Mutex
	of map[int][]noteKernel
}

// noteKernelsAt is the kernel of every bin for a signal at rate.
func noteKernelsAt(rate int) []noteKernel {
	noteKernels.Lock()
	defer noteKernels.Unlock()
	if ks, ok := noteKernels.of[rate]; ok {
		return ks
	}
	ks := make([]noteKernel, NoteBins)
	for i := range ks {
		hz := NoteHz(i)
		// The stage is the octave's rather than the note's, so that an octave
		// is read at one rate throughout.
		top := NoteHz((i/(12*NoteSteps) + 1) * 12 * NoteSteps)
		stage, r := 0, float64(rate)
		for r/2 >= noteStageOver*top {
			stage++
			r /= 2
		}
		if hz >= 0.45*r {
			continue // over what the signal can hold: read as the floor
		}
		n := max(int(math.Min(noteCycles/hz, noteWindowMax)*r), 8)
		k := noteKernel{stage: stage, cos: make([]float32, n), sin: make([]float32, n)}
		sum := 0.0
		for j := range n {
			sum += hannAt(j, n)
		}
		for j := range n {
			w := 2 * hannAt(j, n) / sum
			s, c := math.Sincos(2 * math.Pi * hz * float64(j) / r)
			k.cos[j], k.sin[j] = float32(w*c), float32(w*s)
		}
		ks[i] = k
	}
	if noteKernels.of == nil {
		noteKernels.of = map[int][]noteKernel{}
	}
	noteKernels.of[rate] = ks
	return ks
}

// NewNoteAnalyzer is an analyzer for a signal at rate samples a second.
func NewNoteAnalyzer(rate int) *NoteAnalyzer {
	a := &NoteAnalyzer{rate: rate}
	if rate <= 0 {
		a.kernels = make([]noteKernel, NoteBins)
		return a
	}
	a.kernels = noteKernelsAt(rate)
	last := 0
	for _, k := range a.kernels {
		last = max(last, k.stage)
	}
	a.stages = make([]noteStage, last+1)
	for i := range a.stages {
		a.stages[i].keep = len(halfband)
	}
	for _, k := range a.kernels {
		a.stages[k.stage].keep = max(a.stages[k.stage].keep, len(k.cos))
	}
	a.Reset()
	return a
}

func hannAt(j, n int) float64 {
	return 0.5 - 0.5*math.Cos(2*math.Pi*(float64(j)+0.5)/float64(n))
}

// Rate is the sample rate the analyzer was made for.
func (a *NoteAnalyzer) Rate() int { return a.rate }

// Reset forgets the signal, leaving silence.
func (a *NoteAnalyzer) Reset() {
	for i := range a.stages {
		s := &a.stages[i]
		s.x, s.odd = make([]float32, s.keep, 4*s.keep), false
	}
}

// Push takes in the next samples of the signal.
func (a *NoteAnalyzer) Push(x []float32) {
	const block = 1024
	for len(x) > 0 && len(a.stages) > 0 {
		n := min(block, len(x))
		a.push(x[:n])
		x = x[n:]
	}
}

func (a *NoteAnalyzer) push(x []float32) {
	for i := range a.stages {
		s := &a.stages[i]
		if over := len(s.x) - s.keep; over > 0 && len(s.x)+len(x) > cap(s.x) {
			s.x = s.x[:copy(s.x, s.x[over:])]
		}
		from := len(s.x)
		s.x = append(s.x, x...)
		if i+1 == len(a.stages) {
			return
		}
		// Every second sample, filtered, for the next stage.

		half := s.half[:0]
		for j := from; j < len(s.x); j++ {
			s.odd = !s.odd
			if s.odd {
				continue
			}
			w := s.x[j-len(halfband)+1 : j+1]
			v := halfband[11] * w[11]
			for t := 0; t < 11; t += 2 {
				v += halfband[t] * (w[t] + w[22-t])
			}
			half = append(half, v)
		}
		s.half, x = half, half
	}
}

// Levels reads every bin into out, NoteBins long, in dB: a sine of amplitude
// 1 on a note reads 0.
func (a *NoteAnalyzer) Levels(out []float64) {
	for i := range out {
		out[i] = NoteFloorDB
		if i >= len(a.kernels) || a.kernels[i].cos == nil {
			continue
		}
		k := &a.kernels[i]
		x := a.stages[k.stage].x
		x = x[len(x)-len(k.cos):]
		var re, im float32
		cos, sin := k.cos[:len(x)], k.sin[:len(x)]
		for j, v := range x {
			re += v * cos[j]
			im += v * sin[j]
		}
		if p := float64(re)*float64(re) + float64(im)*float64(im); p > 1e-12 {
			out[i] = 10 * math.Log10(p)
		}
	}
}

// NotePeaks finds the notes in levels: the bins louder than both neighbors a
// semitone either way, within floor dB of the loudest, the strongest most of
// them, lowest first. It appends each one's bin to dst.
func NotePeaks(dst []int, levels []float64, floor float64, most int) []int {
	top := math.Inf(-1)
	for _, v := range levels {
		top = math.Max(top, v)
	}
	if !(top > NoteFloorDB+30) {
		return dst // silence, or as good as
	}
	first := len(dst)
	for i, v := range levels {
		if v < top-floor {
			continue
		}
		peak := true
		for j := max(0, i-NoteSteps); j <= min(len(levels)-1, i+NoteSteps); j++ {
			if levels[j] > v || (levels[j] == v && j < i) {
				peak = false
				break
			}
		}
		if peak {
			dst = append(dst, i)
		}
	}
	for len(dst)-first > most {
		quiet := first
		for j := first; j < len(dst); j++ {
			if levels[dst[j]] < levels[dst[quiet]] {
				quiet = j
			}
		}
		dst = append(dst[:quiet], dst[quiet+1:]...)
	}
	return dst
}
