package attractor

import (
	"math"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/takens"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// A cell of the Grid can have a model of its own (GridCells.ModelSet). A flow
// or a map there runs a path of its own, as a cell with its own constants does
// (gridpaths.go). Any other model is a GridModel, which shares nothing with the
// rack's own but the sound: the page and a native rack draw what it makes.

// GridModelStands reports whether a cell can have model for its own. The rest
// there is one of in the rack: a game, a screen, a picture of the sound, or a
// model made of another's settings.
func GridModelStands(model string) bool {
	if GridPathed(model) {
		return true
	}
	switch model {
	case "takens", "polar", "stereo", "xy", "waterfall", "pitchspiral",
		"lissajou", "graphicartist", "scopeclock", "scopetext", "turtle", "sprottmorph", "magnetosphere":
		return true
	}
	m := ModelOf(model)
	return m.Lines != nil || m.Figure != nil || gridModelSound(model) || PictureClouded(model) || model == modelScanimate.Key
}

// gridModelSound reports whether model is one of SoundFigures.
func gridModelSound(model string) bool {
	for _, key := range SoundFigures {
		if key == model {
			return true
		}
	}
	return false
}

// GridModelHears reports whether a cell's own model is drawn from the sound.
func GridModelHears(model string) bool {
	switch model {
	case "takens", "polar", "stereo", "xy", "waterfall", "pitchspiral", modelScanimate.Key:
		return true
	}
	return gridModelSound(model)
}

// GridModelLabel is the short name a cell's label gives its model.
func GridModelLabel(model string) string { return modeLabel(model) }

// gridModelRefused is what a cell says in place of a model it cannot have.
const gridModelRefused = "stands only once: FOCUS on all shows it"

// GridModelFlat reports whether model is a drawing on a plane at its knobs'
// values, which a cell shows face-on however the others are turned: edge-on it
// is a line.
func GridModelFlat(model string, value func(id string) float64) bool {
	m := ModelOf(model)
	switch model {
	case "xy", modelScanimate.Key:
		return true
	case "sacred":
		return sacredDim(knobInt(value("sacred-dim"))) == 2
	case "globe", "torus", "nestedcube", "polyhedron":
		return knobFlat(value(model + "-dim"))
	}
	if insideSheeted(model) {
		return true
	}
	return isFlatScope(model) || OpeningFlat(model, value) || m.Window && m.Opens.Still && m.Opens.Pose == [3]float64{}
}

// GridModelFit is what a cell's own model is framed by. It is of the model as it
// was when the cell got it, and of how loud its first sound was (SoundFrame), and
// holds whatever the figure does.
type GridModelFit struct {
	Mid [3]float64
	// Reach is how far the figure goes from Mid.
	Reach float64
	// Flat is a drawing on a plane, Half its half width and half height.
	Flat bool
	Half [2]float64
	// Low and High are what a color source of place runs between.
	Low, High [3]float64
}

// gridModelNear is the room a figure's near side needs past its middle's.
const gridModelNear = 1.08

// Span is half the height a cell of this aspect shows at the figure's middle:
// turned any way, nothing of it is cut off.
func (f GridModelFit) Span(aspect float64) float64 {
	aspect = max(aspect, 1e-3)
	if f.Flat && f.Half != [2]float64{} {
		return max(f.Half[1], f.Half[0]/aspect, 1e-9) / GridFill
	}
	return max(f.Reach, 1e-9) * gridModelNear / min(aspect, 1) / GridFill
}

// fitPoints frames pts by their own bounds.
func (f *GridModelFit) fitPoints(pts [][3]float64) {
	if len(pts) == 0 {
		return
	}
	low, high := pts[0], pts[0]
	for _, p := range pts {
		for a := range 3 {
			low[a], high[a] = min(low[a], p[a]), max(high[a], p[a])
		}
	}
	far := 0.0
	for a := range 3 {
		f.Mid[a] = (low[a] + high[a]) / 2
	}
	for _, p := range pts {
		x, y, z := p[0]-f.Mid[0], p[1]-f.Mid[1], p[2]-f.Mid[2]
		far = max(far, x*x+y*y+z*z)
	}
	f.Reach, f.Half = math.Sqrt(far), [2]float64{(high[0] - low[0]) / 2, (high[1] - low[1]) / 2}
	f.Low, f.High = low, high
}

// GridPathModelFit frames a path that fills box, drawn at GridPathAlone: it is
// then a ball of 1, whatever its constants are. A map is seen face-on.
func GridPathModelFit(model string, box GridPathBox) GridModelFit {
	f := GridModelFit{Reach: 1, Flat: isFlatScope(model)}
	if box.Far <= 0 {
		return f
	}
	for a := range 3 {
		half := (box.High[a] - box.Low[a]) / 2 / box.Far
		f.Low[a], f.High[a] = -half, half
	}
	f.Half = [2]float64{f.High[0], f.High[1]}
	return f
}

// GridPathAlone puts a path of a cell's own model in a ball of 1 about the
// origin.
func GridPathAlone(box GridPathBox) GridPathFit {
	if box.Far <= 0 {
		return GridPathFit{}
	}
	return GridPathFit{From: box.Mid, Scale: 1 / box.Far}
}

// GridModelFrame is what the cells' own models are given for a frame. One is
// made for all of them, so that they hear the same samples.
type GridModelFrame struct {
	// Seconds since the last frame, none while the rack is paused, and Now.
	Seconds float64
	Now     time.Time
	// Rate is the sound's, Fresh what RACK L and R and MOD A and B have made
	// since the last frame, and Window the newest n samples of RACK.
	Rate   int
	Fresh  [4][]float32
	Window func(n int) (left, right []float32)
	// Mono is that the sound's source has one channel, on both sides of RACK.
	Mono bool
	// Held are the keys that sound, and Struck those gone down since.
	Held, Struck []int
	// Trail is TRAIL, and Steps and Scale what SPEED asks of a frame.
	Trail, Steps int
	Scale        float64
	// Cells is how many cells the grid has.
	Cells int
	// Sweep is where the generator's sweep is, or below 0 (Waterfall).
	Sweep  float64
	Feeds  GraphicArtistFeeds
	Text   string
	Follow bool // the Lissajous follows the keys
	Dots   bool
	Rest   bool // the beam is shown at rest, with no signal
	// Picture is what the camera has, or the test picture.
	Picture func() *videoin.Frame
	// Source is SRC of the Colors module for the cell.
	Source int
	// Rows are the picture's directions in the model's axes (FigureSeenFrom).
	Rows [3][3]float64
}

// budget is how many points an embedding of the sound is drawn with: the
// smaller the cells, the fewer show.
func (f *GridModelFrame) budget() int {
	const most, whole = 20000, 4 // whole is how many cells have as many as one view
	return min(max(f.Trail, 200), most*whole/max(f.Cells, whole))
}

// frames is the frame's length in sixtieths of a second.
func (f *GridModelFrame) frames() float64 { return min(f.Seconds*60, 60) }

// GridModel runs one model for one cell.
type GridModel struct {
	Model string
	// Sound is the figure of a model that hears, for those that draw it
	// themselves.
	Sound SoundFigure

	fit    GridModelFit
	framed bool         // fit holds, until Reframe
	window [3][]float32 // what the figure is drawn from: the signal, left, right
	frame  SoundFrame
	figure Figure
	madeOf string // the knobs figure was made at

	// knobs are where Set last had them, and turns how often one has been turned.
	knobs   []float32
	turns   int
	stood   int // the turns a figure held through a pause was made at
	roll    float64
	stereo  *StereoScope
	gainFit float64 // the stereo embedding's GAIN when it was framed
	// wholeFit is that its graticule, which is at full scale, was up then.
	wholeFit bool
	turning  takens.Turning
	spiral   *PitchSpiral
	fall     *Waterfall
	heard    [2][]float32 // the waterfall's window
	artist   *GraphicArtist
	text     *FourierText
	turtle   TurtleRun
	beam     LissajousBeam
	morph    *SprottMorph
	morphed  int // the trail the morph was entered at
	owed     float64
	lines    HeardLines // what a model with Lines hears with, or nil
	cloud    *PictureCloud
	scan     *Scanimate
	rung     int // the drawings lines has made with the sound in them
}

// NewGridModel is model for a cell, or nil for one that GridModelStands
// refuses or that runs a path.
func NewGridModel(model string) *GridModel {
	if !GridModelStands(model) || GridPathed(model) {
		return nil
	}
	g := &GridModel{Model: model, lines: NewHeardLines(model)}
	if gridModelSound(model) {
		g.Sound = NewSoundFigure(model)
	}
	if PictureClouded(model) {
		g.cloud = NewPictureCloud(model)
	}
	switch model {
	case "stereo":
		g.stereo = NewStereoScope()
	case "pitchspiral":
		g.spiral = NewPitchSpiral()
	case "waterfall":
		g.fall = NewWaterfall()
	case "graphicartist":
		g.artist = NewGraphicArtist()
	case "scopetext":
		g.text = NewFourierText()
	case modelScanimate.Key:
		g.scan = &Scanimate{}
	case "lissajou":
		g.beam = NewLissajousBeam()
	case "sprottmorph":
		at := 0.5
		g.morph = NewSprottMorph(func() float64 { at = math.Mod(at+0.6180339887, 1); return at })
	}
	return g
}

// Heard is the stretch of sound the figure is drawn from, for the color
// sources of sound: the signal embedded, and the pair.
func (g *GridModel) Heard() (signal, left, right []float32) {
	return g.window[0], g.window[1], g.window[2]
}

// Fit is what the figure is framed by.
func (g *GridModel) Fit() GridModelFit { return g.fit }

// Reframe has the figure framed anew.
func (g *GridModel) Reframe() {
	g.framed, g.frame, g.gainFit = false, SoundFrame{}, 0
	FigureRefit(g.Sound)
	if g.text != nil {
		g.madeOf = ""
	}
	g.fitPoints(g.figure.Points)
}

// fitPoints frames pts by their own bounds, unless the figure is framed.
func (g *GridModel) fitPoints(pts [][3]float64) {
	if !g.framed && len(pts) > 0 {
		g.fit.fitPoints(pts)
		g.framed = true
	}
}

// fitReachOnce is fitReach, unless the figure is framed.
func (g *GridModel) fitReachOnce(reach float64) {
	if !g.framed {
		g.fitReach(reach)
		g.framed = true
	}
}

// Changed counts the figures made, so that one that stands is sent once.
func (g *GridModel) Changed() string { return g.madeOf }

// Knob is where Set had knob id last, or where the model has it at first.
func (g *GridModel) Knob(id string) float64 {
	for i, k := range ModelOf(g.Model).Knobs {
		if k.ID == id && i < len(g.knobs) {
			return float64(g.knobs[i])
		}
	}
	return InsideKnob(g.Model)(id)
}

// Set turns the model's knobs to value's, once a frame.
func (g *GridModel) Set(value func(id string) float64) {
	g.fit.Flat = GridModelFlat(g.Model, value)
	knobs := ModelOf(g.Model).Knobs
	if len(g.knobs) != len(knobs) {
		g.knobs, g.turns = make([]float32, len(knobs)), 1
	}
	for i, k := range knobs {
		v := float32(value(k.ID))
		if v != g.knobs[i] {
			g.knobs[i] = v
			g.turns++
		}
		switch {
		case g.Sound != nil:
			g.Sound.Set(k.ID, v)
		case g.cloud != nil:
			g.cloud.Set(k.ID, v)
		case g.stereo != nil:
			g.stereo.Set(k.ID, v)
		case g.spiral != nil:
			g.spiral.Set(k.ID, v)
		case g.fall != nil:
			g.fall.Set(k.ID, v)
		case g.artist != nil:
			g.artist.Set(k.ID, v)
		case g.text != nil:
			g.text.Set(k.ID, v)
		case g.morph != nil:
			g.morph.Set(k.ID, v)
		}
	}
}

// Hear gives a sound's figure the frame's sound, keys and pace, and frames it.
func (g *GridModel) Hear(f *GridModelFrame) {
	if g.Sound == nil {
		return
	}
	KeysPressed(g.Sound, f.Held, f.Struck)
	if p, ok := g.Sound.(PacedFigure); ok {
		pace := float64(f.Steps) * f.Scale
		if f.Seconds == 0 {
			pace = 0
		}
		p.Pace(f.Trail, pace)
	}
	if f.Seconds > 0 {
		g.Sound.Hear(f.Fresh, f.Rate)
	}
	FigureSeenFrom(g.Sound, f.Rows, [3]float64{})
	if o, ok := g.Sound.(Outlined); ok {
		// Only what it takes up at its largest: Reach is a ball round that.
		g.fitPoints(o.Outline())
	}
	g.fitReachOnce(g.Sound.Reach())
}

// Next is the model's figure for the frame, at value's knobs.
func (g *GridModel) Next(f *GridModelFrame, value func(id string) float64) Figure {
	g.Set(value)
	g.Hear(f)
	switch {
	case g.Sound != nil:
		return g.Sound.FigureNext(f.Seconds)
	case g.spiral != nil:
		g.spiral.Push(g.spiral.Fold(f.Fresh[0], f.Fresh[1]), f.Rate)
		g.spiral.Advance(f.frames())
		g.fitReachOnce(g.spiral.Reach())
		return g.spiral.Figure()
	case g.fall != nil:
		return g.fallNext(f)
	case g.cloud != nil:
		g.fitPoints(PictureCloudOutline(g.Model))
		if f.Picture != nil {
			g.cloud.Take(f.Picture(), f.Seconds)
		}
		return g.cloud.Figure()
	case g.scan != nil:
		g.fitPoints(ScanimateOutline)
		g.scan.Step(f.Seconds, value)
		g.scan.Draw(ScanimateFrame{Words: f.Text, Picture: f.Picture, Sound: f.Window, Rate: f.Rate, Source: f.Source}, value)
		return g.scan.Figure(f.Source)
	case g.artist != nil:
		g.artist.FeedsSet(f.Feeds)
		g.artist.Drift(f.frames(), float32(f.Scale))
		g.fitReach(1.5)
		fig := gridModelPath(f, f.Trail)
		g.artist.Trace(len(fig.Points), func(i int, x, y, z float64) { fig.Points[i] = [3]float64{x, y, z} })
		return fig
	case g.morph != nil:
		return g.morphNext(f)
	}
	switch g.Model {
	case "takens", "polar", "stereo", "xy":
		return g.soundNext(f, value)
	case "lissajou":
		return g.beamNext(f, value)
	case "scopeclock":
		fig := gridModelPath(f, min(f.Trail, 4000))
		if !ClockTrace(f.Now, len(fig.Points), func(i int, x, y float64) { fig.Points[i] = [3]float64{x, y, 0} }) {
			fig.Points = nil
		}
		g.fitOnce("face", fig.Points)
		return fig
	case "scopetext":
		return g.textNext(f)
	case "turtle":
		return g.turtleNext(f, value)
	}
	return g.shapeNext(f, value)
}

// fitReach frames a figure round the origin.
func (g *GridModel) fitReach(reach float64) {
	g.fit = GridModelFit{Reach: reach, Flat: g.fit.Flat, Half: [2]float64{reach, reach}, Low: [3]float64{-reach, -reach, -reach}, High: [3]float64{reach, reach, reach}}
}

// fitOnce frames pts when of has changed, and holds that.
func (g *GridModel) fitOnce(of string, pts [][3]float64) {
	if g.madeOf == of || len(pts) == 0 {
		return
	}
	g.madeOf = of
	g.fit.fitPoints(pts)
}

// gridModelPath is a path of n points to be filled in.
func gridModelPath(f *GridModelFrame, n int) Figure {
	kind := FigurePath
	if f.Dots {
		kind = FigurePoints
	}
	return Figure{Kind: kind, Points: make([][3]float64, max(n, 2))}
}

// shapeNext is a wireframe, made when a knob of it turns.
func (g *GridModel) shapeNext(f *GridModelFrame, value func(id string) float64) Figure {
	if g.Model == "torus" {
		g.roll += value("torus-roll") * SpinPerUnit * f.Seconds
	}
	of := strconv.FormatFloat(g.roll, 'g', 6, 64)
	knobs := make([]float64, 0, 16)
	for _, k := range ModelOf(g.Model).Knobs {
		knobs = append(knobs, value(k.ID))
		of += "," + strconv.FormatFloat(value(k.ID), 'g', 6, 32)
	}
	listens := g.lines != nil && g.lines.Listens(knobs)
	if listens {
		g.lines.Keys(f.Held)
		if f.Seconds > 0 {
			g.lines.Hear(FoldChan(0, f.Fresh[0], f.Fresh[1]), f.Rate, f.Seconds)
			if g.lines.Moves(knobs) {
				g.rung++
			}
		}
		of += "|" + g.lines.Held(knobs) + "|" + strconv.Itoa(g.rung)
	}
	if of == g.madeOf {
		return g.figure
	}
	if listens {
		g.figure, g.madeOf = HeardFigure(g.lines, knobs, !g.framed), of
		g.fitPoints(g.figure.Points)
		return g.figure
	}
	fig, ok := ShapeFigure(g.Model, value, g.roll)
	if !ok {
		fig, _ = StaticFigure(g.Model, 0)
	}
	g.figure, g.madeOf = fig, of
	g.fitPoints(fig.Points)
	return fig
}

// soundNext is an embedding of the sound, or the XY.
func (g *GridModel) soundNext(f *GridModelFrame, value func(id string) float64) Figure {
	if g.Model == "stereo" {
		return g.stereoNext(f, value)
	}
	o := AudioOptions{SampleRate: f.Rate, WindowMS: float32(value(g.Model + "-win")), Budget: f.budget()}
	switch g.Model {
	case "takens":
		o.Dim, o.Axes = float32(value("takens-dim")), float32(value("takens-axes"))
		o.Angle = g.turning.Step(float32(value("takens-turn")), float64(f.Now.UnixNano())/1e6)
		o.Tau, o.Chan, o.Smooth = float32(value("takens-tau")), float32(value("takens-chan")), float32(value("takens-smooth"))
	case "polar":
		o.Tau, o.Chan, o.Smooth = float32(value("takens-tau")), float32(value("polar-chan")), float32(value("takens-smooth"))
		o.PolarMap, o.PolarDrive = float32(value("polar-map")), float32(value("polar-drive"))
	case "xy":
		o.Smooth, o.MidSide = float32(value("xy-smooth")), value("xy-basis") > 0.5
	}
	if f.Seconds == 0 && len(g.figure.Points) > 0 {
		return g.figure
	}
	size, lag := AudioWindow(g.Model, o), 0
	if g.Model == "xy" && f.Mono {
		lag = xyLagSamples(float32(value("xy-lag")), f.Rate)
	}
	left, right := f.Window(size + lag)
	if lag > 0 && len(left) == size+lag {
		left, right = left[lag:], left[:size]
	}
	signal := left
	if g.Model != "xy" {
		signal = FoldChan(o.Chan, left, right)
	}
	g.window = [3][]float32{signal, left, right}
	fig, _ := AudioFigure(g.Model, left, right, len(left), o)
	fig.Kind = FigurePath
	if f.Dots {
		fig.Kind = FigurePoints
	}
	peak := gridModelPeak(fig.Points)
	level := float64(g.frame.Take(float32(peak), float32(f.frames())))
	fig = fig.BeamRested(peak, f.Rest)
	gain := value(g.Model + "-gain")
	if gain <= 0 {
		gain = 1
	}
	for i, p := range fig.Points {
		fig.Points[i] = [3]float64{p[0] * gain, p[1] * gain, p[2] * gain}
	}
	switch g.Model {
	case "takens":
		g.fitReach(float64(TakensFitExtent(AudioGainFit)) * level)
	case "polar":
		g.fitReach(float64(PolarFitExtent(AudioGainFit)) * level)
	default:
		g.fitReach(level / XYScale)
		fig.Colors = make([][3]float32, len(fig.Points))
		for i := range fig.Colors {
			fig.Colors[i] = XYTraceColor
		}
	}
	g.figure = fig
	return fig
}

// gridModelPeak is the largest coordinate of pts.
func gridModelPeak(pts [][3]float64) float64 {
	peak := 0.0
	for _, p := range pts {
		peak = max(peak, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	return peak
}

func (g *GridModel) stereoNext(f *GridModelFrame, value func(id string) float64) Figure {
	if f.Seconds == 0 && len(g.figure.Points) > 0 {
		return g.figure
	}
	smooth, budget := takens.Smooth(float32(value("takens-smooth"))), f.budget()
	snap, verts := g.stereo.Window(f.Rate, budget, smooth)
	left, right := f.Window(snap)
	g.window = [3][]float32{left, left, right}
	if len(left) < snap {
		return Figure{Kind: FigurePath}
	}
	v := make([]float32, 4*verts)
	if g.stereo.Frame(left, right, f.Rate, budget, smooth, v) {
		g.figure = StereoFigure(v)
	}
	gain := max(value("stereo-gain"), 1e-3)
	peak := gridModelPeak(g.figure.Points) / gain
	level := float64(g.frame.Take(float32(PairPeak(peak, left, right)), float32(f.frames())))
	if g.gainFit == 0 {
		g.gainFit, g.wholeFit = gain, len(g.Graticule().Edges) > 0
	}
	if g.wholeFit {
		level = 1
	}
	g.fitReach(float64(TakensFitExtent(float32(g.gainFit))) * level)
	return g.figure.BeamRested(peak, f.Rest)
}

// Graticule is the lines GRID puts behind the figure, or none.
func (g *GridModel) Graticule() Figure {
	if g == nil || g.stereo == nil {
		return Figure{}
	}
	return g.stereo.Graticule()
}

func (g *GridModel) fallNext(f *GridModelFrame) Figure {
	w := g.fall
	g.fitReach(WaterfallSpan)
	if f.Seconds == 0 {
		return w.Figure()
	}
	keep := func(into *[]float32, fresh []float32, n int) bool {
		*into = append(*into, fresh...)
		if over := len(*into) - n; over > 0 {
			*into = append((*into)[:0], (*into)[over:]...)
		}
		return len(*into) == n
	}
	left, right := f.Fresh[0], f.Fresh[1]
	if w.Live() {
		if keep(&g.heard[0], w.Fold(left, right), w.LiveFFT()) {
			w.PushLive(g.heard[0], f.Rate, float64(f.Now.UnixNano())/1e6)
		}
		return w.Figure()
	}
	if w.Swapped() {
		left, right = right, left
	}
	want := f.Rate * WaterfallCaptureSec
	full := keep(&g.heard[0], left, want)
	if keep(&g.heard[1], right, want) && full && w.MeasureDue(f.Sweep, float64(f.Now.UnixNano())/1e6) {
		w.Measure(g.heard[0], g.heard[1], f.Rate)
	}
	return w.Figure()
}

func (g *GridModel) beamNext(f *GridModelFrame, value func(id string) float64) Figure {
	g.beam.SetRatios(float32(value("lissajou-a")), float32(value("lissajou-b")), float32(value("lissajou-c")))
	var held []int
	if f.Follow {
		held = f.Held
	}
	g.beam.Follow(f.Follow, held)
	if f.Seconds > 0 {
		g.beam.Advance(float32(f.Scale*f.frames()), f.Steps)
	}
	fig := gridModelPath(f, f.Trail)
	for i := range fig.Points {
		x, y, z := g.beam.At(i, len(fig.Points))
		fig.Points[i] = [3]float64{float64(x), float64(y), float64(z)}
	}
	g.fitReach(math.Sqrt(3)) // three sines, at their largest together
	return fig
}

func (g *GridModel) textNext(f *GridModelFrame) Figure {
	if f.Text != "" {
		g.text.SetText(f.Text)
	}
	g.text.Sweep(f.frames(), f.Steps, float32(f.Scale))
	fig := Figure{Kind: FigureLines}
	for _, s := range g.text.Strokes() {
		// Each stroke on its own, as the beam is blanked between them.
		for k := 0; k+1 < len(s); k += 2 {
			if k > 0 && len(fig.Points) < 65535 {
				fig.Edges = append(fig.Edges, uint16(len(fig.Points)-1), uint16(len(fig.Points))) //nolint:gosec // held under the index type's reach
			}
			fig.Points = append(fig.Points, [3]float64{s[k], s[k+1], 0})
		}
	}
	g.fitOnce("text "+f.Text, fig.Points)
	return fig
}

func (g *GridModel) turtleNext(f *GridModelFrame, value func(id string) float64) Figure {
	if f.Seconds == 0 && g.stood == g.turns && len(g.figure.Points) > 0 {
		return g.figure // its camera still eases after the walk
	}
	g.stood = g.turns
	var k [11]float32
	for i, id := range TurtleKnobs {
		k[i] = float32(value(id))
	}
	kind := FigurePath
	if f.Dots {
		kind = FigurePoints
	}
	if f.Seconds > 0 {
		g.turtle.Struck(f.Struck)
	}
	fig := Figure{Kind: kind}
	g.turtle.Step(k, f.Trail, f.frames(), f.Steps, float32(f.Scale), f.Seconds > 0, nil, func(x, y, z, tint float32) {
		fig.Points = append(fig.Points, [3]float64{float64(x), float64(y), float64(z)})
		fig.Ages = append(fig.Ages, tint)
	})
	g.fitReach(1.2 * math.Sqrt(3)) // the walk's camera holds it in a cube of 1.2
	g.fit.Half = [2]float64{1.5, 1.5}
	g.figure = fig
	return fig
}

func (g *GridModel) morphNext(f *GridModelFrame) Figure {
	steps := max(f.Trail, 2)
	if !g.morph.Active() || steps != g.morphed {
		g.fitReachOnce(g.morph.Enter(steps))
		g.morphed, g.owed = steps, 0
	}
	g.owed += f.frames()
	if n := int(g.owed); n > 0 {
		g.owed -= float64(n)
		g.morph.Advance(n*f.Steps, float32(f.Scale), steps)
	}
	fig := gridModelPath(f, steps)
	g.morph.Trail(steps, func(k int, x, y, z float64) { fig.Points[k] = [3]float64{x, y, z} })
	return fig
}

// GridModelKnobs are the knobs of a cell's own model that are that cell's: all
// but a flow's INTG, which is the rack's.
func GridModelKnobs(model string) []GridParam {
	if GridPathed(model) {
		return GridCellKnobs(model)
	}
	if !GridModelStands(model) {
		return nil
	}
	var out []GridParam
	for _, k := range ModelOf(model).Knobs {
		if k.Max > k.Min {
			out = append(out, GridParam{k.ID, k.Label, k.Min, k.Max})
		}
	}
	return out
}

// gridModelDefault is where knob id of model starts.
func gridModelDefault(model, id string) (float64, bool) {
	if GridPathed(model) {
		for _, p := range dynamics.Params(model) {
			if p.ID == id {
				return float64(p.Def), true
			}
		}
		return 0, false
	}
	for _, k := range ModelOf(model).Knobs {
		if k.ID == id {
			return float64(k.Def), true
		}
	}
	return 0, false
}
