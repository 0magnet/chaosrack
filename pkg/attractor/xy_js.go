//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/oscilloscope"
)

// The xy scope mode draws (L[i], R[i]) as a line strip on the shared
// #gocanvas — classic oscilloscope-style Lissajous. Mono sources use a
// lag on the same channel to still produce a useful figure (pure
// diagonal on a raw mono signal is not useful; a lagged copy adds an
// orbit).
//
// Own shader program (pass-through vertex + solid-color fragment) with a
// dedicated dynamic-vertex buffer sized to the sample window.
//
// ── THE CONTROLS ─────────────────────────────────────────────────────────
//
// This mode had none. Its window, its deflection, its mono lag and its beam
// smoothing were compile-time constants, and the Parameters module did not even
// appear for it — which is an odd place to end up for the display with the
// highest name recognition in the app, and the one an audio engineer arrives
// looking for. Every one of those constants is now a knob, and the two things
// a hardware goniometer has that this did not — a basis switch and a
// persistence control — are knobs beside them.
//
//	BASIS   L/R or mid/side. M=(L+R)/2 and S=(L−R)/2 are the same plane turned
//	        45°, which is the orientation broadcast goniometers ship in: center
//	        content lies along one axis and difference content along the other,
//	        so "how wide is this" is an extent rather than the eccentricity of a
//	        tilted ellipse. The ½ is what keeps switching basis from resizing
//	        the figure — see stereoChanValue, whose reasoning this shares.
//
//	GAIN    A multiplier on the deflection. The scope drew everything at 0.9 of
//	        the screen and nothing could be done about it, so a quiet source was
//	        a dot in the middle. Clipping is not a hazard the way it is on a
//	        tube: a figure driven past the edge is simply drawn outside the
//	        viewport, and turning the knob back brings it in.
//
//	WIN     The time base, in milliseconds, replacing a fixed 2048 samples.
//	        Short is a single cycle of something low and the instantaneous phase
//	        relationship; long is many cycles overlaid, which is how the width
//	        of a whole mix reads.
//
//	PERSIST The afterglow. A hardware vectorscope's most-used control and the
//	        one this could not do: the mode clears every frame, so a phosphor
//	        selected in the Style module gave the trace its COLOR and no glow at
//	        all. At zero the frame is cleared as before; above it the frame is
//	        multiplied down each frame instead, so the trace decays rather than
//	        vanishing and a transient leaves a trail that can actually be read.
//
//	LAG     How far a mono source is delayed against itself, in milliseconds
//	        rather than in samples, so it means the same thing on every source.
//
//	SMOOTH  The Catmull-Rom upsample. An analog beam is slew-limited and never
//	        draws a corner; this is how much of that to imitate.
//
// CORR is the correlation meter — the number beside every hardware goniometer,
// and the one reading the figure alone cannot give you, because a thin ellipse
// and a line are the same picture at a glance. It shares stereoCorrelation with
// the Stereo Embedding rather than computing its own: it is the same quantity
// over the same kind of window, and two implementations of Pearson's r would be
// two things to keep in step.

// aPass is per instance: one pass of the beam (xyPasses), its offset in
// clip space and its alpha. aPos is a place of the beam (oscilloscope.Place).
const xyVertShaderSrc = `#version 300 es
	in vec3 aPos;
	in vec3 aPass;
	uniform vec2 uDeflect;
	uniform vec4 uStage; // the stage's size and center in clip space (stage_js.go)
	out float vAlpha;
	void main() {
		gl_Position = vec4((aPos.xy * uDeflect + aPass.xy) * uStage.xy + uStage.zw, 0.0, 1.0);
		vAlpha = aPass.z * aPos.z;
	}
`

const xyFragShaderSrc = `#version 300 es
	precision mediump float;
	uniform vec3 uColor;
	uniform float uLit; // 1 for a color as bright as vAlpha says
	in float vAlpha;
	out vec4 fragColor;
	void main(void) {
		fragColor = vec4(uColor * mix(1.0, vAlpha, uLit), vAlpha);
	}
`

// xyDeflection is the per-axis scale from a full-scale sample to clip space,
// and it is TWO numbers because the canvas is not square.
//
// The vertex shader writes gl_Position straight from the sample pair, so a
// coordinate of 1 is the edge of the viewport in whichever direction it is
// written — which on a 1916x998 canvas is 958 pixels across and 499 pixels up.
// A goniometer whose two deflection sensitivities differ by 1.92x is not
// telling the truth about anything it exists to show: the L=R diagonal that
// every mastering engineer reads as "mono" lands at atan(998/1916) = 27.5
// degrees instead of 45, the circle a 90-degree phase difference draws comes
// out as a wide ellipse, and the eccentricity that means "phase" is
// indistinguishable from the eccentricity the window shape put there.
//
// So the scope is squared against the SHORTER side: the full range stays on
// screen in both directions and the surplus on the long axis is left as
// margin, rather than cropping the trace to fill it. Every other mode is
// already isotropic — they go through mgl32.Perspective, which takes the
// aspect ratio — so this is the one display that had to be told.
func xyDeflection() (sx, sy float32) {
	if gpu.width <= 0 || gpu.height <= 0 {
		return XYScale, XYScale
	}
	// Squared against the stage, the part the panel leaves, which is what the
	// trace is drawn in (stage_js.go).
	r := stageRect(gpu.width, gpu.height)
	w, h := r[2], r[3]
	if w > h {
		return XYScale * float32(h) / float32(w), XYScale
	}
	return XYScale, XYScale * float32(w) / float32(h)
}

// xyScope is the XY scope mode: its program, the stereo window it draws, and
// the correlation readout.
type xyScope struct {
	program js.Value
	buf     js.Value
	array   js.Value // the vertex array drawing buf
	aPos    js.Value
	aPass   js.Value
	// passBuf holds the passes of a passW by passH canvas, one instance each.
	passBuf      js.Value
	passes       []linedraw.Pass
	passW, passH int
	uColor       js.Value
	uLit         js.Value
	uDeflect     js.Value
	uStage       js.Value
	ready        bool
	window       int // current window, in samples; derived from the WIN knob
	bufL         []float32
	bufR         []float32
	line         oscilloscope.Signal // smoothing places a sample, in full scales
	jsUint8      js.Value            // persistent upload scratch (byte view)
	jsFloat      js.Value            // persistent upload scratch (float32 view)
	jsRoom       int                 // how many numbers it holds

	// The knobs. xy.winMS and xy.lagMS are durations rather than sample counts for
	// takens.TauSamples' reason: a sample is not a fixed amount of time, and the same
	// setting would otherwise mean one thing on the 48 kHz microphone and another
	// on the 24 kHz server feed.
	basisF   float32  // 0 = L/R, 1 = mid/side
	gain     float32  // multiplier on the deflection
	winMS    float32  // time base, ms (2048 samples at 48 kHz: what it was)
	persist  float32  // afterglow, 0 = clear every frame as before
	lagMS    float32  // mono self-delay, ms (128 samples at 48 kHz)
	smoothF  float32  // Catmull-Rom steps per sample interval
	corrEl   js.Value // the correlation readout in the parameter grid
	corrText string   // last text written to it (DOM write only on change)
	monoSrc  bool
	corrOK   bool
	corr     float32
}

var xy = xyScope{
	window:  2048,
	gain:    1,
	winMS:   43,
	lagMS:   2.67,
	smoothF: 4,
}

// smoothSel is the SMOOTH knob as a step count, clamped. Audio modulation can
// drive any registered parameter, so the value arriving here is not necessarily
// on the dial — and a modulator riding a feature that has gone to zero or to
// infinity can hand over an out-of-range float or a NaN. The range is checked
// BEFORE the conversion, because a float-to-int conversion whose value does not
// fit is implementation-defined in Go (this is stereoAxisSel's argument).
func (x *xyScope) smoothSel() int {
	v := x.smoothF
	if !(v > 1) { // false for NaN too
		return 1
	}
	if v > 16 {
		return 16
	}
	return int(v + 0.5)
}

// isMidSide reports the basis knob's position, by the same clamp.
func (x *xyScope) isMidSide() bool { return x.basisF > 0.5 }

// xyLagSamples is the LAG knob in source samples, at least one — a zero lag is
// the raw mono diagonal this exists to avoid.
func xyLagSamples(lagMS float32, sr int) int {
	if sr <= 0 {
		sr = 48000
	}
	if !(lagMS > 0) {
		return 1
	}
	n := max(int(lagMS/1000*float32(sr)), 1)
	return n
}

func (x *xyScope) initXY() {
	if x.ready {
		return
	}
	vs := glctx.GL.Call("createShader", glctx.Types.VertexShader)
	glctx.GL.Call("shaderSource", vs, xyVertShaderSrc)
	glctx.GL.Call("compileShader", vs)
	fs := glctx.GL.Call("createShader", glctx.Types.FragmentShader)
	glctx.GL.Call("shaderSource", fs, xyFragShaderSrc)
	glctx.GL.Call("compileShader", fs)

	x.program = glctx.GL.Call("createProgram")
	glctx.GL.Call("attachShader", x.program, vs)
	glctx.GL.Call("attachShader", x.program, fs)
	glctx.GL.Call("linkProgram", x.program)

	x.aPos = glctx.GL.Call("getAttribLocation", x.program, "aPos")
	x.uColor = glctx.GL.Call("getUniformLocation", x.program, "uColor")
	x.aPass = glctx.GL.Call("getAttribLocation", x.program, "aPass")
	x.uStage = glctx.GL.Call("getUniformLocation", x.program, "uStage")
	x.uLit = glctx.GL.Call("getUniformLocation", x.program, "uLit")
	x.uDeflect = glctx.GL.Call("getUniformLocation", x.program, "uDeflect")

	x.array = glctx.VertexArrayCreate()
	x.buf = glctx.GL.Call("createBuffer")
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, x.buf)
	glctx.GL.Call("enableVertexAttribArray", x.aPos)
	glctx.GL.Call("vertexAttribPointer", x.aPos, oscilloscope.PlaceNumbers, glctx.Types.Float, false, 0, 0)
	x.passBuf = glctx.GL.Call("createBuffer")
	x.pointPass(x.passBuf)
	x.ready = true
	x.fitBuffers(x.window, x.smoothSel())
}

// fitBuffers sizes the sample buffers and the line for a window and a smoothing
// factor, and does nothing when they already fit.
//
// They grow by half again so that dragging the WIN dial does not reallocate on
// every pixel of the drag, and they never shrink: the largest window a session
// has used is a fair guess at what it will use again.
func (x *xyScope) fitBuffers(win, smooth int) {
	if win < 2 {
		win = 2
	}
	if len(x.bufL) < win {
		grown := win + win/2
		x.bufL = make([]float32, grown)
		x.bufR = make([]float32, grown)
	}
	if need := win * smooth; len(x.line) < need {
		x.line = make(oscilloscope.Signal, need+need/2)
	}
}

// upload puts s in the beam's buffer, which is left bound, by a scratch that is kept: a
// fresh typed array every frame is steady GC pressure.
func (x *xyScope) upload(s oscilloscope.Signal) {
	numbers := s.Numbers()
	if n := len(numbers); x.jsRoom < n {
		x.jsRoom = n + n/2
		x.jsUint8 = js.Global().Get("Uint8Array").New(x.jsRoom * 4)
		x.jsFloat = js.Global().Get("Float32Array").New(x.jsUint8.Get("buffer"), 0, x.jsRoom)
	}
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, x.buf)
	if len(numbers) == 0 {
		return
	}
	js.CopyBytesToJS(x.jsUint8, glctx.Bytes(numbers))
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, x.jsFloat, glctx.Types.DynamicDraw, 0, len(numbers))
}

// renderXYFrame is the full-screen xy-scope MODE: clear the canvas, then draw.
func renderXYFrame() { xy.drawXYScope(true) }

// drawXYScope fills the sample window and draws the Lissajous line strip. When
// clear is true (xy MODE) it clears the canvas first; when false (xy used as a
// BACKGROUND behind an attractor) it draws onto whatever is already there, so
// the caller controls clearing and the attractor can be layered on top.
func (x *xyScope) drawXYScope(clearFirst bool) {
	if !x.ready {
		x.initXY()
	}
	drawn := x.hear(clearFirst)
	sx, sy := xyDeflection()
	if clearFirst {
		drawn = x.rest(drawn, sx, sy)
	}
	// Draw as a flat 2D trace (no depth), so as a background it never occludes
	// or z-fights the attractor layered on top.
	glctx.GL.Call("disable", glctx.Types.DepthTest)
	if clearFirst {
		if k := x.persistK(); k > 0 {
			// PERSIST: multiply the frame down instead of clearing it, so the
			// trace decays over several frames the way a phosphor does. Only on
			// the self-clearing path — as a BACKDROP the scope draws onto a
			// buffer somebody else owns and the model on top of it is redrawn
			// whole every frame, so fading here would smear that instead.
			phos.drawFadeQuad(k, k, k)
			glctx.GL.Call("disable", glctx.Types.DepthTest)
		} else {
			// Transparent clear (alpha 0), like every other mode — so with "Front" on
			// (canvas layered over the panel) the scope shows its trace over the
			// controls instead of an opaque black block that hides the panel and can't
			// be undone.
			clearScreen()
		}
	}

	col := XYTraceColor
	if phos.active() { // scope mode → trace in the selected phosphor color
		p := phosphors[phos.index]
		col = p.Color()
	}
	if c, ok := back.xyColor(); ok { // a backdrop in its own palette
		col = c
	}
	x.beamDraw(x.line[:drawn], signalLook{color: col, deflect: [2]float32{sx, sy}, passes: linedraw.HaloPasses})
}

// hear fills the line with the newest window of the sound, and returns how many places
// that is. leveled has it be as large as the sound view makes a quiet one.
func (x *xyScope) hear(leveled bool) (drawn int) {
	src := aud.ensureAudioSource()
	sr := 48000
	if src.SampleRate() > 0 {
		sr = src.SampleRate()
	}
	smooth := x.smoothSel()
	x.window = xyWindowSamples(x.winMS, sr)
	x.fitBuffers(x.window, smooth)
	drawn = x.window * smooth

	if src.Ready() {
		l, r := x.bufL[:x.window], x.bufR[:x.window]
		src.TimeDomainStereo(l, r)
		latProbe.saw("xy", l, sr)
		// If the source only has one channel, fall back to a lagged
		// pseudo-stereo so the trace isn't a straight diagonal.
		mono := src.Channels() < 2
		if mono {
			lag := xyLagSamples(x.lagMS, sr)
			// Backwards, so a sample is read before the same index is written:
			// forwards, the lagged copy would be built out of samples this loop
			// had already replaced, which for a lag shorter than the window is
			// a feedback comb rather than a delay.
			for i := x.window - 1; i >= 0; i-- {
				if j := i - lag; j < 0 {
					r[i] = 0
				} else {
					r[i] = l[j]
				}
			}
		}
		// The correlation before the basis rotation, because it is a property
		// of the CHANNELS: in mid/side the two axes are constructed to be
		// uncorrelated for centered material, so measuring there would report
		// the rotation rather than the source. A mono source has nothing to
		// correlate and says so instead.
		if mono {
			x.noteState(true, false, 0)
		} else {
			corr, ok := stereoCorrelation(l, r)
			x.noteState(false, ok, corr)
		}
		// Catmull-Rom upsample: `smooth` spline steps per sample segment, per
		// axis, so the beam curves through the samples (analog slew) instead
		// of cornering at every one.
		clampIdx := func(i int) int {
			if i < 0 {
				return 0
			}
			if i >= x.window {
				return x.window - 1
			}
			return i
		}
		// The basis is applied to the SAMPLES, before the spline, so the spline
		// interpolates the axes actually being drawn. Rotating afterwards would
		// give the same answer here — the rotation is linear and Catmull-Rom is
		// a linear combination of its control points, so the two commute — but
		// only while the basis stays linear, and doing it first costs nothing.
		ms := x.isMidSide()
		ax := func(i int) (float32, float32) {
			a, b := l[i], r[i]
			if ms {
				return (a + b) * 0.5, (a - b) * 0.5
			}
			return a, b
		}
		k := x.gain
		if leveled { // a backdrop is of full scale
			peak := float32(0)
			for i := range x.window {
				a, b := ax(i)
				peak = max(peak, abs32(a), abs32(b))
			}
			k /= soundView.level("xy", peak)
		}
		o := 0
		for i := range x.window {
			l0, r0 := ax(clampIdx(i - 1))
			l1, r1 := ax(i)
			l2, r2 := ax(clampIdx(i + 1))
			l3, r3 := ax(clampIdx(i + 2))
			for s := range smooth {
				t := float32(s) / float32(smooth)
				x.line[o] = oscilloscope.Place{X: catmullRom(l0, l1, l2, l3, t) * k, Y: catmullRom(r0, r1, r2, r3, t) * k, Light: 1}
				o++
			}
		}
	} else {
		// Blank the line so we don't draw stale data.
		for i := range drawn {
			x.line[i] = oscilloscope.Place{Light: 1}
		}
		x.noteState(false, false, 0)
	}
	return drawn
}

// signalLook is how a signal is drawn.
type signalLook struct {
	color   [3]float32
	deflect [2]float32 // from its lengths to clip space
	passes  []linedraw.Pass
	// brightest has the brighter show where two meet, and over what still glows. Without
	// it they add up.
	brightest bool
	apart     bool // each two places are a line of their own
}

// beamDraw draws s in the part the panel leaves, as the models are.
func (x *xyScope) beamDraw(s oscilloscope.Signal, look signalLook) {
	gl, t := glctx.GL, &glctx.Types
	gl.Call("useProgram", x.program)
	glctx.VertexArrayBind(x.array)
	x.upload(s)
	gl.Call("uniform3f", x.uColor, look.color[0], look.color[1], look.color[2])
	gl.Call("uniform2f", x.uDeflect, look.deflect[0], look.deflect[1])

	// Additive multi-pass "beam": one bright center line plus dim sub-pixel-
	// offset copies around it, so the 1px GL line reads as a thicker, soft-edged
	// (antialiased) glowing trace like the attractor's lines — WebGL can't set
	// lineWidth reliably, so we fake width + AA with offset passes.
	gl.Call("enable", t.Blend)
	gl.Call("blendFunc", t.SrcAlpha, t.One) // additive glow
	lit := 0
	if look.brightest {
		lit = 1
		gl.Call("blendEquation", gl.Get("MAX"))
	}
	gl.Call("uniform1f", x.uLit, lit)
	kx, ky, ox, oy := stageClip()
	gl.Call("uniform4f", x.uStage, kx, ky, ox, oy)
	if x.passW != gpu.width || x.passH != gpu.height || !slices.Equal(x.passes, look.passes) {
		x.passW, x.passH, x.passes = gpu.width, gpu.height, look.passes
		gl.Call("bindBuffer", t.ArrayBuffer, x.passBuf)
		gl.Call("bufferData", t.ArrayBuffer, glctx.SliceToTypedArray(xyPasses(look.passes, gpu.width, gpu.height)), t.StaticDraw)
	}
	// Every pass in one draw, one instance each, in order: instances are
	// drawn as separate draws in sequence would be, so the blend adds up the
	// same.
	form := t.LineStrip
	if look.apart {
		form = t.Lines
	}
	gl.Call("drawArraysInstanced", form, 0, len(s), len(look.passes))
	if look.brightest {
		gl.Call("blendEquation", t.FuncAdd)
	}
	gl.Call("disable", t.Blend)
}

// rest is how many of the line's drawn points are drawn: with no signal none, or
// with Z on LINE a line as long as it is wide, the beam at rest. across and up are how far
// a full scale goes in clip space.
func (x *xyScope) rest(drawn int, across, up float32) int {
	for _, p := range x.line[:drawn] {
		if !BeamRests(abs32(p.X)*across) || !BeamRests(abs32(p.Y)*up) {
			return drawn
		}
	}
	if !style.beamRest || drawn < 2 {
		return 0
	}
	wide := linedraw.PointSize(1) / float32(max(gpu.width, 1)) / across
	x.line[0], x.line[1] = oscilloscope.Place{X: -wide, Light: 1}, oscilloscope.Place{X: wide, Light: 1}
	return 2
}

// xyPasses is the beam's passes on a w by h canvas, as x offset, y offset
// and alpha in clip space.
func xyPasses(passes []linedraw.Pass, w, h int) []float32 {
	out := make([]float32, 0, 3*len(passes))
	for _, p := range passes {
		out = append(out, 2*p.X/float32(w), 2*p.Y/float32(h), p.Alpha)
	}
	return out
}

// pointPass points aPass at buf, one value per instance, in whichever vertex
// array is bound.
func (x *xyScope) pointPass(buf js.Value) {
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, buf)
	glctx.GL.Call("enableVertexAttribArray", x.aPass)
	glctx.GL.Call("vertexAttribPointer", x.aPass, 3, glctx.Types.Float, false, 0, 0)
	glctx.GL.Call("vertexAttribDivisor", x.aPass, 1)
}

// ── PERSIST, and the correlation meter ───────────────────────────────────

// persistK is the PERSIST knob as a per-frame retention factor, clamped to
// [0, 0.98]. Zero means "clear", which is what the mode always did.
//
// The ceiling is not 1. At a retention of exactly 1 the frame never decays at
// all, so the display fills in and then stays filled — a trace that cannot be
// erased is not a long persistence, it is a stuck picture, and the only way out
// of it would be to leave the mode. 0.98 is about a 2.5-second decay at 60 Hz,
// which is longer than the longest phosphor in the Style module (P33 at 0.985
// there is a decay per frame of the same kind), and it still goes away.
func (x *xyScope) persistK() float32 {
	return float32(linedraw.GlowKeep(float64(x.persist), 1))
}

// noteState records this frame's measurement and updates the readout.
// stereoReadout renders it, because it is the same reading of the same quantity
// and two wordings of "mono" would be two things to keep in step.
func (x *xyScope) noteState(monoSrc, ok bool, corr float32) {
	x.monoSrc, x.corrOK, x.corr = monoSrc, ok, corr
	s := stereoReadout(monoSrc, ok, corr)
	if s == x.corrText {
		// The correlation moves continuously and the DOM does not need to hear
		// about every frame of it — stereoInst.showReadout's argument, and the same
		// trap: a two-decimal readout re-rendered sixty times a second is
		// unreadable even when it is correct.
		return
	}
	x.corrText = s
	if x.corrEl.Truthy() {
		setDotText(x.corrEl, s)
	}
}

// appendXYReadout adds the CORR readout to the model's readout line
// (liveReadoutHost).
func (x *xyScope) appendXYReadout(host js.Value) {
	// Seeded from the last measurement rather than from a placeholder: the
	// panel is rebuilt on every module toggle, and a cell that came back
	// reading "r --" over a live stereo source would be reporting a silence
	// that is not there. xy.corrText is cleared so the next frame writes into
	// the NEW element instead of skipping it as unchanged.
	x.corrText = ""
	x.corrEl = liveReadout(host, "corr", dispFullChars, stereoReadout(x.monoSrc, x.corrOK, x.corr),
		doc("ro.corr"))
}
