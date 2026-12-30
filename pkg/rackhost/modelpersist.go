package rackhost

import (
	"slices"
	"time"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// persistFadeDefault is PERSIST's default: how many seconds a kept line
// lasts.
const persistFadeDefault = 10

// persistModeSync keeps PERSIST's M (the lines kept in the model's
// coordinates) and TRAIL's + (the screen kept) one or the other, as the
// page does, and M on while S, which sweeps what it keeps, is. Called with r.mu
// held.
func (r *Rack) persistModeSync(id, v string) {
	if id == "persist-model" && v != "1" && r.value("persist-sweep") == "1" {
		_ = r.set("persist-sweep", "0") //nolint:errcheck // a switch's own value
	}
	if v != "1" {
		return
	}
	if id == "persist-sweep" {
		if r.value("persist-model") != "1" {
			_ = r.set("persist-model", "1") //nolint:errcheck // a switch's own value
		}
		return
	}
	other := map[string]string{"persist-model": "persist-trail", "persist-trail": "persist-model"}[id]
	if _, ok := r.byID[other]; ok && r.value(other) == "1" {
		_ = r.set(other, "0") //nolint:errcheck // a switch's own value
	}
}

// persistLook is how the model persists this frame.
type persistLook struct {
	model bool    // PERSIST's M
	sweep bool    // the rotation turns the model inside the kept frame
	life  float64 // PERSIST's knob: seconds a kept line lasts
}

// unless is l with nothing kept while the Fore knob cuts the model, as on the page.
func (l persistLook) unless(cut bool) persistLook {
	l.model = l.model && !cut
	return l
}

// persistLook reads the persistence controls. Called with r.mu held.
func (r *Rack) persistLook() persistLook {
	life := r.number("persist-fade")
	if life <= 0 {
		life = persistFadeDefault
	}
	return persistLook{model: r.value("persist-model") == "1", sweep: r.value("persist-sweep") == "1", life: life}
}

// modelPersist is the scene's model persistence: what decides the pushes,
// and the view a drag turns while the sweep is on.
type modelPersist struct {
	core    linedraw.Persistence
	key     string
	epoch   time.Time
	on      bool
	view    mat3
	viewSet bool
	sweep   bool // the sweep was on last frame
}

// viewNow is the view a drag has turned, the identity before any.
func (p *modelPersist) viewNow() mat3 {
	if !p.viewSet {
		return mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	}
	return p.view
}

// viewTurn turns the view by a drag's step.
func (p *modelPersist) viewTurn(inc mat3) {
	p.view, p.viewSet = inc.mul(p.viewNow()), true
}

// poseOf is the rotation X, Y, Z angles stand for, Rx·Ry·Rz.
func poseOf(a [3]float64) mat3 { return rotX(a[0]).mul(rotY(a[1])).mul(rotZ(a[2])) }

// drawnAngle is the pose the model is drawn at: with the sweep on, the view
// a drag turned times the sweep's pose, which the angles hold. A sweep
// switched off leaves the model where it was seen: the view is folded into
// the angles. Called with s.mu held.
func (s *scene) drawnAngle(sweep bool) [3]float64 {
	p := &s.persist
	if !sweep {
		if p.sweep && p.viewSet {
			s.angle = eulerOf(p.viewNow().mul(poseOf(s.angle)))
			p.viewSet = false
		}
		p.sweep = false
		return s.angle
	}
	p.sweep = true
	return eulerOf(p.viewNow().mul(poseOf(s.angle)))
}

func eulerOf(m mat3) [3]float64 {
	x, y, z := m.eulerXYZ()
	return [3]float64{wrapTurn(x), wrapTurn(y), wrapTurn(z)}
}

// mat4Of is m as a column-major 4x4 for linedraw.
func mat4Of(m mat3) [16]float32 {
	out := linedraw.Identity()
	for r := range 3 {
		for c := range 3 {
			out[4*c+r] = float32(m[r][c])
		}
	}
	return out
}

// persistFrame gives frame what model persistence adds this frame: the
// newest lines of the first cell's figure, kept relative to the model (or,
// with the sweep on, to the frame the model turns in), and the view to see
// all that is kept through. Called with s.mu held.
func (s *scene) persistFrame(frame *sceneframe.Frame, key string, pl persistLook, now time.Time) {
	p := &s.persist
	if !pl.model || len(frame.Cells) == 0 {
		p.on = false
		return
	}
	fresh := !p.on || p.key != key
	if fresh {
		p.core.Reset()
		p.epoch, p.key, p.on = now, key, true
	}
	var fig *linedraw.Mesh
	var u linedraw.Uniforms
	for i := range frame.Cells[0].Lines.Models {
		m := &frame.Cells[0].Lines.Models[i]
		if fig == nil || len(m.Mesh.Vertices) > len(fig.Vertices) {
			mesh := m.Mesh
			mesh.Dwells = nil // a kept line is as bright all along
			fig, u = &mesh, m.Uniforms
		}
	}
	mp := &sceneframe.ModelPersist{Clear: fresh}
	frame.ModelPersist = mp
	if fig == nil {
		return
	}
	sweep := linedraw.Identity()
	if pl.sweep {
		sweep = mat4Of(poseOf(s.angle))
		u.M = mat4Of(p.viewNow())
	}
	t := float32(now.Sub(p.epoch).Seconds())
	push, mode := p.core.Next(fig, sweep, t, linedraw.RingCapDefault, pl.life, 1.0/60)
	u.Now, u.Life, u.Gain = t, float32(pl.life), linedraw.PersistGain
	mp.Push, mp.Mode, mp.Uniforms = slices.Clone(push), mode, u
}

// persistSet is what turning id to v does to the kept trail and its exports.
func (r *Rack) persistSet(id, v string) {
	switch id {
	case "persist-model", "persist-trail", "persist-sweep":
		r.persistModeSync(id, v)
	case "persist-export":
		if v != "0" {
			r.persistExportPress(v)
			_ = r.set(id, "0") //nolint:errcheck // the switch's own value
		}
	}
}
