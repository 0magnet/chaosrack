//go:build js && wasm && !canvasonly

package attractor

import (
	"image/color"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videoscope"
)

// The Video scopes on the page: the script of pkg/videoscope on a WebGL context of its
// own, or without one its Go, and the module's three screens painted from there.

// videoScopeRack is the module, and what its screens show.
type videoScopeRack struct {
	numbers map[string]float64
	choices map[string]string
	tests   [2]float32 // LEVEL and RATE, for the Mod matrix

	traces, run js.Value // both scopes' picture, and the script's function on it
	floats      js.Value // a Step on its way there
	inGo        bool     // the script does not run here
	scopes      videoscope.Scopes
	painted     [2][]byte
	pixels      [2]js.Value
	pen         js.Value // of traces, in Go

	screens [3]videoScopeScreen
	sized   float64 // the frame the screens were last measured in
	readAt  float64 // when the picture last was read
	shown   videoScopeShown
	made    int // counts the pictures read
}

// videoScopeScreen is one of the three, and its graticule by itself.
type videoScopeScreen struct {
	id         string
	face, pen  js.Value
	wide, high int
	graticule  js.Value
	parade, hd bool // what the graticule is for
}

// videoScopeShown is all that the screens are painted by, to paint them once.
type videoScopeShown struct {
	lit      bool // there is a picture
	picture  webcamShown
	settings VideoScopeSettings
	sizes    [3][2]int
	mark     int // 1 and the column of the picture screen that is played, 0 for none
}

func (s *videoScopeShown) same(as *videoScopeShown) bool {
	return s.lit == as.lit && (!s.lit || s.picture.same(&as.picture)) && s.settings == as.settings && s.sizes == as.sizes && s.mark == as.mark
}

var videoScopes = videoScopeRack{
	numbers: map[string]float64{}, choices: map[string]string{}, tests: [2]float32{100, 0},
	screens: [3]videoScopeScreen{{id: VideoWaveformScreen}, {id: VideoVectorScreen}, {id: VideoPictureScreen}},
}

var videoScopeScript = videoJS("canvas", videoscope.Script)

// page is what the module does.
func (v *videoScopeRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){}, frame: v.frame}
	for d := range moduleVideoScope.Controls {
		if d.IsSelect {
			out.picked[d.ID] = func(to string) { v.choices[d.ID] = to }
			continue
		}
		v.numbers[d.ID] = d.Def
		out.turned[d.ID] = func(to float64) {
			v.numbers[d.ID] = to
			if k := v.routed(d.ID); k != nil {
				*k = float32(to)
			}
		}
	}
	return out
}

// routed is the number of LEVEL or RATE that a route turns, or nil.
func (v *videoScopeRack) routed(id string) *float32 {
	switch id {
	case VideoTestLevel:
		return &v.tests[0]
	case VideoTestRate:
		return &v.tests[1]
	}
	return nil
}

// test is LEVEL, 0 to 1, and RATE as the Mod matrix has them.
func (v *videoScopeRack) test() (level, rate float64) {
	level, rate = float64(v.tests[0]), float64(v.tests[1])
	for id, to := range videoTestRouting.routed {
		if id == VideoTestLevel {
			level = float64(to)
		} else {
			rate = float64(to)
		}
	}
	return level / 100, rate
}

// frame paints the screens when they are looked at and the picture or a knob is
// another.
func (v *videoScopeRack) frame() {
	if !onScreen.moduleOnScreen(moduleVideoScope.ID) || !v.start() {
		return
	}
	now := videoScopeShown{lit: cam.ready(), sizes: v.shown.sizes}
	if v.sized == 0 || frameNowMs-v.sized > 250 {
		v.sized = frameNowMs
		for i, s := range v.screens {
			now.sizes[i] = [2]int{s.face.Get("clientWidth").Int(), s.face.Get("clientHeight").Int()}
		}
	}
	if now.sizes[0][0] < 8 || now.sizes[0][1] < 8 {
		return
	}
	now.settings = VideoScopeSettingsFrom(func(id string) float64 { return v.numbers[id] }, func(id string) string { return v.choices[id] })
	w, h := 0, 0
	if now.lit {
		now.picture = cam.shown()
		w, h = cam.size()
		now.settings = now.settings.Of(h)
	}
	if at, on := drawnSounds.place(); on {
		now.mark = 1 + int(at*float64(now.sizes[2][0]))
	}
	stands := !now.lit || now.picture.stands(&v.shown.picture, v.readAt)
	if marked := now; stands && now.mark != v.shown.mark {
		// The place played has moved over a picture that stands: that screen alone.
		if marked.mark = v.shown.mark; marked.same(&v.shown) {
			v.shown.mark = now.mark
			v.picturePaint(&now, pictures.of(&cam), w, h)
			return
		}
	}
	if now.same(&v.shown) && stands {
		return
	}
	media := js.Undefined()
	if now.lit {
		media = pictures.of(&cam)
		if now.lit = media.Truthy() && v.read(media, w, h, now.settings); now.lit {
			v.made++
		}
	}
	v.picturePaint(&now, media, w, h)
	set := &now.settings
	for i := range 2 {
		v.screens[i].paint(now.sizes[i], func(s *videoScopeScreen) {
			s.graticuleSet(i, set)
			if now.lit {
				s.trace(v.traces, i)
			}
			s.pen.Call("drawImage", s.graticule, 0, 0)
		})
	}
	v.shown, v.readAt = now, frameNowMs
}

// picturePaint paints the picture's screen, with the place in it that is played.
func (v *videoScopeRack) picturePaint(now *videoScopeShown, media js.Value, w, h int) {
	v.screens[2].paint(now.sizes[2], func(s *videoScopeScreen) {
		x, y, dw, dh := 0., 0., float64(s.wide), float64(s.high)
		if now.lit {
			s.picture(media, w, h, now.settings.Line)
			x, y, dw, dh = VideoScopeFit(w, h, dw, dh)
		}
		if now.mark > 0 {
			s.pen.Set("fillStyle", videoScopeCSS(VideoScopeMark))
			s.pen.Call("fillRect", x+float64(now.mark-1)/float64(s.wide)*dw, y, 1, dh)
		}
	})
}

// start finds the screens and makes the script's function, the first time, and reports
// whether there are any.
func (v *videoScopeRack) start() bool {
	if v.traces.Truthy() {
		return true
	}
	for i := range v.screens {
		s := &v.screens[i]
		if s.face = dom.Doc.Call("getElementById", s.id); !s.face.Truthy() {
			return false
		}
		s.pen = s.face.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	v.traces = dom.Doc.Call("createElement", "canvas")
	if v.run = videoScopeScript(v.traces); v.run.Truthy() {
		v.floats = js.Global().Get("Float32Array").New(videoscope.StepCount)
		return true
	}
	v.inGo = true
	v.traces = dom.Doc.Call("createElement", "canvas")
	v.traces.Set("width", videoscope.WaveformWide+videoscope.VectorSize)
	v.traces.Set("height", videoscope.VectorSize)
	v.pen = v.traces.Call("getContext", "2d")
	v.pixels[0] = v.pen.Call("createImageData", videoscope.WaveformWide, videoscope.WaveformHigh)
	v.pixels[1] = v.pen.Call("createImageData", videoscope.VectorSize, videoscope.VectorSize)
	return true
}

// read has traces be what the scopes show of media, w by h, and reports whether the page
// may read it.
func (v *videoScopeRack) read(media js.Value, w, h int, set VideoScopeSettings) bool {
	if !v.inGo {
		step := set.Step(set.Waveform, set.Vector)
		v.floats.Call("set", glctx.SliceToTypedArray(step[:]))
		if !v.run.Invoke(media, w, h, v.floats).Bool() {
			cam.barred()
			return false
		}
		return true
	}
	f := cam.pixels()
	if f == nil {
		return false
	}
	if set.Line > 0 {
		set.Line = 1 + (set.Line-1)*f.H/h
	}
	v.scopes.Read(f, set.Settings)
	v.painted[0], v.painted[1] = v.scopes.PaintWaveform(v.painted[0], set.Waveform), v.scopes.PaintVector(v.painted[1], set.Vector)
	for i, x := range [2]int{0, videoscope.WaveformWide} {
		js.CopyBytesToJS(v.pixels[i].Get("data"), v.painted[i])
		v.pen.Call("putImageData", v.pixels[i], x, 0)
	}
	return true
}

// paint has draw paint the screen at its size on the page, over black.
func (s *videoScopeScreen) paint(size [2]int, draw func(*videoScopeScreen)) {
	if s.wide != size[0] || s.high != size[1] {
		s.wide, s.high, s.graticule = size[0], size[1], js.Undefined()
		s.face.Set("width", s.wide)
		s.face.Set("height", s.high)
	}
	s.pen.Set("fillStyle", videoScopeCSS(color.NRGBA(VideoScopeGlass)))
	s.pen.Call("fillRect", 0, 0, s.wide, s.high)
	draw(s)
}

func videoScopeCSS(c color.NRGBA) string {
	return "rgba(" + strconv.Itoa(int(c.R)) + "," + strconv.Itoa(int(c.G)) + "," + strconv.Itoa(int(c.B)) + "," + strconv.FormatFloat(float64(c.A)/255, 'f', 3, 64) + ")"
}

// place is where the scope i is on its screen: the vectorscope is round.
func (s *videoScopeScreen) place(i int) (x, y, w, h float64) {
	if i == 0 {
		return 0, 0, float64(s.wide), float64(s.high)
	}
	return VideoScopeFit(1, 1, float64(s.wide), float64(s.high))
}

// trace paints scope i's part of traces.
func (s *videoScopeScreen) trace(traces js.Value, i int) {
	x, y, w, h := s.place(i)
	// The two are side by side, and a scaled copy of one takes in the edge of the other:
	// without the column there it does not.
	from, wide, high, dot := 0, videoscope.WaveformWide, videoscope.WaveformHigh, w/videoscope.WaveformWide
	if i > 0 {
		from, wide, high, dot = videoscope.WaveformWide+1, videoscope.VectorSize, videoscope.VectorSize, w/videoscope.VectorSize
		x += dot
	}
	s.pen.Set("globalCompositeOperation", "lighter")
	s.pen.Call("drawImage", traces, from, 0, wide-1, high, x, y, w-dot, h)
	s.pen.Set("globalCompositeOperation", "source-over")
}

// picture paints media, w by h, with a mark at each side of the line that is read, and
// the rest of it darker.
func (s *videoScopeScreen) picture(media js.Value, w, h, line int) {
	x, y, dw, dh := VideoScopeFit(w, h, float64(s.wide), float64(s.high))
	s.pen.Call("drawImage", media, x, y, dw, dh)
	if line == 0 {
		return
	}
	at := y + VideoScopeLineY(line, h)*dh
	s.pen.Set("fillStyle", videoScopeCSS(VideoScopeShade))
	s.pen.Call("fillRect", x, y, dw, at-y-1)
	s.pen.Call("fillRect", x, at+1, dw, y+dh-at-1)
	s.pen.Set("fillStyle", videoScopeCSS(VideoScopeMark))
	s.pen.Call("fillRect", x, at-0.5, dw, 1)
}

// graticuleSet draws scope i's lines and letters for set on a canvas of their own.
func (s *videoScopeScreen) graticuleSet(i int, set *VideoScopeSettings) {
	parade, hd := set.Show == videoscope.ShowParade, set.HD
	if s.graticule.Truthy() && s.parade == parade && s.hd == hd {
		return
	}
	s.parade, s.hd = parade, hd
	s.graticule = dom.Doc.Call("createElement", "canvas")
	s.graticule.Set("width", s.wide)
	s.graticule.Set("height", s.high)
	pen := s.graticule.Call("getContext", "2d")
	g := videoscope.GraticuleWaveform(parade)
	if i > 0 {
		g = videoscope.GraticuleVector(set.Matrix())
	}
	x, y, w, h := s.place(i)
	at := func(gx, gy float32) (float64, float64) {
		return x + w*(1+float64(gx))/2, y + h*(1-float64(gy))/2
	}
	for _, weight := range []scope.Weight{scope.WeightTick, scope.WeightDiv, scope.WeightAxis} {
		pen.Set("strokeStyle", videoScopeCSS(VideoScopeInks[weight]))
		pen.Call("beginPath")
		for _, l := range g.Lines {
			if l.W == weight {
				x0, y0 := at(l.X0, l.Y0)
				x1, y1 := at(l.X1, l.Y1)
				pen.Call("moveTo", x0, y0)
				pen.Call("lineTo", x1, y1)
			}
		}
		pen.Call("stroke")
	}
	pen.Set("fillStyle", videoScopeCSS(VideoScopeInk))
	pen.Set("font", "11px monospace")
	pen.Set("textAlign", "center")
	pen.Set("textBaseline", "middle")
	for _, m := range g.Marks {
		mx, my := at(m.X, m.Y)
		pen.Call("fillText", m.Text, mx, my)
	}
}
