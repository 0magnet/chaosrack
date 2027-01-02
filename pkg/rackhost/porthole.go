package rackhost

import (
	"fmt"
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The porthole on the native rack (attractor/porthole.go): what the lines of a model have
// swept is a window on the video that colors them.

// portholeKept is where they have been.
type portholeKept struct {
	mask  *image.RGBA
	of    string
	drawn [3]*image.RGBA // in turns, for a frame that is still read
	turn  int
}

// take adds m, drawn with rasterview.SourceMask of what of says, to what keep leaves of
// what there was.
func (p *portholeKept) take(m *image.RGBA, of string, keep float64) {
	if p.mask != nil && p.of == of && p.mask.Rect == m.Rect {
		insideLight(m.Pix, p.mask.Pix, keep)
	}
	p.mask, p.of = m, of
}

// over is the picture that g has through it, on a copy of back if there is one.
func (p *portholeKept) over(g *rasterview.Gradient, back *image.RGBA) *image.RGBA {
	out := p.sheet(p.mask.Rect, back)
	g.PortholeDraw(out, p.mask, out.Rect)
	return out
}

// sheet is a picture over at to draw on: a copy of back, or with none the scene's own back.
func (p *portholeKept) sheet(at image.Rectangle, back *image.RGBA) *image.RGBA {
	p.turn = (p.turn + 1) % len(p.drawn)
	out := p.drawn[p.turn]
	if out == nil || out.Rect != at {
		out = image.NewRGBA(at)
		p.drawn[p.turn] = out
	}
	if back != nil && back.Rect == out.Rect {
		copy(out.Pix, back.Pix)
	} else {
		for i := 0; i < len(out.Pix); i += 4 {
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = sceneBack.R, sceneBack.G, sceneBack.B, 255
		}
	}
	return out
}

// insideKeep is how much of the last picture of the model inside is left after since
// seconds, with TRAIL's persist or PERSIST's M on. Called with r.mu held.
func (r *Rack) insideKeep(since float64) float64 {
	if !attractor.PersistsInside(r.model(), r.videoIn.inside.on) {
		return 0
	}
	l := r.persistLook()
	return attractor.PersistKeep(r.value("persist-trail") == "1", l.model, l.life, since)
}

// portholeWanted is the porthole that a frame is to have of model of, if open.
type portholeWanted struct {
	open, cut bool // cut is that the Fore knob divides the model, which has none then
	of        string
	cells     int // of the Grid, more than one of which have none
	reveal    *revealWanted
}

// persistsNow is how the lines of model key are kept: by TRAIL's persist, by PERSIST, or by
// the first as a porthole. Called with r.mu held.
func (r *Rack) persistsNow(key string) (trail bool, model persistLook, porthole portholeWanted) {
	trail, model = r.value("persist-trail") == "1", r.persistLook()
	if attractor.PersistsInside(key, r.videoIn.inside.on) {
		model.model = false
		return false, model, portholeWanted{}
	}
	src := int(r.number("gradient-source"))
	return trail, model, portholeWanted{of: key, open: trail && !r.videoIn.inside.on && attractor.PortholeOpen(src) && r.camFrame() != nil}
}

// portholeThrough is back with the porthole that is wanted on it, its lines now drawn by
// draw with the gradient that it is given, and whether the lines are still to persist.
// Called with s.mu held.
func (s *scene) portholeThrough(want portholeWanted, persist bool, look sceneLook, back *image.RGBA, draw func(rasterview.Gradient) *image.RGBA) (*image.RGBA, bool) {
	if want.revealed() {
		return s.revealThrough(want.reveal, back, draw), false
	}
	s.reveal = revealRaster{}
	if !want.open || want.cut || want.cells > 1 || look.gradient.Camera == nil {
		s.porthole.mask = nil
		return back, persist
	}
	s.porthole.take(draw(rasterview.Gradient{Source: rasterview.SourceMask, BackNegative: look.gradient.BackNegative}), want.of, 1)
	return s.porthole.over(&look.gradient, back), false
}

// backNegative reports whether SRC's N is on. Called with r.mu held.
func (r *Rack) backNegative() bool { return r.value("back-negative-sw") == "1" }

// kept is m, the model inside just drawn, with what is left of its lines before. masked is
// that m is where they are, for g's video to be seen there. Called with r.mu held.
func (n *insideFeed) kept(m *image.RGBA, g *rasterview.Gradient, masked bool, shows int, keep float64) *image.RGBA {
	of := fmt.Sprint(n.model, shows)
	if !masked {
		if u := n.under; u != nil && n.underOf == of && u.Rect == m.Rect && keep > 0 {
			for i := 0; i < len(m.Pix); i += 4 {
				if m.Pix[i]|m.Pix[i+1]|m.Pix[i+2] == 0 {
					for k := range 3 {
						m.Pix[i+k] = uint8(keep * float64(u.Pix[i+k]))
					}
				}
			}
		}
		n.under, n.underOf = m, of
		return m
	}
	n.under = nil
	n.porthole.take(m, of, keep)
	out := image.NewRGBA(m.Rect)
	for i := 3; i < len(out.Pix); i += 4 {
		out.Pix[i] = 255
	}
	if shows != attractor.VideoCubeCameras {
		g.PortholeDraw(out, m, m.Rect)
		return out
	}
	for face := range attractor.VideoCubeSides {
		g.PortholeDraw(out, m, insideTile(m.Rect, face))
	}
	return out
}

// insideTile is the part of a picture that the Video Cube's camera face has.
func insideTile(all image.Rectangle, face int) image.Rectangle {
	column, row := attractor.VideoCubeTile(face)
	return image.Rect(column*all.Max.X/3, row*all.Max.Y/2, (column+1)*all.Max.X/3, (row+1)*all.Max.Y/2)
}
