package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// GraphicArtist is the Graphic Artist's four oscillators, shared by the page
// (graphicartist_js.go) and a native rack.
type GraphicArtist struct {
	// The Graphic Artist — a digital re-creation of Mitchell Waite's 1975 Popular
	// Electronics "Oscilloscope Graphic Artist" (Nov 1975), which drives a scope's
	// X/Y inputs with two harmonically-related signals to draw 3D-looking Lissajous
	// wireframes.
	//
	// Model (from the article): four relaxation oscillators A/B/C/D, each selectable
	// square or triangle. A is the fixed master; B/C/D lock to it at INTEGER
	// harmonics (this is the sync the original circuit was supposed to enforce — a
	// wiring error on a sync input let them free-run, which is why real builds drew
	// an unstable, unimpressive blur). Here we get perfect lock for free by making
	// B/C/D exact integer multiples of A, so the figure is always a stable closed
	// curve.
	//
	// 	carrier C is split ±45°; the B envelope modulates each phase:
	// 	  VERT  = levelA·A + levelB·(B · C+45)
	// 	  HORIZ = levelD·D + levelB·(B · C-45)
	//
	// The two perpendicular modulated components are what create the 3D volume
	// illusion on a real (2D) scope; we also lift that component onto a real Z so
	// the figure has genuine depth and rotates in the 3D pipeline.
	//
	// Any oscillator can be replaced, as the article allows: "connect it in
	// place of one of the oscillators … by disconnecting one waveform switch
	// input" (Waite 1975, "Operation"). Its source is then a generator, the
	// rack's signal or a Mixer send (GraphicArtistSources). B, C and D can
	// also run free of A's sync, and C's split can be the article's RC networks.
	levelA float32
	levelB float32
	levelD float32
	harmB  float32 // integer harmonics of the master (A)
	harmC  float32 // carrier — higher = denser wireframe hatching
	harmD  float32 // D at the fundamental → base rectangle vs A
	waveA  float32 // 0 = triangle, 1 = square
	waveB  float32
	waveC  float32
	waveD  float32
	phase  float32 // advances each frame → the figure slowly drifts/animates

	// srcA to srcD are each oscillator's source, a position of
	// GraphicArtistSources: 0 is the oscillator itself.
	srcA, srcB, srcC, srcD float32
	// syncB to syncD are 1 where the oscillator is synced to A, 0 where it
	// runs free.
	syncB, syncC, syncD float32
	// freeB to freeD are the continuous HARMONIC pots, as multiples of A:
	// an internal oscillator's frequency while it runs free.
	freeB, freeC, freeD float32
	// slipB to slipD are how fast each slips against A, in Hz off lock.
	slipB, slipC, slipD float32
	// split is C's phase split: 0 exactly ±45°, 1 the article's RC networks.
	split float32

	// drift is B, C and D's phase against A from their slip, in radians,
	// carried from frame to frame.
	drift [3]float64
	// frames is how many of the page's frames the last Drift stood for,
	// which the audio sources' peaks decay over.
	frames float64
	// peak is each oscillator's audio source's recent peak, A to D.
	peak  [4]float32
	feeds GraphicArtistFeeds
	noise uint32
	// rcIn, rcLead and rcLag are the RC split's working buffers.
	rcIn, rcLead, rcLag []float64
}

// GraphicArtistFeeds is what a rack has to put in place of the oscillators.
// A nil func is a source the rack does not have, read as a disconnected
// input: a flat line.
type GraphicArtistFeeds struct {
	// Gen is generator i (0 to 3, Gen 1 to 4) as its knobs set it.
	Gen func(i int) audiosrc.GenVoice
	// Rack is the newest n samples of the rack's signal, left and right,
	// oldest first; Sends the same of the Mixer's MOD A and MOD B.
	Rack  func(n int) (l, r []float32)
	Sends func(n int) (a, b []float32)
	// SampleRate is the rate Rack and Sends are at.
	SampleRate float64
}

// GraphicArtistSources name the positions of an oscillator's source knob.
var GraphicArtistSources = []string{"int", "gen1", "gen2", "gen3", "gen4", "rack L", "rack R", "rack", "mod A", "mod B"}

// The source knob's positions.
const (
	gaSrcInternal = 0
	gaSrcGen1     = 1 // to gaSrcGen1+3, Gen 4
	gaSrcRackL    = 5
	gaSrcRackR    = 6
	gaSrcRack     = 7
	gaSrcModA     = 8
	gaSrcModB     = 9
)

// gaHzA is oscillator A's frequency: "fixed at approximately 60 Hz by R8 and
// C1" (Waite 1975, "Circuit Details"). A generator in A's place sets its own.
const gaHzA = 60

// The phase networks' time constants, from the parts list: C9-R24 (0.01 µF,
// 47 kΩ) shifts C "by +45°" and C10-R25 (0.001 µF, 4.7 kΩ) "by -45°"
// (Waite 1975, "Circuit Details"). Each is exact at one frequency only:
// 339 Hz for the lead and 33.9 kHz for the lag.
const (
	gaTauLead = 47e3 * 0.01e-6
	gaTauLag  = 4.7e3 * 0.001e-6
)

// The slips' defaults in Hz: gentle and apart, so the bulge, the coils and
// the base each move at a pace of their own.
const (
	gaSlipB = 0.06
	gaSlipC = 0.15
	gaSlipD = 0.04
)

// gaRCGrid is how many points per A period the RC split evaluates C at.
const gaRCGrid = 8192

// NewGraphicArtist is the Graphic Artist at the page's defaults.
func NewGraphicArtist() *GraphicArtist {
	return &GraphicArtist{levelA: 0.55, levelB: 0.45, levelD: 0.55, harmB: 2, harmC: 12, harmD: 1,
		syncB: 1, syncC: 1, syncD: 1, freeB: 2, freeC: 12, freeD: 1,
		slipB: gaSlipB, slipC: gaSlipC, slipD: gaSlipD}
}

// GraphicArtistKnobs are its knobs, by the page's ids.
var GraphicArtistKnobs = []string{"ga-la", "ga-lb", "ga-ld", "ga-hb", "ga-hc", "ga-hd", "ga-wa", "ga-wb", "ga-wc", "ga-wd",
	"ga-sa", "ga-sb", "ga-sc", "ga-sd", "ga-yb", "ga-yc", "ga-yd", "ga-fb", "ga-fc", "ga-fd", "ga-ps", "ga-slb", "ga-slc", "ga-sld"}

// knob is the setting knob id holds, or nil.
func (g *GraphicArtist) knob(id string) *float32 {
	switch id {
	case "ga-la":
		return &g.levelA
	case "ga-lb":
		return &g.levelB
	case "ga-ld":
		return &g.levelD
	case "ga-hb":
		return &g.harmB
	case "ga-hc":
		return &g.harmC
	case "ga-hd":
		return &g.harmD
	case "ga-wa":
		return &g.waveA
	case "ga-wb":
		return &g.waveB
	case "ga-wc":
		return &g.waveC
	case "ga-wd":
		return &g.waveD
	case "ga-sa":
		return &g.srcA
	case "ga-sb":
		return &g.srcB
	case "ga-sc":
		return &g.srcC
	case "ga-sd":
		return &g.srcD
	case "ga-yb":
		return &g.syncB
	case "ga-yc":
		return &g.syncC
	case "ga-yd":
		return &g.syncD
	case "ga-fb":
		return &g.freeB
	case "ga-fc":
		return &g.freeC
	case "ga-fd":
		return &g.freeD
	case "ga-slb":
		return &g.slipB
	case "ga-slc":
		return &g.slipC
	case "ga-sld":
		return &g.slipD
	case "ga-ps":
		return &g.split
	}
	return nil
}

// Set turns knob id to v, reporting whether the Graphic Artist has it.
func (g *GraphicArtist) Set(id string, v float32) bool {
	p := g.knob(id)
	if p == nil {
		return false
	}
	*p = v
	return true
}

// value is knob id's setting.
func (g *GraphicArtist) value(id string) float32 {
	if p := g.knob(id); p != nil {
		return *p
	}
	return 0
}

// FeedsSet gives the Graphic Artist the rack's generators and signals, for
// the sources that read them.
func (g *GraphicArtist) FeedsSet(f GraphicArtistFeeds) { g.feeds = f }

// gaWave returns a −1..1 waveform sample at phase ph (radians). kind rounds to
// triangle (0) or square (1) — matching the WAVEFORM A/B/C/D toggle switches.
func gaWave(kind float32, ph float64) float64 {
	p := ph / (2 * math.Pi)
	p -= math.Floor(p) // fractional cycle 0..1
	if kind >= 0.5 {   // square
		if p < 0.5 {
			return 1
		}
		return -1
	}
	// triangle: 0 → +1 → 0 → −1 → 0
	switch {
	case p < 0.25:
		return 4 * p
	case p < 0.75:
		return 2 - 4*p
	default:
		return 4*p - 4
	}
}

// source is oscillator k's (0 A to 3 D) source knob, a position of
// GraphicArtistSources.
func (g *GraphicArtist) source(k int) int {
	v := [4]float32{g.srcA, g.srcB, g.srcC, g.srcD}[k]
	return min(max(int(math.Round(float64(v))), 0), len(GraphicArtistSources)-1)
}

// synced reports whether oscillator k (1 B to 3 D) is synced to A. A is the
// master and always is.
func (g *GraphicArtist) synced(k int) bool {
	if k == 0 {
		return true
	}
	return [3]float32{g.syncB, g.syncC, g.syncD}[k-1] >= 0.5
}

// voice is generator source src's voice, and whether the rack has it.
func (g *GraphicArtist) voice(src int) (audiosrc.GenVoice, bool) {
	if g.feeds.Gen == nil || src < gaSrcGen1 || src > gaSrcGen1+3 {
		return audiosrc.GenVoice{}, false
	}
	return g.feeds.Gen(src - gaSrcGen1), true
}

// hzA is A's frequency: 60 Hz, or a generator's in its place.
func (g *GraphicArtist) hzA() float64 {
	if v, ok := g.voice(g.source(0)); ok && v.Freq > 0 {
		return v.Freq
	}
	return gaHzA
}

// ratio is oscillator k's (0 A to 3 D) frequency over A's: its harmonic
// knob while synced, its continuous HARMONIC while free, or a generator's
// frequency over A's. An audio source has none and reads 1.
func (g *GraphicArtist) ratio(k int, hz float64) float64 {
	if k == 0 {
		return 1
	}
	switch src := g.source(k); {
	case src == gaSrcInternal && g.synced(k):
		return float64([3]float32{g.harmB, g.harmC, g.harmD}[k-1])
	case src == gaSrcInternal:
		return float64([3]float32{g.freeB, g.freeC, g.freeD}[k-1])
	default:
		if v, ok := g.voice(src); ok {
			return v.Freq / hz
		}
	}
	return 1
}

// Drift moves the figure on by frames of the page's, at speed scale. Each of
// B, C and D slips against A by its SLIP knob, as the circuit's imperfect
// sync and near-lock HARMONIC pots let it, and one running free of A's sync
// slips as well by its distance from a whole harmonic, over the A cycles the
// frames take at 60 a second: the figure "revolving on the screen" (Waite
// 1975, "Operation"). D slipping tumbles the base, C crawls the coils along
// the tube and B moves the bulge along it.
func (g *GraphicArtist) Drift(frames float64, scale float32) {
	g.phase += float32(0.006 * frames * float64(scale))
	if g.phase > 1e6 {
		g.phase = 0
	}
	g.frames = frames
	hz := g.hzA()
	dt := frames / 60 * float64(scale) // seconds the frames stand for
	slip := [3]float32{g.slipB, g.slipC, g.slipD}
	for k := 1; k <= 3; k++ {
		rate := float64(slip[k-1]) // Hz off lock
		if !g.synced(k) {
			r := g.ratio(k, hz)
			rate += (r - math.Round(r)) * hz
		}
		g.drift[k-1] = math.Mod(g.drift[k-1]+2*math.Pi*rate*dt, 2*math.Pi)
	}
}

// Trace hands put one closed pass of the Lissajous wireframe, steps points,
// at the phase it has drifted to.
func (g *GraphicArtist) Trace(steps int, put func(i int, x, y, z float64)) {
	invN := 0.0
	if steps > 1 {
		invN = 1 / float64(steps-1)
	}
	const q = math.Pi / 4     // ±45° carrier phase split
	const scale = 1.5         // fill the view
	const dQuad = math.Pi / 2 // 90° A↔D offset so the base traces a rectangle, not a diagonal line
	// Sweep the master phase over one full 2π cycle; because B/C/D are integer
	// harmonics the whole figure closes in that span.
	span := 2 * math.Pi
	hz := g.hzA()
	var osc [4]gaOsc
	for k := range osc {
		osc[k] = g.oscillator(k, hz)
	}
	rc := g.split >= 0.5
	if rc {
		g.carrierRC(&osc[2], hz)
	}
	for i := range steps {
		t := float64(i)*invN*span + float64(g.phase)
		a := osc[0].at(t, 0)
		b := osc[1].at(t, 0)
		d := osc[3].at(t, dQuad)
		var cp, cm float64
		if rc {
			cp, cm = g.rcAt(t)
		} else {
			cp = osc[2].at(t, q)
			cm = osc[2].at(t, -q)
		}
		env := float64(g.levelB) * b
		x := (float64(g.levelD)*d + env*cm) * scale
		y := (float64(g.levelA)*a + env*cp) * scale
		z := env * (cp - cm) * 0.7 * scale // perpendicular component → real depth
		put(i, x, y, z)
	}
}

// gaOsc is one oscillator as this frame draws it, from whichever source.
type gaOsc struct {
	src   int     // a position of GraphicArtistSources
	wave  float32 // the internal oscillator's waveform
	voice audiosrc.GenVoice
	ratio float64 // its frequency over A's
	sync  bool
	drift float64 // its phase against A from its slip
	hz    float64 // A's frequency
	t0    float64 // the trace's first phase of A, where the envelope's now is
	noise *uint32

	// An audio source's samples, scaled to its peak; trig the fractional
	// index where the A cycle starting at phase cycle0 of A falls, sr their
	// rate, and period its own period in seconds, 0 when it has none.
	buf    []float64
	trig   float64
	cycle0 float64
	sr     float64
	period float64
}

// oscillator is oscillator k (0 A to 3 D) for this frame.
func (g *GraphicArtist) oscillator(k int, hz float64) gaOsc {
	o := gaOsc{src: g.source(k), wave: [4]float32{g.waveA, g.waveB, g.waveC, g.waveD}[k], hz: hz, t0: float64(g.phase), noise: &g.noise}
	o.sync = g.synced(k)
	o.ratio = g.ratio(k, hz)
	if k > 0 {
		o.drift = g.drift[k-1]
	}
	switch {
	case o.src == gaSrcInternal:
	case o.src <= gaSrcGen1+3:
		v, ok := g.voice(o.src)
		if !ok {
			v.On = false
		}
		o.voice = v
	default:
		g.audio(&o, k)
	}
	return o
}

// audio fills in o's samples from its audio source: the newest four A
// periods, with the A cycle drawn starting at a rising zero crossing while it
// is synced, as a scope triggers, and at a fixed distance from the newest
// sample while it runs free, so it rolls. Scaled by the source's recent peak,
// as the Mod matrix scales one.
func (g *GraphicArtist) audio(o *gaOsc, k int) {
	sr := g.feeds.SampleRate
	if sr <= 0 {
		sr = 48000
	}
	// Four periods within what a source keeps for a snapshot.
	n := min(max(int(math.Round(sr/o.hz)), 2), audiosrc.DefaultRingSize/4)
	var l, r []float32
	switch o.src {
	case gaSrcRackL, gaSrcRackR, gaSrcRack:
		if g.feeds.Rack != nil {
			l, r = g.feeds.Rack(4 * n)
		}
	case gaSrcModA, gaSrcModB:
		if g.feeds.Sends != nil {
			l, r = g.feeds.Sends(4 * n)
		}
	}
	if len(l) < 4*n || len(r) < len(l) {
		return // not yet four periods of it: a flat line
	}
	x := make([]float64, len(l))
	m := 0.0
	for i := range x {
		switch o.src {
		case gaSrcRackL, gaSrcModA:
			x[i] = float64(l[i])
		case gaSrcRackR, gaSrcModB:
			x[i] = float64(r[i])
		default:
			x[i] = (float64(l[i]) + float64(r[i])) / 2
		}
		m = max(m, math.Abs(x[i]))
	}
	FeatureNorm(&g.peak[k], float32(m), float32(max(g.frames, 1)))
	if p := float64(g.peak[k]); p > 1e-9 {
		for i := range x {
			x[i] /= p
		}
	}
	o.buf, o.sr = x, sr
	o.cycle0 = 2 * math.Pi * math.Floor(o.t0/(2*math.Pi))
	o.trig = float64(len(x) - 2*n)
	ups := gaRisingCrossings(x, 0.1)
	if o.sync {
		// The newest crossing that leaves a period before it for the RC
		// split's run-in and two after it for the trace.
		for j := len(ups) - 1; j >= 0; j-- {
			if c := ups[j]; c >= float64(n) && c <= float64(len(x)-2*n) {
				o.trig = c
				break
			}
		}
	}
	if len(ups) > 1 {
		o.period = (ups[len(ups)-1] - ups[0]) / float64(len(ups)-1) / sr
	}
}

// gaRisingCrossings are the fractional indexes where x rises through zero,
// each after it has been below −hyst of its peak: a scope's trigger, which
// noise near zero does not fire twice.
func gaRisingCrossings(x []float64, hyst float64) []float64 {
	m := 0.0
	for _, v := range x {
		m = max(m, math.Abs(v))
	}
	if m == 0 {
		return nil
	}
	h := hyst * m
	var ups []float64
	armed := false
	for i, v := range x {
		switch {
		case v < -h:
			armed = true
		case armed && v >= 0 && i > 0:
			p := x[i-1]
			ups = append(ups, float64(i-1)+(0-p)/(v-p))
			armed = false
		}
	}
	return ups
}

// phaseAt is the oscillator's own phase at phase t of A: reset at every A
// cycle while synced (hard sync), and running on while free, either way
// moved on by its slip.
func (o *gaOsc) phaseAt(t float64) float64 {
	switch {
	case !o.sync:
		return o.ratio*t + o.drift
	case o.ratio == math.Trunc(o.ratio):
		// A whole harmonic is the same either way, and this is the original
		// expression, so with no slip yet the figure is the same bit for bit.
		return t*o.ratio + o.drift
	default:
		return o.ratio*(t-2*math.Pi*math.Floor(t/(2*math.Pi))) + o.drift
	}
}

// at is the oscillator's value at phase t of A, shifted by off radians of
// its own phase: an audio source by that share of its own period.
func (o *gaOsc) at(t, off float64) float64 {
	switch {
	case o.src == gaSrcInternal:
		return gaWave(o.wave, o.phaseAt(t)+off)
	case o.src <= gaSrcGen1+3:
		if o.voice.On && !o.voice.Periodic() {
			// Noise and the stimuli have no phase to evaluate; drawn as noise.
			*o.noise = *o.noise*1664525 + 1013904223
			return (float64(*o.noise>>8)/(1<<23) - 1) * o.voice.Amp
		}
		return o.voice.At(o.phaseAt(t)+off, (t-o.t0)/(2*math.Pi*o.hz))
	}
	if o.buf == nil {
		return 0
	}
	sec := (t-o.cycle0)/(2*math.Pi*o.hz) + off/(2*math.Pi)*o.period
	f := o.trig + sec*o.sr
	j := int(math.Floor(f))
	if j < 0 {
		return o.buf[0]
	}
	if j >= len(o.buf)-1 {
		return o.buf[len(o.buf)-1]
	}
	w := f - float64(j)
	return o.buf[j]*(1-w) + o.buf[j+1]*w
}

// carrierRC runs C through the article's two phase networks, the lead
// C9-R24 and the lag C10-R25, so its split, and with it the figure's depth,
// is ±45° at one frequency each and moves with C's. C is evaluated on a fine
// grid from one A period before the trace, so the networks have settled.
func (g *GraphicArtist) carrierRC(c *gaOsc, hz float64) {
	n := 2*gaRCGrid + 1
	if cap(g.rcIn) < n {
		g.rcIn, g.rcLead, g.rcLag = make([]float64, n), make([]float64, n), make([]float64, n)
	}
	in, lead, lag := g.rcIn[:n], g.rcLead[:n], g.rcLag[:n]
	t0 := float64(g.phase) - 2*math.Pi
	for j := range in {
		in[j] = c.at(t0+float64(j)*2*math.Pi/gaRCGrid, 0)
	}
	h := 1 / (hz * gaRCGrid)
	gaLowPass(in, h, gaTauLead, lead)
	for j := range lead {
		lead[j] = in[j] - lead[j] // the voltage across R24: C9-R24 is a high-pass
	}
	gaLowPass(in, h, gaTauLag, lag)
}

// rcAt is the RC split's two carriers at phase t of A, from carrierRC's grid.
func (g *GraphicArtist) rcAt(t float64) (lead, lag float64) {
	f := (t - float64(g.phase) + 2*math.Pi) / (2 * math.Pi) * gaRCGrid
	j := min(max(int(f), 0), 2*gaRCGrid-1)
	w := f - float64(j)
	return g.rcLead[j]*(1-w) + g.rcLead[j+1]*w, g.rcLag[j]*(1-w) + g.rcLag[j+1]*w
}

// gaLowPass is a first-order RC low-pass of time constant tau over x, samples
// h seconds apart, into y: solved exactly for x moving in straight lines
// between samples, so it holds for any tau against h, even a corner above
// the samples' Nyquist frequency. It starts settled at x[0].
func gaLowPass(x []float64, h, tau float64, y []float64) {
	if len(x) == 0 {
		return
	}
	a := math.Exp(-h / tau)
	y[0] = x[0]
	for j := 1; j < len(x); j++ {
		s := (x[j] - x[j-1]) / h * tau
		y[j] = x[j] - s + (y[j-1]-x[j-1]+s)*a
	}
}
