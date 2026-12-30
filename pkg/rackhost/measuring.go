package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/measure"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// MEASURE (attractor's measuring.go): points taken on a figure of lines, and what is
// between them written over it.

// figureMeasure is MEASURE on the figure on show.
type figureMeasure struct {
	attractor.Measuring
	key   string // the model measured
	fig   attractor.Figure
	scene measure.Scene
	ready bool // whether scene is fig's
	view  rasterview.View
	w, h  int // 0 with no figure to measure on show
	reach float64
	marks []attractor.MeasureMark
	pic   *image.RGBA // of marks
}

// measureDrawn notes the figure drawn, for a hand to measure. Called with r.mu held.
func (r *Rack) measureDrawn(key string, single bool, fig attractor.Figure, o attractor.DrawOptions, reach float64) {
	m := &r.measured
	m.w, m.h = 0, 0
	if m.key != key {
		m.Clear()
		m.key = key
	}
	if !single || !attractor.MeasureServes(key) || fig.Kind != attractor.FigureLines {
		return
	}
	if !slices.Equal(m.fig.Edges, fig.Edges) || !slices.Equal(m.fig.Points, fig.Points) {
		m.fig, m.ready = attractor.Figure{Points: slices.Clone(fig.Points), Edges: slices.Clone(fig.Edges)}, false
	}
	m.view, m.w, m.h, m.reach = o.View, o.Width, o.Height, reach
}

// measureMode is MODE's position, off under a model it does not serve. Called with r.mu
// held.
func (r *Rack) measureMode() int {
	if !attractor.MeasureServes(r.model()) {
		return attractor.MeasureOff
	}
	return int(r.number(attractor.MeasureControl))
}

// see is where a point of the figure is on a w by h scene.
func (m *figureMeasure) see(w, h float64) measure.Project {
	return func(p measure.P) (x, y float64, ok bool) {
		x, y, near := m.view.PointPlace(p, m.w, m.h, m.reach)
		if m.view.Dist > 0 && near >= m.view.Dist {
			return 0, 0, false
		}
		return x * w / float64(m.w), y * h / float64(m.h), true
	}
}

// measureAt is the point a press at x, y of a w by h scene would take. Called with r.mu
// held.
func (r *Rack) measureAt(w, h int, x, y float64) (measure.Snapped, bool) {
	m := &r.measured
	if m.w == 0 || w <= 0 || h <= 0 || r.measureMode() == attractor.MeasureOff {
		return measure.Snapped{}, false
	}
	if !m.ready {
		m.scene, m.ready = measure.Scene{}, true
		at := func(i uint16) measure.P { return measure.P(m.fig.Points[i]) }
		for i := 0; i+1 < len(m.fig.Edges); i += 2 {
			if a, b := m.fig.Edges[i], m.fig.Edges[i+1]; int(max(a, b)) < len(m.fig.Points) {
				m.scene.Segs = append(m.scene.Segs, [2]measure.P{at(a), at(b)})
			}
		}
		m.scene.Prepare()
	}
	return m.scene.Snap(x, y, m.see(float64(w), float64(h)), attractor.MeasureReach)
}

// measurePointer has a press at x, y take the point there, and reports whether there is
// one, so that it does not turn the view too.
func (r *Rack) measurePointer(w, h int, x, y float64, kind string) bool {
	if kind != "down" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.measureAt(w, h, x, y)
	if ok {
		r.measured.Take(p.P, r.measureMode())
	}
	return ok
}

// SceneHover has the pointer rest at x, y of a w by h scene with nothing pressed: the
// point a press would take is ringed.
func (r *Rack) SceneHover(w, h int, x, y float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.measured.Hover(r.measureAt(w, h, x, y))
}

// measurePicture is what is measured as a w by h picture on a see-through ground, or nil
// with nothing to show.
func (r *Rack) measurePicture(w, h int) *image.RGBA {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, mode := &r.measured, r.measureMode()
	if m.w == 0 || !m.Shown(mode) {
		return nil
	}
	marks := m.Marks(m.see(float64(w), float64(h)), mode)
	if m.pic == nil || m.pic.Rect.Dx() != w || m.pic.Rect.Dy() != h || !slices.Equal(marks, m.marks) {
		m.marks, m.pic = marks, measurePaint(marks, w, h)
	}
	return m.pic
}

// measureFace is the words' face.
var measureFace = sync.OnceValue(func() font.Face {
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 13, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	return face
})

// measurePaint draws marks on a w by h picture. Called with r.mu held, which guards the
// face.
func measurePaint(marks []attractor.MeasureMark, w, h int) *image.RGBA {
	pic := image.NewRGBA(image.Rect(0, 0, w, h))
	face := measureFace()
	for _, k := range marks {
		ink := color.RGBA{k.Color[0], k.Color[1], k.Color[2], 255}
		switch {
		case k.Text != "" && face != nil:
			d := font.Drawer{Face: face}
			wide := d.MeasureString(k.Text).Ceil()
			box := image.Rect(int(k.X)-3, int(k.Y)-9, int(k.X)+wide+3, int(k.Y)+9)
			draw.Draw(pic, box, image.NewUniform(color.RGBA{A: 166}), image.Point{}, draw.Over)
			colorKeyWrite(pic, face, ink, k.Text, int(k.X), int(k.Y)-face.Metrics().Height.Round()/2, 0)
		case k.Text != "":
		case k.Radius > 0:
			measureDots(pic, ink, k.X-k.Radius-1, k.Y-k.Radius-1, k.X+k.Radius+1, k.Y+k.Radius+1, func(x, y float64) float64 {
				away := math.Hypot(x-k.X, y-k.Y) - k.Radius
				if !k.Filled {
					away = math.Abs(away) - measureLineHalf
				}
				return 0.5 - away
			})
		default:
			measureLine(pic, ink, k)
		}
	}
	return pic
}

// measureLineHalf is half a line's width.
const measureLineHalf = 0.75

// measureLine draws k's line on pic, a piece at a time so that little is looked at twice.
func measureLine(pic *image.RGBA, ink color.RGBA, k attractor.MeasureMark) {
	dx, dy := k.X1-k.X, k.Y1-k.Y
	long := math.Hypot(dx, dy)
	if long == 0 || long > 1e5 {
		return
	}
	dx, dy = dx/long, dy/long
	for at := 0.0; at < long; at += 8 {
		to := min(at+8, long)
		x0, y0, x1, y1 := k.X+dx*at, k.Y+dy*at, k.X+dx*to, k.Y+dy*to
		measureDots(pic, ink, min(x0, x1)-2, min(y0, y1)-2, max(x0, x1)+2, max(y0, y1)+2, func(x, y float64) float64 {
			if along := (x-k.X)*dx + (y-k.Y)*dy; along < at || along >= to {
				return 0
			}
			return 0.5 + measureLineHalf - math.Abs((y-k.Y)*dx-(x-k.X)*dy)
		})
	}
}

// measureDots lays ink on each pixel between x0, y0 and x1, y1 by how much of it cover
// says is covered.
func measureDots(pic *image.RGBA, ink color.RGBA, x0, y0, x1, y1 float64, cover func(x, y float64) float64) {
	box := image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1))).Intersect(pic.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := min(cover(float64(x)+0.5, float64(y)+0.5), 1)
			if c <= 0 {
				continue
			}
			to := pic.Pix[pic.PixOffset(x, y):]
			for i, v := range [4]uint8{ink.R, ink.G, ink.B, 255} {
				to[i] = uint8(float64(v)*c + float64(to[i])*(1-c) + 0.5)
			}
		}
	}
}
