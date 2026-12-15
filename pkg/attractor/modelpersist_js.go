//go:build js && wasm

package attractor

// Model persistence, Display's PERSIST on model: the lines the model
// traced are kept in its own coordinates in a ring on the GPU
// (pkg/linedraw Ring), each with the time it was traced, and drawn every
// frame through the view as it is now, faded by age and added to what is
// there. With the sweep on (PERSIST's S), what the rotation knobs and
// auto-rotate turn is the model inside the kept frame, so the kept lines
// are what the model swept through; a drag turns the view of all of it.

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/go-gl/mathgl/mgl32"
)

// PERSIST's positions.
const (
	persistOff    = 0
	persistScreen = 1
	persistModel  = 2
)

// persistFadeDefault is FADE's default, the seconds a kept line lasts.
const persistFadeDefault = 10

var mpersist struct {
	mode  int
	sweep bool
	life  float64

	gl    *linedraw.WebGL
	ring  linedraw.Ring
	core  linedraw.Persistence
	key   string
	epoch float64 // ms, frameNowMs when the ring was emptied
	on    bool
	u     struct{ now, life, gain js.Value }
	mesh  linedraw.Mesh
}

// persistSweeping is whether a drag turns the view rather than the model.
func persistSweeping() bool { return mpersist.mode == persistModel && mpersist.sweep }

// wirePersistControls wires PERSIST, its sweep and FADE.
func wirePersistControls() {
	mpersist.life = persistFadeDefault
	sel := dom.Doc.Call("getElementById", "persist-mode")
	if sel.Truthy() {
		dom.On(sel, "change", func(js.Value, []js.Value) any {
			mpersist.mode = sel.Get("selectedIndex").Int()
			// Screen is TRAIL's + switch, the one control it always was.
			if checkedOn("persist-trail") != (mpersist.mode == persistScreen) {
				setSwitch("persist-trail", mpersist.mode == persistScreen)
			}
			return nil
		})
	}
	if pt := dom.Doc.Call("getElementById", "persist-trail"); pt.Truthy() && sel.Truthy() {
		dom.On(pt, "change", func(js.Value, []js.Value) any {
			on := pt.Get("checked").Bool()
			switch {
			case on && mpersist.mode != persistScreen:
				sel.Set("selectedIndex", persistScreen)
				dom.Fire(sel, "change")
			case !on && mpersist.mode == persistScreen:
				sel.Set("selectedIndex", persistOff)
				dom.Fire(sel, "change")
			}
			return nil
		})
	}
	if sw := dom.Doc.Call("getElementById", "persist-sweep"); sw.Truthy() {
		dom.On(sw, "change", func(js.Value, []js.Value) any {
			mpersist.sweep = sw.Get("checked").Bool()
			return nil
		})
	}
	registerControl(ControlDesc{ID: "persist-mode", Label: "persist", IsSelect: true, SelectDef: "0"}, moduleOfControl("persist-mode"))
	adoptDescControl(ControlDesc{ID: "persist-fade", Label: "Fade", Min: 1, Max: 60, Step: 1, Def: persistFadeDefault,
		PermaKey: "pd", LEDID: "slider-value-fade", ResetID: "rst-fade",
		Apply: func(v float64) { mpersist.life = max(v, 1) }})
}

// persistMesh is the figure the page last uploaded, as linedraw reads it,
// or false when there is none it can keep.
func persistMesh() (*linedraw.Mesh, bool) {
	m := &mpersist.mesh
	*m = linedraw.Mesh{Vertices: gpu.verts, Stride: gpu.stride}
	switch {
	case gpu.stride == 4:
		lt := gpu.lastTrace
		if !lt.mode.Truthy() {
			return nil, false
		}
		m.Points = [2]int{lt.first, lt.first + lt.n}
		m.Strip = !lt.mode.Equal(glctx.Types.Points)
		return m, lt.n > 1
	case gpu.stride == 3 && gpu.indexMode.Truthy() && gpu.indexMode.Equal(glctx.Types.Line):
		m.Indices = gpu.indices
		return m, len(gpu.indices) >= 2
	}
	return nil, false
}

// persistFrame pushes this frame's lines and draws what is kept, over the
// one view just drawn. push is false when nothing moved (a paused frame).
func persistFrame(push bool) {
	p := &mpersist
	if p.mode != persistModel || !gpu.ready || len(viewRects()) != 1 {
		if p.on {
			p.ring.Clear()
			p.on = false
		}
		return
	}
	gl := glctx.GL
	if p.gl == nil {
		p.gl = linedraw.NewWebGL(gl)
		p.u.now = gl.Call("getUniformLocation", gpu.program, "uNow")
		p.u.life = gl.Call("getUniformLocation", gpu.program, "uLife")
		p.u.gain = gl.Call("getUniformLocation", gpu.program, "uGain")
	}
	if !p.on || p.key != run.selectedMode {
		p.ring.Clear()
		p.core.Reset()
		p.on, p.key, p.epoch = true, run.selectedMode, frameNowMs
	}
	now := float32((frameNowMs - p.epoch) / 1000)
	p.gl.Begin()
	defer p.gl.End()
	if m, ok := persistMesh(); ok && push {
		sweep := linedraw.Identity()
		if p.sweep {
			sweep = [16]float32(eulerOf(view.angleX, view.angleY, view.angleZ))
		}
		if v, mode := p.core.Next(m, sweep, now, linedraw.RingCapDefault, p.life, 1.0/60); len(v) > 0 {
			p.ring.Push(p.gl, mode, v)
		}
	}
	if p.ring.Len() == 0 {
		return
	}
	look := view.modelMat
	if p.sweep {
		look = view.ball.orient
	}
	gl.Call("useProgram", gpu.program)
	gl.Call("uniformMatrix4fv", gpu.u.model, false, texp.mat4ToTyped(&look))
	gl.Call("uniform1f", p.u.now, now)
	gl.Call("uniform1f", p.u.life, p.life)
	gl.Call("uniform1f", p.u.gain, linedraw.PersistGain)
	gl.Call("disable", glctx.Types.DepthTest)
	p.gl.BlendAdd(true)
	p.ring.Draw(p.gl, now-float32(p.life))
	p.gl.BlendAdd(false)
	gl.Call("enable", glctx.Types.DepthTest)
	gl.Call("uniform1f", p.u.life, 0)
	gl.Call("uniformMatrix4fv", gpu.u.model, false, texp.mat4ToTyped(&view.modelMat))
}

// eulerOf is the knobs' pose, Rx·Ry·Rz, as rebuildModelMatrix makes it.
func eulerOf(x, y, z float32) mgl32.Mat4 {
	return mgl32.HomogRotate3DX(x).Mul4(mgl32.HomogRotate3DY(y)).Mul4(mgl32.HomogRotate3DZ(z))
}
