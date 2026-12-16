// Package listen hears a stretch of sound and says what is in it, as data a
// program can read: where the onsets are and how strong, the notes and the
// chord, the tempo, the level every 50 ms, where it clips and where it is
// silent, and how the notes it was told were sent compare with what it heard.
//
// It imports nothing of chaosrack's. Times are seconds on the caller's
// clock: sample 0 of a Capture is at its Start.
package listen

import (
	"math"
	"sort"
)

// Capture is a stretch of stereo sound: Rate samples a second, sample 0 at
// clock time Start.
type Capture struct {
	Rate  int
	Start float64
	L, R  []float32
}

// Seconds is how long c lasts.
func (c Capture) Seconds() float64 {
	if c.Rate <= 0 {
		return 0
	}
	return float64(len(c.L)) / float64(c.Rate)
}

// mono is the two channels averaged.
func (c Capture) mono() []float64 {
	out := make([]float64, len(c.L))
	for i, l := range c.L {
		r := l
		if i < len(c.R) {
			r = c.R[i]
		}
		out[i] = (float64(l) + float64(r)) / 2
	}
	return out
}

// Onset is where a sound starts: its clock time, and its strength from 0 to
// 1 against the strongest in the capture.
type Onset struct {
	At       float64 `json:"at"`
	Strength float64 `json:"strength"`
}

// Note is a pitch heard: its MIDI key, its name, its frequency, when it was
// heard from and for how long, and its salience from 0 to 1.
type Note struct {
	Key      int     `json:"key"`
	Name     string  `json:"name"`
	Hz       float64 `json:"hz"`
	At       float64 `json:"at"`
	Seconds  float64 `json:"seconds"`
	Salience float64 `json:"salience"`
}

// Span is a stretch of clock time.
type Span struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

// Envelope is the level every Step seconds: the RMS and the peak of both
// channels, from 0 to 1 (full scale).
type Envelope struct {
	Step float64   `json:"step"`
	RMS  []float64 `json:"rms"`
	Peak []float64 `json:"peak"`
}

// Report is what Hear heard.
type Report struct {
	Start   float64 `json:"start"`
	Seconds float64 `json:"seconds"`
	Onsets  []Onset `json:"onsets"`
	Notes   []Note  `json:"notes"`
	// Chroma is how much of each pitch class there was, C first, the
	// largest 1.
	Chroma [12]float64 `json:"chroma"`
	// Chord is the chord the chroma is nearest, such as "C", "Am" or "G7",
	// or "" when there is no clear pitch.
	Chord    string   `json:"chord"`
	TempoBPM float64  `json:"tempo_bpm"`
	Envelope Envelope `json:"envelope"`
	Clipping []Span   `json:"clipping"`
	Silence  []Span   `json:"silence"`
	// Compared is the notes sent against what was heard, when notes were
	// sent.
	Compared *Comparison `json:"compared,omitempty"`
}

// Sent is a note that was sent to be played, at clock time At. Drum says
// it is a percussion hit, which has an onset but no pitch to check.
type Sent struct {
	At   float64 `json:"at"`
	Key  int     `json:"key"`
	Drum bool    `json:"drum,omitempty"`
}

// The analysis's settings.
const (
	envelopeStep   = 0.05  // seconds
	clipLevel      = 0.999 // full scale
	clipJoin       = 0.01  // seconds between clips joined into one span
	silenceLevel   = 0.001 // -60 dBFS
	silenceMin     = 0.1   // seconds
	silenceWindow  = 0.01  // seconds
	onsetGap       = 0.03  // seconds between onsets at least
	onsetFloor     = 0.05  // of the strongest flux, below which no onset
	onsetRise      = 2     // times the energy before, at least, of an onset
	matchWindow    = 0.06  // seconds a heard onset may be from a sent note
	pitchMinHz     = 40
	pitchMaxHz     = 2000
	pitchesMax     = 4
	pitchSalience  = 0.2 // of the strongest fundamental, below which none
	pitchFrameSize = 8192
)

// Hear listens to c, and compares what it heard with sent when there is
// anything sent.
func Hear(c Capture, sent []Sent) Report {
	rep := Report{Start: c.Start, Seconds: c.Seconds(), Onsets: []Onset{}, Notes: []Note{}, Clipping: []Span{}, Silence: []Span{}}
	if c.Rate <= 0 || len(c.L) == 0 {
		return rep
	}
	x := c.mono()
	rep.Envelope = envelopeOf(c)
	rep.Clipping = clipping(c)
	rep.Silence = silence(x, c.Rate, c.Start)
	odf, hop := onsetStrength(x, c.Rate)
	rep.Onsets = onsetsPicked(odf, hop, x, c.Rate, c.Start)
	rep.TempoBPM = tempo(odf, float64(c.Rate)/float64(hop), len(rep.Onsets))
	rep.Notes, rep.Chroma = pitches(x, c.Rate, c.Start, rep.Onsets)
	rep.Chord = ChordName(rep.Chroma)
	if len(sent) > 0 {
		cmp := Compare(sent, rep.Onsets, rep.Notes)
		rep.Compared = &cmp
	}
	return rep
}

// envelopeOf is the RMS and peak of both channels every envelopeStep.
func envelopeOf(c Capture) Envelope {
	step := max(int(math.Round(envelopeStep*float64(c.Rate))), 1)
	e := Envelope{Step: envelopeStep}
	for i := 0; i < len(c.L); i += step {
		end := min(i+step, len(c.L))
		var sum, peak float64
		for j := i; j < end; j++ {
			l := math.Abs(float64(c.L[j]))
			r := l
			if j < len(c.R) {
				r = math.Abs(float64(c.R[j]))
			}
			sum += (l*l + r*r) / 2
			peak = max(peak, l, r)
		}
		e.RMS = append(e.RMS, math.Sqrt(sum/float64(end-i)))
		e.Peak = append(e.Peak, peak)
	}
	return e
}

// clipping is where either channel reaches full scale, stretches less than
// clipJoin apart joined.
func clipping(c Capture) []Span {
	out := []Span{}
	join := int(clipJoin * float64(c.Rate))
	last := -1 << 31
	for i, l := range c.L {
		r := l
		if i < len(c.R) {
			r = c.R[i]
		}
		if math.Abs(float64(l)) < clipLevel && math.Abs(float64(r)) < clipLevel {
			continue
		}
		t := c.Start + float64(i)/float64(c.Rate)
		if n := len(out); n > 0 && i-last <= join {
			out[n-1].To = t + 1/float64(c.Rate)
		} else {
			out = append(out, Span{From: t, To: t + 1/float64(c.Rate)})
		}
		last = i
	}
	return out
}

// silence is where the level stays under silenceLevel for silenceMin or
// longer, measured in silenceWindow steps.
func silence(x []float64, rate int, start float64) []Span {
	out := []Span{}
	step := max(int(silenceWindow*float64(rate)), 1)
	from := -1
	flush := func(to int) {
		if from >= 0 && float64(to-from)/float64(rate) >= silenceMin {
			out = append(out, Span{From: start + float64(from)/float64(rate), To: start + float64(to)/float64(rate)})
		}
		from = -1
	}
	for i := 0; i < len(x); i += step {
		end := min(i+step, len(x))
		var sum float64
		for _, v := range x[i:end] {
			sum += v * v
		}
		quiet := math.Sqrt(sum/float64(end-i)) < silenceLevel
		switch {
		case quiet && from < 0:
			from = i
		case !quiet:
			flush(i)
		}
	}
	flush(len(x))
	return out
}

// The onset detector's transform.
const (
	onsetFrame = 1024
	onsetHop   = 128
)

// onsetStrength is the spectral flux of x, its rise in log magnitude summed
// over the bins, one value a hop, and the hop. Value i is the change into
// the frame starting at sample i*hop.
func onsetStrength(x []float64, rate int) ([]float64, int) {
	n, hop := onsetFrame, onsetHop
	if rate < 32000 {
		n, hop = n/2, hop/2
	}
	win := hann(n)
	frames := (len(x)-n)/hop + 1
	if frames < 2 {
		return nil, hop
	}
	out := make([]float64, frames)
	prev := make([]float64, n/2)
	cur := make([]float64, n/2)
	re, im := make([]float64, n), make([]float64, n)
	for f := range frames {
		for i := range n {
			re[i], im[i] = x[f*hop+i]*win[i], 0
		}
		fft(re, im)
		var flux float64
		for k := 1; k < n/2; k++ {
			cur[k] = math.Log1p(1000 * math.Hypot(re[k], im[k]))
			if f > 0 {
				flux += max(cur[k]-prev[k], 0)
			}
		}
		out[f] = flux
		prev, cur = cur, prev
	}
	return out, hop
}

// onsetsPicked finds the peaks of the flux odf: each over an adaptive
// threshold, the largest within onsetGap. Each is then placed on the sample
// where x's energy rises fastest near it.
func onsetsPicked(odf []float64, hop int, x []float64, rate int, start float64) []Onset {
	out := []Onset{}
	if len(odf) < 3 {
		return out
	}
	top := 0.0
	for _, v := range odf {
		top = max(top, v)
	}
	if top <= 0 {
		return out
	}
	w := max(int(0.1*float64(rate)/float64(hop)), 3)
	var cands []Onset
	for i := 1; i < len(odf)-1; i++ {
		v := odf[i]
		if v < onsetFloor*top || v < odf[i-1] || v < odf[i+1] {
			continue
		}
		lo, hi := max(i-w, 0), min(i+w, len(odf)-1)
		local := append([]float64(nil), odf[lo:hi+1]...)
		sort.Float64s(local)
		if v < local[len(local)/2]*1.5+0.02*top {
			continue
		}
		s, rise := onsetRefined(x, i*hop, hop, onsetFrame, rate)
		if rise < onsetRise {
			continue
		}
		// A sound cut off splashes the spectrum as an onset does, but
		// leaves less behind it than before it.
		if energyAround(x, s, rate/50, true) < 1.1*energyAround(x, s, rate/50, false) {
			continue
		}
		cands = append(cands, Onset{At: start + float64(s)/float64(rate), Strength: v / top})
	}
	// The strongest first, each keeping those within onsetGap of it away.
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].Strength > cands[b].Strength })
	for _, c := range cands {
		near := false
		for _, o := range out {
			if math.Abs(o.At-c.At) < onsetGap {
				near = true
				break
			}
		}
		if !near {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].At < out[b].At })
	return out
}

// onsetRefined is the sample, near the frame that starts at from, where the
// energy rises the most over the most it reached in the 25 ms before, and
// by how many times: the
// flux of a frame n long knows only that the onset is in it, the energy in
// short windows where. Against the most before, not the window before,
// because a low tone's energy in a window shorter than its period swings
// with its phase.
func onsetRefined(x []float64, from, hop, n, rate int) (int, float64) {
	const short, step = 64, 16
	back := max(rate/40/step, 1)
	lo, hi := max(from-hop-rate/40, 0), min(from+n+hop+int(onsetGap*float64(rate)), len(x))
	var e []float64
	for i := lo; i+short <= hi; i += step {
		var s float64
		for _, v := range x[i : i+short] {
			s += v * v
		}
		e = append(e, s/short+1e-12)
	}
	best, at := 0.0, from+n/2
	for k := back; k < len(e); k++ {
		before := 0.0
		for j := k - back; j < k; j++ {
			before = max(before, e[j])
		}
		if r := e[k] / before; r > best {
			best, at = r, lo+k*step
		}
	}
	return min(max(at, 0), len(x)-1), best
}

// tempo is the beats a minute the onset strength odf, at rate values a
// second, repeats at most strongly, from 60 to 200, leaning toward 120; 0
// with fewer than four onsets.
func tempo(odf []float64, rate float64, onsets int) float64 {
	if onsets < 4 || len(odf) < 8 {
		return 0
	}
	mean := 0.0
	for _, v := range odf {
		mean += v
	}
	mean /= float64(len(odf))
	d := make([]float64, len(odf))
	for i, v := range odf {
		d[i] = v - mean
	}
	best, bestLag := 0.0, 0
	for bpm := 60.0; bpm <= 200; bpm += 0.5 {
		lag := int(math.Round(60 * rate / bpm))
		if lag >= len(d) {
			continue
		}
		var s float64
		for i := lag; i < len(d); i++ {
			s += d[i] * d[i-lag]
		}
		s /= float64(len(d) - lag)
		// A gentle lean toward 120 so a doubled or halved tempo loses a tie.
		s *= math.Exp(-0.5 * math.Pow(math.Log2(bpm/120)/1.4, 2))
		if s > best {
			best, bestLag = s, lag
		}
	}
	if bestLag == 0 {
		return 0
	}
	return math.Round(600*rate/float64(bestLag)) / 10
}

// hann is the Hann window n long.
func hann(n int) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
	}
	return w
}

// fft transforms re, im in place; their length is a power of two.
func fft(re, im []float64) {
	n := len(re)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		a := -2 * math.Pi / float64(size)
		wr, wi := math.Cos(a), math.Sin(a)
		for s := 0; s < n; s += size {
			cr, ci := 1.0, 0.0
			for k := range size / 2 {
				i, j := s+k, s+k+size/2
				tr := re[j]*cr - im[j]*ci
				ti := re[j]*ci + im[j]*cr
				re[j], im[j] = re[i]-tr, im[i]-ti
				re[i], im[i] = re[i]+tr, im[i]+ti
				cr, ci = cr*wr-ci*wi, cr*wi+ci*wr
			}
		}
	}
}

// energyAround is the mean square of x over the n samples after at, or
// before it.
func energyAround(x []float64, at, n int, after bool) float64 {
	lo, hi := at-n, at
	if after {
		lo, hi = at, at+n
	}
	lo, hi = max(lo, 0), min(hi, len(x))
	if hi <= lo {
		return 0
	}
	var e float64
	for _, v := range x[lo:hi] {
		e += v * v
	}
	return e / float64(hi-lo)
}
