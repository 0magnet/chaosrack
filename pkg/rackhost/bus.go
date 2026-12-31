package rackhost

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/takens"
)

// The rack's signal, RACK L and R: every source the rack makes, and the
// capture, mixed by the Mixer's RACK rows, as the page's bus (audiosrc.Bus)
// mixes them for everything that analyzes the rack. The audio models draw
// it. It is made with the speakers' samples while they play, and on the
// clock while they do not, so a model of the capture moves with nothing to
// hear.

// rackRows are the Mixer's RACK rows, left and right.
var rackRows = [2]string{"rl", "rr"}

// modRows are the Mixer's sends to modulation, MOD A and MOD B.
var modRows = [2]string{"ma", "mb"}

// capKeys are the Mixer's capture columns, left and right: on RACK rows only,
// never on the speakers.
var capKeys = [2]string{"cl", "cr"}

// busRing is how much of the rack's signal is kept: more than any audio
// model's window, 500 ms and two delays of 512 samples.
const busRing = 2 * sampleRate

// maxIdleMake is the most of the signal one look makes while the speakers are
// idle: a panel that looked away does not come back to seconds of work.
const maxIdleMake = sampleRate / 2

// speakersIdleAfter is how long after the speakers last made samples a look
// makes them instead. A browser's speakers make 0.4 s ahead in chunks
// (pkg/hostaudio), and a busy page holds them up past a tenth of a second;
// making the same stretch twice then only made the page busier.
const speakersIdleAfter = 750 * time.Millisecond

// rackBus is the rack's signal: its gains and the recent stretch of it.
type rackBus struct {
	gain [2][nSources]float64 // each column's gain on RACK L and R
	cap  [2][2]float64        // the capture's, CAP L and R, on each
	ring [2][]float32
	// capRing is the capture as it came in, unmixed, beside the ring: what a
	// scope probing CAP L or R shows wherever the Mixer sends it.
	capRing [2][]float32
	at      int // where the next sample goes
	n       int // how many samples the ring holds
	// made counts every sample the bus has made, so a reader can take only
	// what is new since it last read (since).
	made int
	// lead is how many of the newest samples the speakers have not played
	// yet (sound.leadSet): what is read ends at the one heard now.
	lead int
	// keys is the Keys, left and right: a side each, or while SPREAD is on
	// the voices it deals to this bus (keyspread.go).
	keys [2]float64
	// layers is the Looper's, left and right.
	layers *[looper.LayersMost][2]float64
	// own is what the speakers play now, where the capture is the rack's own
	// speakers and not the machine's sound, and nil otherwise.
	own *speakersOwn
}

// speakersOwn is one sample of what the speakers play: each column's gain on
// them, the Keys left and right, and the two sides.
type speakersOwn struct {
	spk   *[2][nSources]float64
	keys  [2]float64
	volts [3]float64 // Wander's, as the speakers have them
	sides [2]float32
}

// next takes the speakers' next sample, the Keys' ky, Wander's volts and the two sides, and
// gives the capture to mix beside it: none in loopback, where it is the
// speakers as they were.
func (o *speakersOwn) next(ky [2]float64, volts [3]float64, left, right, capL, capR float32, loopback bool) (l, r float32) {
	if o == nil {
		return capL, capR
	}
	o.keys, o.volts, o.sides = ky, volts, [2]float32{left, right}
	if loopback {
		return 0, 0
	}
	return capL, capR
}

// on reports whether anything is in the mix.
func (b *rackBus) on() bool { return b.capOn() || b.uses() }

// uses reports whether a column the rack makes is in the mix.
func (b *rackBus) uses() bool {
	for side := range b.gain {
		for _, g := range b.gain[side] {
			if g != 0 {
				return true
			}
		}
	}
	return false
}

// capOn reports whether the capture is in the mix.
func (b *rackBus) capOn() bool { return b.cap != [2][2]float64{} }

// push adds a sample of the mix of v and the capture's cl and cr.
func (b *rackBus) push(v *[nSources]float64, cl, cr float32) {
	if b.ring[0] == nil {
		b.ring = [2][]float32{make([]float32, busRing), make([]float32, busRing)}
		b.capRing = [2][]float32{make([]float32, busRing), make([]float32, busRing)}
	}
	b.capRing[0][b.at], b.capRing[1][b.at] = cl, cr
	if b.own != nil {
		b.capRing[0][b.at] += b.own.sides[0]
		b.capRing[1][b.at] += b.own.sides[1]
	}
	for side := range b.ring {
		b.ring[side][b.at] = float32(b.side(v, cl, cr, side))
	}
	b.at = (b.at + 1) % busRing
	b.n = min(b.n+1, busRing)
	b.made++
}

// last puts the newest samples of the mix in l and r.
func (b *rackBus) last(l, r []float32) {
	for j := range l {
		i := (b.at - len(l) + j + busRing) % busRing
		l[j], r[j] = b.ring[0][i], b.ring[1][i]
	}
}

// keep adds a sample made already, for a bus that is one source's.
func (b *rackBus) keep(l, r float32) {
	if b.ring[0] == nil {
		b.ring = [2][]float32{make([]float32, busRing), make([]float32, busRing)}
	}
	b.ring[0][b.at], b.ring[1][b.at] = l, r
	b.at = (b.at + 1) % busRing
	b.n = min(b.n+1, busRing)
	b.made++
}

// side is one side of the mix of v and the capture's cl and cr. A column with
// a pin of its own here is not taken off the speakers too, which would be the
// same sound twice.
func (b *rackBus) side(v *[nSources]float64, cl, cr float32, side int) float64 {
	x := b.cap[side][0]*float64(cl) + b.cap[side][1]*float64(cr)
	for i, g := range b.gain[side] {
		switch {
		case g == 0 && b.own != nil:
			for c, at := range b.cap[side] {
				y := v[i]
				switch {
				case i == srcKY:
					y = b.own.keys[c]
				case i >= srcW && i < srcL1:
					y = b.own.volts[i-srcW]
				case i >= srcL1 && b.layers != nil:
					y = b.layers[i-srcL1][c]
				}
				x += at * b.own.spk[c][i] * y
			}
		case g == 0:
		case i == srcKY:
			x += g * b.keys[side]
		case i >= srcL1 && b.layers != nil:
			x += g * b.layers[i-srcL1][side]
		default:
			x += g * v[i]
		}
	}
	return x
}

// since is the samples made after the first from of them, up to the one
// heard now, oldest first, or the newest the ring still holds, and the
// count to read from next time.
func (b *rackBus) since(from int) (l, r []float32, next int) {
	end := b.made - b.lead
	l, r = b.window(max(end-from, 0))
	return l, r, end
}

// window is the n samples of each side up to the one heard now, oldest
// first, or as many as there are.
func (b *rackBus) window(n int) (l, r []float32) {
	return newestOf(b.ring, b.at-b.lead, min(n, b.n-b.lead))
}

// capWindow is the n samples of the capture as it came in up to the one
// heard now, or as many as there are.
func (b *rackBus) capWindow(n int) (l, r []float32) {
	return newestOf(b.capRing, b.at-b.lead, min(n, b.n-b.lead))
}

// newestOf is the n samples before at in ring, oldest first.
func newestOf(ring [2][]float32, at, n int) (l, r []float32) {
	n = max(n, 0)
	l, r = make([]float32, n), make([]float32, n)
	for k := range n {
		i := ((at-n+k)%busRing + busRing) % busRing
		l[k], r[k] = ring[0][i], ring[1][i]
	}
	return l, r
}

// capture is the machine's audio coming in, as the page's server captures it
// (pkg/audiocap): stereo at the rack's rate, kept a second deep, the newest
// kept when the rack falls behind.
type capture struct {
	mu   sync.Mutex
	fifo [2][]float32
	most int // the most samples that came in at once
	stop func()
	// loopback is the capture being the rack's own speakers, fed as it
	// renders them, where the machine's audio cannot be had.
	loopback bool
	err      error
	// choice has the speakers read past a capture that is quiet, or that
	// brings nothing.
	choice audiosrc.DirectChoice
	// apart is whether the rack's own sound is left out of the capture, which
	// the speakers are then added to. echo is ECHO, which asks for it with
	// the rest.
	apart atomic.Bool
	echo  bool
}

// open starts the capture of source: without the rack's own sound where that
// can be, unless ECHO is on.
func (c *capture) open(source string) (func(), error) {
	c.apart.Store(false)
	if source == captureMic || c.echo || startCaptureApart == nil {
		return startCapture(source, c.write)
	}
	return startCaptureApart(source, c.write, c.apart.Store)
}

// passes reports whether the speakers may be read past the capture: while it
// is the machine's sound and not the microphone's.
func (c *capture) passes(s *sound) bool {
	return c.running() && !c.loopback && !s.speakersHeard && !s.mic.on
}

// ownPassed is what the rack's buses take for sample j, which the speakers
// have as left and right: speakers where the capture is passed by, or nil.
//
// With the rack's own sound left out of the capture it is both, always.
func (s *sound) ownPassed(j int, left, right float32, speakers *speakersOwn) (own *speakersOwn, passed bool) {
	if s.capt.apart.Load() {
		s.rack.own, s.mod.own = speakers, speakers
		return speakers, false
	}
	if passed = s.capt.passed(s.capL[j], s.capR[j], left, right); passed {
		own = speakers
	}
	s.rack.own, s.mod.own = own, own
	return own, passed
}

// passed takes one sample of the capture and of the speakers, left and right,
// and reports whether the speakers are the one to read.
func (c *capture) passed(capL, capR, left, right float32) bool {
	return c.choice.Step(max(capL, -capL, capR, -capR), max(left, -left, right, -right), 1.0/sampleRate)
}

// errCaptureNone is a capture's error where the platform never lets the
// machine's audio be heard, which SoundErr leaves unsaid.
var errCaptureNone = errors.New("no capture of what is playing on this platform")

// captureDepth is how much of the capture waits to be mixed.
const captureDepth = sampleRate

// captureSlack is how much more than one arrival and one taking may wait, for
// chunks that come late. What is older was missed and is dropped.
const captureSlack = sampleRate / 20

// startCapture is how a capture starts (hostCapture). Tests replace it.
var startCapture = hostCapture

// startCaptureApart is startCapture for the machine's sound without the rack's
// own, where that can be told apart (hostCaptureApart), or nil. apart is told
// whether it is left out now.
var startCaptureApart = hostCaptureApart

// CaptureStartSet replaces how the rack starts its capture, for a front end
// that has audio of its own to hand in, such as a canvas-only page
// (pkg/canvasrack). start is given the source wanted and a write that takes
// interleaved stereo at SampleRate, and returns how to stop. Call it before
// the rack is made.
func CaptureStartSet(start func(source string, write func([]float32) error) (stop func(), err error)) {
	startCapture, startCaptureApart = start, nil
}

// write takes a chunk of the capture, interleaved left and right.
func (c *capture) write(p []float32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.most = max(c.most, len(p)/2)
	for i := 0; i+1 < len(p); i += 2 {
		c.fifo[0] = append(c.fifo[0], p[i])
		c.fifo[1] = append(c.fifo[1], p[i+1])
	}
	if over := len(c.fifo[0]) - captureDepth; over > 0 {
		c.fifo[0] = append(c.fifo[0][:0], c.fifo[0][over:]...)
		c.fifo[1] = append(c.fifo[1][:0], c.fifo[1][over:]...)
	}
	return nil
}

// take moves n samples of the capture into l and r: what has come in, the
// rest silence. It keeps to the newest: samples that piled up while nothing
// took them would otherwise delay every one after.
func (c *capture) take(l, r []float32, n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	from := max(len(c.fifo[0])-n-c.most-captureSlack, 0)
	to := min(from+n, len(c.fifo[0]))
	k := to - from
	copy(l, c.fifo[0][from:to])
	copy(r, c.fifo[1][from:to])
	clear(l[k:n])
	clear(r[k:n])
	c.fifo[0] = append(c.fifo[0][:0], c.fifo[0][to:]...)
	c.fifo[1] = append(c.fifo[1][:0], c.fifo[1][to:]...)
}

// running reports whether the capture is open.
func (c *capture) running() bool { return c.stop != nil }

// close stops the capture.
func (c *capture) close() {
	if c.stop != nil {
		c.stop()
		c.stop, c.loopback = nil, false
	}
	c.mu.Lock()
	c.fifo, c.most = [2][]float32{}, 0
	c.mu.Unlock()
}

// needCapture opens the capture while an audio model draws a mix it is in,
// and closes it otherwise: the machine's audio is listened to only while
// something shows it. The Mixer's MIC switch records the microphone; off, the
// capture is what the machine plays, and where the rack cannot hear that
// (Android, or no sound server) it is the rack's own sound, as a monitor of
// its speakers, and SoundErr says so. Called with r.mu held.
func (r *Rack) needCapture() {
	s := r.sound
	// Held throughout: opening or closing a record waits on nothing that
	// takes it, since the capture's writer takes only its own lock.
	s.mu.Lock()
	defer s.mu.Unlock()
	want := r.powered() && s.rack.capOn() && (r.modelsAny(listens) || r.videoIn.inside.on && attractor.InsideListens(r.videoIn.inside.model) || (r.model() == "ruttetra" || r.ruttBehindNow()) && attractor.RuttListens(r.number) ||
		r.model() == attractor.ScanimateModel && attractor.ScanimateListens(r.number) ||
		r.model() == attractor.OscilloscopeModel && attractor.OscilloscopeListens(r.number) || r.linesListen(r.model()) || r.slow.listening) || s.mod.capOn() && (r.modRouted() || r.modelsAny(attractor.SoundsFour)) || s.observedCapture()
	c := &s.capt
	switch {
	case want && r.fed:
		// Handed its samples (offline.go): nothing to open.
	case want && !c.running() && c.err == nil:
		source := r.audioSource
		if s.mic.on && !s.mic.asking {
			source = captureMic
		}
		stop, err := c.open(source)
		switch {
		case err == nil:
			c.stop, c.choice = stop, audiosrc.NewDirectChoice()
		case source == captureMic:
			// Refused, or no microphone: MIC goes back off and says why.
			s.mic.on, s.mic.err = false, fmt.Errorf("the microphone: %w", err)
			r.switchOffQuiet(micSwitch)
		default:
			c.stop, c.loopback = func() {}, true
			if !errors.Is(err, errCaptureNone) {
				c.err = err
			}
		}
	case !want && c.running():
		c.close()
		c.err = nil
	case !want:
		c.err = nil
	}
}

// busLook makes the rack's signal up to now when the speakers are idle, as
// the page's bus is drained each frame whatever is heard, but not while an
// agent observes, whose clock only the speakers move. Called without the
// sound's lock.
func (s *sound) busLook() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.unpowered || s.held || !s.rack.on() && !s.mod.on() || now.Sub(s.filled) < speakersIdleAfter {
		s.made = now
		return
	}
	n := min(int(now.Sub(s.made).Seconds()*sampleRate), maxIdleMake)
	s.made = now
	if n <= 0 {
		return
	}
	if cap(s.idle[0]) < n {
		s.idle = [2][]float32{make([]float32, n), make([]float32, n)}
	}
	s.render(s.idle[0][:n], s.idle[1][:n])
}

// audioOptions are audio model key's knobs. Called with r.mu held.
func (r *Rack) audioOptions(key string) attractor.AudioOptions {
	o := attractor.AudioOptions{SampleRate: sampleRate, WindowMS: float32(r.number(key + "-win"))}
	switch key {
	case "takens", "polar":
		if key == "takens" {
			o.Dim = float32(r.number("takens-dim"))
			o.Axes = float32(r.number("takens-axes"))
			o.Angle = r.turning.Step(float32(r.number("takens-turn")), float64(r.sound.now().UnixNano())/1e6)
		}
		o.Tau = float32(r.number("takens-tau"))
		o.Chan = float32(r.number(key + "-chan"))
		o.Smooth = float32(r.number("takens-smooth"))
		if key == "polar" {
			o.PolarMap = float32(r.number("polar-map"))
			o.PolarDrive = float32(r.number("polar-drive"))
		}
	case "xy", attractor.OscilloscopeModel:
		o.Smooth = float32(r.number(key + "-smooth"))
		o.MidSide = r.number(key+"-basis") > 0.5
	}
	return o
}

// audioFigure is audio model key drawn from the newest of the rack's signal
// at the panel's knobs, as the page draws its newest window, the frame it is
// drawn in, and the lines it is read against: the page's camera fit for an
// embedding, and full scale for the XY. Called with r.mu held.
func (r *Rack) audioFigure(key string) (fig, grat attractor.Figure, fit [][3]float64) {
	if key == "stereo" {
		return r.stereoFigure()
	}
	if key == "takens" {
		r.measureTau()
	}
	o, gain := r.audioOptions(key), r.audioGain(key)
	if key == attractor.OscilloscopeModel {
		key = "xy" // at its own knobs
	}
	l, rt := r.cellWindow(attractor.AudioWindow(key, o))
	r.trailAudio(key, l, rt)
	if key == "xy" {
		// The channels' correlation, before the basis turns them: a property
		// of the source, as the page measures it.
		r.analyzers.ro.corr = attractor.StereoReadout(l, rt)
	}
	fig, ok := attractor.AudioFigure(key, l, rt, len(l), o)
	if !ok {
		fig = attractor.Figure{Kind: attractor.FigurePath}
	}
	// At GAIN, as the page uploads it, so the camera's fit and a grid cell's
	// own gain move the figure as they move the page's.
	for i, p := range fig.Points {
		fig.Points[i] = [3]float64{p[0] * gain, p[1] * gain, p[2] * gain}
	}
	level := r.soundLevel(fig.Points, gain)
	fig = fig.BeamRested(reachOf(fig.Points)/max(gain, 1e-3), r.beamRest())
	switch key {
	case "xy":
		r.analyzers.deflected = level
		// One beam color, as the page draws it, and full scale at XYScale
		// (drawScene).
		fig.Colors = make([][3]float32, len(fig.Points))
		for i := range fig.Colors {
			fig.Colors[i] = attractor.XYTraceColor
			for c := range 3 {
				fig.Points[i][c] /= level
			}
		}
		return fig, grat, axes(1)
	case "polar":
		return fig, grat, axes(float64(attractor.PolarFitExtent(attractor.AudioGainFit)) * level)
	}
	if ok && len(l) >= attractor.AudioWindow(key, o) {
		r.takensLevel(fig.Points, gain)
	}
	if r.opening.on() {
		return fig, grat, axes(float64(attractor.TakensFitExtent(attractor.AudioGainFit)) * level)
	}
	level = float64(max(r.analyzers.takensFit, attractor.AudioFitLevel(0)))
	return fig, grat, axes(float64(attractor.TakensFitExtent(attractor.AudioGainFit)) * level)
}

// soundLevel is the share of full scale that a sound model whose figure, drawn at
// gain, is points is framed for (attractor.SoundFrame): in an opening view what
// the sound has needed, and one zoomed by hand stays as it is.
func (r *Rack) soundLevel(points [][3]float64, gain float64) float64 {
	if !r.opening.on() || r.value(r.selector) == "lattice" {
		return 1
	}
	peak := 0.0
	for _, p := range points {
		peak = max(peak, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	if r.number("camera-zoom") != 0 {
		peak = 0
	}
	now := float64(r.sound.now().UnixNano()) / 1e6
	frames := min(attractor.FramesElapsed(now-r.analyzers.frameAt), 6)
	r.analyzers.frameAt = now
	return float64(r.analyzers.frame.Take(float32(peak/gain), float32(frames)))
}

// takensLevel fits the Takens camera to the first full window of sound, drawn
// at gain, as the page does. With the capture alone in the mix silence is a
// capture yet to come, which the page does not draw either.
func (r *Rack) takensLevel(points [][3]float64, gain float64) {
	if r.analyzers.takensFit > 0 {
		return
	}
	peak := 0.0
	for _, p := range points {
		peak = max(peak, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	if peak > 0 || r.sound.rack.uses() {
		r.analyzers.takensFit = attractor.AudioFitLevel(float32(peak / gain))
	}
}

// axes is a fit reaching e from the origin along each axis: e is both the
// largest coordinate, as the page's camera fits, and the distance, as the
// renderer fits.
func axes(e float64) [][3]float64 {
	return [][3]float64{{-e, 0, 0}, {e, 0, 0}, {0, -e, 0}, {0, e, 0}, {0, 0, -e}, {0, 0, e}}
}

// stereoView is the native Stereo Embedding: the page's scope, and the frame
// it drew last, which a trigger holding keeps up.
type stereoView struct {
	scope *attractor.StereoScope
	v     []float32
	fig   attractor.Figure
	// gainFit is the GAIN it was framed at, 0 for not yet, and wholeFit that
	// it was framed at full scale, for the graticule.
	gainFit  float64
	wholeFit bool
}

// stereoFigure draws the Stereo Embedding as audioFigure draws the others,
// through the rack's own scope so that its trigger remembers what it caught.
// Framed to GAIN, as the page fits it, so VG and SPAN can push the trace off
// the screen as they do there. Called with r.mu held.
func (r *Rack) stereoFigure() (fig, grat attractor.Figure, fit [][3]float64) {
	return r.stereoFigureOf(&r.stereo)
}

// stereoFigureOf is stereoFigure through scope st: the rack's, or a grid
// cell's own (grid.go). Called with r.mu held.
func (r *Rack) stereoFigureOf(st *stereoView) (fig, grat attractor.Figure, fit [][3]float64) {
	for _, id := range attractor.StereoKnobs {
		st.scope.Set(id, float32(r.number(id)))
	}
	smooth := takens.Smooth(float32(r.number("takens-smooth")))
	snap, nv := st.scope.Window(sampleRate, stereoBudget, smooth)
	grat = st.scope.Graticule()
	if st.gainFit == 0 {
		st.gainFit, st.wholeFit = r.number("stereo-gain"), len(grat.Edges) > 0
	}
	fit = cube(st.gainFit)
	l, rt := r.cellWindow(snap)

	r.trailAudio("stereo", l, rt)
	// The raw pair, as the page reports the source as it is, so ALIGN and
	// WIDE can ask what-if questions without the number moving.
	r.analyzers.ro.corr = attractor.StereoReadout(l, rt)
	framed := func() {
		if gain := r.number("stereo-gain"); gain > 0 {
			sounding := st.fig.Points
			if attractor.PairPeak(1, l, rt) == 0 {
				sounding = nil
			}
			level := r.soundLevel(sounding, gain)
			if st.wholeFit {
				level = 1 // the graticule is at full scale
			}
			fit = cube(st.gainFit * level)
		}
	}
	if len(l) < snap {
		// Not yet a window of signal: dark, as the other models are.
		st.fig = attractor.Figure{Kind: attractor.FigurePath}
		framed()
		return st.fig, grat, fit
	}
	if cap(st.v) < 4*nv {
		st.v = make([]float32, 4*nv)
	}
	if st.scope.Frame(l, rt, sampleRate, stereoBudget, smooth, st.v[:4*nv]) {
		st.fig = attractor.StereoFigure(st.v[:4*nv])
	}
	framed()
	gain := max(r.number("stereo-gain"), 1e-3)
	return st.fig.BeamRested(reachOf(st.fig.Points)/gain, r.beamRest()), grat, fit
}

// beamRest reports whether the beam is shown at rest, with no signal: LINE's Z.
// Called with r.mu held.
func (r *Rack) beamRest() bool { return r.value("beam-rest") == "1" }

// stereoBudget is the Stereo Embedding's point budget, the page's default.
const stereoBudget = 20000

// cube is the cube of half-width e about the origin.
func cube(e float64) [][3]float64 {
	return [][3]float64{{-e, -e, -e}, {e, e, e}}
}

// window is the newest n samples of the rack's signal, or as many as there
// are.
func (s *sound) window(n int) (l, r []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leadSet()
	return s.rack.window(n)
}

// since is the rack's signal made since sample from (rackBus.since).
func (s *sound) since(from int) (l, r []float32, next int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leadSet()
	return s.rack.since(from)
}

// rackPinSet reads a pin of the Mixer's RACK or MOD rows into its bus.
// Called with r.mu and the sound's lock held.
func (r *Rack) rackPinSet(id string) {
	for _, bus := range [...]struct {
		b    *rackBus
		rows [2]string
	}{{&r.sound.rack, rackRows}, {&r.sound.mod, modRows}} {
		for side, row := range bus.rows {
			for src, k := range mixKeys {
				if id == "mix-"+row+"-"+k {
					bus.b.gain[side][src] = r.number(id)
				}
			}
			for c, k := range capKeys {
				if id == "mix-"+row+"-"+k {
					bus.b.cap[side][c] = r.number(id)
				}
			}
		}
	}
}

// SetAudioSource sets what the capture records: "monitor" (what is playing,
// the default), "default" (the input), or a PulseAudio source's ID. A
// capture already open keeps its source until it is next opened.
func (r *Rack) SetAudioSource(source string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if source == "" {
		source = "monitor"
	}
	r.audioSource = source
	r.sound.mu.Lock()
	r.sound.capt.err = nil
	r.sound.mu.Unlock()
}

// sweepPos is how far through its pass the first generator playing the
// sweep into the rack's signal is, 0..1, or 0 with none (FuncGen's).
func (s *sound) sweepPos() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fg.SweepPosition(func(i int) bool {
		return s.level[i] > 0 && (s.rack.gain[0][i] != 0 || s.rack.gain[1][i] != 0)
	})
}

// leadSet works out how many of the rack's newest samples the speakers have
// not played yet, while they play: what their player keeps ahead of them,
// less what it has played since it last asked for more. A display then
// reads up to a little past the sample heard (drawnAheadMost). Called with
// s.mu held.
func (s *sound) leadSet() {
	s.rack.lead, s.heardLead = 0, 0
	sp, ok := s.speaker.(interface{ Latency() time.Duration })
	if !ok || !s.told {
		return
	}
	played := s.now().Sub(s.filled)
	if played > speakersIdleAfter {
		return
	}
	s.heardLead = min(max(int((sp.Latency()-played).Seconds()*sampleRate), 0), busRing/4)
	s.rack.lead = max(s.heardLead-drawnAheadMost, 0)
}

// drawnAheadMost is how many samples sooner than it is heard the rack's sound
// is drawn, if its player keeps so many ahead, as on the page
// (attractor.DrawnAheadMost). The capture is mixed in where the newest are
// made, so what is held back of those is delay to it.
const drawnAheadMost = sampleRate * attractor.DrawnAheadMostMS / 1000
