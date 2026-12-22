//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/takens"
	"strconv"
	"syscall/js"
)

// Takens delay embedding — the mode that turns LIVE AUDIO into an attractor.
// Takens' theorem (1981): the delay vector (s(t), s(t−τ), s(t−2τ)) of a
// single observable reconstructs a manifold diffeomorphic to the source
// system's attractor. Feed it a pure tone and you get a closed loop (a
// Lissajous-like ellipse whose shape is set by τ); feed it music, speech or
// a chaotic circuit's output and you see the geometry of whatever generated
// the signal, live. The reconstructed trail rides the NORMAL 3D pipeline —
// rotate, zoom, persist, gradient, beam-dwell, even Model Out SCAN all work.
//
// The τ knob is a DELAY, and it is counted in samples at a fixed reference rate
// so that one position is one duration on every source — see takens.TauSamples for why
// raw samples of the source stream were the wrong unit. Too small stretches the
// figure along the diagonal, too large folds it, and the right value is a
// property of the signal rather than something to guess: the first minimum of
// its average mutual information, with the false-nearest-neighbor dimension
// alongside it (see pkg/takens). That is measured ONCE when the mode first
// has audio, again when the source changes, and on the MEAS button whenever
// asked — but never over a τ somebody has set, and never per frame. The
// section comment above emb.measure is where that rule is argued.
//
// The WIN knob is what makes it feel live, and it is a DURATION, not a point
// count. This mode used to take its span from the global trail knob the way
// the ODE modes do, which meant the default 20000 points became a 20000-SAMPLE
// window: 833 ms at 24 kHz. A frame then replaced ~2% of a dense tangle, and
// measured against the previous frame 250 ms earlier, 0.0% of the lit pixels
// changed — an image that is technically live and looks frozen. The xy scope
// next door had it right all along with a fixed xy.window of 2048 samples, so
// that is the default here too: 85 ms, at which the same measurement changes
// ~80%. The trail knob still sets the point BUDGET (the stride is derived to
// fit the window into it), so a long window stays affordable.
//
// The SCALE IS FIXED. GAIN maps a full-scale sample to world units and nothing
// adjusts it at runtime — a quiet passage draws a small figure and a loud one
// draws a large figure, which is the honest picture and, more to the point, the
// one that holds still.
//
// This is worth stating plainly because the obvious alternative was tried and
// is wrong. Any automatic scaling divides by a measured level, and the drawn
// size is level/divisor, so the moment the divisor moves the figure resizes:
// that reads as the whole thing zooming in and out in time with the music.
// Normalizing the peak is worse than it sounds — measured live it held the
// outermost point to a 1.32x range while the BODY of the figure swung 3.26x,
// because the crest factor of music itself varies (2.8x over fourteen seconds).
// Normalizing the RMS instead fixed that (body 1.12x) but still moved, and it
// still had to reserve screen space for peaks it could not predict. A constant
// never moves, and there is nothing left to tune.
//
// Nothing can leave the frame, because a fixed scale has a knowable worst case:
// samples are bounded to ±1, so no coordinate exceeds GAIN and the camera is
// fitted once to that bound rather than to whatever happened to be playing.

// takensMode is the Takens embedding mode: the window of audio it embeds, the
// measured delay, and its knobs.
type takensMode struct {
	tau     float32 // delay τ, in reference samples (see takens.TauSamples)
	gain    float32 // world units a full-scale (±1) sample maps to
	win     float32 // display window, milliseconds
	ring    []float32
	w       int // monotonic write cursor into emb.ring
	scratch []float32
	cursor  int // read position in the shared audio tap

	// chanF is the SRC knob: which signal of the live pair is embedded.
	//
	// Takens' theorem takes ONE observable, and until the tap carried both
	// channels the only observable available was the mix — so the one mode
	// whose whole subject is "reconstruct the system behind this signal" could
	// not be pointed at a signal. The side channel is the interesting position:
	// it is what the two channels do NOT have in common, which on a real mix is
	// the reverb, the stereo width and the room rather than the instruments, and
	// it reconstructs a different manifold from the same recording.
	chanF float32

	// dimF, axesF and turnF are DIM, AXES and TURN: how many delays there
	// are, which three of them are drawn, and how fast the whole vector turns
	// through the ones that are not. proj is what they made this frame.
	dimF, axesF, turnF float32
	turning            takens.Turning
	proj               takens.Projection
	points             [][3]float32 // the window's source points, on the drawn axes

	// fitGain is the GAIN the camera was fitted at, AudioGainFit, or 0 for
	// "not fitted since audio arrived". The fit is to the bound at
	// AudioGainFit, never at GAIN: fitted to GAIN, a turn of GAIN moved the
	// camera by just as much and the figure kept its size, so the knob only
	// changed how bright the trace was. Zoom still frames it by hand.
	fitGain  float32
	measEl   js.Value // the readout beside the button
	TauMeter          // the one-shot measurement of τ (taumeter.go)

}

var emb = takensMode{
	tau:    takens.TauDef,
	gain:   10,
	win:    85,
	dimF:   3,
	proj:   takens.Project(3, 0, 0),
	cursor: tapUnjoined,
}

func init() {
	registerGenerate("takens", emb.generateTakens)
	attractorParams["takens"] = []paramDef{
		{"takens-chan", "src", &emb.chanF, 0, 0, float32(len(tapChanNames) - 1), 1},
		{"takens-tau", "τ", &emb.tau, takens.TauDef, 1, takens.TauMax, 1},
		{"takens-win", "win", &emb.win, 85, 5, 500, 5},
		{"takens-gain", "gain", &emb.gain, 10, 0.5, 50, 0.5},
		{"takens-smooth", "smth", &takensSmoothF, 4, 1, 16, 1},
		{"takens-dim", "dim", &emb.dimF, 3, 3, takens.DimMax, 1},
		{"takens-axes", "axes", &emb.axesF, 0, 0, float32(len(takens.Axes) - 1), 1},
		{"takens-turn", "turn", &emb.turnF, 0, -90, 90, 1},
	}
}

// armAudioFits forgets the audio embeddings' camera fits after a model
// change has fitted the camera to one frame, so their next frame fits their
// bound again: Takens after a turn through Stereo came back larger.
func armAudioFits() {
	emb.fitGain = 0
	polar.fitGain = 0
	for _, s := range viewInsts {
		s.fitGain = 0
	}
}

// generateTakens drains the audio source into a persistent ring and draws the
// newest window of delay vectors. When there's no (or not yet enough) audio
// the previous frame is re-uploaded, so the model doesn't flicker while the
// source spins up.
func (t *takensMode) generateTakens() {
	src := aud.ensureAudioSource()
	sr := 24000
	if src.SampleRate() > 0 {
		sr = src.SampleRate()
	}
	tau := takens.TauSamples(t.tau, sr)
	n, stride := takensWindow(t.win, sr, sim.steps)
	t.proj = takens.Project(t.dimF, t.axesF, t.turning.Step(t.turnF, frameNowMs))
	reach := t.proj.Lags() * tau // how far back the oldest delay is
	span := (n-1)*stride + reach
	if need := span + 1; len(t.ring) < need {
		t.ring = make([]float32, need+need/2)
		t.w = 0
	}
	if t.scratch == nil {
		t.scratch = make([]float32, 8192)
	}
	if tap.ready() {
		// The tap has already drained this frame; take our own copy of it.
		for drained := 0; drained < 16384; {
			n := tap.readChan(&t.cursor, t.scratch, tapChanSel(t.chanF))
			if n <= 0 {
				break
			}
			for i := range n {
				t.ring[t.w%len(t.ring)] = t.scratch[i]
				t.w++
			}
			drained += n
			if n < len(t.scratch) {
				break
			}
		}
	}
	avail := min(t.w, len(t.ring))
	nv := takensVerts(n)
	if avail < span+1 {
		t.fitGain = 0 // camera was fitted to silence — refit on real data
		gpu.uploadVerticesOnly(sim.vertBuf[:nv*4], gpu.drawMode, nv)
		return
	}
	// A different SRC is a different signal, so the τ measured from the last
	// one describes nothing about this one — the same argument the source swap
	// makes, one level down. Re-arming rather than measuring, so the one-shot
	// still has to see a full window before it fires.
	t.rearmOnChan(t.chanF)
	// Once, when the ring first holds enough to measure from — see the section
	// comment below for why this is allowed to be reached from here at all, and
	// why it does nothing on every frame but one.
	t.autoMeasure()
	latProbe.sawRing("takens", t.ring, t.w, span+1, sr)
	rn := len(t.ring)
	base := t.w - 1 - span // oldest sample the window needs
	g := t.gain

	// The source points are brought down to three axes before the spline,
	// which is linear, so the figure is the same and a turned vector's extra
	// delays are read once a point and not once a vertex.
	if len(t.points) < n {
		t.points = make([][3]float32, n)
	}
	points := t.points[:n]
	turned, mix := t.proj.Turned(), t.proj.Matrix()
	var delays [takens.DimMax]float32
	for k := range points {
		newest := base + reach + k*stride
		if turned {
			for lag := range t.proj.Dim {
				delays[lag] = t.ring[(newest-lag*tau)%rn]
			}
			points[k] = t.proj.Point(&mix, &delays)
			continue
		}
		for c, lag := range t.proj.Drawn {
			points[k][c] = t.ring[(newest-lag*tau)%rn]
		}
	}
	// at is source point k, clamped to the window so the spline's outer
	// control points at either end are defined.
	at := func(k int) *[3]float32 { return &points[min(max(k, 0), n-1)] }
	invN := float32(1) / float32(nv-1)
	vertices := sim.vertBuf[:nv*4]
	sm := takensSmooth()
	for m := range nv {
		i := m / sm
		f := float32(m%sm) / float32(sm)
		j := m * 4
		q0, q1, q2, q3 := at(i-1), at(i), at(i+1), at(i+2)
		for c := range 3 {
			p0, p1, p2, p3 := q0[c], q1[c], q2[c], q3[c]
			// Catmull-Rom through p1..p2.
			vertices[j+c] = 0.5 * (2*p1 + (-p0+p2)*f +
				(2*p0-5*p1+4*p2-p3)*f*f +
				(-p0+3*p1-3*p2+p3)*f*f*f) * g
		}
		vertices[j+3] = float32(m) * invN
	}
	gpu.uploadVerticesOnly(vertices, gpu.drawMode, nv)
	if t.fitGain == 0 {
		// The mode-entry auto-fit saw silence (a dot), so fit when the first
		// full window of real audio arrives — and fit to the FIXED scale's
		// worst case, not to this window's extent. Fitting the instantaneous
		// figure is what used to put louder passages off the screen: whatever
		// was playing at that moment became the whole viewport. Fitting the
		// bound instead is correct for good, so this never fights a manual
		// zoom and never moves with the signal. It is made at AudioGainFit,
		// not at GAIN, so GAIN sizes the figure, and to AudioFitLevel of the
		// first window's peak, so a key at -30 dBFS is not a dot.
		peak := float32(0)
		for m := range nv {
			for c := range 3 {
				peak = max(peak, abs32(vertices[m*4+c]))
			}
		}
		t.fitGain = AudioGainFit
		view.fitOverride = TakensFitExtent(AudioGainFit) * AudioFitLevel(peak/g)
		view.autoFitCamera()
	}
}

// ── Measuring τ instead of guessing it ───────────────────────────────────
//
// ONCE. That is the constraint, and it is the whole design of the feature
// rather than an implementation detail: per-frame auto-adjustment was
// deliberately taken OUT of this mode because a quantity that re-tunes itself
// sixty times a second makes the figure move in time with the music, and the
// eye reads that as the signal. τ is a static property of the source — a
// violin's first MI minimum does not change between frames — so it is measured
// when there is something to measure, written into the knob, and then holds
// still and can be turned by hand like any other knob.
//
// The rule used to read "ON A BUTTON, ONCE", and the frame loop was forbidden
// to reach any of this at all. The button being the only way in had a cost, and
// the cost was the mode's first impression: a default τ is a guess, a guess
// that is wrong collapses the figure toward the diagonal, and the one control
// that fixes it was a button nobody knew to press. So the measurement now also
// runs ONCE when the mode first has enough audio to measure it from — see
// emb.autoMeasure.
//
// What has NOT changed is the property the old rule was protecting. The
// measurement is still one-shot and still never per-frame; the guard that makes
// it so is a flag that only mode entry and a change of source clear. Nothing
// here may acquire a caller that runs more often than that, and the frame loop
// reaches exactly one function here — emb.autoMeasure — which is written to
// do nothing on all but one of the frames it is called on.

// autoMeasure runs the estimator ONCE, the first time the mode has enough
// audio to measure from, and writes the answer into the τ knob.
//
// Called from generateTakens, which is the only place that knows when the audio
// has arrived — and which calls it on every frame, so the very first thing it
// does is refuse. Two conditions guard it, and they are different in kind:
//
//   - emb.autoDone is the ONE-SHOT. It is what makes this a measurement
//     rather than a control loop, and it is why calling this from the frame
//     loop does not reintroduce the per-frame auto-tuning the section comment
//     above rejects.
//   - the window length is the QUALITY GATE. Measuring the first 512 samples
//     of a source that has just opened is measuring its fade-in, so the
//     estimate waits for a full takensEstMax of audio — about 85 ms at 48 kHz,
//     a fraction of a second after the mode is entered. It is also what keeps
//     the answer from being taken during the silence at the start.
//
// A measurement that comes back with no first minimum (white noise, or too
// little structure to have one) still counts as done. Retrying it every frame
// against a source that cannot produce an answer is exactly the per-frame work
// this is not allowed to be, and "no min" is an answer.
func (t *takensMode) autoMeasure() {
	if !t.autoDue() {
		return
	}
	// Set BEFORE measuring, not after. emb.measure writes the τ knob, which
	// dispatches a DOM input event, and an event handler that reached the frame
	// loop again would find the guard still open and measure a second time.
	t.autoDone = true
	t.measure()
	// Remember what it wrote, so a later automatic measurement can tell this
	// value from one somebody turned the knob to. Recorded whether or not the
	// estimate landed: "no min" leaves τ where it was, and where it was is
	// still not a value anybody chose.
	t.autoSet = t.tau
}

// autoDue is emb.autoMeasure's guard on its own, so that the one-shot,
// the quality gate and the deference to a chosen τ can all be tested without a
// DOM to write a knob into.
func (t *takensMode) autoDue() bool {
	return t.due(t.tau, min(t.w, len(t.ring)))
}

// estWindow copies the newest samples out of the ring, oldest first, as
// the float64 series the estimators take. Returns nil when there is not enough
// audio to measure — the ring is empty until the mode has been running.
func (t *takensMode) estWindow() []float64 {
	avail := min(t.w, len(t.ring))
	if avail > takensEstMax {
		avail = takensEstMax
	}
	if avail < 512 {
		return nil
	}
	out := make([]float64, avail)
	rn := len(t.ring)
	base := t.w - avail
	for i := range out {
		out[i] = float64(t.ring[(base+i)%rn])
	}
	return out
}

// measure runs both estimators on the current window and writes τ into
// the knob. The dimension is a READOUT rather than a second knob: the trail is
// three delay coordinates because the screen has three axes, so when the
// signal needs more than three the honest thing to say is that what is drawn
// is a projection — not to silently draw something else.
func (t *takensMode) measure() {
	x := t.estWindow()
	if x == nil {
		t.meas = takens.EmbeddingResult{}
		t.showTakensMeasurement("no audio")
		return
	}
	// In SOURCE samples, the series' own units (TauMeter.estimate).
	sr := takensSourceRate()
	tau, ok := t.estimate(x, sr)
	if !ok {
		// White noise has no first minimum — its mutual information is at the
		// estimator's floor for every delay — and neither does a signal too
		// short to have one. Saying so beats moving the knob to a number that
		// means nothing.
		t.showTakensMeasurement("no min")
		return
	}
	setTakensTauSamples(tau, sr)
	// Milliseconds, not the sample count: the knob is the same delay on every
	// source now, and a readout in a unit that changes with the source would be
	// the one place left saying otherwise.
	t.showTakensMeasurement(t.measText(t.tau))
}

// takensSourceRate is the live source's sample rate, or the fallback every
// other function here uses when it has not reported one yet. The bus as it
// is (activeAudioSource): the meters ask for this every frame, and making
// the capture here asked a plain visit for the microphone at load.
func takensSourceRate() int {
	if src := aud.activeAudioSource(); src.SampleRate() > 0 {
		return src.SampleRate()
	}
	return 24000
}

// setTakensTauSamples writes a delay measured in SOURCE samples into the knob,
// converting to the knob's reference-rate unit on the way.
func setTakensTauSamples(tauSrc, sr int) {
	emb.setTakensTau(int(tauKnob(tauSrc, sr)))
}

// setTakensTau moves the knob, rather than only the variable behind it: the
// hidden range input is the value, and its input event is what repaints the
// dial and the LED. Writing emb.tau alone would draw the new embedding under
// a knob still showing the old number.
func (t *takensMode) setTakensTau(tau int) {
	if tau < 1 {
		tau = 1
	} else if tau > int(takens.TauMax) {
		tau = int(takens.TauMax)
	}
	t.tau = float32(tau)
	el := dom.Doc.Call("getElementById", "takens-tau")
	if !el.Truthy() {
		return
	}
	el.Set("value", strconv.Itoa(tau))
	dom.Fire(el, "input")
}

func (t *takensMode) showTakensMeasurement(s string) {
	if t.measEl.Truthy() {
		setDotText(t.measEl, s)
	}
}

// appendTakensEstimate adds the MEAS readout and its button to the model's
// readout line (liveReadoutHost), in the order the Lyapunov readout has them.
func (t *takensMode) appendTakensEstimate(host js.Value) {
	t.measEl = liveReadout(host, "meas", dispFullChars, t.measText(t.tau), doc("ro.meas"))
	btn := dom.Doc.Call("createElement", "button")
	btn.Set("className", "rst")
	btn.Set("textContent", "↻")
	btn.Set("title", doc("takens-measure"))
	btn.Set("id", "takens-remeasure") // a rack without the page presses it by this (collect.js)
	dom.On(btn, "click", func(this js.Value, a []js.Value) any {
		t.measure()
		return nil
	})
	t.measEl.Get("parentNode").Call("appendChild", btn)
}
