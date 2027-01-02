package rackhost

import (
	"cmp"
	"image"
	"image/draw"
	"slices"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/oscilloscope"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Inside module and the Video bay's band MODEL on this rack
// (attractor/moduleinside.go): a model drawn out of sight, which is what the camera
// reads while one is on.

// insideSeqs is what the numbers of the frames begin at, so that none is taken for one
// of the camera's, of the effects' or of the patterns'.
const insideSeqs = 1 << 42

// insideBack is what is behind the model: black.
var insideBack = [4]uint8{0, 0, 0, 255}

// insideStage is the place of the model's colors among the cells'.
const insideStage = attractor.GridMax

// insideFeed is the model that is the bay's picture. The camera's lock guards on, shown
// and asked, and the rack's the rest.
type insideFeed struct {
	hand attractor.InsideHand // on the scene (insidehand.go)
	held bool

	on     bool
	model  string
	opened attractor.InsideOpened
	shown  *videoin.Frame
	// under is the last picture, and porthole the lines', for what is kept of them.
	under    *image.RGBA
	underOf  string
	porthole portholeKept
	made     uint64
	asked    bool // something has read shown since the last frame

	stage   int // the place of its colors, 0 for insideStage
	stages  gridStages
	run     *attractor.GridModel
	path    gridPath
	rainbow paletteDriftClock
	depth   attractor.InsideDepth // of shown, while the Rutt-Etra is a relief of it
	bend    videochain.BendPlaces // of the magnet, for that
	line    oscilloscope.Signal   // of the Oscilloscope while it draws the model
	lined   bool                  // the model has one
	thick   int                   // Display's Line, in its pixels
	last    float64               // when shown was made, in seconds
	readAt  float64               // when it was last read
	// turnedAt is when its angles last turned on, 0 before they have.
	turnedAt float64
	cost     float64 // how long that took
	clock    attractor.TurtleCycle
}

// colorStage is the place of the model's colors.
func (n *insideFeed) colorStage() int { return cmp.Or(n.stage, insideStage) }

// insideUnread is for how long, in seconds, a flat picture is still drawn after it was
// last read. Then it is only listened for, and the Rutt-Etra has its lines from that.
const insideUnread = 0.5

// insideShare is the most of the time that is spent on it.
const insideShare = 0.25

// insideModels are the models that TUNE has where KIND stands.
func (r *Rack) insideModels() []string {
	if out := attractor.InsideModels(r.value(videoKind)); len(out) > 0 {
		return out
	}
	return attractor.InsideModels("")
}

// insideStart puts model on in place of what the bay has. Called with r.mu and the
// sound's lock held.
func (r *Rack) insideStart(model string) {
	r.sound.video.stop()
	r.videoTestStop()
	r.sound.tv.stop()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	n := &r.videoIn.inside
	if r.insideModel() != model {
		r.insideKnobsLeave()
	}
	*n = insideFeed{on: true, model: model, made: n.made, asked: true, opened: n.opened}
	if to, set := n.opened.Choose(model, nil); set {
		r.insideAnglesSet(to)
	}
}

// insideAnglesSet has the angles stand at deg. Called with r.mu held.
func (r *Rack) insideAnglesSet(deg [3]float64) {
	r.anglesSet(attractor.InsideAngles, deg)
}

// insideAnglesFollow has them go with a knob that makes the model flat, while nobody has
// turned it. Called with r.mu held.
func (r *Rack) insideAnglesFollow() {
	n, now := &r.videoIn.inside, [3]float64{}
	for i, id := range attractor.InsideAngles {
		now[i] = r.number(id)
	}
	if to, set := n.opened.Follow(n.model, n.knob(r), now); set {
		r.insideAnglesSet(to)
	}
}

// insideStop takes it off.
func (r *Rack) insideStop() {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	r.videoIn.inside.on = false
}

// insideStep is Prev or Next on the band MODEL, which puts a model on. Called with r.mu
// and the sound's lock held.
func (r *Rack) insideStep(by int) {
	n, models := &r.videoIn.inside, r.insideModels()
	at := slices.Index(models, n.model)
	switch {
	case !n.on && at >= 0:
		by = 0
	case at < 0:
		at, by = 0, 0
	}
	r.insideStart(models[(at+by+len(models))%len(models)])
}

// insideSet is the module's selector turned. Called with r.mu and the sound's lock held.
func (r *Rack) insideSet(id string) (more [][2]string) {
	n := &r.videoIn.inside
	if id == attractor.InsideLayer && r.value(id) == attractor.InsideLayerOuter {
		r.inputFollow(-1)
	}
	switch model := r.value(id); {
	case r.videoIn.showing || id != attractor.InsideModel:
	case model == attractor.InsideOff && n.on:
		return [][2]string{{videoPower, "0"}}
	case model != attractor.InsideOff && !(n.on && n.model == model):
		r.insideStart(model)
		return [][2]string{{videoBand, videodeck.BandModel}}
	}
	return nil
}

// insideSync draws the model for the frame, and reports whether one is on. Called with
// r.mu held, once a frame, before the sound's lock is taken.
func (r *Rack) insideSync() bool {
	n := &r.videoIn.inside
	if !n.on {
		n.turnedAt = 0
		return false
	}
	if r.videoIn.camera && r.powered() && r.value(CameraSwitch) == "0" {
		r.insideStop()
		return false
	}
	r.insideAnglesFollow()
	now := float64(r.sound.now().UnixNano()) / 1e9
	// By the time gone by, not by the pictures drawn, which may be few.
	if r.powered() && n.turnedAt != 0 {
		r.insideAnglesTurn(min(max(now-n.turnedAt, 0), 0.25))
	}
	n.turnedAt = now
	if n.model == "turtle" {
		r.turtleCycle(&n.clock, attractor.InsideKnobPrefix, r.sound.now(), r.powered() && r.value("pause-sw") != "1")
	}
	if r.insideAsked() {
		n.readAt = now
	}
	if sheet := n.run.Sheet(); sheet != nil && r.powered() && now-n.readAt > insideUnread {
		n.framed(r, attractor.Turn{})
		n.run.Set(n.knob(r))
		n.run.Hear(&n.stages.frame)
		sheet.ColorsSet(n.sheetGradient(r))
		sheet.Listen(n.stages.frame.Seconds)
		return true
	}
	if since := now - n.last; !r.powered() || n.shown != nil && since < max(1./videoin.FPS, n.cost/insideShare) && !r.grid.offline {
		return true
	}
	since := min(max(now-n.last, 1./60), 0.25)
	n.last = now
	from := time.Now()
	n.thick = r.insideThick()
	f := n.draw(r, since)
	n.cost = time.Since(from).Seconds()
	if f == nil {
		return true
	}
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	n.made++
	f.Seq = insideSeqs + n.made
	n.shown = f
	return true
}

// insideThick is how many pixels across a model inside has Display's Line.
func (r *Rack) insideThick() int {
	w, h := r.sceneWide, r.sceneHigh
	// The rack over the view leaves a strip of it, whose height says nothing of the lines.
	return attractor.InsideLine(lineWidth(r.look().line, w), attractor.InsideHigh, max(h, w/2)) *
		attractor.VideoCubeLine(r.model(), attractor.VideoCubeShows(r.model(), true, r.number))
}

// insideAsked reports whether the picture has been read since it was last asked.
func (r *Rack) insideAsked() bool {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	n := &r.videoIn.inside
	asked := n.asked
	n.asked = false
	return asked
}

// insideSheet is the model inside as a flat picture where that is what the camera has,
// straight on and with no effect on it, for the Rutt-Etra to scan. Else it is nil. Called
// with r.mu held.
func (r *Rack) insideSheet() *attractor.InsideSheet {
	n, c := &r.videoIn.inside, &r.cam
	c.mu.Lock()
	seen := n.on && n.shown != nil && c.picture.shown == nil && r.camRaw() == n.shown
	c.mu.Unlock()
	if !seen || !attractor.InsideViewOf(r.number, r.value(attractor.InsideFrame)).Straight() {
		return nil
	}
	return n.run.Sheet()
}

// draw is the model since seconds on, in a frame of its own. Called with r.mu held.
func (n *insideFeed) draw(r *Rack, since float64) *videoin.Frame {
	view := attractor.InsideViewOf(r.number, r.value(attractor.InsideFrame))
	knob := n.knob(r)
	view.Knob, view.Pose = knob, n.run.InsidePose(knob)
	outer := r.insideOuter()
	turn := view.Turn(n.model, outer)
	shows := attractor.VideoCubeShows(r.model(), true, r.number)
	if shows == attractor.VideoCubeWindow || shows == attractor.VideoCubeFree {
		turn = outer.After(turn)
	}
	angles := eulerOf(mat3(turn))
	fig, fit, sound := n.figure(r, knob, turn, since)
	if len(fig.Points) == 0 || fit.Reach <= 0 {
		return nil
	}
	if shows == attractor.VideoCubeWindow {
		fit = attractor.VideoSolidOf(r.number).WindowFit(fit)
	}
	fit = view.Fit(n.model, fit)
	sight := attractor.InsideSightOf(turn, fit, 0)
	if r.oscilloscopeInside() {
		n.line, n.lined = attractor.OscilloscopeLine(n.line[:0], fig, &sight)
	}

	if attractor.RuttDeep(r.number) {
		n.depth.Begin(sight)
		of := fig
		if n.depth.Model(n.run) {
			of.Surface = nil
		}
		if step := attractor.InsideTrailStep(len(of.Points)); step > 1 && of.Kind == attractor.FigurePath && of.Lights == nil {
			of.Points = nil
			for i := 0; i < len(fig.Points); i += step {
				of.Points = append(of.Points, fig.Points[i])
			}
		}
		n.depth.Figure(of)
	}

	g, src := n.gradient(r)
	const aspect = float64(attractor.InsideWide) / attractor.InsideHigh
	o := attractor.DrawOptions{
		Width: attractor.InsideWide, Height: attractor.InsideHigh, Gradient: g, Fit: fitAround(fit.Mid, fit.Reach),
		View: rasterview.View{
			AngleX: angles[0], AngleY: angles[1], AngleZ: angles[2], LineWidth: n.thick,
			Lens: attractor.ViewTan, Scale: fit.Reach / (fit.Span(aspect) * min(aspect, 1)),
		},
	}
	o.Background.R, o.Background.G, o.Background.B, o.Background.A = insideBack[0], insideBack[1], insideBack[2], insideBack[3]
	c := &r.color
	model, w, left, right := c.model, c.w, c.l, c.r
	c.model, c.w, c.l, c.r = n.model, sound[0], sound[1], sound[2]
	fig = r.audioColored(fig, &o.Gradient, src, n.colorStage())
	c.model, c.w, c.l, c.r = model, w, left, right
	look := sceneLook{line: float64(n.thick)}
	fig, o = look.dotted(fig, o, figureEachFrame(n.model), false)
	keep, colors := r.insideKeep(since), o.Gradient
	revealed := n.stage == 0 && r.revealInside()
	masked := !revealed && keep > 0 && r.insideColored() && attractor.PortholeOpen(src) && colors.Camera != nil
	if masked || revealed {
		o.Gradient = rasterview.Gradient{Source: rasterview.SourceMask, BackNegative: colors.BackNegative}
	}
	paint := func(o attractor.DrawOptions) *image.RGBA {
		m := heard{}.draw(fig, o)
		if grat := n.run.Graticule(); len(grat.Edges) > 0 {
			insideLight(m.Pix, attractor.DrawFigure(grat, 0, len(grat.Edges), heard{}.graticuleLook(o)).Pix, 1)
		}
		return m
	}
	var m *image.RGBA
	if shows == attractor.VideoCubeCameras {
		o.View.Scale = fit.Reach / fit.Span(1)
		m = insideCameras(attractor.VideoSolidOf(r.number), o, turn, paint)
	} else {
		m = paint(o)
	}
	if !revealed && n.model == "xy" && n.shown != nil && len(n.shown.Pix) == len(m.Pix) {
		insideLight(m.Pix, n.shown.Pix, glowKeep(knob("xy-persist"), since))
	}
	if revealed {
		m = n.revealed(r, m, shows, since)
	} else {
		m = n.kept(m, &colors, masked, shows, attractor.VideoSolidOf(r.number), keep)
	}
	return &videoin.Frame{W: m.Rect.Dx(), H: m.Rect.Dy(), Pix: m.Pix}
}

// insideCameras is the model as the cameras of the Video Solids have it, side by side.
func insideCameras(s attractor.VideoSolid, o attractor.DrawOptions, turn attractor.Turn, paint func(attractor.DrawOptions) *image.RGBA) *image.RGBA {
	all := image.NewRGBA(image.Rect(0, 0, o.Width, o.Height))
	for face := range s.Faces() {
		at := s.Sheet().Tile(face, all.Rect.Dx(), all.Rect.Dy())
		angles := eulerOf(mat3(s.Sight(face).After(turn)))
		o.Width, o.Height = at.Dx(), at.Dy()
		o.View.AngleX, o.View.AngleY, o.View.AngleZ = angles[0], angles[1], angles[2]
		o.View.PixelAspect = float64(at.Dy()) / float64(at.Dx())
		draw.Draw(all, at, paint(o), image.Point{}, draw.Src)
	}
	return all
}

// insideLight has pix, whose back is black, be nowhere darker than keep of under.
func insideLight(pix, under []uint8, keep float64) {
	if keep <= 0 {
		return
	}
	for i, v := range pix {
		if i%4 != 3 {
			pix[i] = max(v, uint8(keep*float64(under[i])))
		}
	}
}

// knob is where the model's knobs stand, routes and all: those of its own, the rack's
// where it shares them, and else where it opens.
func (n *insideFeed) knob(r *Rack) func(id string) float64 {
	opens := attractor.InsideKnob(n.model)
	return func(id string) float64 {
		if attractor.InsideKnobsShared(n.model) && r.value(id) != "" {
			return r.number(id)
		}
		if own := attractor.InsideKnobPrefix + id; r.value(own) != "" {
			return r.number(own)
		}
		return opens(id)
	}
}

// figure runs the model on, its knobs at knob, to be seen at turn. sound is what it was
// drawn from.
func (n *insideFeed) figure(r *Rack, knob func(id string) float64, turn attractor.Turn, since float64) (fig attractor.Figure, fit attractor.GridModelFit, sound [3][]float32) {
	if attractor.GridPathed(n.model) {
		fig, fit = n.pathFigure(r, knob, since)
		return fig, fit, sound
	}
	if n.run == nil {
		n.run = attractor.NewInsideModel(n.model)
		r.color.tables[n.colorStage()] = attractor.NewAudioColor()
	}
	n.framed(r, turn)
	n.run.Set(knob)
	if sheet := n.run.Sheet(); sheet != nil {
		sheet.ColorsSet(n.sheetGradient(r))
	}
	fig = n.run.Next(&n.stages.frame, knob)
	sound[0], sound[1], sound[2] = n.run.Heard()
	return fig, n.run.Fit(), sound
}

// framed takes what a model of its own is given for the frame, seen at turn.
func (n *insideFeed) framed(r *Rack, turn attractor.Turn) {
	s := &n.stages
	s.frameNow(r)
	s.frame.Rows, s.frame.Cells, s.frame.Dots = turn, 1, false
	s.frame.Picture = attractor.InsideNoPicture
	_, s.frame.Source = n.gradient(r)
}

// pathFigure is a flow's trail or a map's points, with the model's own constants.
func (n *insideFeed) pathFigure(r *Rack, knob func(id string) float64, since float64) (attractor.Figure, attractor.GridModelFit) {
	p := &n.path
	if p.params == nil {
		p.key, p.params = n.model, r.params.Copy()
		p.trail.params, p.cloud.params = p.params, p.params
		opens := map[*float32]float32{}
		for _, k := range dynamics.Params(n.model) {
			if k.Value != nil {
				opens[k.Value] = k.Def
			}
		}
		p.params.ValuesSet(opens) // which the box is of, as it is of a cell's
		p.params.Use(func() { p.box = attractor.GridPathBoxOf(n.model) })
		p.cloud.within = p.box
		p.framing.Follow(n.model, p.box, nil)
	}
	stands := map[*float32]float32{}
	for _, k := range dynamics.Params(n.model) {
		switch _, steers := dynamics.SteerParam(k.ID); {
		case k.Value == nil || steers:
		case strings.HasSuffix(k.ID, dynamics.IntegratorSuffix):
			p.params.IntegratorSet(map[bool]dynamics.Integrator{true: dynamics.EulerIntegrator, false: dynamics.RK4Integrator}[knob(k.ID) > 0.5])
		default:
			stands[k.Value] = float32(knob(k.ID))
		}
	}
	p.params.ValuesSet(stands)
	fig := attractor.Figure{Kind: attractor.FigurePath}
	paused, run := r.value("pause-sw") == "1", int(r.number("trail-slider"))
	pts := [][3]float64(nil)
	if dynamics.IsMap(n.model) {
		fig.Kind = attractor.FigurePoints
		pts, _ = p.cloud.iterateFigure(n.model, "", paused, run)
	} else {
		if !paused || len(p.trail.pts) == 0 {
			p.trail.advanceIn(n.model, run, r.number("speed-slider"), attractor.FramesElapsed(since*1000), trailBudget/4)
		}
		pts = p.trail.pts
	}
	if len(p.box.Way) > 0 {
		pts = p.box.Way
	}
	fig.Points = make([][3]float64, len(pts))
	for i, at := range pts {
		fig.Points[i] = p.framing.Fit.Point(at)
	}
	return fig, attractor.GridPathModelFit(n.model, p.framing.Box)
}
