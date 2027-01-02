//go:build js && wasm && !canvasonly

package attractor

import (
	"maps"
	"slices"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/go-gl/mathgl/mgl32"
)

// The page's half of the Inside module (moduleinside.go). The model is drawn at the
// start of a frame in a corner of the rack's own canvas, copied to a canvas that is the
// camera's picture, and what was in the corner is put back.

// insideRack is the module.
type insideRack struct {
	knobs  map[string]*float32
	own    insideKnobSet // the model's own
	frame  string        // where FRAME stands
	opened InsideOpened  // whose angles those at the knobs were

	insideScene

	on bool
	// drawing is that what is drawn now is the model inside.
	drawing bool
	// monitored is that a hand on a monitor of the scene has it (screenhand_js.go).
	monitored bool
	model     string
	quiet     bool // the module moves its own selector
	path      int  // the place of its path (gridPaths.cells)
	// kept are where the model's own knobs stand while it is not the one at the knobs.
	kept map[string]float32
	// rates are how fast its angles turn by themselves, last at the frame turnedAt.
	rates    [3]float64
	turnedAt float64
	clock    TurtleCycle
	stages   gridStages
	depth    *InsideDepth          // of the picture depthOf, while something asks for it
	bend     videochain.BendPlaces // of the magnet, for that
	depthOf  int
	points   [][3]float64 // depthNow's, kept
	// read is the count of the pictures when one was last read back, at readAt.
	read   int
	readAt float64
	at     float64 // the frame of the page the picture is of
	made   int     // counts the pictures
	// wantedAt is the frame in which something last read the picture.
	wantedAt float64
	// scannedAt is the frame in which the Rutt-Etra last had its lines from the levels.
	scannedAt float64
	// pixelsAt and reliefAt are when its pixels and its depth last were.
	pixelsAt, reliefAt float64
	pixels             insidePixels

	under insideCorner // what was in the corner

	kinds, kind string // KIND as the other bands have it
	kindsKept   bool

	layer string // LAYER
	hand  InsideHand
}

// insideScene is a model inside as it runs, and the canvas that has its picture.
type insideScene struct {
	stage       *gridStage
	view        InsideView // as it was drawn last, and turn too
	turn        Turn
	rainbow     float32
	canvas, ctx js.Value
	glow        insideCorner // the last picture, while something keeps it
	glowOf      insideGlow
}

var insides = insideRack{
	path:   GridMax,
	stages: gridStages{cursor: tapUnjoined, inside: true}, frame: insideByRack,
	knobs: func() map[string]*float32 {
		out := map[string]*float32{}
		for _, k := range insideRouting.Knobs {
			v := k.Def
			out[k.ID] = &v
		}
		return out
	}(),
}

// insideWantedMS is for how long after it was last read the picture is still drawn.
const insideWantedMS = 500

// insidePerspective is how far off the eye is, in halves of the picture's height.
const insidePerspective = 5

func (n *insideRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){
		InsideModel: n.picked,
		InsideFrame: func(v string) { n.frame = v },
		InsideLayer: func(v string) { n.layer = v; inputs.layerPicked(v); layerFollow() },
	}}
	for id, at := range n.knobs {
		out.turned[id] = func(v float64) { *at = float32(v) }
	}
	for i, id := range InsideRates {
		out.turned[id] = func(v float64) { n.rates[i] = v }
	}
	return out
}

// picked is the module's own selector turned to model.
func (n *insideRack) picked(model string) {
	switch {
	case n.quiet:
	case model == InsideOff:
		if n.on {
			video.stop()
		}
	case video.face.Truthy() && !(n.on && n.model == model):
		n.open(model)
		video.bandChoose(videodeck.BandModel)
		at := func() int {
			return slices.IndexFunc(video.clips(), func(c videoClip) bool { return c.url == model })
		}
		if at() < 0 {
			video.setQuietly(video.kind, "")
			video.show()
		}
		video.play(at())
		n.own.modelSet(model) // with no power on the rack it is not on yet
	}
}

// open has the angles be those that model opens at, as it is chosen.
func (n *insideRack) open(model string) {
	if to, set := n.opened.Choose(model, nil); set {
		n.anglesSet(to)
	}
}

// anglesFollow has them go with a knob that makes the model flat, while nobody has turned it.
func (n *insideRack) anglesFollow() {
	knobs := n.knobsNow()
	if knobs == nil {
		return
	}
	now := [3]float64{}
	for i, id := range InsideAngles {
		now[i] = float64(*n.knobs[id])
	}
	if to, set := n.opened.Follow(n.model, func(id string) float64 { return float64(knobs[id]) }, now); set {
		n.anglesSet(to)
	}
}

func (n *insideRack) anglesSet(deg [3]float64) {
	for i, id := range InsideAngles {
		setParamSlider(id, deg[i])
	}
}

// selectorShow has that selector stand at model.
func (n *insideRack) selectorShow(model string) {
	sel := dom.Doc.Call("getElementById", InsideModel)
	if !sel.Truthy() || sel.Get("value").String() == model {
		return
	}
	n.quiet = true
	sel.Set("value", model)
	dom.Fire(sel, "change")
	n.quiet = false
}

// clips are the models of a kind as TUNE has them.
func (n *insideRack) clips(kind string) (out []videoClip) {
	for _, g := range InsideGroups {
		if kind != "" && g.Label != kind {
			continue
		}
		for _, key := range g.Models {
			out = append(out, videoClip{name: modeLabel(key), url: key, about: g.Label})
		}
	}
	return out
}

// kindsFill has KIND be the MODEL knob's categories on the band MODEL, and what it was
// on the others.
func (n *insideRack) kindsFill(b *videoBay) {
	if on := b.band == videodeck.BandModel; on == n.kindsKept {
		return
	}
	if n.kindsKept = !n.kindsKept; !n.kindsKept {
		b.kind.Set("innerHTML", n.kinds)
		b.selectOr(b.kind, n.kind, "")
		return
	}
	n.kinds, n.kind = b.kind.Get("innerHTML").String(), b.kind.Get("value").String()
	var opts strings.Builder
	opts.WriteString(radioOption("", "all", "every category"))
	for _, g := range InsideGroups {
		opts.WriteString(radioOption(g.Label, g.Label, g.Label))
	}
	b.kind.Set("innerHTML", opts.String())
	b.setQuietly(b.kind, "")
}

// canvasMake makes the canvas that the picture is on, once.
func (s *insideScene) canvasMake() {
	if s.canvas.Truthy() {
		return
	}
	s.canvas = dom.Doc.Call("createElement", "canvas")
	s.canvas.Set("className", "video-pattern")
	s.canvas.Set("width", InsideWide)
	s.canvas.Set("height", InsideHigh)
	s.ctx = s.canvas.Call("getContext", "2d", map[string]any{"alpha": false})
}

// show puts model on in place of what the bay has.
func (n *insideRack) show(b *videoBay, model string) {
	if !n.on {
		b.player.shut(b)
		n.pixels.frame, n.pixels.depth.made = nil, false
	}
	n.canvasMake()
	n.on, n.model, n.rainbow, n.wantedAt = true, model, 0, frameNowMs
	n.glow.wide = 0
	n.open(model)
	n.own.modelSet(model)
	b.faceShow(n.canvas)
	cam.givePattern(n.canvas)
	n.selectorShow(model)
	b.tellSay("a model of the rack", doc(insideDoc(model)), "on")
	syncHomedModules(run.selectedMode)
}

// off is the model no longer being the picture.
func (n *insideRack) off() {
	if n.on {
		n.on = false
		n.selectorShow(InsideOff)
		syncHomedModules(run.selectedMode)
	}
}

// advance has the picture be of this frame of the page, where something shows it.
func (n *insideRack) advance() {
	if !n.on || !gpu.ready || n.at == frameNowMs {
		return
	}
	seen := video.monitorOn() && onScreen.moduleOnScreen("video-module")
	if !seen && frameNowMs-n.wantedAt > insideWantedMS {
		if insideSheeted(n.model) && frameNowMs-n.scannedAt <= insideWantedMS {
			n.at = frameNowMs
			n.anglesTurn()
			n.listen()
		}
		return
	}
	n.at = frameNowMs
	n.anglesFollow()
	n.anglesTurn()
	n.turtleCycle()
	wide, high := InsideWide, InsideHigh
	if k := min(float64(gpu.width)/InsideWide, float64(gpu.height)/InsideHigh); k < 1 {
		wide, high = max(int(InsideWide*k), 1), max(int(InsideHigh*k), 1)
	}
	n.under.keep(wide, high)
	n.paint(wide, high)
	n.made++
	n.pixels.ask(n, wide, high)
	n.underBack(wide, high)
}

// paint draws the model in the corner and copies that to its canvas.
func (n *insideRack) paint(wide, high int) {
	n.draw(wide, high)
	if reveals.ofInside() {
		n.glow.wide = 0
		reveals.insideDraw(wide, high)
	} else if n.glowKeep() > 0 {
		n.glow.keep(wide, high)
		if n.glowOf.mask {
			n.portholeDraw(wide, high)
		}
	} else {
		n.glow.wide = 0
	}
	n.ctx.Call("drawImage", glctx.Canvas, 0, gpu.height-high, wide, high, 0, 0, InsideWide, InsideHigh)
}

// leave takes the model away from the module, to be drawn by keptDraw.
func (n *insideRack) leave() *insideKept {
	k := &insideKept{scene: n.insideScene, model: n.model, frame: n.frame, view: map[string]float32{}, own: map[string]float32{}}
	for id, at := range n.knobs {
		k.view[id] = *at
	}
	if n.own.model == n.model {
		k.own = n.own.now()
	}
	n.insideScene = insideScene{}
	return k
}

// take puts a model that was taken away at the module's knobs again.
func (n *insideRack) take(k *insideKept) {
	n.insideScene = k.scene
	video.faceShow(n.canvas)
	cam.givePattern(n.canvas)
	for id, v := range k.view {
		setParamSlider(id, float64(v))
	}
	n.opened = InsideOpened{k.model, InsideOpening(k.model, func(id string) float64 { return float64(k.own[id]) })}
	setSelect(InsideFrame, k.frame)
	for id, v := range k.own {
		setParamSlider(InsideKnobPrefix+id, float64(v))
	}
}

// keptDraw draws k's picture for this frame, its path at place path.
func (n *insideRack) keptDraw(k *insideKept, path int) {
	was := *n
	n.insideScene, n.model, n.frame, n.path, n.kept = k.scene, k.model, k.frame, path, k.own
	n.knobs = map[string]*float32{}
	for id, v := range k.view {
		n.knobs[id] = &v
	}
	wide, high := InsideWide, InsideHigh
	if s := min(float64(gpu.width)/InsideWide, float64(gpu.height)/InsideHigh); s < 1 {
		wide, high = max(int(InsideWide*s), 1), max(int(InsideHigh*s), 1)
	}
	n.under.keep(wide, high)
	n.paint(wide, high)
	n.underBack(wide, high)
	k.scene = n.insideScene
	stages, under := n.stages, n.under
	*n = was
	n.stages, n.under = stages, under
}

// knobsNow is where the model's own knobs stand, or nil while they are another's.
func (n *insideRack) knobsNow() map[string]float32 {
	switch {
	case n.kept != nil:
		return n.kept
	case n.own.model == n.model:
		return n.own.now()
	}
	return nil
}

// turtleCycle is the CYCLE of a Turtle inside, which turns that Turtle's MOD.
func (n *insideRack) turtleCycle() {
	if n.model != "turtle" || n.own.model != n.model {
		return
	}
	knobs := n.own.now()
	secs := float64(knobs["turtle-cycle"])
	if run.paused {
		secs = 0
	}
	if next, due := n.clock.Next(float64(knobs["turtle-mod"]), secs, frameNowMs/1000); due {
		setParamSlider(InsideKnobPrefix+"turtle-mod", float64(next))
	}
}

// insideCorner is a copy of the corner the model is drawn in, as a texture.
type insideCorner struct {
	texture    js.Value
	wide, high int // 0 for none kept
}

// keep copies the corner.
func (k *insideCorner) keep(wide, high int) {
	gl, t := glctx.GL, &glctx.Types
	if !k.texture.Truthy() {
		k.texture = gl.Call("createTexture")
	}
	gl.Call("activeTexture", t.Texture0)
	gl.Call("bindTexture", t.Texture2D, k.texture)
	if k.wide != wide || k.high != high {
		k.wide, k.high = wide, high
		gl.Call("copyTexImage2D", t.Texture2D, 0, t.RGBA, 0, 0, wide, high, 0)
		gl.Call("texParameteri", t.Texture2D, t.TextureMinFilter, t.Nearest)
		gl.Call("texParameteri", t.Texture2D, t.TextureMagFilter, t.Nearest)
		gl.Call("texParameteri", t.Texture2D, t.TextureWrapS, t.ClampToEdge)
		gl.Call("texParameteri", t.Texture2D, t.TextureWrapT, t.ClampToEdge)
		return
	}
	gl.Call("copyTexSubImage2D", t.Texture2D, 0, 0, 0, 0, 0, wide, high)
}

// draw puts it back, over the viewport.
func (k *insideCorner) draw() {
	glctx.GL.Call("disable", glctx.Types.DepthTest)
	cam.bg.draw(k.texture, [2]float32{1, 1}, [4]float64{0, 0, 1, 1}, true)
}

// underBack puts back what the corner had.
func (n *insideRack) underBack(wide, high int) {
	glctx.GL.Call("viewport", 0, 0, wide, high)
	n.under.draw()
	glctx.GL.Call("viewport", 0, 0, gpu.width, gpu.height)
}

// insideGlow is what the last picture was of: another is not drawn over it.
type insideGlow struct {
	mask  bool // the lines alone, for the video to show through
	shows int
}

func (n *insideRack) glowNow() insideGlow {
	of := insideGlow{shows: videoCubeShows()}
	if reveals.ofInside() {
		of.mask = true
		return of
	}
	if insideColored() && PortholeOpen(style.gradientSource) {
		wide, high := videoChannels.colorBind()
		of.mask = wide > 0 && high > 0
	}
	return of
}

// glowKeep is how much of the last picture is still lit: the XY Scope's GLOW, or TRAIL's
// and PERSIST's keeping.
func (n *insideRack) glowKeep() float32 {
	if n.model == "xy" && n.view.Knob != nil {
		return float32(linedraw.GlowKeep(n.view.Knob("xy-persist"), 1))
	}
	return persistKeep()
}

// viewNow is the view the knobs and their routes ask for.
func (n *insideRack) viewNow() InsideView {
	over := maps.Collect(insideRouting.routed)
	v := InsideViewOf(func(id string) float64 {
		if v, ok := over[id]; ok {
			return float64(v)
		}
		return float64(*n.knobs[id])
	}, n.frame)
	if knobs := n.knobsNow(); knobs != nil {
		v.Knob = func(id string) float64 { return float64(knobs[id]) }
	}
	return v
}

// outer is how what shows the picture is turned.
func (n *insideRack) outer() Turn {
	switch {
	case run.stopped:
		return turnIdentity
	case InsideContains(run.selectedMode, spect.fill, rutt.knob):
		return cubeCamera.outer()
	case ruttBehindNow() && InsideContains(bgVisual, false, rutt.knob):
		pose, _ := OpeningPose(bgVisual, false)
		return TurnOf(pose)
	}
	return turnIdentity
}

// viewTurn is how the model is seen.
func viewTurn() (out Turn) {
	m := view.modelMat.Mat3()
	for i := range 3 {
		for j := range 3 {
			out[i][j] = float64(m.At(i, j))
		}
	}
	return out
}

// insideDrawing is that what is traced now is the model inside, colored by a picture.
var insideDrawing bool

// draw draws the model in the corner, with nothing of the rack's own look on it.
func (n *insideRack) draw(wide, high int) {
	gl, t := glctx.GL, &glctx.Types
	n.drawing = true
	defer func() { n.drawing = false }()
	if n.stage == nil {
		n.stage = n.stages.stageMade()
	}
	n.view = n.viewNow()
	n.view.Pose = n.stage.run.InsidePose(n.view.Knob)
	outer := n.outer()
	n.turn = n.view.Turn(n.model, outer)
	shows := videoCubeShows()
	if shows == VideoCubeWindow || shows == VideoCubeFree {
		n.turn = outer.After(n.turn)
	}

	lineWas, modeWas := gpu.lineWidth, gpu.drawMode
	styleWas, cameraWas, passWas, tintWas := style, *view, viewPass, passTint
	shiftWas, driftWas, phosWas, projWas, pointsWas := gradientShift, paletteDrift.phase, phos.index, gpu.proj, pointCount
	style, gradientShift, paletteDrift.phase = n.styleNow()
	colors := insideSheetGradientOf(&style, gradientShift, paletteDrift.phase)
	phos.index, pointCount = 0, 0
	viewPass, passTint = GridMax, nil
	knobs := n.knobsApply()
	if RainbowFlows(n.model, style.gradientSource) && !run.paused {
		n.rainbow += 0.003
		if n.rainbow >= 1 {
			n.rainbow--
		}
	}
	defer func() {
		knobs()
		style, viewPass, passTint = styleWas, passWas, tintWas
		gradientShift, paletteDrift.phase, phos.index, pointCount = shiftWas, driftWas, phosWas, pointsWas
		*view = cameraWas
		gpu.drawMode, gpu.proj = modeWas, projWas
		gpu.lineWidthSet(lineWas)
		uploadSwatches()
		restoreTraceColor()
		gl.Call("disable", t.ScissorTest)
		setViewport([4]int{0, 0, gpu.width, gpu.height})
		view.updateViewMatrix()
		view.updateModelMatrix()
	}()

	gpu.drawMode = t.LineStrip
	gpu.lineWidthSet(InsideLine(lineWas, high, gpu.height) * VideoCubeLine(run.selectedMode, videoCubeShows()))
	uploadSwatches()
	if insideDrawing = SourcePictured(style.gradientSource) == gradientSourceCamera; insideDrawing {
		defer func() { insideDrawing = false }()
	}
	setViewport([4]int{0, 0, wide, high})
	view.initDist, view.snug, view.defaultDist, view.panX, view.panY, view.cellScale = insidePerspective, 0, insidePerspective, 0, 0, 0
	n.turnedBy(n.turn)

	gl.Call("enable", t.ScissorTest)
	gl.Call("scissor", 0, 0, wide, high)
	gl.Call("enable", t.DepthTest)
	gl.Call("clearColor", 0, 0, 0, 1)
	gl.Call("clear", t.ColorDepthBufferBit)
	gl.Call("clearColor", style.bgColor[0], style.bgColor[1], style.bgColor[2], 0)

	of := n.glowNow()
	if k := n.glowKeep(); k > 0 && n.glow.wide == wide && n.glow.high == high && n.glowOf == of {
		n.glow.draw()
		if k < 1 {
			phos.drawFadeQuad(k, k, k)
		}
		gl.Call("useProgram", gpu.program)
		gl.Call("enable", t.DepthTest)
	}

	n.glowOf = of
	if of.mask && (n.glowKeep() > 0 || reveals.ofInside()) {
		defer porthole.mask()()
	}
	n.stages.frameBegin()
	n.stages.frame.Picture, n.stages.frame.Cells = InsideNoPicture, 1
	n.stages.frame.Seconds = n.stages.secondsNow()
	n.stage.modelSet(n.model)
	if sheet := n.stage.run.Sheet(); sheet != nil {
		sheet.ColorsSet(colors)
	}
	pass := gridStagePass{path: n.path, aspect: float64(wide) / float64(high), turned: true, sized: func(fit GridModelFit) GridModelFit { return n.view.Fit(n.model, fit) }}
	switch shows {
	case VideoCubeCameras:
		n.camerasDraw(pass, wide, high)
		return
	case VideoCubeWindow:
		pass.sized = func(fit GridModelFit) GridModelFit { return n.view.Fit(n.model, videoSolidNow().WindowFit(fit)) }
	}
	n.stage.draw(pass)
}

// camerasDraw draws the model as the cameras of the Video Solids have it, side by side.
func (n *insideRack) camerasDraw(pass gridStagePass, wide, high int) {
	pass.aspect = 1
	paused, frame := run.paused, n.stages.frame
	defer func() { run.paused, n.stages.frame = paused, frame }()
	s := videoSolidNow()
	for face := range s.Faces() {
		at := s.Sheet().Tile(face, wide, high)
		setViewport([4]int{at.Min.X, high - at.Max.Y, at.Dx(), at.Dy()})
		n.turnedBy(s.Sight(face).After(n.turn))
		n.stage.draw(pass)
		// The others see it as the first did.
		run.paused, pass.again, n.stages.frame.Seconds, n.stages.frame.Fresh = true, true, 0, [4][]float32{}
	}
}

// turnedBy has what is drawn next in the picture be turned by t.
func (n *insideRack) turnedBy(t Turn) {
	view.modelMat = modelMatOf(t)
	view.updateViewMatrix()
	view.updateModelMatrix()
}

func modelMatOf(t Turn) mgl32.Mat4 {
	m := mgl32.Ident4()
	for i := range 3 {
		for j := range 3 {
			m.Set(i, j, float32(t[i][j]))
		}
	}
	return m
}

// listen runs}

// listen runs a flat picture on without drawing it.
func (n *insideRack) listen() {
	if n.stage == nil {
		n.stage = n.stages.stageMade()
	}
	n.stages.frameBegin()
	n.stage.modelSet(n.model)
	defer n.knobsApply()()
	n.stage.run.Set(n.stage.value)
	n.stage.run.Hear(&n.stages.frame)
	sheet := n.stage.run.Sheet()
	look, shift, drift := n.styleNow()
	sheet.ColorsSet(insideSheetGradientOf(&look, shift, drift))
	sheet.Listen(n.stages.frame.Seconds)
}

// sheet is the model as a flat picture where that is what the camera has, straight on and
// with no effect on it, for the Rutt-Etra to scan. Else it is nil.
func (n *insideRack) sheet() *InsideSheet {
	if !n.on || !insideSheeted(n.model) || !cam.ready() || !cam.media.Equal(n.canvas) || pictures.up() || !n.viewNow().Straight() {
		return nil
	}
	n.scannedAt = frameNowMs
	if n.stage == nil || n.stage.model != n.model {
		n.listen()
	}
	return n.stage.run.Sheet()
}

// knobsApply puts the model's knobs where those of the model inside stand, and is what
// puts them back. The spectrogram's are the rack's, and stay (InsideKnobsShared).
func (n *insideRack) knobsApply() (undo func()) {
	type kept struct {
		at *float32
		v  float32
	}
	var was []kept
	for id, v := range n.knobsNow() {
		if at := cellParam(n.model, id); at != nil {
			was = append(was, kept{at, *at})
			*at = v
		}
	}
	return func() {
		for _, k := range was {
			*k.at = k.v
		}
	}
}

// insideReadMS is how long a picture stands for what reads its pixels: about as long as
// a video's frame does. What draws it as a texture has each one.
const insideReadMS = 29

// readable is made, the count of the pictures, as it was when they were last to be read.
func (n *insideRack) readable(made int) int {
	if !n.on {
		return made
	}
	if made != n.read && frameNowMs-n.readAt >= insideReadMS {
		n.read, n.readAt = made, frameNowMs
	}
	return n.read
}

// depthNow is how far toward the viewer the model stands in the picture that was drawn
// taken last, or nil with none on.
func (n *insideRack) depthNow() *InsideDepth {
	if !n.on || n.made == 0 {
		return nil
	}
	n.reliefAt = frameNowMs
	for _, d := range []*insideDepths{&n.pixels.depth, &pictures.pixels.depth} {
		if d.made {
			return d.last
		}
	}
	if n.depth == nil {
		n.depth = &InsideDepth{}
	}
	if n.depthOf != n.made {
		n.depthOf = n.made
		n.depthTo(n.depth)
	}
	return n.depth
}

// depthTo has d be the depth of the model as it was drawn last.
func (n *insideRack) depthTo(d *InsideDepth) {
	s := n.stage
	d.Begin(InsideSightOf(n.turn, s.fit, InsideEye))
	if sheet := d.Model(s.run); s.run != nil && s.surface != nil && s.solid != nil && !sheet {
		d.Surface(s.solid)
	}
	d.Figure(n.figure(insideTrailMost))
}

// figure is the model's own as it was drawn last, of a flow's trail about most points. It
// stands until the next is asked for.
func (n *insideRack) figure(most int) Figure {
	switch s := n.stage; {
	case s.run == nil:
		ring := &paths.cells[GridMax].ring
		fig := Figure{Kind: FigurePath, Points: n.points[:0]}
		if dynamics.IsMap(n.model) {
			fig.Kind = FigurePoints
		}
		step := 1
		if fig.Kind == FigurePath {
			step = ring.filled/most + 1
		}
		for k := 0; k < ring.filled; k += step {
			p, _ := ring.newest(k)
			fig.Points = append(fig.Points, paths.cells[GridMax].frame.Fit.Point([3]float64{float64(p[0]), float64(p[1]), float64(p[2])}))
		}
		n.points = fig.Points
		return fig
	case s.surface != nil:
		verts := s.surface.path.Vertices
		fig := Figure{Kind: FigurePath, Lights: s.surface.path.Lights, Points: n.points[:0]}
		for i := 3; i < len(verts); i += 4 {
			fig.Points = append(fig.Points, [3]float64{float64(verts[i-3]), float64(verts[i-2]), float64(verts[i-1])})
		}
		n.points = fig.Points
		return fig
	default:
		return s.figure
	}
}
