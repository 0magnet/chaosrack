//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"

	"github.com/go-gl/mathgl/mgl32"
)

// rebuildModelMatrix reconstructs view.modelMat as the camera-relative drag
// orientation composed with the absolute X/Y/Z euler pose (X→Y→Z order,
// matching randomizeOrientation). Called every frame and after any direct
// change (knob, drag, permalink restore).
func (c *camera) rebuildModelMatrix() {
	euler := mgl32.HomogRotate3DX(c.angleX)
	euler = euler.Mul4(mgl32.HomogRotate3DY(c.angleY))
	euler = euler.Mul4(mgl32.HomogRotate3DZ(c.angleZ))
	c.modelMat = c.ball.orient.Mul4(euler)
	if t, seen := cubeCamera.seen(); seen {
		c.modelMat = modelMatOf(t)
	}
	if m := c.middle; m != (mgl32.Vec3{}) {
		c.modelMat = c.modelMat.Mul4(mgl32.Translate3D(-m[0], -m[1], -m[2]))
	}
}

// dragQuatString serializes the trackball-drag orientation as "x,y,z,w" for
// the permalink (empty when there's no drag). The euler knob angles are saved
// separately (&rot); this captures the mouse/touch-dragged part so a link or
// refresh restores the exact pose.
func (c *camera) dragQuatString() string {
	if c.ball.orient == mgl32.Ident4() {
		return ""
	}
	q := mgl32.Mat4ToQuat(c.ball.orient)
	return permaFmt(q.V[0]) + "," + permaFmt(q.V[1]) + "," + permaFmt(q.V[2]) + "," + permaFmt(q.W)
}

// setDragQuat restores the trackball orientation from a serialized quaternion.
func (c *camera) setDragQuat(x, y, z, w float32) {
	q := mgl32.Quat{W: w, V: mgl32.Vec3{x, y, z}}
	if q.Len() == 0 {
		return
	}
	c.ball.orient = q.Normalize().Mat4()
	c.rebuildModelMatrix()
}

// beginDrag starts a trackball drag at screen (cx,cy): it records the
// canvas center and decides z-roll (grab near the rim) vs x/y-tilt.
func beginDrag(cx, cy float64) {
	if insides.handBegin(cx, cy) || cubeCamera.handBegin(cx, cy) {
		return
	}
	if x, y, w, h, ok := stageBox(); ok {
		view.ball.cx, view.ball.cy, view.ball.r = x+w/2, y+h/2, math.Min(w, h)/2
	}
	dx, dy := cx-view.ball.cx, cy-view.ball.cy
	view.ball.zMode = view.ball.r > 0 && math.Hypot(dx, dy) > 0.65*view.ball.r
	view.ball.lastTheta = math.Atan2(dy, dx)
	view.ball.lastX, view.ball.lastY = float32(cx), float32(cy)
	// A rim twist on a figure that has weight spins the FIGURE, not the camera.
	// The gesture is the one that was already there; with mass in the room there
	// is a better thing to aim it at.
	if view.ball.zMode {
		grab.spinBegin()
	} else {
		grab.tiltBegin()
	}
}

// dragMove applies a trackball step: near the rim it rolls about the
// camera Z axis (angle swept around center); otherwise it tilts about the
// camera Y (horizontal) and X (vertical) axes. Camera-relative, so it's
// pre-multiplied onto view.ball.orient. moving is that Shift is held.
func dragMove(cx, cy float64, moving bool) {
	if insides.handMove(cx, cy, moving) || cubeCamera.handMove(cx, cy) {
		return
	}
	// Spinning the figure rather than rolling the view: same swept angle, aimed
	// at the body.
	if grab.spinDrag {
		th := math.Atan2(cy-view.ball.cy, cx-view.ball.cx)
		d := th - view.ball.lastTheta
		for d > math.Pi {
			d -= 2 * math.Pi
		}
		for d < -math.Pi {
			d += 2 * math.Pi
		}
		view.ball.lastTheta = th
		grab.spinBy(-float32(d))
		return
	}
	// Tilting the figure in three dimensions rather than the camera: same screen
	// axes a trackball uses, aimed at the object.
	if grab.tiltDrag {
		dax := float32((cy - float64(view.ball.lastY)) * 0.01)
		day := float32((cx - float64(view.ball.lastX)) * 0.01)
		grab.tiltMove(dax, day)
		view.ball.lastX, view.ball.lastY = float32(cx), float32(cy)
		return
	}
	// Camera-RELATIVE trackball that also keeps the X/Y/Z knobs in sync: build the
	// incremental rotation about the SCREEN axes, pre-multiply it onto the CURRENT
	// pose (so it rotates about the screen axes regardless of how the model is
	// turned — no inversion when the grabbed point is on the far side), then
	// decompose the result back into the absolute X→Y→Z euler angles the knobs
	// display. (The old code added the drag straight into the euler angles, which
	// rotate about fixed WORLD axes and so inverted once the model was flipped.)
	var inc mgl32.Mat4
	if view.ball.zMode {
		th := math.Atan2(cy-view.ball.cy, cx-view.ball.cx)
		d := th - view.ball.lastTheta
		for d > math.Pi {
			d -= 2 * math.Pi
		}
		for d < -math.Pi {
			d += 2 * math.Pi
		}
		view.ball.lastTheta = th
		inc = mgl32.HomogRotate3DZ(-float32(d)) // roll about the screen normal
	} else {
		dax := float32((cy - float64(view.ball.lastY)) * 0.01) // vertical drag → pitch about camera X
		day := float32((cx - float64(view.ball.lastX)) * 0.01) // horizontal drag → yaw about camera Y
		inc = mgl32.HomogRotate3DX(dax).Mul4(mgl32.HomogRotate3DY(day))
	}
	if persistSweeping() {
		// PERSIST on model with the sweep: a hand turns the view of what
		// is kept, and the knobs keep turning the model inside it.
		view.ball.orient = inc.Mul4(view.ball.orient)
		view.ball.lastX, view.ball.lastY = float32(cx), float32(cy)
		view.rebuildModelMatrix()
		return
	}
	x, y, z := decomposeXYZ(inc.Mul4(view.modelMat)) // apply in the camera frame, re-extract euler
	view.angleX, view.angleY, view.angleZ = wrapTwoPi(x), wrapTwoPi(y), wrapTwoPi(z)
	view.ball.orient = mgl32.Ident4() // pose now fully in the euler angles
	view.ball.lastX, view.ball.lastY = float32(cx), float32(cy)
	view.rebuildModelMatrix()
	rotKnobs.update()
}

// ── Rotation knob DOM (digital-pot style) ────────────────────────────────────

// rotationKnobs is the three digital-pot rotation knobs: their pointers and
// degree readouts.
type rotationKnobs struct {
	ptr     [3]js.Value // pointer element per axis (X,Y,Z)
	style   [3]js.Value // each pointer's style, which update sets every turn
	led     [3]js.Value // degree readout per axis
	ready   bool
	lastDeg [3]int
}

var rotKnobs = rotationKnobs{
	lastDeg: [3]int{-1, -1, -1},
}

// addAngleAxis turns the pose by d about axis, for the angle knobs in main.go.
func addAngleAxis(axis int, d float32) {
	switch axis {
	case 0:
		view.angleX = wrapTwoPi(view.angleX + d)
	case 1:
		view.angleY = wrapTwoPi(view.angleY + d)
	case 2:
		view.angleZ = wrapTwoPi(view.angleZ + d)
	}
	view.rebuildModelMatrix()
	view.updateModelMatrix()
	rotKnobs.update()
}

// follow is update for the render loop, where the view turns on its own: on
// the panel's clock (panelclock.go). Every write repaints the panel, and on
// this page any repaint there makes Chrome re-layerize the whole panel (a
// changed paint chunk's bounds or effect is enough), 5–10 ms each. A spin
// wrote a new degree on most frames, so it re-layerized on most frames. A knob
// being turned still answers at once: its handlers call update.
func (r *rotationKnobs) follow() {
	if frameNowMs > 0 && !pclock.due {
		return
	}
	r.update()
}

// update rotates each knob's pointer and refreshes its LED readout
// to match the live angle. Cheap: it only touches the DOM for an axis
// whose integer degree changed since the last write, so a held pose costs
// nothing. The render loop calls follow instead.
func (r *rotationKnobs) update() {
	if !r.ready {
		return
	}
	angs := [3]float32{view.angleX, view.angleY, view.angleZ}
	for i := range 3 {
		deg := int(angs[i]*57.2957795+0.5) % 360
		if deg == r.lastDeg[i] {
			continue
		}
		r.lastDeg[i] = deg
		if r.style[i].Truthy() {
			turnStyle(r.style[i], float64(deg))
		}
		if r.led[i].Truthy() {
			s := strconv.Itoa(deg)
			for len(s) < 3 {
				s = "0" + s
			}
			r.led[i].Set("textContent", s+"°")
		}
		viewTurnFollow(i)
	}
}

func (r *renderer) setupShaders() {
	r.lgl = linedraw.NewWebGL(glctx.GL)
	r.lines = linedraw.New(r.lgl)
	if err := r.lines.Init(); err != nil {
		js.Global().Get("console").Call("error", err.Error())
		return
	}
	r.program = r.lines.Program().(js.Value)
	r.lineWidth = 1
	r.vpW, r.vpH = r.width, r.height
	at := func(name string) js.Value {
		if l, ok := r.lines.UniformLocation(name); ok {
			return l.(js.Value)
		}
		return js.Null()
	}

	r.aPosition = glctx.GL.Call("getAttribLocation", r.program, "position")
	r.aTrailT = glctx.GL.Call("getAttribLocation", r.program, "aTrailT")
	r.aDwell = glctx.GL.Call("getAttribLocation", r.program, "aDwell")
	// What a draw reads for an attribute whose array is off: full brightness,
	// and the head of the trail. The static mesh has neither array and the
	// beam has no dwell. No other program sets these.
	glctx.GL.Call("vertexAttrib1f", r.aDwell, 1.0)
	glctx.GL.Call("vertexAttrib1f", r.aTrailT, 0.0)
	glctx.GL.Call("useProgram", r.program)
	r.setupVertexArrays()

	r.u.baseColor.loc = at("uBaseColor")
	r.u.topColor = at("uTopColor")
	r.u.midColor = at("uMidColor")
	r.u.minZ = at("uMinZ")
	r.u.maxZ = at("uMaxZ")
	r.u.minX = at("uMinX")
	r.u.maxX = at("uMaxX")
	r.u.minY = at("uMinY")
	r.u.maxY = at("uMaxY")
	r.u.gradientSource.loc = at("uGradientSource")
	r.u.audioLUT = at("uAudioLUT")
	r.u.palette = at("uPalette")
	r.u.dashDuty.loc = at("uDashDuty")
	r.u.dashCount.loc = at("uDashCount")
	// The colormap lives on its own texture unit; tell the sampler which.
	glctx.GL.Call("uniform1i", r.u.palette, paletteUnit)
	r.u.camera = at("uCamera")
	r.u.cameraMap = at("uCameraMap")
	r.u.backNegative.loc = at("uBackNegative")
	r.u.cameraShift = at("uCameraShift")
	glctx.GL.Call("uniform1i", r.u.camera, camUnit)
	r.u.gradientColors.loc = at("uGradientColors")
	r.u.gradientFreq.loc = at("uGradientFreq")
	r.u.gradientPhase.loc = at("uGradientPhase")
	r.u.paletteShift.loc = at("uPaletteShift")
	r.u.paletteDrift.loc = at("uPaletteDrift")
	r.u.gradientReverse.loc = at("uGradientReverse")
	r.u.pointSize = at("uPointSize")
	r.u.model = at("Mmatrix")
	r.u.view = at("Vmatrix")
	r.u.proj = at("Pmatrix")
	r.u.trailHead.loc = at("uTrailHead")
	r.u.trailHead.set1f(0)
	r.u.splitZ = at("uSplitZ")
	r.u.splitSide = at("uSplitSide")
	setSplitPlane(splitNone, 0)
	glctx.GL.Call("uniform1f", r.u.pointSize, linedraw.PointSize(r.lineWidth))
	r.u.depthCue = at("uDepthCue")
	r.u.depthExtent = at("uDepthExtent")
	glctx.GL.Call("uniform1f", r.u.depthCue, 0)
	glctx.GL.Call("uniform1f", r.u.depthExtent, 1)
	r.u.baseColor.set3f(float32(style.baseColor[0]), float32(style.baseColor[1]), float32(style.baseColor[2]))
	glctx.GL.Call("uniform3f", r.u.topColor, style.topColor[0], style.topColor[1], style.topColor[2])
	glctx.GL.Call("uniform3f", r.u.midColor, style.midColor[0], style.midColor[1], style.midColor[2])
	glctx.GL.Call("uniform1f", r.u.minZ, float64(-1))
	glctx.GL.Call("uniform1f", r.u.maxZ, float64(1))
	glctx.GL.Call("uniform1f", r.u.minX, float64(-1))
	glctx.GL.Call("uniform1f", r.u.maxX, float64(1))
	glctx.GL.Call("uniform1f", r.u.minY, float64(-1))
	glctx.GL.Call("uniform1f", r.u.maxY, float64(1))
	r.u.gradientSource.set1i(2) // Z
	r.u.gradientColors.set1i(2) // two-color
	r.u.gradientReverse.set1i(0)
	r.ready = true

	glctx.GL.Call("clearColor", 0, 0, 0, 0)
	glctx.GL.Call("clearDepth", 1.0)
	glctx.GL.Call("viewport", 0, 0, r.width, r.height)
	glctx.GL.Call("depthFunc", glctx.Types.LEqual)
}

func setupMatrices() {
	// gpu.proj is a pkg var (textured_js.go) so texp.program can reuse it.
	// Far plane must clear the auto-fit camera distance (maxExtent·3, capped at
	// fitDistMost) PLUS the model's own extent (~maxExtent) PLUS the zoom-out range —
	// otherwise the back of a large attractor pokes past the far plane and gets
	// clipped ("cutting through the black background").
	gpu.proj = stageProjection(gpu.width, gpu.height) // the part the panel leaves (stage_js.go)
	gpu.vpW, gpu.vpH = gpu.width, gpu.height
	glctx.GL.Call("useProgram", gpu.program)
	glctx.GL.Call("uniformMatrix4fv", gpu.u.proj, false, texp.mat4ToTyped(&gpu.proj))

	view.modelMat = mgl32.Ident4()
	view.updateViewMatrix()
	view.updateModelMatrix()
}

// updateViewMatrix recomputes the camera and uploads it to the attractor
// program. texp.program receives it separately (useTexProgram reads the
// camera's viewMat), so we force the attractor program active here to
// keep the upload correct even if a textured draw left texp.program bound.
func (c *camera) updateViewMatrix() {
	cameraPosition := mgl32.Vec3{-c.panX, -c.panY, c.defaultDist}
	center := mgl32.Vec3{-c.panX, -c.panY, 0.0}
	c.viewMat = mgl32.LookAtV(cameraPosition, center, mgl32.Vec3{0.0, 1.0, 0.0})
	// Not before the program is linked: useProgram on it then is an
	// INVALID_OPERATION, which a page opened on a map raised every time (its
	// entry pose is set before setup). Setup uploads both matrices itself.
	if !gpu.ready {
		return
	}
	glctx.GL.Call("useProgram", gpu.program)
	glctx.GL.Call("uniformMatrix4fv", gpu.u.view, false, texp.mat4ToTyped(&c.viewMat))
}

func (c *camera) updateModelMatrix() {
	if !gpu.ready { // see updateViewMatrix
		return
	}
	glctx.GL.Call("useProgram", gpu.program)
	glctx.GL.Call("uniformMatrix4fv", gpu.u.model, false, texp.mat4ToTyped(&c.modelMat))
}

// soundReach is how far a model that is small in silence can reach, or 0 for
// one that is fitted to what it draws.
func soundReach(mode string) float32 {
	if mode == "quad" {
		return float32(quadEmb.Reach())
	}
	if s := surfaceModes[mode]; s != nil && s.figure != nil {
		return float32(s.figure.Reach())
	}
	if mode == modelCoupledPair.Key && coupledPage.pair != nil {
		return float32(coupledPage.pair.Reach())
	}
	return float32(pictureCloudReach(mode))
}

// autoFitCamera fits the camera to what was last uploaded. The zoom stays, on
// the knob as in the view: written 0 here, the knob refused the 0 a scene set.
//
// view.fitOverride, when set, provides the TRUE extent of the attractor
// (measured during a warmup) instead of the current trail's — for systems
// whose visible window is only a small arc of a much larger structure
// (hyper-Rössler), fitting the instantaneous arc left the camera blind for
// most of the orbit. It is consumed and cleared here.
func (vs *viewState) autoFitCamera() {
	// The Lattice draws through a program of its own, and so does a model
	// drawn in it: what is on screen is the volume, which is fixed.
	if run.selectedMode == "lattice" || latticeDraws(run.selectedMode) {
		vs.fitOverride = latticeExtent
	} else if len(gpu.verts) < 3 && soundReach(run.selectedMode) == 0 {
		return
	}
	maxAbs := figureReach()
	if vs.fitOverride > 0 {
		maxAbs = vs.fitOverride
		vs.fitOverride = 0
	}
	vs.fitTo(maxAbs)
}

// fitTo stands the camera off for a figure that reaches ext, with the zoom
// left as it is.
func (vs *viewState) fitTo(ext float32) {
	// Kept because the depth partition needs to know how deep the model is:
	// the plane sweeps from just beyond its far side to just in front of its
	// near one, and that span is this number. See split_js.go.
	vs.fitExtent = ext
	dist := fitDistFor(ext)
	vs.initDist = dist
	vs.defaultDist = dist
	vs.updateViewMatrix()
}

// standNow puts the camera where the zoom and the fit have it.
func (vs *viewState) standNow() {
	if dist := ZoomDist(vs.initDist, vs.snug, vs.ctl.zoom); dist != vs.defaultDist {
		vs.defaultDist = dist
		vs.updateViewMatrix()
	}
}

// fitDistFor converts a content extent into a camera distance that shows
// the whole thing: ~3× the extent, clamped, and backed off further on
// portrait screens — the projection scales the horizontal FOV by the
// aspect ratio, so without the correction wide content (the Pong court, a
// text banner) runs off both edges on a phone held upright. Every camera
// fit (autoFitCamera and the modes that set distance directly) goes
// through this.
func fitDistFor(ext float32) float32 {
	// The stage, the part the panel leaves, which is portrait with the panel
	// down a side (stage_js.go). A grid's cell is a view of its own: the
	// viewport maps the same view into it, so a figure that fits the stage fits
	// the cell, and only a cell narrower than tall needs the room.
	a := stageAspect(gpu.width, gpu.height)
	if cells := viewRects(); len(cells) > 1 && !grid.overlay {
		a = float32(cells[0][2]) / float32(cells[0][3])
	}
	return FitDist(ext, a)
}

const (
	// farPlane is the projection's, past the farthest fit and the figure. The
	// near plane, at 1, is what depth's precision hangs on, not this.
	farPlane = 20000
)

func generateForMode(mode string) {
	gpu.ownColors = false
	// Spectrogram is a textured plane drawn through the shared 3D pipeline
	// (texp.program); update its texture and draw it, then bail out of the
	// attractor path.
	if isSpectroSurface(mode) {
		spect.renderSpectrogramMode(frameNowMs)
		return
	}
	// The Shader model draws itself over the whole view with its own
	// programs (shader_js.go), so it leaves before the scope face and the
	// vertex pipeline as the textured planes do.
	if mode == "shader" {
		shd.draw()
		return
	}
	// The recurrence plot is a texture on a plane too — its own square one
	// rather than the spectrogram's landscape one — so it takes the same early
	// exit. Its generator is in the registry like every other mode's; it is
	// dispatched here instead of at the bottom of this function because the
	// vertex pipeline in between would bind its shader over the plot's.
	// The scope face goes up BEFORE the trace, so the trace is drawn over
	// its own graticule rather than under it. Behind the early exits above
	// because those modes are textured planes, and a ruled face behind a
	// spectrogram would be a ruler behind a photograph.
	if scopeFaceOn() {
		drawScopeGraticule(view.fitExtent)
	}
	if mode == "recurrence" {
		if quietNote.shown != "" {
			return // silence recurs everywhere: one white square
		}
		if fn := modeGenerate[mode]; fn != nil {
			fn()
		}
		return
	}
	// Spectrogram skin: paint the live texture onto a surface model
	// instead of its wireframe, drawn through the same textured pipeline.
	surface := surfaceModes[mode]
	if surface != nil && (skin.skinned(mode) || !surface.beamed()) {
		surface.draw()
		return
	}
	if surface == nil && skin.skinned(mode) {
		skin.renderSkinnedMode(mode, frameNowMs)
		if mode != modelVideoCube.Key { // which has its edges over it
			return
		}
		done, drawn := videoCubeEdgesBegin()
		if !drawn {
			return
		}
		defer done()
	}
	// xy scope draws on its own 2D program via renderAudioFrame; skip the
	// attractor pipeline entirely. This path is still reached via
	// onModeChange / buildParamPanel / paused-frame redraw, so a plain
	// return is the correct response.
	if isAudioMode(mode) {
		return
	}
	// Transitioning back into an attractor mode from audio: restore
	// the attractor useProgram binding NOW rather than waiting for the
	// next render frame, because our caller (onModeChange) is about to
	// issue drawArrays / drawElements and would draw with the wrong
	// shader program bound.
	if aud.modeActive {
		aud.deactivateAudioMode()
	}
	// Ensure the attractor program is bound — a prior spectrogram frame
	// leaves texp.program active, and the uniform/draw calls below apply to
	// whatever program is current.
	if !gpu.program.IsUndefined() {
		glctx.GL.Call("useProgram", gpu.program)
	}
	if gpu.ready {
		setTraceUniforms(true)
		// No depth cue unless the swarm sets it again this frame.
		gpu.setDepthCue(0, 1)
	}
	// Audio-reactive: modulate ODE params (dt, primary chaos param) for
	// this integration step, and the colors / point size for this frame.
	// No-op unless audio-reactive is on and the mode is an attractor.
	saved := applyAudioModulation(mode)
	// Track the most recent real flow mode — the bifurcation explorer sweeps
	// it and the Poincaré section sections it. Both are excluded by name: they
	// are not flows, but dynamics.FlowFor4 also answers from integrate3D's per-frame
	// capture, so a mode that ever reached that loop could name ITSELF as its
	// own source and section its own scatter.
	if _, isFlow := dynamics.FlowFor4(mode); isFlow && mode != "bifurcation" && mode != "poincare" {
		bif.lastFlowMode = mode
	}
	// A flow or a map just switched to: centered before it is first drawn,
	// not while it is on screen (warmCenter). Not the figures, which may
	// draw by other means or sound as they move, and are centered on their
	// first frame well enough.
	if !sim.centerReady && sim.centerWarmup == 0 && passFirst {
		switch modeInfo[mode].Class {
		case ClassFlow3D, ClassFlow4D, ClassMap:
			if fn := modeGenerate[mode]; fn != nil {
				warmCenter(fn)
			}
		}
	}
	// A cell of the Grid with constants of its own draws its own path.
	if paths.draw(mode) {
		holdShow(mode)
		restoreAudioModulation(saved)
		return
	}
	// The Grid's start sweep: draws this cell's own trajectory itself.
	if starts.tick(mode) {
		holdShow(mode)
		restoreAudioModulation(saved)
		sect.tick(mode)
		return
	}
	// Ring-trail beam step (TRAIL − (Display)): draws the frame itself when active
	// and primed; otherwise the scan generator below runs (and primes it).
	// The swarm draws its particles itself, so it takes the ring's place.
	if !swarm.on && ring.tick(mode) {
		holdShow(mode)
		restoreAudioModulation(saved)
		sect.tick(mode)
		return
	}
	if surface != nil {
		beamGenerate(mode, surface.draw)
	} else if fn := modeGenerate[mode]; fn != nil {
		if latticeDraws(mode) {
			latticeGenerate(fn)
		} else {
			beamGenerate(mode, fn)
		}
	}
	holdShow(mode)
	restoreAudioModulation(saved)
	ring.primeAfterScan(mode)
	sect.tick(mode) // Poincaré overlay draws above the finished trail
}

// tmark is the previous frame's timestamp, which renderLoop measures the
// frame from.
var tmark float32

func renderLoop(this js.Value, args []js.Value) any {
	defer slowMotion.frame() // slow_motion keeps what was drawn, by whichever way out
	if len(args) > 0 {
		frameNowMs = args[0].Float() // rAF timestamp (ms), used by spectrogram scroll
		// When the page last drew, for a picture to say it is stale
		// (pkg/rackpic collect.js, stamp).
		js.Global().Set("__chaosFrameAt", args[0])
		if !rackPowered() { // nothing computed, nothing drawn
			js.Global().Call("requestAnimationFrame", renderFrame)
			return nil
		}
		followFrame(frameNowMs)     // what the audio followers advance by
		tpanel.frame(frameNowMs)    // the rack's own frame meter; see timing.go
		frameProbeFrame(frameNowMs) // smoothness_probe's timeline (frameprobe_js.go)
		pclock.advance(frameNowMs)  // whether the panel's readouts are written this frame
		latProbe.frameBegin(frameNowMs)
		// Latched here rather than at the end of the frame because renderLoop
		// has four exits and a meter that misses the paused one would go blank
		// exactly when someone stopped to read it. The window is thirty frames
		// long, so latching before this frame's spans land costs nothing.
		tpanel.tick()
		jamTick(frameNowMs)
		scenePlaying.tick() // a scene playing in the page (scene_js.go)
		shd.tick()          // a shader file dropped or linked, and its message (shader_js.go)
	}

	// Everything from the tap to the last sequencer clock is the METERS span
	// of the frame budget: the work the rack does on its own audio rather than
	// on the model. It is the share the analyzers' own knobs move, so it is
	// the one worth showing beside the model's.
	metersMark := timingStart()

	// Fan the audio stream out for this frame BEFORE anything reads it. Every
	// consumer below (the scopes, the counter here, the backdrop and the model
	// later) takes its own copy from the tap; draining the source twice would
	// split it. This sits ahead of the audio-mode return below, which is a
	// live frame too.
	tap.pump()

	// Refresh audio features (no-op unless audio-reactive is on); Phase 2
	// mappings read these to modulate the attractors.
	for _, frame := range moduleFrames {
		frame()
	}
	af.updateAudioFeatures()
	effects.wobbulatorFollow()
	effects.chainFollow()
	counter.tick() // frequency-counter gate (no-op unless the module is on)
	// The three window analyzers, here or elsewhere. mc.workerTick hands
	// the audio to the worker and reports that it owns them; when there is no
	// worker it reports false and they run on this thread exactly as before.
	// See metersclient_js.go.
	if !mc.workerTick() {
		thd.tick(frameNowMs)  // distortion analysis (no-op unless the module is on screen)
		lufs.tick(frameNowMs) // loudness (no-op unless the module is on screen)
		wow.tick(frameNowMs)  // wow & flutter (no-op unless the module is on screen)
	}
	genEnvTick() // Envelope module shaper (no-op unless the gen audio runs)
	tm.tick()    // Tonematrix sequencer clock (no-op unless the module runs)
	loops.show() // the Looper's picture
	loopEars.rest()
	clockFollow()
	keys.arpTick() // the arpeggiator, on the Tonematrix's clock
	keysLines.tick()
	drums.flowTick()
	tpanel.budget.Meters += metersMark.ms()

	// The rack scope is its own instrument on its own canvas: it draws
	// every frame regardless of what the model is doing, and before the
	// early exits below, because a scope that goes dark when the MODEL
	// knob moves to a polyhedron is not an instrument in the rack. After the
	// tap, so it draws the moment the frame shows, as the model does.
	// Model Out's queue, filled every frame too: a busy page runs its
	// frames ahead of the worklet's messages asking for more.
	son.pump()
	wandering.voice.pump()
	scopeMark := timingStart()
	drawRackScopes()
	tpanel.budget.Scope += scopeMark.ms()

	// MODEL at OFF (or the manual, which draws no model):
	// no model, but the loop goes on, because everything above is the rack's
	// own and a scope that stops with the model is no instrument. The loop
	// used to end here, and the manual's scopes and meters stood still.
	// setModelShown cleared the canvas.
	if run.stopped {
		js.Global().Call("requestAnimationFrame", renderFrame)
		return nil
	}

	// Audio modes (spectrogram, xy) render with their own shader
	// program on the shared #gocanvas. Route them here so we skip the
	// entire 3D attractor pipeline for the frame. Transition helpers
	// swap the useProgram binding when moving between attractor and
	// audio modes so neither pipeline sees the other's state.
	if isAudioMode(run.selectedMode) && !grid.apartNow() {
		if !aud.modeActive {
			aud.activateAudioMode()
		}
		looks.under()
		renderAudioFrame(run.selectedMode)
		looks.overlay()
		js.Global().Call("requestAnimationFrame", renderFrame)
		return nil
	}
	if aud.modeActive {
		aud.deactivateAudioMode()
	}

	now := float32(args[0].Float())
	tdiff := now - tmark
	tmark = now
	scan.framesSet(tdiff) // how far a flow runs on this frame (scantrail_js.go)

	// Debug frame timing
	if debugEnabled && fstats.lastStart > 0 {
		frameMs := now - fstats.lastStart
		fstats.count++
		fstats.totalMs += frameMs
		if frameMs < fstats.minMs {
			fstats.minMs = frameMs
		}
		if frameMs > fstats.maxMs {
			fstats.maxMs = frameMs
		}
	}
	fstats.lastStart = now

	looks.under()
	glctx.GL.Call("enable", glctx.Types.DepthTest)
	bgOn := bgVisualActive()
	if phos.active() {
		// Phosphor persistence: don't clear the color buffer — fade it toward
		// black by the phosphor's decay so old trace lingers as an afterglow.
		// Clear depth only so the new trace still draws on top.
		glctx.GL.Call("clear", glctx.Types.DepthBufferBit)
		phos.drawPhosphorFade()
		glctx.GL.Call("enable", glctx.Types.DepthTest)
	} else if !persistsTrail() || bgOn {
		// A background visualizer repaints the whole backdrop each frame, so
		// the color buffer must be cleared first even if Persist is on (a
		// persisted trail can't coexist with a live scrolling backdrop).
		glctx.GL.Call("clear", glctx.Types.ColorDepthBufferBit)
	} else {
		// Only clear depth so new draws appear on top, but keep color buffer (old trails)
		glctx.GL.Call("clear", glctx.Types.DepthBufferBit)
	}

	// Background audio visualizer: paint the reactive backdrop (spectrogram or
	// xy scope) behind the model. Not here when the Fore knob splits the
	// model: the backdrop belongs behind the panel, so drawSplitPasses paints
	// it into the far pass, and painted here it was lifted onto the canvas
	// above the panel with the near half.
	if bgOn && (run.paused || !nearShown()) {
		paintBackdrop()
	}
	// The model draws in its own colors while the Colors module is showing
	// the backdrop's (backlayer_js.go).
	defer back.frontIn()()
	// The measurements, over whatever this frame draws (measure_js.go).
	defer drawMeasureOverlay()

	if run.paused {
		held := reveals.begin()
		// Redraw current geometry without advancing trail / auto-rotate.
		// Attractors use drawArrays with the line-strip buffer
		// (pausedCount = last frame's step count). Polyhedra +
		// geometry primitives use drawElements via generateForMode,
		// so for those we need to re-emit the geometry — drawArrays
		// alone would not consult the index buffer and the canvas
		// goes blank. Both paths skip the integrator step so the
		// visual snapshot is preserved.
		switch {
		case len(viewRects()) > 1:
			drawViewPasses(run.selectedMode) // every cell as it stands
		case densityShowing(run.selectedMode):
			// The buffer holds only the box's corners: the picture is the
			// density image, drawn again as it stands.
			drawDensityQuad()
		case isAttractorMode(run.selectedMode) && surfaceModes[run.selectedMode] == nil:
			gpu.bindTraceArray()
			gpu.traceDraw(mapDrawMode(run.selectedMode), 0, run.pausedCount)
		default:
			generateForMode(run.selectedMode)
		}
		held()
		persistFrame(false)
		// Still allow camera interaction while paused (zoom read
		// from the Go-side cache instead of parseFloat per frame).
		view.standNow()
		// Still allow drag while paused (view.ball.orient is updated by the
		// pointer handlers; rebuild+upload so it shows).
		view.rebuildModelMatrix()
		view.updateModelMatrix()
		looks.overlay()
		js.Global().Call("requestAnimationFrame", renderFrame)
		return nil
	}

	// Audio-modulate the camera/motion controls (zoom, pan, spin rates, line)
	// AND the rainbow period in place before they're consumed; restored at
	// frame end so the base values (and their knobs) are unchanged. This must
	// run BEFORE generateForMode, which reads gradientFreq into the shader and
	// draws — otherwise the rainbow-period mod lands a frame too late (i.e.
	// never takes visible effect).
	viewSaved := pmod.applyViewModulation()

	// CRT (phosphor) mode draws a real scope trace: instead of redrawing the
	// whole curve every frame, draw only a short advancing beam and let the
	// phosphor persistence (the non-cleared, fading framebuffer) leave the trail
	// behind it. The trail length then comes from the phosphor's afterglow, not
	// the geometric point count — so the Trail control is blank in this mode.
	// Implemented by shrinking `steps` (which the generators use for both the
	// integrate-count and the draw-count) just around generateForMode.
	realSteps := sim.steps
	if crtBeam() && PhosphorBeam < sim.steps {
		sim.steps = PhosphorBeam
	}
	// With the Fore knob at either end this is one pass, exactly as it always
	// was. In between, the model is drawn twice — near half onto the canvas
	// above the panel, far half onto the one below it — which is the only way
	// to have DOM sitting between two parts of one scene.
	// The MODEL span of the frame budget: the passes that put the instrument
	// on the canvas, which is what the rack is for.
	if gradientScanOwed {
		gradientScanOwed = false
		refreshGradient()
	}
	scenePlaying.cutPass()
	modelMark := timingStart()
	switch {
	case splitDrawing():
		// The Fore knob owns the passes when it is in play: near and far
		// of one scene are what it exists to draw, and stacking a
		// side-by-side split inside that is two splits arguing.
		drawSplitPasses(run.selectedMode, bgOn)
	case frontByCopy():
		// All of it in front, where raising the canvas would not do.
		drawAllInFront(run.selectedMode, bgOn)
	default:
		// One view or two, side by side. See views_js.go.
		held := porthole.begin()
		drawViewPasses(run.selectedMode)
		held()
		persistFrame(true) // PERSIST's M (modelpersist_js.go)
	}
	tpanel.budget.Model += modelMark.ms()
	// The gradient extents, if the mode change could not take them: an audio
	// mode has no geometry on its first frame, and this is the first frame that
	// does. Costs one comparison per frame once it has been paid.
	if gradientRangeDue() {
		refreshGradient()
	}
	// The lens goes last: it re-reads the finished frame through the fluid
	// surface, so everything drawn above — model, backdrop, overlays — is what
	// it refracts. Before the model it would only distort an empty buffer.
	if waterActive() {
		water.drawWaterLens()
	}
	// A playing scene's effects work on the whole frame, the lens's included,
	// as a render's do on its blended layers (scenefx_js.go).
	sceneFX.draw(scenePlaying.fx)
	// Its transition goes over that, as a render lays it over the effects
	// (scenetransition_js.go).
	scenePlaying.drawTransition()
	looks.overlay() // and a look's on its way in (looks_js.go)

	beamDrawn := gpu.lastDrawn // what was drawn, which is not always all of `steps`
	sim.steps = realSteps

	// Slider values come from view.ctl.zoom/RotX/Y/Z, kept in sync by
	// input listeners in Run(). Eliminates 4 parseFloat round-trips
	// + 4 textContent writes per frame.
	zoomVal := view.ctl.zoom
	rotationX, rotationY, rotationZ := view.ctl.spinX, view.ctl.spinY, view.ctl.spinZ
	// Auto-rotate is added HERE rather than being written into the Y rate
	// slider. Baking it into the slider made the switch and the rate two
	// representations of one thing that every code path had to keep in step,
	// and they came apart constantly: the permalink serializes ar and ry
	// independently, so restoring a link subtracted a contribution that had
	// never been added (the model span with the switch reading off, and
	// switching it on canceled the rate to zero — the control read backwards)
	// or added one that was already there (the rate crept +0.1 per reload).
	// As a separate term there is nothing to keep in sync: the slider holds
	// only what the user asked for, and the switch means what it says.
	if view.ctl.autoRotate {
		rotationY += autoRotYDelta
	}

	// Zoom slider directly controls camera distance (absolute position);
	// the X/Y position knobs pan the scene. Both go through the view matrix.
	newDist := ZoomDist(view.initDist, view.snug, zoomVal)
	// Map the ±8 X/Y position sliders to ≈±1 screen of travel, so the model can
	// be pushed just off-screen (like an oscilloscope's position controls) yet
	// not miles away. The screen half-extent at the object plane is
	// dist·tan(fov/2); scale X by the aspect so ±8 spans a full screen width and
	// ±8 spans a full screen height — and it tracks zoom so a given setting keeps
	// the model at the same screen fraction.
	halfH := newDist * 0.41421                   // tan(22.5°), half the 45° vertical FOV
	aspect := stageAspect(gpu.width, gpu.height) // the picture's shape (stage_js.go)
	psY := halfH * 2 / 8
	psX := psY * aspect
	npx, npy := view.ctl.panX*psX, view.ctl.panY*psY
	if newDist != view.defaultDist || npx != view.panX || npy != view.panY {
		view.defaultDist = newDist
		view.panX, view.panY = npx, npy
		view.updateViewMatrix()
	}
	// Advance the absolute angles by the per-axis spin rate (the X/Y/Z
	// rate sliders), scaled by how long the frame actually took so the
	// rate is per SECOND and not per frame. See frameScale: a fixed step
	// per frame makes every dropped frame a visible hesitation and every
	// refresh rate a different speed.
	fs := float32(1)
	if timebaseCorrect {
		fs = frameScale(tdiff)
	}
	if rotationX != 0 {
		view.angleX += rotationX / 20 * fs
	}
	if rotationY != 0 {
		view.angleY += rotationY / 20 * fs
	}
	if rotationZ != 0 {
		view.angleZ += rotationZ / 20 * fs
	}

	view.angleX = wrapTwoPi(view.angleX)
	view.angleY = wrapTwoPi(view.angleY)
	view.angleZ = wrapTwoPi(view.angleZ)
	view.rebuildModelMatrix()
	rotKnobs.follow()

	view.updateModelMatrix()
	restoreAudioModulation(viewSaved) // put zoom/pan/spin base values back
	run.pausedCount = beamDrawn       // paused CRT keeps showing just the beam

	js.Global().Call("requestAnimationFrame", renderFrame)
	return nil
}

// setTraceUniforms sets the trace shader's colors for the frame: what the trail is
// colored by, the palette, the dashes, the rainbow. advance moves the
// rainbow on, which happens once a frame: a Grid cell that redraws the
// frame another cell drew (drawViewPasses) sets its own colors and leaves
// the rainbow where it is.
func setTraceUniforms(advance bool) {
	gpu.u.gradientSource.set1i(SourcePictured(style.gradientSource))
	gpu.u.backNegative.set1i(backNegative.uniform())
	if porthole.masking {
		gpu.u.gradientSource.set1i(linedraw.MaskSource)
	} else if SourcePictured(style.gradientSource) == linedraw.CameraSource {
		cam.traceScreen()
	}
	// Only when it is being used: the fill runs a short FFT per table slot,
	// which is not work to do for a figure colored by Z.
	if gradientSourceIsAudio(style.gradientSource) {
		kept := acolor.lut
		if s := stageNow; s != nil {
			acolor.lut = s.colorsFill()
		} else {
			acolor.updateAudioColorLUT(tracedModel())
			kept = acolor.lut
		}
		glctx.GL.Call("uniform1fv", gpu.u.audioLUT, acolor.lutToTyped())
		acolor.lut = kept
	}
	gpu.u.gradientColors.set1i(gradientColorsUniform())
	// Uploaded before the draw that reads it, and only when a colormap is
	// actually selected — the upload is skipped on the palettes that do not
	// sample it, and a failed build falls back to the two-color mix rather
	// than sampling a texture that is not there.
	if !pal.ensurePaletteTexture(style.gradientColors) && gradientColorsUniform() >= colormap.First {
		gpu.u.gradientColors.set1i(2)
	}
	updateDashFromPointCount(gpu.lastDrawn)
	gpu.u.dashDuty.set1f(float32(dashDuty))
	gpu.u.dashCount.set1f(float32(dashCount))
	gpu.u.gradientFreq.set1f(float32(style.gradientFreq))
	// The colormap window's other half. Uploaded beside the period it pairs
	// with rather than under a "is this a colormap" test: the branch that
	// reads it is in the shader already, and a second copy of that
	// condition here is a second thing to keep in step with colormap.First.
	// Read AFTER applyViewModulation (which runs before generateForMode
	// gets here), so a shift routed from audio lands on this frame rather
	// than the next one — the same ordering the rainbow period depends on.
	gpu.u.paletteShift.set1f(float32(gradientShift))
	// The palette turned with time at DRIFT's rate (palettemod_js.go).
	advance = advance && !run.paused && !rutt.behind // a picture that stands still keeps its colors too
	if advance {
		paletteDrift.step(frameNowMs)
	}
	gpu.u.paletteDrift.set1f(float32(paletteDrift.phase))
	// Animate the rainbow: advance the hue offset each frame so the
	// spectrum flows. At a low period only a slice is visible at once,
	// and it cycles gradually through all colors over time rather than
	// staying stuck on part of the spectrum.
	//
	// Not when the trail parameter is a turtle path's tint, though. That is
	// a set of six colors standing for six things — which pass laid a step
	// down, how many times it has been walked — rather than a spectrum to
	// flow along, and rotating the hue makes every segment already on screen
	// change color for no reason anything in the figure did.
	// Nor when the color is following the SOUND. The same argument as the
	// turtle case below, and it bites harder: the whole claim of the audio
	// source is that a stretch of trail is this color BECAUSE of what was
	// playing when it was drawn. A hue offset marching under it at a fixed
	// rate makes every segment already on screen change color for a reason
	// nothing in the sound did — and since the phase advances every frame
	// while the spectrum only sometimes moves, the drift is what the eye
	// picks up. It reads as "the rainbow is cycling", which is precisely
	// the reading that hides the feature.
	if (run.selectedMode == modelRuttEtra.Key || rutt.behind) && stageNow == nil {
		rutt.colorsSet()
	}
	if advance && RainbowFlows(run.selectedMode, style.gradientSource) {
		style.gradientPhase += 0.003
		if style.gradientPhase >= 1 {
			style.gradientPhase--
		}
	}
	phase := style.gradientPhase
	if style.gradientSource == gradientSourceNote {
		phase = 0 // wherever the drift had stopped, C is the same hue
	}
	gpu.u.gradientPhase.set1f(float32(phase))
	if style.gradientReverse {
		gpu.u.gradientReverse.set1i(1)
	} else {
		gpu.u.gradientReverse.set1i(0)
	}
	// Scope phosphor: override the gradient with the phosphor's mono color.
	if phos.active() {
		phos.applyPhosphorColor()
	}
	// An overlaid grid cell after the first is drawn in one color of its
	// own, so the cells can be told apart (overlayTint): after the
	// phosphor, or under it every cell would be its one color.
	if passTint != nil {
		gpu.u.gradientColors.set1i(passTint.Colors)
		gradientEndsSet(passTint.Base, passTint.Mid, passTint.Top)
	}
}

// tracedModel is the model whose trace is being drawn.
func tracedModel() string {
	if rutt.behind {
		return modelRuttEtra.Key
	}
	return run.selectedMode
}

// gradientEndsSet puts the colors the two and three color palettes run between
// in the trace's program.
func gradientEndsSet(base, mid, top [3]float32) {
	gpu.u.baseColor.set3f(base[0], base[1], base[2])
	glctx.GL.Call("uniform3f", gpu.u.midColor, mid[0], mid[1], mid[2])
	glctx.GL.Call("uniform3f", gpu.u.topColor, top[0], top[1], top[2])
}

// restoreTraceColor hands the trace's two color uniforms back to their
// owner after something has drawn in a color of its own. renderFrame
// re-uploads the gradient every frame but NOT uBaseColor, which is written
// only when a color knob moves, so an override left set would tint the
// trail until something touched the palette. While the phosphor is on it
// owns both, and renderFrame set them from it earlier this frame.
func restoreTraceColor() {
	if phos.active() {
		phos.applyPhosphorColor()
		return
	}
	gpu.u.gradientColors.set1i(gradientColorsUniform())
	gradientEndsSet(style.baseColor, style.midColor, style.topColor)
}

// traceDraw draws n vertices of the bound trace array from first in mode,
// a pass for each pixel across the Line knob's width.
func (r *renderer) traceDraw(mode js.Value, first, n int) {
	r.tracePasses(mode, false, first, n)
}

// traceDrawElements draws n indices of the bound index buffer in mode, as
// traceDraw does.
func (r *renderer) traceDrawElements(mode js.Value, n int) {
	r.tracePasses(mode, true, 0, n)
}

// tracePasses draws the trace once, or once a linedraw.WidthPasses pass
// with the projection moved by it, as the Gio window draws a wide line.
func (r *renderer) tracePasses(mode js.Value, elements bool, first, n int) {
	gl := glctx.GL
	defer r.litBegin()()
	if r.ownColors && !elements {
		defer r.ownColorsBegin()()
	}
	draw := func() {
		if elements {
			gl.Call("drawElements", mode, n, glctx.Types.UnsignedShort, 0)
			return
		}
		gl.Call("drawArrays", mode, first, n)
	}
	lines := mode.Equal(glctx.Types.Line) || mode.Equal(glctx.Types.LineStrip)
	if r.lineWidth <= 1 || r.vpW <= 0 || r.vpH <= 0 || !lines {
		draw()
		return
	}
	p := [16]float32(r.proj)
	for _, ps := range linedraw.WidthPasses(r.lineWidth) {
		m := mgl32.Mat4(linedraw.ClipShift(p, 2*ps.X/float32(r.vpW), 2*ps.Y/float32(r.vpH)))
		gl.Call("uniformMatrix4fv", r.u.proj, false, texp.mat4ToTyped(&m))
		draw()
	}
	gl.Call("uniformMatrix4fv", r.u.proj, false, texp.mat4ToTyped(&r.proj))
}

// lineWidthSet is the Line knob: how many pixels across the trace is, and
// its points as big (linedraw.PointSize).
func (r *renderer) lineWidthSet(w int) {
	r.lineWidth = max(w, 1)
	if !r.ready {
		return
	}
	glctx.GL.Call("useProgram", r.program)
	glctx.GL.Call("uniform1f", r.u.pointSize, linedraw.PointSize(r.lineWidth))
}
