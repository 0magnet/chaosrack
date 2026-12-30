package rackhost

import (
	"image"
	"image/color"

	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// AREA of the Record module at region: the next drag on the scene draws the part to
// record rather than turn the model, and a dashed line round it stays, as on the page
// (attractor's recordregion_js.go). Back at full, the region is gone.

const recordRegionSwitch = "rec-region-sw"

// recordArea is a part of the scene, in shares of its width and height. The zero is all
// of it.
type recordArea struct{ x0, y0, x1, y1 float64 }

func (a recordArea) chosen() bool { return a.x1 > a.x0 && a.y1 > a.y0 }

// on is the area on a picture of size, at least a pixel of it.
func (a recordArea) on(size image.Point) image.Rectangle {
	size = image.Pt(max(size.X, 1), max(size.Y, 1))
	if !a.chosen() {
		return image.Rectangle{Max: size}
	}
	from := image.Pt(min(int(a.x0*float64(size.X)+0.5), size.X-1), min(int(a.y0*float64(size.Y)+0.5), size.Y-1))
	return image.Rectangle{Min: from, Max: image.Pt(
		min(max(int(a.x1*float64(size.X)+0.5), from.X+1), size.X), min(max(int(a.y1*float64(size.Y)+0.5), from.Y+1), size.Y))}
}

// recordRegion is the region chosen, and the drag that chooses it.
type recordRegion struct {
	at          recordArea
	armed, drag bool
	x0, y0      float64 // where the drag began, in shares
	// whole is the size the scene was last drawn at for a take to have.
	whole image.Point
	line  recordLine
}

// recordRegionLeast is the least side of a region, in the scene's pixels: less is a click.
const recordRegionLeast = 4

// switched follows AREA's switch.
func (g *recordRegion) switched(on bool) { g.armed, g.drag, g.at = on, false, recordArea{} }

// hand has what a hand does at x, y of a w by h scene draw the region, and reports
// whether it does.
func (g *recordRegion) hand(w, h int, x, y float64, kind string) bool {
	if w <= 0 || h <= 0 || !g.armed {
		return false
	}
	x, y = min(max(x/float64(w), 0), 1), min(max(y/float64(h), 0), 1)
	switch kind {
	case "down":
		g.drag, g.x0, g.y0, g.at = true, x, y, recordArea{}
		return true
	case "move", "up", "up-shift":
	default:
		return false
	}
	if !g.drag {
		return false
	}
	g.at = recordArea{min(g.x0, x), min(g.y0, y), max(g.x0, x), max(g.y0, y)}
	if kind != "move" {
		g.drag = false
		if (g.at.x1-g.at.x0)*float64(w) <= recordRegionLeast || (g.at.y1-g.at.y0)*float64(h) <= recordRegionLeast {
			g.at = recordArea{} // a click: the next drag still chooses
		} else {
			g.armed = false
		}
	}
	return true
}

// recordLine is the dashed line round a region, as pictures of its four sides, kept while
// it stays where it is.
type recordLine struct {
	round image.Rectangle
	size  image.Point
	sides []recordSide
}

type recordSide struct {
	pic *image.RGBA
	at  image.Rectangle
}

const (
	// recordLineOff is how far outside the region the line is, clear of what is recorded.
	recordLineOff  = 3
	recordLineDash = 4
)

var recordLineInk = color.RGBA{102, 204, 255, 255}

// round draws the line round part of a picture of size.
func (l *recordLine) draw(part image.Rectangle, size image.Point) []recordSide {
	if l.round == part && l.size == size {
		return l.sides
	}
	*l = recordLine{round: part, size: size}
	o := part.Inset(-recordLineOff)
	for _, side := range []image.Rectangle{
		{Min: o.Min, Max: image.Pt(o.Max.X, o.Min.Y+1)},
		{Min: image.Pt(o.Min.X, o.Max.Y-1), Max: o.Max},
		{Min: o.Min, Max: image.Pt(o.Min.X+1, o.Max.Y)},
		{Min: image.Pt(o.Max.X-1, o.Min.Y), Max: o.Max},
	} {
		at := side.Intersect(image.Rectangle{Max: size})
		if at.Empty() {
			continue
		}
		pic := image.NewRGBA(image.Rectangle{Max: at.Size()})
		for i := range at.Dx() * at.Dy() { // one of the two is 1
			if i/recordLineDash%2 == 0 {
				copy(pic.Pix[4*i:], []uint8{recordLineInk.R, recordLineInk.G, recordLineInk.B, recordLineInk.A})
			}
		}
		l.sides = append(l.sides, recordSide{pic, at})
	}
	return l.sides
}

// recordLineSides is the line to show on a w by h scene, a take's own while one runs, as
// another would lie over its picture. Called with r.mu held.
func (r *Rack) recordLineSides(w, h int) []recordSide {
	area := r.region.at
	if r.rec.on {
		area = r.rec.area
	}
	if !area.chosen() || !r.powered() {
		return nil
	}
	size := image.Pt(w, h)
	return r.region.line.draw(area.on(size), size)
}

// recordLineCells is that for the GPU.
func (r *Rack) recordLineCells(w, h int) (cells []sceneframe.Cell) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, side := range r.recordLineSides(w, h) {
		cells = append(cells, noteCell(side.pic, side.at))
	}
	return cells
}

// recordLineDraw is that on m.
func (r *Rack) recordLineDraw(m *rackpic.Image) {
	if m == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, side := range r.recordLineSides(m.W, m.H) {
		for i := range side.at.Dx() * side.at.Dy() {
			if side.pic.Pix[4*i+3] != 0 {
				x, y := side.at.Min.X+i%side.at.Dx(), side.at.Min.Y+i/side.at.Dx()
				copy(m.Px[3*(y*m.W+x):], side.pic.Pix[4*i:4*i+3])
			}
		}
	}
}
