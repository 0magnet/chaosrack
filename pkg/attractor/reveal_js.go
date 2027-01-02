//go:build js && wasm && !canvasonly

package attractor

import (
	"maps"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/reveal"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Reveal module on the page (modulereveal.go): the lines are drawn as the porthole's
// are, and pkg/reveal's shaders make the picture of them.

// The texture units of its passes, beyond those that anything else keeps something on.
const (
	revealNowUnit = 8 + iota
	revealOpenUnit
	revealCellsUnit
	revealFirstUnit
	revealSecondUnit
	revealKeptUnit
	revealPaintUnit
)

// revealTarget is a texture that is drawn in.
type revealTarget struct{ texture, buffer js.Value }

// revealPass is a pass's program, with the places of its uniforms as they are asked for.
type revealPass struct {
	prog js.Value
	at   map[string]js.Value
}

// revealRack is the module.
type revealRack struct {
	effect   reveal.Effect
	from, to string
	knobs    map[string]*float32
	clock    reveal.Clock
	started  bool // START was pressed since the last frame
	over     bool // the wipe came to its end in the last frame
	first    int  // the channels of the frame, or -1
	second   int
	beforeMs float64 // the last frame that it drew

	passes                [reveal.PassCount]revealPass
	vao                   js.Value
	now, under            insideCorner
	open, cells, relief   [2]revealTarget // the newest first
	paint                 [2]revealTarget
	gathered              revealTarget
	pictures              [2]js.Value
	kept                  js.Value
	keptBuffer            js.Value
	keptAt, keptCount     int
	wide, high            int
	inside                bool // what it was last drawn for
	heardLeft, heardRight []float32
}

var reveals = revealRack{
	from: RevealVideo, to: RevealNext, first: -1, second: -1,
	knobs: func() map[string]*float32 {
		out := map[string]*float32{}
		for _, k := range revealRouting.Knobs {
			v := k.Def
			out[k.ID] = &v
		}
		return out
	}(),
}

func (r *revealRack) page() modulePage {
	out := modulePage{
		turned: map[string]func(float64){},
		picked: map[string]func(string){
			RevealEffect: r.picked,
			RevealFrom:   func(v string) { r.from = v },
			RevealTo:     func(v string) { r.to = v },
		},
		switched: map[string]func(bool){RevealStart: r.switched},
		trios:    map[string]trioProgram{RevealTime: revealStartTrio},
		frame:    r.frame,
	}
	for id, at := range r.knobs {
		out.turned[id] = func(v float64) { *at = float32(v) }
	}
	return out
}

// revealStartTrio are TIME's buttons: the first has the iris go.
var revealStartTrio = trioProgram{
	keys:     []string{"S", "", ""},
	switches: []string{RevealStart},
	help:     []string{doc("trio." + RevealTime + "=0")},
	press:    func(int) { setSwitch(RevealStart, !checkedOn(RevealStart)) },
	lits:     func() []bool { return []bool{checkedOn(RevealStart), false, false} },
	drive:    []string{RevealStart},
}

func (r *revealRack) on() bool { return r.effect != reveal.Off }

func (r *revealRack) picked(choice string) {
	was := r.on()
	r.effect = RevealEffectOf(choice)
	if r.on() != was {
		modMxDestsFollow()
	}
}

func (r *revealRack) switched(on bool) {
	if r.started = on; !on {
		r.clock.Stop()
	}
}

// frame finds the pictures, and ends and begins the wipe.
func (r *revealRack) frame() {
	if r.over || checkedOn(RevealStart) && r.effect != reveal.Iris {
		setSwitch(RevealStart, false)
	}
	if r.over && r.second >= 0 {
		r.wiped()
	}
	r.over = false
	if !r.on() {
		r.first, r.second = -1, -1
		if r.wide > 0 {
			r.free()
		}
		return
	}
	if !videoChannels.started && rackPowered() {
		videoChannels.start()
	}
	r.first, r.second = r.between()
	if r.started && r.second >= 0 {
		r.started = false
		r.clock.Start()
	}
}

func (r *revealRack) between() (first, second int) {
	return RevealBetween(r.from, r.to, videoChannels.at, insideColored(), func(i int) bool { return videoChannels.picture(i).Truthy() })
}

// wiped has the second channel be the one that is on.
func (r *revealRack) wiped() {
	from, to := RevealOver(r.to, r.first, r.second, r.inside)
	if !r.inside {
		if videoChannels.turnTo(r.second) {
			setParamSlider(VideoCubeChannel, float64(r.second+1))
		} else {
			from = strconv.Itoa(r.second + 1)
		}
	}
	setSelect(RevealFrom, from)
	setSelect(RevealTo, to)
}

// ofInside reports whether it has the lines of the model inside now.
func (r *revealRack) ofInside() bool {
	return r.on() && r.first >= 0 && insides.kept == nil && insideColored()
}

// ofScene reports whether it has those of a model by itself, alone on the screen.
func (r *revealRack) ofScene() bool {
	return r.on() && r.first >= 0 && !insideColored() && !phos.active() && len(viewRects()) == 1 &&
		!InsideContains(run.selectedMode, spect.fill, rutt.knob)
}

// begin has what is drawn until the returned function be the lines of the model on the
// screen, which then shows the effect over what was there.
func (r *revealRack) begin() func() {
	if !r.ofScene() {
		return func() {}
	}
	gl, t := glctx.GL, &glctx.Types
	wide, high := gpu.width, gpu.height
	r.under.keep(wide, high)
	gl.Call("clearColor", 0, 0, 0, 1)
	gl.Call("clear", t.ColorDepthBufferBit)
	gl.Call("clearColor", style.bgColor[0], style.bgColor[1], style.bgColor[2], 0)
	unmask := porthole.mask()
	gl.Call("disable", t.Blend) // the nearest line is the one that counts, and thick ones hide many
	gl.Call("enable", t.DepthTest)
	if run.paused { // what it draws again keeps the colors it had
		gl.Call("useProgram", gpu.program)
		setTraceUniforms(false)
	}
	return func() {
		unmask()
		r.draw(wide, high, [][4]int{{gpu.vpX, gpu.vpY, gpu.vpW, gpu.vpH}}, r.under.draw)
		gl.Call("enable", t.DepthTest)
	}
}

// insideDraw has the corner show the effect in place of the lines in it, each of the Video
// Cube's cameras with the whole picture.
func (r *revealRack) insideDraw(wide, high int) {
	parts := [][4]int{{0, 0, wide, high}}
	if videoCubeShows() == VideoCubeCameras {
		parts = parts[:0]
		for face := range VideoCubeSides {
			column, row := VideoCubeTile(face)
			x, y := column*wide/3, (1-row)*high/2
			parts = append(parts, [4]int{x, y, (column+1)*wide/3 - x, (2-row)*high/2 - y})
		}
	}
	r.draw(wide, high, parts, func() {
		gl, t := glctx.GL, &glctx.Types
		gl.Call("enable", t.ScissorTest)
		gl.Call("scissor", 0, 0, wide, high)
		gl.Call("clearColor", 0, 0, 0, 1)
		gl.Call("clear", t.ColorBufferBit)
		gl.Call("clearColor", style.bgColor[0], style.bgColor[1], style.bgColor[2], 0)
		gl.Call("disable", t.ScissorTest)
	})
	setViewport([4]int{0, 0, gpu.width, gpu.height})
}

// settings are the knobs as the Mod matrix has them.
func (r *revealRack) settings() reveal.Settings {
	over := maps.Collect(revealRouting.routed)
	s := RevealSettingsFrom(r.effect, func(id string) float64 {
		if v, ok := over[id]; ok {
			return float64(v)
		}
		return float64(*r.knobs[id])
	}, checkedOn("persist-trail"), mpersist.model, mpersist.life)
	s.Negative = checkedOn(backNegativeSwitch)
	return s
}

// hear has the effect SOUND hear the rack.
func (r *revealRack) hear(seconds float64) {
	src := aud.activeAudioSource()
	if !src.Ready() {
		r.clock.Ear.Hear(0, seconds)
		return
	}
	if r.heardLeft == nil {
		r.heardLeft, r.heardRight = make([]float32, RevealHears), make([]float32, RevealHears)
	}
	src.TimeDomainStereo(r.heardLeft, r.heardRight)
	r.clock.Ear.Hear(RevealLevel(r.heardLeft, r.heardRight), seconds)
}

// draw makes the picture of the lines in the corner wide by high of the canvas, and has it
// be there over what back draws. Each of parts has the whole of the pictures.
func (r *revealRack) draw(wide, high int, parts [][4]int, back func()) {
	gl, t := glctx.GL, &glctx.Types
	seconds := min(max((frameNowMs-r.beforeMs)/1000, 0), 0.25)
	if r.beforeMs = frameNowMs; run.paused {
		seconds = 0
	}
	if r.effect == reveal.Sound {
		r.hear(seconds)
	}
	r.now.keep(wide, high)
	fresh := r.fit(wide, high) || r.inside != insideColored()
	r.inside = insideColored()
	step, over := r.clock.Next(r.settings(), seconds, wide, high)
	step.Clear = step.Clear || fresh
	r.over = r.over || over

	where := [2][][4]float32{}
	for i, channel := range []int{r.first, r.second}[:step.Effect.Pictured()] {
		if channel < 0 {
			channel = r.first
		}
		media := videoChannels.picture(channel)
		size := videoChannelSize(media)
		w, h := size.Index(0).Int(), size.Index(1).Int()
		if w > 0 && h > 0 {
			gl.Call("activeTexture", t.Texture0.Int()+revealFirstUnit+i)
			canvasTextureBind(&r.pictures[i])
			webcamUpload(gl, media, true)
		}
		for _, p := range parts {
			where[i] = append(where[i], revealMap(w, h, p))
		}
	}
	if !step.Resting {
		r.openDraw(&step, parts, where[0], wide, high)
	}

	gl.Call("bindFramebuffer", t.Framebuffer, nil)
	gl.Call("activeTexture", t.Texture0)
	gl.Call("viewport", 0, 0, wide, high)
	back()
	p := r.use(reveal.PassShow)
	r.stepSet(p, &step)
	shown := int(step.Effect)
	if step.Resting {
		shown = 0
	}
	gl.Call("uniform1i", p.uniform("uEffect"), shown)
	if step.Effect == reveal.Glass {
		r.bind(revealCellsUnit, r.relief[0].texture)
	}
	gl.Call("uniform2i", p.uniform("uRing"), r.keptAt, r.keptCount)
	gl.Call("uniform3f", p.uniform("uAges"), step.Since, step.Every, step.Blend)
	gl.Call("uniform1f", p.uniform("uHigh"), high)
	gl.Call("enable", t.Blend)
	gl.Call("blendFunc", t.One, t.OneMinusSrcAlpha)
	r.partsDraw(p, parts, where)
	gl.Call("blendFunc", t.SrcAlpha, t.OneMinusSrcAlpha)
	gl.Call("disable", t.Blend)
	glctx.VertexArrayBind(js.Null())
	gl.Call("activeTexture", t.Texture0)
	gl.Call("useProgram", gpu.program)
}

// openDraw does the passes before the picture.
func (r *revealRack) openDraw(step *reveal.Step, parts [][4]int, first [][4]float32, wide, high int) {
	gl, t := glctx.GL, &glctx.Types
	gl.Call("disable", t.DepthTest)
	gl.Call("disable", t.Blend)
	if step.Clear {
		r.keptCount = 0
	}
	across, up := reveal.Cells(wide, high)
	r.bind(revealNowUnit, r.now.texture)

	p := r.use(reveal.PassOpen)
	r.stepSet(p, step)
	r.into(&r.open, revealOpenUnit)
	r.partsDraw(p, parts, [2][][4]float32{first})
	r.turn(&r.open, revealOpenUnit)

	if step.Coarse() {
		gl.Call("viewport", 0, 0, across, up)
		width := -1
		if step.Gathers() {
			width = step.Width
			p = r.use(reveal.PassGather)
			r.stepSet(p, step)
			gl.Call("bindFramebuffer", t.Framebuffer, r.gathered.buffer)
			gl.Call("drawArrays", t.Triangles, 0, 3)
			r.bind(revealNowUnit, r.gathered.texture)
		}
		p = r.use(reveal.PassCells)
		r.stepSet(p, step)
		rounds := min((step.Grow+reveal.GrowMost-1)/reveal.GrowMost, 8)
		for i := range max(rounds, 1) {
			if i > 0 {
				width = -1
				gl.Call("uniform1f", p.uniform("uFade"), 0)
				gl.Call("uniform1i", p.uniform("uClear"), 0)
			}
			rise := 0.
			if i >= rounds-1 {
				rise = float64(step.Rise) / 255
			}
			gl.Call("uniform1f", p.uniform("uRise"), rise)
			gl.Call("uniform1i", p.uniform("uWidth"), width)
			gl.Call("uniform1i", p.uniform("uGrow"), max(min(step.Grow-i*reveal.GrowMost, reveal.GrowMost), 0))
			r.into(&r.cells, revealCellsUnit)
			gl.Call("drawArrays", t.Triangles, 0, 3)
			r.turn(&r.cells, revealCellsUnit)
		}
	}
	switch step.Effect {
	case reveal.Glass:
		p = r.use(reveal.PassRelief)
		r.stepSet(p, step)
		gl.Call("uniform1i", p.uniform("uReach"), reveal.ReliefReach(up))
		columns := 0
		for _, part := range parts {
			if part[1] == parts[0][1] {
				columns++
			}
		}
		gl.Call("uniform2i", p.uniform("uParts"), columns, len(parts)/columns)
		for stage := range 4 {
			gl.Call("uniform1i", p.uniform("uStage"), stage)
			gl.Call("bindFramebuffer", t.Framebuffer, r.relief[1].buffer)
			gl.Call("drawArrays", t.Triangles, 0, 3)
			r.turn(&r.relief, revealCellsUnit)
		}
	case reveal.Depth:
		if step.Keep {
			r.keep()
		}
	case reveal.Brush:
		gl.Call("viewport", 0, 0, wide, high)
		p = r.use(reveal.PassPaint)
		r.stepSet(p, step)
		gl.Call("uniform1f", p.uniform("uDry"), float64(step.Dry)/255)
		r.into(&r.paint, revealPaintUnit)
		r.partsDraw(p, parts, [2][][4]float32{first})
		r.turn(&r.paint, revealPaintUnit)
	}
}

// keep puts the first picture among the kept.
func (r *revealRack) keep() {
	gl, t := glctx.GL, &glctx.Types
	array := gl.Get("TEXTURE_2D_ARRAY")
	gl.Call("activeTexture", t.Texture0.Int()+revealKeptUnit)
	if !r.kept.Truthy() {
		r.kept, r.keptBuffer = gl.Call("createTexture"), gl.Call("createFramebuffer")
		gl.Call("bindTexture", array, r.kept)
		gl.Call("texStorage3D", array, 1, gl.Get("RGBA8"), reveal.KeptWide, reveal.KeptHigh, reveal.KeptCount)
		for _, k := range []js.Value{t.TextureMinFilter, t.TextureMagFilter} {
			gl.Call("texParameteri", array, k, t.Linear)
		}
		for _, k := range []js.Value{t.TextureWrapS, t.TextureWrapT} {
			gl.Call("texParameteri", array, k, t.ClampToEdge)
		}
	}
	r.keptAt = (r.keptAt + 1) % reveal.KeptCount
	r.keptCount = min(r.keptCount+1, reveal.KeptCount)
	r.use(reveal.PassKeep)
	gl.Call("bindFramebuffer", t.Framebuffer, r.keptBuffer)
	gl.Call("framebufferTextureLayer", t.Framebuffer, t.ColorAttachment0, r.kept, 0, r.keptAt)
	gl.Call("viewport", 0, 0, reveal.KeptWide, reveal.KeptHigh)
	gl.Call("drawArrays", t.Triangles, 0, 3)
}

// stepSet gives p what step says to all of them.
func (r *revealRack) stepSet(p *revealPass, step *reveal.Step) {
	gl := glctx.GL
	flag := func(on bool) int {
		if on {
			return 1
		}
		return 0
	}
	across, up := reveal.Cells(r.wide, r.high)
	gl.Call("uniform2i", p.uniform("uCount"), across, up)
	gl.Call("uniform1i", p.uniform("uCell"), reveal.Cell(r.high))
	gl.Call("uniform1i", p.uniform("uClear"), flag(step.Clear))
	gl.Call("uniform1i", p.uniform("uCoarse"), flag(step.Coarse()))
	gl.Call("uniform1i", p.uniform("uFull"), flag(step.Full))
	gl.Call("uniform1i", p.uniform("uNegative"), flag(step.Negative))
	gl.Call("uniform1f", p.uniform("uFade"), float64(step.Fade)/255)
	gl.Call("uniform1f", p.uniform("uRise"), float64(step.Rise)/255)
	gl.Call("uniform1f", p.uniform("uCut"), step.Cut)
	gl.Call("uniform1f", p.uniform("uGate"), step.Gate)
	gl.Call("uniform1f", p.uniform("uHold"), step.Hold)
	gl.Call("uniform1f", p.uniform("uBend"), step.Bend)
}

// partsDraw draws p's pass over each of parts, where maps has the pictures.
func (r *revealRack) partsDraw(p *revealPass, parts [][4]int, maps [2][][4]float32) {
	gl, t := glctx.GL, &glctx.Types
	for i, at := range parts {
		for k, name := range []string{"uFirstMap", "uSecondMap"} {
			if i < len(maps[k]) {
				m := maps[k][i]
				gl.Call("uniform4f", p.uniform(name), m[0], m[1], m[2], m[3])
			}
		}
		gl.Call("viewport", at[0], at[1], at[2], at[3])
		gl.Call("drawArrays", t.Triangles, 0, 3)
	}
}

// revealMap is where of a picture, wide by high, a pixel over part is, which it fills.
func revealMap(wide, high int, part [4]int) [4]float32 {
	w, h := float32(max(part[2], 1)), float32(max(part[3], 1))
	sx, sy := videoin.CoverScale(float32(wide)/float32(max(high, 1)), w/h)
	ax, ay := sx/w, sy/h
	return [4]float32{ax, ay, 0.5 - (float32(part[0])+w/2)*ax, 0.5 - (float32(part[1])+h/2)*ay}
}

// use makes pass the program.
func (r *revealRack) use(pass int) *revealPass {
	gl, p := glctx.GL, &r.passes[pass]
	if !p.prog.Truthy() {
		p.prog, p.at = compileProgram(webcamBackdropVertex, reveal.Shader(pass)), map[string]js.Value{}
		gl.Call("useProgram", p.prog)
		for name, unit := range map[string]int{
			"uNow": revealNowUnit, "uOpen": revealOpenUnit, "uCells": revealCellsUnit, "uFirst": revealFirstUnit,
			"uSecond": revealSecondUnit, "uKept": revealKeptUnit, "uPaint": revealPaintUnit,
		} {
			gl.Call("uniform1i", p.uniform(name), unit)
		}
	}
	if !r.vao.Truthy() {
		r.vao = glctx.VertexArrayCreate()
	}
	gl.Call("useProgram", p.prog)
	glctx.VertexArrayBind(r.vao)
	return p
}

// uniform is null for one that the pass has no use for, which GL then leaves alone.
func (p *revealPass) uniform(name string) js.Value {
	at, known := p.at[name]
	if !known {
		at = glctx.GL.Call("getUniformLocation", p.prog, name)
		p.at[name] = at
	}
	return at
}

func (r *revealRack) bind(unit int, texture js.Value) {
	gl, t := glctx.GL, &glctx.Types
	gl.Call("activeTexture", t.Texture0.Int()+unit)
	gl.Call("bindTexture", t.Texture2D, texture)
	gl.Call("activeTexture", t.Texture0)
}

// into has the older of pair be drawn in, with the newer on unit, and turn has that be the
// newer.
func (r *revealRack) into(pair *[2]revealTarget, unit int) {
	r.bind(unit, pair[0].texture)
	glctx.GL.Call("bindFramebuffer", glctx.Types.Framebuffer, pair[1].buffer)
}

func (r *revealRack) turn(pair *[2]revealTarget, unit int) {
	pair[0], pair[1] = pair[1], pair[0]
	r.bind(unit, pair[0].texture)
}

// fit has the textures be for a picture wide by high, and reports whether they are new.
func (r *revealRack) fit(wide, high int) bool {
	if r.wide == wide && r.high == high {
		return false
	}
	r.free()
	r.wide, r.high = wide, high
	across, up := reveal.Cells(wide, high)
	for i := range 2 {
		r.open[i], r.paint[i] = revealTargetMake(wide, high, false), revealTargetMake(wide, high, false)
		r.cells[i], r.relief[i] = revealTargetMake(across, up, false), revealTargetMake(across, up, true)
	}
	r.gathered = revealTargetMake(across, up, false)
	return true
}

// revealTargetMake is one wide by high, with fine numbers of more than 8 bits if the card
// draws in any.
func revealTargetMake(wide, high int, fine bool) (out revealTarget) {
	gl, t := glctx.GL, &glctx.Types
	out.texture, out.buffer = gl.Call("createTexture"), gl.Call("createFramebuffer")
	gl.Call("bindTexture", t.Texture2D, out.texture)
	format := "RGBA8"
	if fine && (gl.Call("getExtension", "EXT_color_buffer_float").Truthy() || gl.Call("getExtension", "EXT_color_buffer_half_float").Truthy()) {
		format = "RGBA16F"
	}
	gl.Call("texStorage2D", t.Texture2D, 1, gl.Get(format), wide, high)
	gl.Call("texParameteri", t.Texture2D, t.TextureMinFilter, t.Nearest)
	gl.Call("texParameteri", t.Texture2D, t.TextureMagFilter, t.Nearest)
	gl.Call("bindFramebuffer", t.Framebuffer, out.buffer)
	gl.Call("framebufferTexture2D", t.Framebuffer, t.ColorAttachment0, t.Texture2D, out.texture, 0)
	gl.Call("bindFramebuffer", t.Framebuffer, nil)
	return out
}

// free lets go of the card's memory.
func (r *revealRack) free() {
	gl := glctx.GL
	all := []*revealTarget{&r.gathered}
	for i := range 2 {
		all = append(all, &r.open[i], &r.cells[i], &r.relief[i], &r.paint[i])
	}
	for _, at := range all {
		if at.texture.Truthy() {
			gl.Call("deleteFramebuffer", at.buffer)
			gl.Call("deleteTexture", at.texture)
		}
		*at = revealTarget{}
	}
	for i, at := range r.pictures {
		if at.Truthy() {
			gl.Call("deleteTexture", at)
			r.pictures[i] = js.Undefined()
		}
	}
	if r.kept.Truthy() {
		gl.Call("deleteFramebuffer", r.keptBuffer)
		gl.Call("deleteTexture", r.kept)
		r.kept = js.Undefined()
	}
	r.wide, r.high, r.keptCount = 0, 0, 0
}
