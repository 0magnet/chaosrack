package rackhost

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The View module on the layer inside (attractor.InsideLayer). Its cells then are of
// controls that turn the same of the model inside, in the units of the View's own, whose
// displays and pointers they have. The View's own keep their ids and their meaning.

// layerFaceMark ends the id of such a control, after that of the View's own.
const layerFaceMark = "@inner"

// degree is one in radians.
const degree = math.Pi / 180

// layerFace is one: the View's own control, and what of the Inside module it turns.
type layerFace struct {
	own, of string
	// shown is where it stands with that at v, and value the other way.
	shown, value func(v float64) float64
}

// layerFaces are the View's cells, its angles by the speeds on their shafts.
var layerFaces = func() (out []layerFace) {
	same := func(v float64) float64 { return v }
	for i, rate := range attractor.InsideRates {
		out = append(out, layerFace{rotationKnobs[i], rate, same, same})
	}
	for i, own := range []string{"pan-x", "pan-y", "camera-zoom"} {
		k, turn := attractor.LayerKnobs[i], halfTurn[own]/180
		out = append(out, layerFace{own, k.Of,
			func(v float64) float64 { return k.Turned(v) * turn },
			func(v float64) float64 { return k.Value(v / turn) }})
	}
	return out
}()

// layerFaceOf is the View's own control that id is of, if it is one of the layer inside.
func layerFaceOf(id string) (own string, one bool) { return strings.CutSuffix(id, layerFaceMark) }

// layerFaceAt is its face, or nil.
func layerFaceAt(id string) *layerFace {
	own, one := layerFaceOf(id)
	i := slices.IndexFunc(layerFaces, func(f layerFace) bool { return f.own == own })
	if !one || i < 0 {
		return nil
	}
	return &layerFaces[i]
}

// layerControls adds them. Called once, as the rack is made.
func (r *Rack) layerControls() {
	for _, f := range layerFaces {
		i, has := r.byID[f.own]
		if _, inside := r.byID[f.of]; !has || !inside {
			continue
		}
		c := r.ctls[i]
		r.addControl(racktui.Control{Value: c.Value, PUnit: c.PUnit, Loc: c.Loc, ControlInfo: controlspec.ControlInfo{
			ID: f.own + layerFaceMark, Label: c.Label, Module: c.Module,
			Min: c.Min, Max: c.Max, Step: c.Step, Def: c.Def}})
	}
}

// layerInner reports whether the knobs have the model inside. Called with r.mu held.
func (r *Rack) layerInner() bool {
	return attractor.InnerKnobs(r.model(), r.videoIn.inside.on, r.value(attractor.InsideLayer), r.inputAt())
}

// layerBoxes has the View's cells be of the layer that is chosen. Called as the bank is
// put up, which it is anew with another layer.
func (r *Rack) layerBoxes() {
	inner := r.layerInner()
	if r.layerShown == inner {
		return
	}
	r.layerShown = inner
	for _, f := range layerFaces {
		from, to := f.own, f.own+layerFaceMark
		if !inner {
			from, to = to, from
		}
		if box, ok := r.outsideBox[from]; ok {
			delete(r.outsideBox, from)
			r.outsideBox[to] = box
		}
	}
}

// layerShow brings the View's cells up to the layer they are of. Called with r.mu held.
func (r *Rack) layerShow() {
	for _, f := range layerFaces {
		own, has := r.byID[f.own]
		i, ok := r.byID[f.own+layerFaceMark]
		if !has || !ok {
			continue
		}
		c := &r.ctls[own]
		if r.layerShown {
			c = &r.ctls[i]
			c.Value = strconv.FormatFloat(f.shown(r.knob(f.of)), 'f', -1, 64)
		}
		as := *c
		as.ID = f.own
		r.layerDrawing = true
		r.turn(&as)
		r.layerDrawing = false
	}
	r.showAngles(r.viewAngle)
}

// layerHides reports whether control id's cell is of the other layer now, so that what
// it goes to is not on the panel.
func (r *Rack) layerHides(id string) bool {
	return r.layerShown && !r.layerDrawing && slices.ContainsFunc(layerFaces, func(f layerFace) bool { return f.own == id })
}

// layerIDs are the controls that a part of the panel made for ids has now.
func (r *Rack) layerIDs(ids ...string) []string {
	if r.layerShown {
		for i, id := range ids {
			if layerFaceAt(id+layerFaceMark) != nil {
				ids[i] += layerFaceMark
			}
		}
	}
	return ids
}

// layerAngles are the angles that the View's rings show, with the scene's at angle.
func (r *Rack) layerAngles(angle [3]float64) [3]float64 {
	if !r.layerShown {
		return angle
	}
	for i, id := range attractor.InsideAngles {
		angle[i] = r.knob(id) * degree
	}
	return angle
}

// layerSet is a hand on control id, if it is of the layer inside.
func (r *Rack) layerSet(id, value string) (handled bool, err error) {
	f := layerFaceAt(id)
	if f == nil {
		return false, nil
	}
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return true, err
	}
	if err := r.set(f.of, strconv.FormatFloat(f.value(v), 'f', -1, 64)); err != nil {
		return true, err
	}
	r.layerShow()
	return true, nil
}

// layerReset puts back what control id is of, and the angle round a speed with it.
func (r *Rack) layerReset(id string) (handled bool, err error) {
	f := layerFaceAt(id)
	if f == nil {
		return false, nil
	}
	back := []string{f.of}
	if i := slices.Index(attractor.InsideRates[:], f.of); i >= 0 {
		back = append(back, attractor.InsideAngles[i])
	}
	for _, id := range back {
		if err := r.reset(&r.ctls[r.byID[id]]); err != nil {
			return true, err
		}
	}
	r.layerShow()
	return true, nil
}
