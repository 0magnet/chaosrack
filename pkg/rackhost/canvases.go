package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// The panel's screens, natively: what the page draws into the canvases set
// in its panel — the model bay's monitor (rowmonitor_js.go), the Record
// module's monitor and the four scopes' tubes — drawn here for the panel to
// lay over its picture of them.

// The kinds of screen.
const (
	canvasMonitor = iota // the model bay's: the model, or STANDBY
	canvasRecord         // the Record module's: what would be recorded
	canvasScope          // a scope's tube
	canvasModule         // one of moduleScreens
	canvasView           // the display bay's Monitor: the picture, beside the View knobs
)

// panelCanvas is what one of the picture's canvases is: its kind, and for a
// scope which, or for a module of moduleScreens its screen's id.
type panelCanvas struct {
	kind, n int
	id      string
}

// moduleScreens draw the screens modules have (attractor.ModuleScreen), by id.
var moduleScreens = map[string]func(r *Rack, w, h int) *image.RGBA{
	wander.Screen:                 (*Rack).wanderFrame,
	attractor.VoiceCurveScreen:    (*Rack).voiceCurveFrame,
	attractor.VideoScreen:         (*Rack).videoFrame,
	attractor.VideoWaveformScreen: (*Rack).videoWaveformFrame,
	attractor.VideoVectorScreen:   (*Rack).videoVectorFrame,
	attractor.VideoPictureScreen:  (*Rack).videoLineFrame,
	attractor.SlowScanScreen:      (*Rack).slowScanFrame,
	attractor.LooksPadScreen:      (*Rack).looksPadsFrame,
	attractor.LooksOutScreen:      (*Rack).looksOutFrame,
	attractor.RoomScreen:          (*Rack).roomFrame,
}

// canvasesOf is what each canvas of the picture is, by its item: each is
// told by the control nearest under it — the monitor's power switch, a
// scope's VOLTS — and the one with neither is the Record module's. The receiver's,
// with its switches to the side, is told by its title. Called with r.mu held.
func (r *Rack) canvasesOf() map[int]panelCanvas {
	if r.canvasKinds != nil || r.pic == nil {
		return r.canvasKinds
	}
	under := map[string]panelCanvas{"bay-visual-0-mon-on": {kind: canvasMonitor}, "view-mon-on": {kind: canvasView}}
	for n := range scopeCount {
		under[attractor.ScopePrefix(n)+"-volts"] = panelCanvas{kind: canvasScope, n: n}
	}
	for _, m := range attractor.RackModules() {
		for foot, screen := range m.ScreenFeet {
			under[foot] = panelCanvas{kind: canvasModule, id: screen}
		}
	}
	r.canvasKinds = map[int]panelCanvas{}
	for i, it := range r.pic.Items {
		if it == nil || it.Canvas == 0 {
			continue
		}
		if _, title, _ := strings.Cut(it.Title, " · "); strings.HasPrefix(title, receiverMonitorTitle) {
			r.canvasKinds[i] = panelCanvas{kind: canvasModule, id: attractor.VideoScreen}
			continue
		}
		bx, by := it.X+it.W/2, it.Y+it.H
		best, kind := 350.0, panelCanvas{kind: canvasRecord}
		for id, k := range under {
			b, ok := r.pic.Ctls[id]
			if !ok {
				continue
			}
			if d := math.Hypot(b[0]+b[2]/2-bx, b[1]-by); d < best {
				best, kind = d, k
			}
		}
		r.canvasKinds[i] = kind
	}
	return r.canvasKinds
}

// Canvases draws the screens the panel shows, each at the size it is drawn.
func (r *Rack) Canvases(_ int, want []rackpic.CanvasWant) (map[int]*rackpic.Image, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kinds := r.canvasesOf()
	out := map[int]*rackpic.Image{}
	powered := r.powered()
	for _, w := range want {
		k, ok := kinds[w.Index]
		if !ok || w.W <= 0 || w.H <= 0 {
			continue
		}
		var m *image.RGBA
		if !powered {
			m = image.NewRGBA(image.Rect(0, 0, w.W, w.H))
			fillRGBA(m, scopeDark, 1)
			out[w.Index] = toRackImage(m)
			continue
		}
		switch k.kind {
		case canvasScope:
			m = r.scopeFrame(k.n, w.W, w.H)
		case canvasModule:
			m = moduleScreens[k.id](r, w.W, w.H)
		case canvasMonitor:
			m = r.monitorFrame(w.W, w.H, r.value("bay-visual-0-mon-on") != "0", nil)
		case canvasView:
			if r.inputAt() >= 0 {
				m = r.inputFrame(w.W, w.H)
				break
			}
			m = r.monitorFrame(w.W, w.H, r.value("view-mon-on") != "0", nil)
		default:
			// The Record module's: what a take has in it, dark at the switch beside it.
			if r.value("rec-mon-on") == "0" {
				m = image.NewRGBA(image.Rect(0, 0, w.W, w.H))
				fillRGBA(m, scopeDark, 1)
				break
			}
			m = r.monitorFrame(w.W, w.H, true, r.recordScreenNow())
		}
		out[w.Index] = toRackImage(m)
	}
	return out, nil
}

// monitorPicturesMost is how many sizes of monitor are kept to draw in.
const monitorPicturesMost = 8

// monitorFrame is a monitor w by h: the model as last drawn, fitted and
// captioned, or at MODEL's OFF or with the screen's switch down, standing by
// with the model its bay would play. The recorder's has rec: the picture is its area, and
// what it says is written over it as the page does. It is good until the next of its
// size. Called with r.mu held.
func (r *Rack) monitorFrame(w, h int, power bool, rec *recordScreen) *image.RGBA {
	m := r.monitorPictures[image.Pt(w, h)]
	if m == nil {
		m = image.NewRGBA(image.Rect(0, 0, w, h))
		if len(r.monitorPictures) >= monitorPicturesMost || r.monitorPictures == nil {
			r.monitorPictures = map[image.Point]*image.RGBA{}
		}
		r.monitorPictures[image.Pt(w, h)] = m
	}
	fillRGBA(m, scopeDark, 1)
	name := r.modelName(r.model())
	if !power || r.model() == "" {
		drawCentered(m, h/2-7, "STANDBY", color.RGBA{42, 74, 58, 255})
		drawCentered(m, h/2+8, name, color.RGBA{58, 106, 82, 255})
		return m
	}
	var shown *image.RGBA
	if src, ok := r.monitorTrend(m); ok {
		// Recurrence's model is on the scene already: with TREND up the
		// monitor carries the history of RR, DET and LAM instead.
		name = "RQA · " + src
	} else {
		// Without the scene's lock, which is taken before r.mu and never
		// under it (scene.mu).
		shown = r.scene.monitor.Load()
		if f := r.scene.monitorLines.Load(); shown == nil && f != nil && f.Size.X > 0 && f.Size.Y > 0 {
			// The GPU drew the model: its lines, small, here.
			r.scene.monitorRaster.draw(m, f, rec.part(f.Size))
		}
	}
	if shown != nil {
		if cut, ok := shown.SubImage(rec.part(shown.Rect.Size()).Add(shown.Rect.Min)).(*image.RGBA); ok {
			shown = cut
		}
		// Fit, not fill: a monitor that stretched its picture would make
		// every model the shape of the monitor.
		sw, sh := float64(shown.Rect.Dx()), float64(shown.Rect.Dy())
		k := math.Min(float64(w)/sw, float64(h)/sh)
		dw, dh := int(sw*k), int(sh*k)
		ox, oy := (w-dw)/2, (h-dh)/2
		cols := make([]int, dw)
		for x := range cols {
			cols[x] = shown.PixOffset(shown.Rect.Min.X+min(int(float64(x)/k), shown.Rect.Dx()-1), shown.Rect.Min.Y)
		}
		for y := range dh {
			src := shown.Pix[(min(int(float64(y)/k), shown.Rect.Dy()-1))*shown.Stride:]
			dst := m.Pix[m.PixOffset(ox, oy+y):]
			for x, c := range cols {
				copy(dst[4*x:4*x+4], src[c:c+4])
			}
		}
	}
	if rec != nil {
		rec.draw(m)
	} else if name != "" {
		// The caption, on a dark band at the bottom left, as the page's: 9px
		// monospace on 13px of black at 0.55 (pkg/attractor rowmonitor_js.go rowMonID).
		monitorCaption(m, name)
	}
	return m
}

// drawText writes s with its top left at x, y, in c at alpha a. A character
// basicfont has no glyph for is written as the nearest it has: a dash for a
// dot or a long dash, a space for the rest.
func drawText(m *image.RGBA, x, y int, s string, c color.RGBA, a float64) {
	s = strings.Map(func(ch rune) rune {
		if _, ok := basicfont.Face7x13.GlyphAdvance(ch); ok {
			return ch
		}
		if strings.ContainsRune("·•–—", ch) {
			return '-'
		}
		return ' '
	}, s)
	k := max(0, min(a, 1))
	src := color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), uint8(255 * k)} //nolint:gosec // scaled bytes are bytes
	d := font.Drawer{Dst: m, Src: image.NewUniform(src), Face: basicfont.Face7x13,
		Dot: fixed.P(x, y+basicfont.Face7x13.Ascent)}
	d.DrawString(s)
}

// drawCentered writes s centered across m with its middle at y.
func drawCentered(m *image.RGBA, y int, s string, c color.RGBA) {
	if s == "" {
		return
	}
	tw := font.MeasureString(basicfont.Face7x13, s).Ceil()
	drawText(m, (m.Rect.Dx()-tw)/2, y-6, s, c, 1)
}

// toRackImage is m as the panel takes a canvas: three bytes a pixel.
func toRackImage(m *image.RGBA) *rackpic.Image {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	out := &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
	for i := range w * h {
		copy(out.Px[3*i:3*i+3], m.Pix[4*i:4*i+3])
	}
	return out
}

// modelName is model key as the page names it: the selector's option reads
// "Lorenz" padded with no-break spaces to a count beside it, and the name
// is the part before them.
func (r *Rack) modelName(key string) string {
	i, ok := r.byID[r.selector]
	if !ok {
		return key
	}
	// A family's member is no option of the MODEL knob, all but the first.
	if dial, first := r.familyOf(key); dial != "" && key != first {
		return attractor.ModelLabel(key)
	}
	name, _, _ := strings.Cut(labelOf(&r.ctls[i], key), "\u00a0")
	return strings.TrimSpace(name)
}

// monitorCaptionFace is the monitor caption's face: Go Mono at 9px, as wide
// a character as the browser's monospace at that size.
var monitorCaptionFace = sync.OnceValue(func() font.Face {
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return basicfont.Face7x13
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 9, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return basicfont.Face7x13
	}
	return face
})

// monitorCaptionMu guards the face, which is not safe to share.
var monitorCaptionMu sync.Mutex

// monitorCaption writes a monitor's caption at its bottom left.
func monitorCaption(m *image.RGBA, name string) {
	monitorCaptionMu.Lock()
	defer monitorCaptionMu.Unlock()
	face := monitorCaptionFace()
	h := m.Rect.Dy()
	tw := font.MeasureString(face, name).Ceil()
	draw.Draw(m, image.Rect(0, h-13, tw+10, h), &image.Uniform{color.RGBA{0, 0, 0, 140}}, image.Point{}, draw.Over)
	d := font.Drawer{Dst: m, Src: image.NewUniform(color.RGBA{143, 227, 176, 255}), Face: face, Dot: fixed.P(5, h-4)}
	d.DrawString(name)
}

// monitorRaster keeps a frame's lines drawn small for each monitor size,
// so monitors redrawn before the next frame do not draw them again.
type monitorRaster struct {
	mu  sync.Mutex
	f   *sceneframe.Frame
	pix map[monitorView]*monitorPixels
}

// monitorView is a monitor's size and the part of the frame it shows.
type monitorView struct {
	size image.Point
	part image.Rectangle
}

// monitorPictureEvery is how often a frame with pictures is drawn small: ten times a second,
// as the page copies its canvas.
const monitorPictureEvery = 100 * time.Millisecond

// monitorPixels is a frame's lines in a monitor, whose storage the next frame's take.
type monitorPixels struct {
	f   *sceneframe.Frame // a frame that still looks so
	pix []byte
	at  time.Time // when it was drawn, for one with pictures; zero else
}

// draw draws part of f's cells, their pictures and lines, into m, fitted and centered, over
// m as it is.
func (mr *monitorRaster) draw(m *image.RGBA, f *sceneframe.Frame, part image.Rectangle) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	if mr.f == nil || mr.f != f && !f.Still(mr.f) {
		mr.f = f // else the one it looks like
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	view := monitorView{image.Pt(w, h), part}
	kept := mr.pix[view]
	if kept != nil && (kept.f == mr.f || !kept.at.IsZero() && pictured(f) && time.Since(kept.at) < monitorPictureEvery) {
		copy(m.Pix, kept.pix)
		return
	}
	k := math.Min(float64(w)/float64(part.Dx()), float64(h)/float64(part.Dy()))
	glass := image.Rectangle{Max: image.Pt(int(float64(part.Dx())*k), int(float64(part.Dy())*k))}
	glass = glass.Add(image.Pt((w-glass.Dx())/2, (h-glass.Dy())/2)) // no line of the rest beside it
	at := glass.Min.Sub(image.Pt(int(float64(part.Min.X)*k), int(float64(part.Min.Y)*k)))
	on, _ := m.SubImage(glass).(*image.RGBA)
	for i := range f.Cells {
		c := &f.Cells[i]
		from := at.Add(image.Pt(int(float64(c.At.Min.X)*k), int(float64(c.At.Min.Y)*k)))
		cell, _ := on.SubImage(image.Rectangle{Min: from, Max: from.Add(image.Pt(int(math.Ceil(float64(c.At.Dx())*k)), int(math.Ceil(float64(c.At.Dy())*k))))}).(*image.RGBA)
		for q := range c.Quads {
			if !c.Quads[q].Note { // words too small to read
				c.Quads[q].Raster(cell, k, from)
			}
		}
		c.Lines.Raster(on, k, from)
	}
	if kept == nil {
		if mr.pix == nil || len(mr.pix) >= monitorPicturesMost {
			mr.pix = map[monitorView]*monitorPixels{}
		}
		kept = &monitorPixels{}
		mr.pix[view] = kept
	}
	kept.f, kept.pix = mr.f, append(kept.pix[:0], m.Pix...)
	if kept.at = (time.Time{}); pictured(f) {
		kept.at = time.Now()
	}
}

// pictured reports whether f has pictures besides the words over it.
func pictured(f *sceneframe.Frame) bool {
	return slices.ContainsFunc(f.Cells, func(c sceneframe.Cell) bool {
		return slices.ContainsFunc(c.Quads, func(q sceneframe.Quad) bool { return !q.Note })
	})
}

// stripWide is how many times wider than high a view is a strip: what the rack over it
// leaves, the model small in its middle.
const stripWide = 3

// part is the part of a picture of size the monitor shows: all of it with no rec, and
// of a strip its middle, 4 by 3.
func (rec *recordScreen) part(size image.Point) image.Rectangle {
	if rec == nil {
		if wide := size.Y * 4 / 3; size.X > stripWide*size.Y && wide > 0 {
			left := (size.X - wide) / 2
			return image.Rect(left, 0, left+wide, size.Y)
		}
		return image.Rectangle{Max: size}
	}
	return rec.area.on(size)
}

// draw writes what the recorder's monitor says over m, on dark bands at its head and
// foot: the time and what runs, the format and the size (attractor recordmodule_js.go
// drawRecOSD).
func (rec *recordScreen) draw(m *image.RGBA) {
	monitorCaptionMu.Lock()
	defer monitorCaptionMu.Unlock()
	face := monitorCaptionFace()
	w, h := m.Rect.Dx(), m.Rect.Dy()
	for _, band := range []image.Rectangle{image.Rect(0, 0, w, 13), image.Rect(0, h-13, w, h)} {
		draw.Draw(m, band, &image.Uniform{color.RGBA{0, 0, 0, 140}}, image.Point{}, draw.Over)
	}
	write := func(s string, x, y int, ink color.RGBA) {
		d := font.Drawer{Dst: m, Src: image.NewUniform(ink), Face: face, Dot: fixed.P(x, y)}
		d.DrawString(s)
	}
	write(rec.time, 4, 10, color.RGBA{159, 180, 199, 255})
	write(rec.tally, w-font.MeasureString(face, rec.tally).Ceil()-5, 10, color.RGBA{255, 59, 59, 255})
	write(rec.foot, 4, h-4, color.RGBA{124, 147, 168, 255})
}
