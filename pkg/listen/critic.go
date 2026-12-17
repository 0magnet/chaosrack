package listen

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

// The critic: what a listener would notice in a capture, in plain words and
// numbers, for an agent that cannot hear. It reads the sound itself, the
// notes sent, and the voices the rack says it started (Played), so a note
// the synth never started is told apart from one the ear missed.

// Played is a voice the rack started, or was asked to and did not: the
// note's key, velocity and channel (1 to 16), the time it was due and the
// time its voice started, on the window's clock.
type Played struct {
	Source   string  `json:"source"` // "keys" or "drums"
	Key      int     `json:"key"`
	Velocity int     `json:"velocity"`
	Channel  int     `json:"channel"`
	Due      float64 `json:"due"`
	At       float64 `json:"at"`
	LateMS   float64 `json:"late_ms"`
	Started  bool    `json:"started"`
	// Why says why a voice never started ("out of range", "no sound for
	// the note"), or that it was stolen for another and when.
	Why string `json:"why,omitempty"`
	// StolenAt is when another note took the voice, before its end.
	StolenAt *float64 `json:"stolen_at,omitempty"`
}

// Source is one source of the rack heard on its own, before the Mixer
// sums it with the rest: the Keys, the Drums.
type Source struct {
	Name  string  `json:"name"`
	RMSDB float64 `json:"rms_db"`
	// PeakDB is its loudest sample, in dB under full scale.
	PeakDB float64 `json:"peak_db"`
	// LUFS is its loudness, as BS.1770-4 measures it.
	LUFS   float64 `json:"lufs"`
	Onsets []Onset `json:"onsets"`
	Notes  []Note  `json:"notes,omitempty"`
	Chord  string  `json:"chord,omitempty"`
}

// HearSource hears one source's sound, x, on its own.
func HearSource(name string, x []float32, rate int, start float64) Source {
	c := Capture{Rate: rate, Start: start, L: x, R: x}
	rep := Hear(c, nil)
	s := Source{Name: name, Onsets: rep.Onsets, Notes: rep.Notes, Chord: rep.Chord}
	var sum, peak float64
	for _, v := range x {
		sum += float64(v) * float64(v)
		peak = max(peak, math.Abs(float64(v)))
	}
	if len(x) > 0 {
		s.RMSDB = dB(math.Sqrt(sum / float64(len(x))))
	}
	s.PeakDB = dB(peak)
	s.LUFS, _ = Loudness(c)
	s.LUFS = max(s.LUFS, -120)
	if name == "drums" {
		s.Notes, s.Chord = nil, ""
	}
	return s
}

// Glitch is something that should not be in the sound: a "gap" (the sound
// cut out and came back), a "click" (a jump between two samples), a "lump"
// (notes due at different times sounding at once) or a "late" note.
type Glitch struct {
	Kind string  `json:"kind"`
	At   float64 `json:"at"`
	MS   float64 `json:"ms,omitempty"`
	// Notes is how many notes a lump or a late start holds.
	Notes int    `json:"notes,omitempty"`
	Said  string `json:"said"`
}

// Timing is the notes heard against the grid they were sent on.
type Timing struct {
	LateMeanMS   float64 `json:"late_mean_ms"`
	LateSpreadMS float64 `json:"late_spread_ms"`
	LateMaxMS    float64 `json:"late_max_ms"`
	// TempoBPM is the tempo the notes were heard at, from the line through
	// their times against the times sent; SentBPM what they were sent at.
	TempoBPM float64 `json:"tempo_bpm"`
	SentBPM  float64 `json:"sent_bpm"`
	// SwingPct is how much later the off-beat eighths were heard than the
	// beats, as a share of an eighth: 0 straight, about 33 a triplet swing.
	SwingPct float64 `json:"swing_pct"`
}

// Agreement is the notes sent, the voices the rack started for them, and
// the notes heard, counted against each other.
type Agreement struct {
	Sent    int `json:"sent"`
	Played  int `json:"played"`
	Heard   int `json:"heard"`
	Missing int `json:"missing"`
	// PlayedLateMaxMS is the latest a voice started after it was due, and
	// HeardLateMaxMS the furthest a heard onset was from its note.
	PlayedLateMaxMS float64  `json:"played_late_max_ms"`
	HeardLateMaxMS  float64  `json:"heard_late_max_ms"`
	NeverStarted    []Played `json:"never_started,omitempty"`
	Stolen          int      `json:"stolen,omitempty"`
}

// Critique is the critic's account of a capture.
type Critique struct {
	// Said is the account in plain sentences, the first the verdict.
	Said      []string   `json:"said"`
	Agreement *Agreement `json:"agreement,omitempty"`
	Timing    *Timing    `json:"timing,omitempty"`
	// Bars is the chord heard in each bar of four beats, "" where none is
	// clear, and BarsPlayed the chord of the keys' voices that started in it.
	Bars       []string `json:"bars,omitempty"`
	BarsPlayed []string `json:"bars_played,omitempty"`
	// KeysOverDrumsDB is how much louder the Keys are than the Drums.
	KeysOverDrumsDB *float64 `json:"keys_over_drums_db,omitempty"`
	LUFS            float64  `json:"lufs"`
	PeakDB          float64  `json:"peak_db"`
	RangeLU         float64  `json:"range_lu"`
	CrestDB         float64  `json:"crest_db"`
	// LowDB is the share of the energy under 120 Hz, HarshDB from 2 to
	// 5 kHz, each in dB of the whole.
	LowDB   float64 `json:"low_db"`
	HarshDB float64 `json:"harsh_db"`
	// Roughness is the beating between the partials that sound together,
	// from 0 (smooth) to 1 (rough), by Sethares's dissonance curve.
	Roughness float64  `json:"roughness"`
	ClippedMS float64  `json:"clipped_ms"`
	Glitches  []Glitch `json:"glitches"`
}

// CriticArgs is what the critic is given.
type CriticArgs struct {
	Capture Capture
	Heard   Report
	Sources []Source
	Sent    []Sent
	// Played is nil when the rack keeps no voice log.
	Played []Played
	Tempo  float64
}

// The critic's thresholds.
const (
	lateNoticedMS = 5    // a voice this late is told
	lumpWithin    = 0.01 // seconds: voices due apart but started this close are a lump
	gapFrame      = 0.002
	gapFall       = 0.05  // the level in a gap, of the level before it: -26 dB
	gapLoud       = 0.005 // the least level before a gap that is heard cut: -46 dBFS
	gapSilent     = 0.001 // the most level in a gap: -60 dBFS, below a slow wave passing zero
	gapMax        = 2.0   // seconds
	clickJump     = 10    // a click's second difference, times the local
	clickLevel    = 0.05
	barBeats      = 4
)

// Critic hears a capture as a listener would and says what it noticed.
func Critic(a CriticArgs) Critique {
	c := a.Capture
	cr := Critique{Glitches: []Glitch{}}
	if c.Rate <= 0 || len(c.L) == 0 {
		cr.Said = []string{"Nothing was heard."}
		return cr
	}
	x := c.mono()
	lufs, rng := Loudness(c)
	cr.LUFS, cr.RangeLU = max(lufs, -120), rng
	var sum, peak float64
	for i, l := range c.L {
		r := l
		if i < len(c.R) {
			r = c.R[i]
		}
		peak = max(peak, math.Abs(float64(l)), math.Abs(float64(r)))
		sum += (float64(l)*float64(l) + float64(r)*float64(r)) / 2
	}
	cr.PeakDB = dB(peak)
	cr.CrestDB = cr.PeakDB - dB(math.Sqrt(sum/float64(len(c.L))))
	for _, s := range a.Heard.Clipping {
		cr.ClippedMS += (s.To - s.From) * 1000
	}
	cr.LowDB, cr.HarshDB = spectralShares(x, c.Rate)
	keysX := x
	var keys, drums *Source
	for i := range a.Sources {
		switch a.Sources[i].Name {
		case "keys":
			keys = &a.Sources[i]
		case "drums":
			drums = &a.Sources[i]
		}
	}
	if keys != nil && drums != nil && keys.LUFS > -100 && drums.LUFS > -100 {
		d := keys.LUFS - drums.LUFS
		cr.KeysOverDrumsDB = &d
	}
	if k, ok := sourceSound(c, "keys"); ok {
		keysX = k
	}
	if a.Tempo > 0 {
		cr.Bars = barChords(keysX, c.Rate, c.Start, a.Tempo)
		if len(a.Played) > 0 {
			cr.BarsPlayed = playedBars(a.Played, a.Tempo, len(cr.Bars))
		}
	}
	cr.Roughness = roughness(keysX, c.Rate)
	if a.Heard.Compared != nil && a.Tempo > 0 {
		cr.Timing = timingOf(a.Heard.Compared.Matched, a.Tempo)
	}
	if len(a.Sent) > 0 {
		cr.Agreement = agreementOf(a.Sent, a.Played, a.Heard.Compared)
	}
	cuts := gaps(x, c.Rate, c.Start)
	cr.Glitches = append(cr.Glitches, cuts...)
	for _, k := range clicks(x, c.Rate, c.Start, a.Heard.Onsets) {
		// A cut clicks where it starts and ends; the gap says so already.
		if !slices.ContainsFunc(cuts, func(g Glitch) bool { return k.At > g.At-0.005 && k.At < g.At+g.MS/1000+0.005 }) {
			cr.Glitches = append(cr.Glitches, k)
		}
	}
	cr.Glitches = append(cr.Glitches, lumpsPlayed(a.Played)...)
	if a.Played == nil && a.Heard.Compared != nil {
		cr.Glitches = append(cr.Glitches, lumpsHeard(a.Heard.Compared)...)
	}
	sort.SliceStable(cr.Glitches, func(i, j int) bool { return cr.Glitches[i].At < cr.Glitches[j].At })
	cr.Said = criticSaid(cr)
	return cr
}

// sourceSound is c's source name, when it carries one.
func sourceSound(c Capture, name string) ([]float64, bool) {
	s, ok := c.Sources[name]
	if !ok || len(s) == 0 {
		return nil, false
	}
	out := make([]float64, len(s))
	for i, v := range s {
		out[i] = float64(v)
	}
	return out, true
}

// agreementOf counts the notes sent, the voices started and the notes heard.
func agreementOf(sent []Sent, played []Played, cmp *Comparison) *Agreement {
	ag := &Agreement{Sent: len(sent)}
	for _, p := range played {
		if !p.Started {
			ag.NeverStarted = append(ag.NeverStarted, p)
			continue
		}
		ag.Played++
		if math.Abs(p.LateMS) > math.Abs(ag.PlayedLateMaxMS) {
			ag.PlayedLateMaxMS = p.LateMS
		}
		if p.StolenAt != nil {
			ag.Stolen++
		}
	}
	if played == nil {
		ag.Played = -1 // the rack keeps no voice log
	}
	if cmp != nil {
		ag.Heard = len(cmp.Matched)
		ag.Missing = len(cmp.Missing)
		ag.HeardLateMaxMS = cmp.LateMaxMS
	}
	return ag
}

// timingOf is the matched notes' timing against the grid at tempo.
func timingOf(ms []Match, tempo float64) *Timing {
	if len(ms) == 0 {
		return nil
	}
	t := &Timing{SentBPM: tempo, TempoBPM: tempo}
	var sum, sq float64
	for _, m := range ms {
		sum += m.LateMS
		if math.Abs(m.LateMS) > math.Abs(t.LateMaxMS) {
			t.LateMaxMS = m.LateMS
		}
	}
	t.LateMeanMS = sum / float64(len(ms))
	for _, m := range ms {
		sq += (m.LateMS - t.LateMeanMS) * (m.LateMS - t.LateMeanMS)
	}
	t.LateSpreadMS = math.Sqrt(sq / float64(len(ms)))
	// The tempo heard: the slope of heard against sent.
	var sx, sy, sxx, sxy float64
	for _, m := range ms {
		sx += m.Sent
		sy += m.Heard
		sxx += m.Sent * m.Sent
		sxy += m.Sent * m.Heard
	}
	n := float64(len(ms))
	if den := n*sxx - sx*sx; n >= 4 && den > 1e-9 {
		if slope := (n*sxy - sx*sy) / den; slope > 0 {
			t.TempoBPM = tempo / slope
		}
	}
	beat := 60 / tempo
	var on, off []float64
	for _, m := range ms {
		f := m.Sent/beat - math.Floor(m.Sent/beat)
		switch {
		case f < 0.05 || f > 0.95:
			on = append(on, m.LateMS)
		case math.Abs(f-0.5) < 0.05:
			off = append(off, m.LateMS)
		}
	}
	if len(on) > 0 && len(off) > 0 {
		t.SwingPct = (meanOf(off) - meanOf(on)) / (beat / 2 * 1000) * 100
	}
	return t
}

func meanOf(v []float64) float64 {
	var s float64
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

// spectralShares is the share of x's energy under 120 Hz and from 2 to
// 5 kHz, each in dB of the whole.
func spectralShares(x []float64, rate int) (low, harsh float64) {
	const n = 4096
	if len(x) < n {
		return -120, -120
	}
	win := hann(n)
	re, im := make([]float64, n), make([]float64, n)
	var total, lo, hs float64
	for f := 0; f+n <= len(x); f += n / 2 {
		for i := range n {
			re[i], im[i] = x[f+i]*win[i], 0
		}
		fft(re, im)
		for k := 1; k < n/2; k++ {
			hz := float64(k) * float64(rate) / n
			p := re[k]*re[k] + im[k]*im[k]
			total += p
			if hz < 120 {
				lo += p
			}
			if hz >= 2000 && hz <= 5000 {
				hs += p
			}
		}
	}
	if total <= 0 {
		return -120, -120
	}
	share := func(p float64) float64 { return max(10*math.Log10(p/total+1e-12), -120) }
	return share(lo), share(hs)
}

// barChords is the chord of each bar of x, four beats at tempo, from the
// window's start.
func barChords(x []float64, rate int, start, tempo float64) []string {
	bar := barBeats * 60 / tempo
	var out []string
	for t := 0.0; t < float64(len(x))/float64(rate)+start-0.25*bar; t += bar {
		from := max(int((t-start)*float64(rate)), 0)
		to := min(int((t+bar-start)*float64(rate)), len(x))
		if to-from < rate/10 {
			break
		}
		out = append(out, ChordName(chromaOf(x[from:to], rate)))
	}
	return out
}

// chromaOf is the chroma of the pitches found in x's average spectrum, the
// largest 1. Pitches rather than bins, so a bass note's overtones add nothing.
func chromaOf(x []float64, rate int) [12]float64 {
	var chroma [12]float64
	n := pitchFrameSize
	if rate < 32000 {
		n /= 2
	}
	win := hann(n)
	re, im := make([]float64, n), make([]float64, n)
	mag := make([]float64, n/2)
	for f := 0; f+n/4 <= len(x); f += n / 2 {
		for i := range n {
			re[i], im[i] = 0, 0
			if f+i < len(x) {
				re[i] = x[f+i] * win[i]
			}
		}
		fft(re, im)
		for k := range mag {
			mag[k] += math.Hypot(re[k], im[k])
		}
	}
	top := 0.0
	for _, p := range fundamentals(mag, rate, n) {
		chroma[((p.key%12)+12)%12] += p.salience
		top = max(top, chroma[((p.key%12)+12)%12])
	}
	if top > 0 {
		for i := range chroma {
			chroma[i] /= top
		}
	}
	return chroma
}

// roughness is the dissonance between the strongest partials of x, from
// Sethares's fit of Plomp and Levelt's curve ("Tuning, Timbre, Spectrum,
// Scale", 2nd ed., appendix E), against the most the pairs could beat.
func roughness(x []float64, rate int) float64 {
	const n = 8192
	if len(x) < n {
		return 0
	}
	win := hann(n)
	re, im := make([]float64, n), make([]float64, n)
	avg := make([]float64, n/2)
	for f := 0; f+n <= len(x); f += n {
		for i := range n {
			re[i], im[i] = x[f+i]*win[i], 0
		}
		fft(re, im)
		for k := range avg {
			avg[k] += math.Hypot(re[k], im[k])
		}
	}
	type partial struct{ hz, amp float64 }
	var ps []partial
	top := 0.0
	for _, v := range avg {
		top = max(top, v)
	}
	if top <= 0 {
		return 0
	}
	for k := 2; k < len(avg)-1; k++ {
		hz := float64(k) * float64(rate) / n
		if hz < 50 || hz > 5000 || avg[k] < 0.03*top || avg[k] < avg[k-1] || avg[k] < avg[k+1] {
			continue
		}
		ps = append(ps, partial{hz, avg[k] / top})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].amp > ps[j].amp })
	ps = ps[:min(len(ps), 24)]
	var d, w float64
	for i := range ps {
		for j := i + 1; j < len(ps); j++ {
			lo, hi := min(ps[i].hz, ps[j].hz), max(ps[i].hz, ps[j].hz)
			s := 0.24 / (0.0207*lo + 18.96)
			a := ps[i].amp * ps[j].amp
			d += a * (math.Exp(-3.51*s*(hi-lo)) - math.Exp(-5.75*s*(hi-lo)))
			w += a
		}
	}
	if w <= 0 {
		return 0
	}
	// The curve's peak is about 0.18; a pair at it is as rough as can be.
	return min(d/w/0.18*4, 1)
}

// gaps finds where the sound cut out: its level falling by gapFall or more
// within two gapFrames, one of which the cut may fall inside, from a level
// that is heard, to near silence, and coming back. The slope has to fall as
// well. A slow wave crossing zero is quiet for a few milliseconds but not
// silent, and it is moving fastest there, where a cut stops it.
func gaps(x []float64, rate int, start float64) []Glitch {
	fr := max(int(gapFrame*float64(rate)), 1)
	var lv, sl []float64
	for i := 0; i+fr <= len(x); i += fr {
		var s, d float64
		for k, v := range x[i : i+fr] {
			s += v * v
			if k > 0 {
				d += (v - x[i+k-1]) * (v - x[i+k-1])
			}
		}
		lv = append(lv, math.Sqrt(s/float64(fr)))
		sl = append(sl, math.Sqrt(d/float64(max(fr-1, 1))))
	}
	out := []Glitch{}
	for i := 4; i < len(lv); i++ {
		ref := max(lv[i-4], lv[i-3], lv[i-2])
		if ref < gapLoud || lv[i] >= gapFall*ref || lv[i] >= gapSilent || lv[i-2] < 0.5*ref ||
			sl[i] >= gapFall*max(sl[i-4], sl[i-3], sl[i-2]) {
			continue
		}
		j := i
		for j < len(lv) && lv[j] < 0.1*ref {
			j++
		}
		dur := float64(j-i+1) * gapFrame
		if j >= len(lv) || dur > gapMax {
			i = j
			continue
		}
		// It came back: the level within 0.5 s is near what it was.
		back := false
		for k := j; k < min(j+int(0.5/gapFrame), len(lv)); k++ {
			if lv[k] >= 0.3*ref {
				back = true
				break
			}
		}
		if back {
			at := start + float64((i-1)*fr)/float64(rate)
			out = append(out, Glitch{Kind: "gap", At: at, MS: dur * 1000, Said: fmt.Sprintf("the sound cut out for %.0f ms at %.2f s", dur*1000, at)})
		}
		i = j
	}
	return out
}

// clicks finds jumps between samples: a second difference clickJump times
// the local one, away from any onset.
func clicks(x []float64, rate int, start float64, onsets []Onset) []Glitch {
	out := []Glitch{}
	if len(x) < 3 {
		return out
	}
	d := make([]float64, len(x))
	for i := 2; i < len(x); i++ {
		d[i] = math.Abs(x[i] - 2*x[i-1] + x[i-2])
	}
	win := max(rate/200, 8) // 5 ms each side
	// A running sum of squares gives each sample's local level.
	cum := make([]float64, len(d)+1)
	for i, v := range d {
		cum[i+1] = cum[i] + v*v
	}
	last := -1.0
	for i := 2; i < len(d); i++ {
		if d[i] < clickLevel {
			continue
		}
		lo, hi := max(i-win, 0), min(i+win, len(d))
		local := math.Sqrt((cum[hi] - cum[lo] - d[i]*d[i]) / float64(hi-lo-1))
		if d[i] < clickJump*local {
			continue
		}
		at := start + float64(i)/float64(rate)
		near := false
		for _, o := range onsets {
			if math.Abs(o.At-at) < 0.01 {
				near = true
				break
			}
		}
		if near || at-last < 0.02 {
			continue
		}
		last = at
		out = append(out, Glitch{Kind: "click", At: at, Said: fmt.Sprintf("a click at %.3f s", at)})
	}
	return out
}

// lumpsPlayed finds voices that started late, and voices due apart that
// started together.
func lumpsPlayed(played []Played) []Glitch {
	out := []Glitch{}
	var late []Played
	for _, p := range played {
		if p.Started && p.LateMS > lateNoticedMS {
			late = append(late, p)
		}
	}
	sort.SliceStable(late, func(i, j int) bool { return late[i].At < late[j].At })
	for i := 0; i < len(late); {
		j := i + 1
		dues := map[float64]bool{late[i].Due: true}
		worst := late[i].LateMS
		for j < len(late) && late[j].At-late[i].At < lumpWithin {
			dues[late[j].Due] = true
			worst = max(worst, late[j].LateMS)
			j++
		}
		g := Glitch{Kind: "late", At: late[i].At, MS: worst, Notes: j - i}
		if len(dues) > 1 {
			g.Kind = "lump"
			g.Said = fmt.Sprintf("%d notes due at %d different times started together at %.2f s, up to %.0f ms late", j-i, len(dues), late[i].At, worst)
		} else {
			g.Said = fmt.Sprintf("%d note(s) started %.0f ms late at %.2f s", j-i, worst, late[i].At)
		}
		out = append(out, g)
		i = j
	}
	return out
}

// lumpsHeard finds, without a voice log, onsets no note was sent for that
// come after notes heard missing: the notes, late, heard at once.
func lumpsHeard(cmp *Comparison) []Glitch {
	out := []Glitch{}
	for _, e := range cmp.Extra {
		dues := map[float64]bool{}
		n := 0
		for _, m := range cmp.Missing {
			if m.At < e.At-matchWindow && m.At > e.At-2 {
				dues[m.At] = true
				n++
			}
		}
		if n == 0 {
			continue
		}
		g := Glitch{Kind: "late", At: e.At, Notes: n, Said: fmt.Sprintf("notes due before %.2f s were heard late, at once", e.At)}
		if len(dues) > 1 {
			g.Kind = "lump"
			g.Said = fmt.Sprintf("%d notes due at %d different times were heard together at %.2f s", n, len(dues), e.At)
		}
		out = append(out, g)
	}
	return out
}

// criticSaid is the critique in sentences, the verdict first.
func criticSaid(cr Critique) []string {
	var said []string
	var bad []string
	for _, g := range cr.Glitches {
		bad = append(bad, g.Said)
	}
	if cr.ClippedMS > 0 {
		bad = append(bad, fmt.Sprintf("it clipped for %.0f ms", cr.ClippedMS))
	}
	if ag := cr.Agreement; ag != nil && len(ag.NeverStarted) > 0 {
		bad = append(bad, fmt.Sprintf("%d note(s) sent never started a voice", len(ag.NeverStarted)))
	}
	if len(bad) == 0 {
		said = append(said, "Clean: no dropouts, clicks, lumps, late voices or clipping.")
	} else {
		said = append(said, "Problems: "+strings.Join(bad, "; ")+".")
	}
	if ag := cr.Agreement; ag != nil {
		s := fmt.Sprintf("Notes: %d sent, ", ag.Sent)
		if ag.Played >= 0 {
			s += fmt.Sprintf("%d started (latest %.1f ms after due", ag.Played, ag.PlayedLateMaxMS)
			if ag.Stolen > 0 {
				s += fmt.Sprintf(", %d cut short by voice stealing", ag.Stolen)
			}
			s += "), "
		}
		s += fmt.Sprintf("%d heard, %d not heard (furthest %.1f ms off).", ag.Heard, ag.Missing, ag.HeardLateMaxMS)
		said = append(said, s)
	}
	if t := cr.Timing; t != nil {
		feel := "straight"
		switch {
		case t.SwingPct > 15:
			feel = "swung"
		case t.SwingPct > 5:
			feel = "slightly swung"
		case t.SwingPct < -5:
			feel = "pushed (off-beats early)"
		}
		said = append(said, fmt.Sprintf("Timing: heard %.1f ms late on average, spread %.1f ms; tempo %.1f BPM (sent %.0f); %s (swing %.0f%%).",
			t.LateMeanMS, t.LateSpreadMS, t.TempoBPM, t.SentBPM, feel, t.SwingPct))
	}
	if len(cr.Bars) > 0 {
		var bs []string
		for i, b := range cr.Bars {
			if b == "" {
				b = "no clear chord"
			}
			if i < len(cr.BarsPlayed) && cr.BarsPlayed[i] != "" && cr.BarsPlayed[i] != b {
				b = cr.BarsPlayed[i] + " played, " + b + " heard"
			}
			bs = append(bs, fmt.Sprintf("bar %d %s", i+1, b))
		}
		said = append(said, "Chords: "+strings.Join(bs, ", ")+".")
	}
	if d := cr.KeysOverDrumsDB; d != nil {
		switch {
		case *d > 6:
			said = append(said, fmt.Sprintf("Balance: the keys are %.1f dB over the drums; the drums are buried.", *d))
		case *d < -6:
			said = append(said, fmt.Sprintf("Balance: the drums are %.1f dB over the keys; the keys are buried.", -*d))
		default:
			said = append(said, fmt.Sprintf("Balance: keys and drums within %.1f dB of each other.", math.Abs(*d)))
		}
	}
	tone := []string{fmt.Sprintf("Tone: %.0f dB of the energy under 120 Hz", cr.LowDB)}
	if cr.LowDB > -3 {
		tone = append(tone, "the low end builds up")
	}
	tone = append(tone, fmt.Sprintf("%.0f dB from 2 to 5 kHz", cr.HarshDB))
	if cr.HarshDB > -10 {
		tone = append(tone, "harsh")
	}
	rough := "smooth"
	switch {
	case cr.Roughness > 0.5:
		rough = "rough, beating"
	case cr.Roughness > 0.2:
		rough = "some beating"
	}
	tone = append(tone, fmt.Sprintf("roughness %.2f (%s)", cr.Roughness, rough))
	said = append(said, strings.Join(tone, ", ")+".")
	said = append(said, fmt.Sprintf("Level: %.1f LUFS, peak %.1f dBFS, range %.1f LU, crest %.1f dB.", cr.LUFS, cr.PeakDB, cr.RangeLU, cr.CrestDB))
	return said
}

// playedBars is the chord of the pitch classes of the keys' voices that
// started in each of bars bars, each counted once, so a doubled bass does not
// outweigh the third; "" where none did.
func playedBars(played []Played, tempo float64, bars int) []string {
	bar := barBeats * 60 / tempo
	out := make([]string, bars)
	for i := range out {
		var chroma [12]float64
		for _, p := range played {
			if p.Source == "keys" && p.Started && p.At >= float64(i)*bar-0.05 && p.At < float64(i+1)*bar-0.05 {
				chroma[((p.Key%12)+12)%12] = 1
			}
		}
		out[i] = ChordName(chroma)
	}
	return out
}
