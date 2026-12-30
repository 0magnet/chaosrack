package rackhost

import (
	"image"
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The Fore knob, natively: the model on both sides of the panel, as the page's
// split_js.go has it. The model is drawn twice, what is farther than a plane and
// what is nearer, and the window lays the near part over its panel. Under water the
// plane is the surface.

// fore is the Fore knob at a frame.
type fore struct {
	frac  float64 // the knob, -1 behind the panel to 1 in front of it
	water bool
}

// foreNow is the knob as it stands. Called with r.mu held.
func (r *Rack) foreNow() fore { return fore{frac: r.number("model-fore"), water: r.waterOn()} }

// all is the model in front of the panel whole.
func (f fore) all() bool { return f.frac >= 1-attractor.ForeEnd }

// split reports whether model key is drawn in two parts. All of it in front is
// one, but over water, which is behind it.
func (f fore) split(key string) bool {
	return f.frac > -1+attractor.ForeEnd && (f.water || !f.all()) && attractor.IsSplit(key)
}

// foreCut is where a frame's model is cut, if it is.
type foreCut struct {
	on bool
	z  float64
}

// cutAt is where model key, reaching reach, is cut, if a panel or water is between
// the parts.
func (f fore) cutAt(key string, reach float64, panel bool) foreCut {
	return foreCut{on: f.split(key) && (panel || f.water), z: -f.frac * reach}
}

// behind and before are the parts of the model on either side of the cut: all of it
// where there is none.
func (c foreCut) behind() rasterview.Cut { return c.side(-1) }
func (c foreCut) before() rasterview.Cut { return c.side(1) }

func (c foreCut) side(side int) rasterview.Cut {
	if !c.on {
		return rasterview.Cut{}
	}
	return rasterview.Cut{Side: side, Z: c.z}
}

// sceneSideDraw draws a frame's model through a View cut by cut. again says it is drawn
// already this frame, so nothing in it moves on.
type sceneSideDraw func(cut rasterview.Cut, again bool, into *sceneframe.Frame) *image.RGBA

// record has draw put the model in rec, what is nearer than the cut apart from the rest.
func (c foreCut) record(rec *sceneRecord, draw sceneSideDraw) {
	draw(c.behind(), false, rec.frame)
	if c.on {
		rec.near = &sceneframe.Frame{}
		draw(c.before(), true, rec.near)
	}
}

// whole is the frame with the model not cut, for the monitor.
func (rec *sceneRecord) whole() *sceneframe.Frame {
	if rec.near == nil {
		return rec.frame
	}
	f := *rec.frame
	f.Cells = append(slices.Clone(f.Cells), rec.near.Cells...)
	return &f
}

// panelOver reports whether a panel lies beside or over the frame.
func (rec *sceneRecord) panelOver() bool {
	return rec != nil && rec.around != (image.Rectangle{Max: rec.frame.Size})
}

// frontMake gives rec's finished frame what the knob brings in front of the panel.
func (f fore) frontMake(rec *sceneRecord) {
	fr := rec.frame
	if rec.near == nil && (!f.all() || !rec.panelOver() && !f.water) || fr.Image != nil {
		return
	}
	from := rec.near
	if from == nil {
		// All of it as it is shown, afterglow and all, but what is behind it.
		all := *fr
		from = &all
		if fr.ModelPersist != nil {
			kept := *fr.ModelPersist // which this frame adds to
			kept.Clear, kept.Push = false, nil
			from.ModelPersist = &kept
		}
	}
	front := &sceneframe.Frame{
		Size: rec.around.Size(), Background: fr.Background, Phosphor: fr.Phosphor,
		Glow: from.Glow, Persist: from.Persist, ModelPersist: from.ModelPersist,
	}
	fr.Front, fr.FrontAt = front, image.Point{}.Sub(rec.around.Min)
	if front.ModelPersist != nil && len(from.Cells) > 0 && from.Cells[0].At.Size() == fr.Size {
		front.ModelPersist.Uniforms.P = linedraw.ProjectionWidened(front.ModelPersist.Uniforms.P, fr.Size, front.Size, fr.FrontAt)
	}
	for _, c := range from.Cells {
		front.Cells = append(front.Cells, c.Widened(fr.Size, front.Size, fr.FrontAt))
	}
	fr.FrontOver = f.water || rec.near != nil
	if rec.near == nil && f.water {
		fr.Cells = nil // out of the water, which stays behind the panel
	}
}

// frontLaid lays near, a picture on sceneBack or nil, over the finished picture m.
func frontLaid(m *rackpic.Image, near *image.RGBA) {
	if near == nil || near.Bounds() != image.Rect(0, 0, m.W, m.H) {
		return
	}
	for i := range m.W * m.H {
		if p := near.Pix[4*i : 4*i+3]; !isBack(p) {
			copy(m.Px[3*i:3*i+3], p)
		}
	}
}
