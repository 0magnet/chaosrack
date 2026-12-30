package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The analyzers, drawn from the rack's signal as the page draws them from its
// tap: the measurement and the lines are the page's own (pkg/attractor), and
// the lines are laid flat over the scene, the page's clip space stretched to
// its edges as the page stretches it over its canvas.

// analyzers are the native rack's analyzers and when they last looked.
type analyzers struct {
	rta  *attractor.RTA
	xfer *attractor.Transfer
	rec  *attractor.Recurrence
	// recPic is the recurrence plot's matrix as a picture, kept up while the
	// matrix is not rebuilt.
	recPic *image.RGBA
	spect  spectroView
	wfall  waterfallView
	spiral spiralView
	// oscilloscope is the model of that name (oscilloscope.go).
	oscilloscope oscilloscopeView
	// figures are the models that remember what they heard (soundfigure.go).
	figures map[string]*soundFigureView
	lines   heardLinesView
	morph   morphView
	scope   scopeModels
	bif     bifView
	sect    sectView
	tau     attractor.TauMeter
	// takensFit is the share of full scale the Takens camera is fitted to, or
	// 0 until there has been a full window of sound (Rack.takensLevel).
	takensFit float32
	// frame is the share the sound models are framed for in an opening view.
	frame   attractor.SoundFrame
	frameAt float64 // when it last took a sound in, ms
	// deflected is the share of full scale that the XY scope draws at its edge,
	// 0 while it is not shown.
	deflected float64
	ro        readoutLine
	// colors is whether the SRC and MAP rings still follow the model
	// (followMode), or a knob in the Colors module has been turned.
	colors attractor.ColorFollow
	// colorsOf is the model they last followed (colorsModelFollow).
	colorsOf string
	// lastFlow is the flow the panel drew last, whose trajectory the
	// recurrence plot's traj source plots, as the page's lastFlowMode.
	lastFlow string
	// trendOff is the recurrence head's TREND switch down: the monitor
	// shows the model, not the RQA trend (trend.go).
	trendOff bool
	last     time.Time
}

func newAnalyzers(c *chance) analyzers {
	return analyzers{
		rta:      attractor.NewRTA(),
		xfer:     attractor.NewTransfer(),
		rec:      attractor.NewRecurrence(),
		spect:    spectroView{ctl: attractor.NewSpectroControls()},
		wfall:    waterfallView{w: attractor.NewWaterfall()},
		spiral:   spiralView{p: attractor.NewPitchSpiral()},
		figures:  newSoundFigures(),
		morph:    morphView{run: attractor.NewSprottMorph(c.Float64)},
		scope:    newScopeModels(),
		sect:     sectView{sect: attractor.NewPoincareSection()},
		lastFlow: "lorenz",
	}
}

// isAnalyzer reports whether the native rack draws model key as a flat
// analyzer.
func isAnalyzer(key string) bool {
	return attractor.ModelOf(key).Native == attractor.NativeAnalyzer
}

// isTerminalModel reports whether model key is a terminal's screen, drawn
// flat as an analyzer is.
func isTerminalModel(key string) bool {
	return attractor.ModelOf(key).Native == attractor.NativeTerminal
}

// listens reports whether model key is drawn from the rack's signal. The
// Shader model is not here: a shader behind the scene hears it by itself.
func listens(key string) bool {
	m := attractor.ModelOf(key)
	return m.Sound && m.Native != attractor.NativeStill
}

// figureEachFrame reports whether model key is a figure made anew each
// frame and framed to its full scale.
func figureEachFrame(key string) bool {
	return attractor.ModelOf(key).Native == attractor.NativeMoving
}

// plotPass is lines drawn at one width.
type plotPass struct {
	v     []attractor.PlotVertex
	width int
}

// analyzerPlot is analyzer key's lines now, measured from the newest of the
// rack's signal at the panel's knobs, for a frame w wide. Called with r.mu
// held.
func (r *Rack) analyzerPlot(key string, w int) []plotPass {
	a := &r.analyzers
	now := r.sound.now()
	// The page's ballistics are per frame at 60 a second; the panel's frames
	// come slower, so each look advances by the frames it stood in for.
	frames := 1.0
	if !a.last.IsZero() {
		frames = math.Min(now.Sub(a.last).Seconds()*60, 60)
	}
	a.last = now
	nowMs := float64(now.UnixNano()) / 1e6
	switch key {
	case "rta":
		m := a.rta
		for _, id := range attractor.RTAKnobs {
			m.Set(id, float32(r.number(id)))
		}
		if l, rt := r.sound.window(attractor.RTAFFT); len(l) == attractor.RTAFFT {
			m.Analyze(m.Fold(l, rt), sampleRate, nowMs)
		}
		m.Advance(frames)
		bars, marks := m.Lines(r.analyzerColors())
		// The page widens its bars to about 2.5 of its thousand-odd pixels
		// and draws its marks one pixel high.
		return []plotPass{
			{v: clone(bars), width: max(1, int(math.Round(float64(w)/400)))},
			{v: clone(marks), width: 1},
		}
	case "xfer":
		m := a.xfer
		for _, id := range attractor.TransferKnobs {
			m.Set(id, float32(r.number(id)))
		}
		if l, rt := r.sound.window(attractor.XferFFT); !m.RoomShown() && len(l) == attractor.XferFFT && m.Due(nowMs) {
			m.Analyze(l, rt, sampleRate)
		}
		// The page draws its curves about three of its pixels thick.
		return []plotPass{{v: clone(m.Lines(r.analyzerColors())), width: max(1, int(math.Round(float64(w)/400)))}}
	}
	return nil
}

// analyzerColors is how the Colors module colors an analyzer: its colormap,
// when it names one, and the scope's green otherwise. Called with r.mu held.
func (r *Rack) analyzerColors() attractor.AnalyzerColors {
	m, ok := colormap.Index(int(r.number("gradient-colors")))
	return attractor.AnalyzerColors{Map: m, Mapped: ok, Flat: attractor.ScopeGreen}
}

func clone(v []attractor.PlotVertex) []attractor.PlotVertex {
	return append([]attractor.PlotVertex(nil), v...)
}

// drawPlot draws passes over a w by h frame of the scene's background.
func drawPlot(passes []plotPass, w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), &image.Uniform{sceneBack}, image.Point{}, draw.Src)
	for _, p := range passes {
		for i := 0; i+1 < len(p.v); i += 2 {
			plotLine(m, p.v[i], p.v[i+1], p.width)
		}
	}
	return m
}

// plotLine draws a line between two clip-space ends, its color running from
// one end's to the other's, width pixels across.
func plotLine(m *image.RGBA, a, b attractor.PlotVertex, width int) {
	w, h := float64(m.Rect.Dx()), float64(m.Rect.Dy())
	// Clip space's -1..1 spans the frame; a pixel's center is at +0.5.
	ax, ay := (float64(a.X)+1)/2*w-0.5, (1-float64(a.Y))/2*h-0.5
	bx, by := (float64(b.X)+1)/2*w-0.5, (1-float64(b.Y))/2*h-0.5
	steps := int(math.Ceil(math.Max(math.Abs(bx-ax), math.Abs(by-ay))))
	lo := -(width - 1) / 2
	for s := 0; s <= steps; s++ {
		t := 0.0
		if steps > 0 {
			t = float64(s) / float64(steps)
		}
		x, y := int(math.Round(ax+(bx-ax)*t)), int(math.Round(ay+(by-ay)*t))
		var c [3]uint8
		for k := range c {
			c[k] = uint8(math.Round(255 * math.Max(0, math.Min(1, float64(a.C[k]+(b.C[k]-a.C[k])*float32(t))))))
		}
		for dy := lo; dy < lo+width; dy++ {
			for dx := lo; dx < lo+width; dx++ {
				if !(image.Point{x + dx, y + dy}).In(m.Rect) {
					continue
				}
				o := m.PixOffset(x+dx, y+dy)
				m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = c[0], c[1], c[2], 255
			}
		}
	}
}

// heard is what the rack's signal draws this frame: an audio model's figure,
// the lines and frame it is read against and the XY's glow, or an analyzer's
// lines.
type heard struct {
	fig, grat attractor.Figure
	fit       [][3]float64
	reached   [][3]float64 // what an opening view is fitted to, when it is known
	faced     bool         // it is drawn on the ruled face of a tube (scopeface.go)
	face      float64      // how high half of that is, in what the view is fitted to
	glow      float64
	spot      int // how many pixels wide the Oscilloscope's beam is, 0 for another model
	plot      []plotPass
	// overlay is LINE S's crossings, drawn in gold over a running flow.
	overlay attractor.Figure
	quad    *rasterview.Quad
	// quads are several pictures in space, the desk's windows: drawn
	// farthest first.
	quads []*rasterview.Quad
	// fill lays the quad flat over the whole frame instead, as the page's Fill
	// switch lays the spectrogram's plane over its canvas.
	fill bool
	// wide has the quad as wide as the scene is for its height.
	wide bool
	// snug has it fill the scene.
	snug bool
	// boxed has it framed as the Video model's plane, holes says that parts of
	// it may be transparent, and behind is what is seen there.
	boxed, holes bool
	behind       *image.RGBA
}

// hear measures what model key draws from the rack's signal, in a frame w
// wide. Called with r.mu held.
func (r *Rack) hear(key string, w int) (h heard) {
	runs := r.value("pause-sw") != "1"
	if r.panelModel() == key {
		defer r.showReadouts(key, float64(r.sound.now().UnixNano())/1e6)
	}
	r.color.model = key
	r.color.w, r.color.l, r.color.r = nil, nil, nil // until a model draws a window of the signal
	if key != "termanim" && r.value("bg-visual") != "termanim" {
		r.anim.close() // a demo runs only while it is on show, or behind
	}
	if r.flowKnown(key) {
		r.analyzers.lastFlow = key
		h.overlay = r.sectionOverlay(key, runs)
	}
	switch {
	case attractor.IsAudioModel(key):
		h.fig, h.grat, h.fit = r.audioFigure(key)
		if key == "xy" {
			h.glow = r.number("xy-persist")
		}
	case isScopeModel(key):
		h.fig, h.fit, h.reached = r.scopeFigure(key, runs)
	case key == "lattice":
		h.fig, h.fit = r.latticeFigure(nil)
	case key == "poincare":
		h.fig, h.fit, h.reached = r.sectionFigure(runs)
	case key == "bifurcation":
		h.fig, h.fit = r.bifFigure(runs)
		h.overlay, r.analyzers.bif.cur = r.bifCursor()
	case attractor.PictureClouded(key):
		h.fig, h.fit = r.pictureCloudHeard(key, runs)
	case key == attractor.ScanimateModel:
		h.fig, h.fit = r.scanimateHeard(runs)
	case key == "ruttetra":
		h.fig, h.fit = r.ruttFigure()
	case key == "sprottmorph":
		h.fig, h.fit = r.morphFigure(runs)
	case key == "waterfall":
		h.fig, h.fit = r.waterfallFigure(float64(r.sound.now().UnixNano()) / 1e6)
	case key == "pitchspiral":
		h.fig, h.fit = r.spiralFigure()
	case r.analyzers.figures[key] != nil:
		h.fig, h.fit = r.soundFigure(key)
	case key == "spectrogram":
		now := float64(r.sound.now().UnixNano()) / 1e6
		h.quad = r.spectrogram(now, r.mapNow())
		h.fill = r.value("spect-fill") == "1"
		if r.opening.on() && !h.fill && r.gridNow(w, w).n <= 1 {
			h.quad = r.analyzers.spect.opened(w)
			h.wide = true
		}
	case key == attractor.SlowScanModel:
		r.slowScanHear(&h)
	case isPicture(key):
		r.videoPlaneHear(&h)
	case key == "termanim":
		h.quad = r.animFigure()
	case key == "desk":
		r.desk.sync()
		h.quads = r.desk.quads(r.deskStyle())
	case (key == "hostterm" || key == "terminal"):
		h.quad = r.shellOf(key).figure()
	case key == "recurrence":
		h.quad = r.recurrencePlot(float64(r.sound.now().UnixNano()) / 1e6)
		h.snug = r.opening.on()
	case isAnalyzer(key):
		h.plot = r.analyzerPlot(key, w)
	}
	return h
}

// texHalf is the half height of the page's textured planes: the
// recurrence plot's square is this either side of the middle.
const texHalf = 1.5

// recurrencePlot is the recurrence plot now, at the panel's knobs: of the
// rack's signal, or of the last flow's trajectory. Called with r.mu held.
func (r *Rack) recurrencePlot(nowMs float64) *rasterview.Quad {
	a := &r.analyzers
	m := a.rec
	for _, id := range attractor.RecurrenceKnobs {
		m.Set(id, float32(r.number(id)))
	}
	m.Leveled = r.opening.soundLevels("recurrence")
	var fresh bool
	if m.Trajectory() {
		var vals []float32
		for _, p := range dynamics.Params(a.lastFlow) {
			if p.Value != nil {
				vals = append(vals, r.params.Value(p.Value))
			}
		}
		m.Pause = r.params.Yield
		r.params.Use(func() { fresh = m.FromTrajectory(a.lastFlow, vals, nowMs) })
	} else {
		tau := float32(r.number("takens-tau"))
		l, rt := r.sound.window(m.AudioNeed(sampleRate, tau))
		x := make([]float32, len(l))
		for i := range x {
			x[i] = (l[i] + rt[i]) * 0.5 // the page's tap: the mix
		}
		fresh = m.FromAudio(x, len(x), sampleRate, tau)
	}
	n := attractor.RecurrenceSide
	if a.recPic == nil {
		a.recPic = image.NewRGBA(image.Rect(0, 0, n, n))
		fresh = true
	}
	if fresh {
		a.ro.recDirty = true
	}
	if fresh {
		// Row j of the matrix is the j-th oldest moment, and the page puts
		// the first row at the bottom: time runs up and to the right.
		mat := m.Matrix()
		for j := range n {
			for i := range n {
				v := mat[j*n+i]
				a.recPic.SetRGBA(i, n-1-j, coverColor(color.RGBA{v, v, v, 255}))
			}
		}
	}
	return &rasterview.Quad{
		Pic: a.recPic,
		BL:  [3]float64{-texHalf, -texHalf, 0},
		BR:  [3]float64{texHalf, -texHalf, 0},
		TL:  [3]float64{-texHalf, texHalf, 0},
	}
}

// drawQuads draws qs over a frame of the scene's background, in view v:
// posed and turned with the scene, framed by their own corners, farthest
// first, as the page's textured models are.
func drawQuads(qs []*rasterview.Quad, v rasterview.View, w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), &image.Uniform{sceneBack}, image.Point{}, draw.Src)
	quadsOver(m, qs, v)
	return m
}

func quadsOver(m *image.RGBA, qs []*rasterview.Quad, v rasterview.View) {
	order, reach := quadsOrder(qs, v)
	for _, i := range order {
		v.RenderQuad(m, *qs[i], reach)
	}
}

// quadsOrder is qs's order to draw in, in view v, farthest first, and how
// far from the origin they reach, which frames them.
func quadsOrder(qs []*rasterview.Quad, v rasterview.View) ([]int, float64) {
	reach := 0.0
	depth := make([]float64, len(qs))
	for i, q := range qs {
		far := add(q.BR, q.TL, q.BL)
		for _, c := range [][3]float64{q.BL, q.BR, q.TL, far} {
			reach = math.Max(reach, math.Sqrt(c[0]*c[0]+c[1]*c[1]+c[2]*c[2]))
		}
		mid := [3]float64{(q.BR[0] + q.TL[0]) / 2, (q.BR[1] + q.TL[1]) / 2, (q.BR[2] + q.TL[2]) / 2}
		depth[i] = v.Depth(mid)
	}
	order := make([]int, len(qs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return depth[order[a]] < depth[order[b]] })
	return order, reach
}

// picture is an analyzer's picture in cell at of the frame: posed in view v, or
// its lines laid flat.
func (h heard) picture(v rasterview.View, at image.Rectangle) *image.RGBA {
	w, ht := at.Dx(), at.Dy()
	if h.quad != nil && h.boxed {
		q, v := h.planePosed(v, at)
		m := h.ground(at)
		quadsOver(m, []*rasterview.Quad{q}, v)
		return m
	}
	if h.quad != nil && h.fill {
		return drawFlat(h.quad, w, ht)
	}
	if h.quad != nil {
		return drawQuads([]*rasterview.Quad{h.quad}, v, w, ht)
	}
	if len(h.quads) > 0 {
		return drawQuads(h.quads, v, w, ht)
	}
	return drawPlot(h.plot, w, ht)
}

// add is a + b - c: the fourth corner of the parallelogram on c, a and b.
func add(a, b, c [3]float64) [3]float64 {
	return [3]float64{a[0] + b[0] - c[0], a[1] + b[1] - c[1], a[2] + b[2] - c[2]}
}

// drawFlat lays q's picture over the whole w by h frame, face-on.
func drawFlat(q *rasterview.Quad, w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	pw, ph := q.Pic.Rect.Dx(), q.Pic.Rect.Dy()
	from := make([]int, w) // where in a row of the picture each column is
	for x := range from {
		u := (float64(x)+0.5)/float64(w) + q.Shift
		u -= math.Floor(u)
		from[x] = 4 * min(int(u*float64(pw)), pw-1)
	}
	last := -1
	for y := range h {
		sy, to := y*ph/h, m.Pix[y*m.Stride:(y+1)*m.Stride]
		if sy == last {
			copy(to, m.Pix[(y-1)*m.Stride:])
			continue
		}
		last = sy
		row := q.Pic.Pix[sy*q.Pic.Stride:]
		for x, at := range from {
			copy(to[4*x:4*x+4], row[at:at+4])
		}
	}
	return m
}

// spectroTexW is the spectrogram's history, in columns: the page's texture
// width, audioprism's own 2048.
const spectroTexW = 2048

// spectroView is the native spectrogram: its knobs, its column pipeline, and
// the scrolling picture the columns are written into, as the page writes
// them into its texture.
type spectroView struct {
	ctl  *attractor.SpectroControls
	feed attractor.SpectroFeed
	pic  *image.RGBA // spectroTexW columns, one row per bin
	col  int         // where the next column goes; the oldest is here too
	read int         // the bus sample the feed has read up to
	// columns is how many have been written.
	columns uint64

	// part is the part of it an opening view shows.
	part *image.RGBA
}

// spectrogram is the spectrogram now: the rack's signal since the last look
// turned into columns at the panel's knobs, on the page's 5 by 3 plane,
// scrolled so the newest column is at its right edge. Called with r.mu held.
func (r *Rack) spectrogram(nowMs float64, paint colormap.Map) *rasterview.Quad {
	sp := &r.analyzers.spect
	for _, id := range attractor.SpectroKnobs {
		sp.ctl.Set(id, float32(r.number(id)))
	}
	resized := sp.ctl.Apply()
	rows := sp.ctl.Rows()
	if resized || sp.pic == nil || sp.pic.Rect.Dy() != rows {
		// The history goes with a new transform size: its columns are
		// spectra at the old resolution, as the page rebuilds its texture.
		sp.pic = image.NewRGBA(image.Rect(0, 0, spectroTexW, rows))
		for i := 3; i < len(sp.pic.Pix); i += 4 {
			sp.pic.Pix[i] = 255
		}
		sp.col = 0
		sp.feed.Reset(attractor.SpectroSize())
	}
	l, rt, next := r.sound.since(sp.read)
	sp.read = next
	x := sp.ctl.Fold(l, rt)
	if over := len(x) - sp.feed.Room(); over > 0 {
		x = x[over:] // the newest, as the page's bounded drain keeps
	}
	sp.feed.Add(x, sampleRate)
	sp.feed.Step(sp.ctl, attractor.SpectroPixel(paint))
	sp.feed.Flush(nowMs, func(col []byte) {
		// The column's first row is 0 Hz, at the bottom.
		for y := 0; y < rows && 4*y+3 < len(col); y++ {
			o := sp.pic.PixOffset(sp.col, rows-1-y)
			copy(sp.pic.Pix[o:o+3], col[4*y:4*y+3])
		}
		sp.col = (sp.col + 1) % spectroTexW
		sp.columns++
	})
	return &rasterview.Quad{
		Pic:   sp.pic,
		BL:    [3]float64{-texHalfW, -texHalf, 0},
		BR:    [3]float64{texHalfW, -texHalf, 0},
		TL:    [3]float64{-texHalfW, texHalf, 0},
		Shift: float64(sp.col) / spectroTexW,
		// 2048 columns are drawn in far fewer pixels, and they scroll: the
		// nearest of them would flicker as each crossed the pixel grid.
		Average: true,
	}
}

// texHalfW is the half width of the page's spectrogram plane.
const texHalfW = 2.5

// mapNow is the MAP ring as the panel has it set, with the Palette's swatches.
// Called with r.mu held.
func (r *Rack) mapNow() colormap.Map {
	base, mid, top, _ := r.swatches()
	return colormap.Map{
		Colors: int(r.number("gradient-colors")),
		Base:   base, Mid: mid, Top: top,
		Freq: float32(r.number("rainbow-freq")),
	}
}

// followMode puts the model's colors on the SRC and MAP rings, as the page
// does: on every change of model, until a knob in the Colors module is turned
// (attractor.ColorFollow). Called with r.mu held.
func (r *Rack) followMode(model string) {
	r.analyzers.colorsOf = model
	defer r.cellsLight()
	c, ok := r.analyzers.colors.For(model, r.opening.on())
	if !ok {
		return
	}
	defer r.focusAway()()               // the model's colors are every cell's
	_ = r.set("gradient-source", c.Src) //nolint:errcheck // a ring the catalog lacks has nothing to show
	_ = r.set("gradient-colors", c.Map) //nolint:errcheck // as above
}

// waterfallView is the native waterfall: its surface, and the signal it is
// built from, as the page keeps them from its tap.
type waterfallView struct {
	w    *attractor.Waterfall
	read int       // the bus sample read up to
	live []float32 // the live surface's window: the newest LiveFFT of its channel
	// ref and meas are the decay surface's capture, the newest
	// WaterfallCaptureSec of the reference and the measurement.
	ref, meas []float32
}

// waterfallFigure is the waterfall's surface now, at the panel's knobs, and
// the sphere it is framed to: the page fits the camera to the surface's
// half-span. Called with r.mu held.
func (r *Rack) waterfallFigure(nowMs float64) (attractor.Figure, [][3]float64) {
	wv := &r.analyzers.wfall
	w := wv.w
	for _, id := range attractor.WaterfallKnobs {
		w.Set(id, float32(r.number(id)))
	}
	if w.Switched(func(id string, p *float32, v float32) {
		// Turned on the panel too, so its knob shows what the surface uses.
		*p = v
		_ = r.set(id, strconv.FormatFloat(float64(v), 'f', -1, 32)) //nolint:errcheck // the knob's own default
	}) {
		wv.live, wv.ref, wv.meas = wv.live[:0], wv.ref[:0], wv.meas[:0]
	}
	l, rt, next := r.sound.since(wv.read)
	wv.read = next
	if w.RoomShown() {
		w.RoomFollow()
	} else if w.Live() {
		n := w.LiveFFT()
		if len(wv.live) > n {
			// FFT turned: the surface is spectra of a window that is gone.
			wv.live = wv.live[:0]
			w.DropSurface()
		}
		wv.live = newest(append(wv.live, w.Fold(l, rt)...), n)
		if len(wv.live) == n {
			w.PushLive(wv.live, sampleRate, nowMs)
		}
	} else {
		if w.Swapped() {
			l, rt = rt, l
		}
		want := sampleRate * attractor.WaterfallCaptureSec
		wv.ref = newest(append(wv.ref, l...), want)
		wv.meas = newest(append(wv.meas, rt...), want)
		// Measured when the rack's own sweep comes round, or on the page's
		// free-running clock with none, as the page does with an external one.
		if len(wv.ref) == want && w.MeasureDue(r.sound.sweepPos(), nowMs) {
			w.Measure(wv.ref, wv.meas, sampleRate)
		}
	}
	s := attractor.WaterfallSpan
	return w.Figure(), [][3]float64{{-s, 0, 0}, {s, 0, 0}}
}

// spiralView is the native Pitch Spiral, and the signal it has heard.
type spiralView struct {
	p     *attractor.PitchSpiral
	read  int // the bus sample read up to
	clock followClock
}

// spiralFigure is the Pitch Spiral now, at the panel's knobs, and the sphere
// it is framed to. Called with r.mu held.
func (r *Rack) spiralFigure() (attractor.Figure, [][3]float64) {
	sv := &r.analyzers.spiral
	for _, id := range attractor.PitchSpiralKnobs {
		sv.p.Set(id, float32(r.number(id)))
	}
	l, rt, next := r.sound.since(sv.read)
	sv.read = next
	sv.p.Push(sv.p.Fold(l, rt), sampleRate)
	sv.p.Advance(float64(sv.clock.frames(r.sound.now())))
	reach := sv.p.Reach()
	return sv.p.Figure(), [][3]float64{{-reach, 0, 0}, {reach, 0, 0}}
}

// newest is the last n of x, moved to the front of its own array so it does
// not grow without end.
func newest(x []float32, n int) []float32 {
	if over := len(x) - n; over > 0 {
		x = append(x[:0], x[over:]...)
	}
	return x
}

// morphView is the native Sprott Morph: its run, its reach when entered, and
// when it last stepped.
type morphView struct {
	run   *attractor.SprottMorph
	steps int // the trail's length it was entered at
	reach float64
	last  time.Time
	frac  float64
}

// morphFigure steps the Sprott Morph on to now, while running, and is its
// trail and the sphere it was framed to when entered, as the page fits its
// camera to the warmed trail. Called with r.mu held.
func (r *Rack) morphFigure(running bool) (attractor.Figure, [][3]float64) {
	mv := &r.analyzers.morph
	for _, id := range attractor.SprottMorphKnobs {
		mv.run.Set(id, float32(r.number(id)))
	}
	steps := max(int(r.number("trail-slider")), 2)
	now := r.sound.now()
	if !mv.run.Active() || steps != mv.steps {
		mv.reach, mv.steps = mv.run.Enter(steps), steps
		mv.last, mv.frac = now, 0
	}
	if running {
		// The page steps its sub-steps a frame at 60 a second; the panel's
		// frames come slower, so each look steps the frames it stood in for.
		sub, scale := speedSteps(r.number("speed-slider"))
		frames := min(now.Sub(mv.last).Seconds()*60, 60) + mv.frac
		n := int(frames)
		mv.frac = frames - float64(n)
		if n > 0 {
			mv.run.Advance(n*sub, float32(scale), steps)
		}
	}
	mv.last = now
	f := attractor.Figure{Kind: attractor.FigurePath, Points: make([][3]float64, steps)}
	mv.run.Trail(steps, func(k int, x, y, z float64) { f.Points[k] = [3]float64{x, y, z} })
	return f, [][3]float64{{-mv.reach, 0, 0}, {mv.reach, 0, 0}}
}

// pictureRecord is picture recorded for the GPU in cell at of the frame:
// its pictures as quads, or its lines, a cell for each width they are
// drawn at.
func (h heard) pictureRecord(v rasterview.View, at image.Rectangle) []sceneframe.Cell {
	w, ht := float32(at.Dx()), float32(at.Dy())
	if h.quad != nil && h.boxed {
		h.quad, v = h.planePosed(v, at)
		h.fill = false
	}
	switch {
	case h.quad != nil && h.fill:
		if h.quad.Pic == nil {
			return nil
		}
		return []sceneframe.Cell{{At: at, Quads: []sceneframe.Quad{{
			Pic: h.quad.Pic, BL: [2]float32{0, ht}, BR: [2]float32{w, ht}, TL: [2]float32{0, 0}, Shift: float32(h.quad.Shift),
		}}}}
	case h.quad != nil || len(h.quads) > 0:
		qs := h.quads
		if h.quad != nil {
			qs = []*rasterview.Quad{h.quad}
		}
		order, reach := quadsOrder(qs, v)
		c := sceneframe.Cell{At: at}
		for _, i := range order {
			q := qs[i]
			if q.Pic == nil {
				continue
			}
			bl, br, tl := v.QuadCorners(*q, at.Dx(), at.Dy(), reach)
			c.Quads = append(c.Quads, sceneframe.Quad{
				Pic: q.Pic, Shift: float32(q.Shift), Average: q.Average, Smooth: q.Smooth,
				Triangles: v.QuadTriangles(*q, at.Dx(), at.Dy(), reach),
				BL:        [2]float32{float32(bl[0]), float32(bl[1])},
				BR:        [2]float32{float32(br[0]), float32(br[1])},
				TL:        [2]float32{float32(tl[0]), float32(tl[1])},
			})
		}
		return []sceneframe.Cell{c}
	}
	cells := make([]sceneframe.Cell, 0, len(h.plot))
	for _, p := range h.plot {
		c := sceneframe.Cell{At: at}
		c.Lines.Size, c.Lines.Width = at.Size(), p.width
		seg := make([]float32, 0, len(p.v)*rasterview.LinesVertex)
		for _, pv := range p.v[:len(p.v)&^1] {
			// Clip space's -1..1 spans the cell, y up, as plotLine places it.
			seg = append(seg, (pv.X+1)/2*w, (1-pv.Y)/2*ht,
				min(max(pv.C[0], 0), 1), min(max(pv.C[1], 0), 1), min(max(pv.C[2], 0), 1))
		}
		c.Lines.Segments = seg
		cells = append(cells, c)
	}
	return cells
}
