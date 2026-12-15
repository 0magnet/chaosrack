package attractor

import (
	"math"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/ssfscript"
)

// The Shader model draws a full-screen fragment shader (pkg/shader), on the
// page and in the Gio window's GPU layer. Its knobs are a picker, a fade, a
// speed and ShaderKnobs, which the shader's own controls share in the order
// it lists them.

// ShaderKnobs are the knobs a shader's controls are turned by.
var ShaderKnobs = []string{"shader-a", "shader-b", "shader-c", "shader-d", "shader-e", "shader-f", "shader-g", "shader-h"}

// ShaderPickFile is the picker's name for the shader last loaded from a
// file or a link, after the carried ones.
const ShaderPickFile = "file"

// ShaderPickNames are the picker's positions: the carried shaders, then
// the one loaded.
func ShaderPickNames() []string { return append(slices.Clone(shader.BundledNames), ShaderPickFile) }

// ShaderKnobValues are a program's control values with the shader knobs at
// knobs, each 0 to 1.
func ShaderKnobValues(p *shader.Program, knobs []float64) []shader.Value {
	vals := make([]shader.Value, len(p.Controls))
	k := make([][2]float64, len(p.Controls))
	for i, c := range p.Controls {
		k[i] = [2]float64{c.KnobDefault(0), c.KnobDefault(1)}
	}
	slots, _ := shader.KnobSlots(p.Controls)
	for i, s := range slots {
		if i < len(knobs) {
			k[s.Control][s.Axis] = knobs[i]
		}
	}
	for i, c := range p.Controls {
		vals[i] = c.KnobValue(k[i])
	}
	return vals
}

// ShaderKnobDefaults are where the shader knobs sit for p's defaults, and
// their labels: "" for a knob no control has.
func ShaderKnobDefaults(p *shader.Program) (defs []float64, labels []string) {
	defs = make([]float64, len(ShaderKnobs))
	labels = make([]string, len(ShaderKnobs))
	slots, _ := shader.KnobSlots(p.Controls)
	for i, s := range slots {
		c := p.Controls[s.Control]
		defs[i], labels[i] = c.KnobDefault(s.Axis), c.KnobLabel(s.Axis)
	}
	return defs, labels
}

// ShaderValuesSet puts a scene's values for p's controls, by name
// (scenekit.Layer.ShaderSet), over vals.
func ShaderValuesSet(p *shader.Program, vals []shader.Value, set map[string]float64) {
	for i, c := range p.Controls {
		if i >= len(vals) {
			return
		}
		v := &vals[i]
		if x, ok := set[c.Name]; ok {
			switch c.Kind {
			case shader.ControlBool, shader.ControlEvent:
				v.B, v.F[0] = x >= 0.5, float32(math.Round(x))
			case shader.ControlChoice:
				v.I, v.F[0] = int(math.Round(x)), float32(math.Round(x))
			default:
				v.F[0] = float32(x)
			}
		}
		for j, axis := range []string{"x", "y"} {
			if x, ok := set[c.Name+"."+axis]; ok && c.Kind == shader.ControlPoint {
				v.F[j] = float32(x)
			}
		}
		for j, ch := range []string{"r", "g", "b", "a"} {
			if x, ok := set[c.Name+"."+ch]; ok && c.Kind == shader.ControlColor {
				v.F[j] = float32(x)
			}
		}
	}
}

// ShaderLive carries a shader from frame to frame where its controls move
// of themselves (shader.ControlMotion) or an SSF script.js runs: the
// page's Shader model and the Gio window's each keep one.
type ShaderLive struct {
	prog    *shader.Program
	motion  shader.ControlMotion
	script  *ssfscript.Script
	extras  [][4]float32
	held    map[int]shader.Value // controls without a knob the script set
	release []int                // event knobs the script turned on, off next frame
	failed  string
	rnd     uint64
}

// ShaderStep moves f a frame of dt seconds on: its controls' values by
// their motion, and the script's uniforms in f.Extras. It gives the knobs
// the script turned, by index into ShaderKnobs, each 0 to 1, and what the
// script printed or why it stopped, once.
func (l *ShaderLive) ShaderStep(p *shader.Program, f *shader.Frame, dt float64) (knobs map[int]float64, says []string) {
	if p != l.prog {
		l.Close()
		l.prog, l.motion, l.held, l.release, l.failed = p, shader.ControlMotion{}, map[int]shader.Value{}, nil, ""
		l.extras = make([][4]float32, len(p.Extras))
		for i, e := range p.Extras {
			l.extras[i] = e.Default
		}
		if p.Script != "" {
			s, err := ssfscript.New(p.Script)
			if err != nil {
				l.failed = err.Error()
				says = append(says, l.failed)
			}
			l.script = s
		}
	}
	knobs = map[int]float64{}
	slots, _ := shader.KnobSlots(p.Controls)
	for _, k := range l.release {
		knobs[k] = 0
	}
	l.release = nil
	for i, v := range l.held {
		if i < len(f.Values) {
			f.Values[i] = v
		}
	}
	l.motion.Step(p, f.Values, dt)
	f.Extras = slices.Clone(l.extras) // the GPU may read it after the next step
	if l.script == nil || l.failed != "" {
		return knobs, says
	}
	r, ok, err := l.script.Step(dt, shaderScriptInputs(p, f))
	if err != nil {
		l.failed = err.Error()
		return knobs, append(says, l.failed)
	}
	if !ok {
		return knobs, says
	}
	for name, v := range r.Uniforms {
		for i, e := range p.Extras {
			if e.Name == name {
				for k := range min(len(v), 4) {
					l.extras[i][k] = float32(v[k])
				}
			}
		}
	}
	for _, c := range r.Controls {
		l.change(p, slots, c, knobs)
	}
	return knobs, append(says, r.Prints...)
}

// change does what a script asked of a control: the knob turned where the
// control has one, held where it has none.
func (l *ShaderLive) change(p *shader.Program, slots []shader.KnobSlot, c ssfscript.Change, knobs map[int]float64) {
	if c.Bank == "meta" {
		return // Synesthesia's meta controls are its own
	}
	fold := func(s string) string {
		return strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.ToLower(s))
	}
	for i, ct := range p.Controls {
		group := c.Op == "randomGroup" || c.Op == "defaultGroup"
		if group && fold(ct.Group) != fold(c.Name) || !group && fold(ct.Name) != fold(c.Name) {
			continue
		}
		var at [2]float64
		for axis := range 2 {
			at[axis] = ct.KnobDefault(axis)
			switch c.Op {
			case "random", "randomGroup":
				l.rnd = l.rnd*6364136223846793005 + 1442695040888963407
				at[axis] = float64(l.rnd>>11) / (1 << 53)
			case "set", "norm":
				k := axis
				if c.Dimension >= 0 {
					if c.Dimension != axis {
						at[axis] = -1
						continue
					}
					k = 0
				}
				if k >= len(c.Values) {
					at[axis] = -1
					continue
				}
				v := c.Values[k]
				if c.Op == "norm" {
					at[axis] = min(max(v, 0), 1)
				} else {
					at[axis] = ct.KnobAt(axis, v)
				}
			}
		}
		onKnob := false
		for k, s := range slots {
			if s.Control != i || at[s.Axis] < 0 {
				continue
			}
			onKnob = true
			knobs[k] = at[s.Axis]
			if ct.Kind == shader.ControlEvent && at[s.Axis] >= 0.5 {
				l.release = append(l.release, k)
			}
		}
		if !onKnob {
			v := ct.KnobValue([2]float64{max(at[0], 0), max(at[1], 0)})
			if ct.Kind == shader.ControlColor && c.Op == "set" && len(c.Values) >= 3 {
				v.F = [4]float32{float32(c.Values[0]), float32(c.Values[1]), float32(c.Values[2]), 1}
			}
			l.held[i] = v
		}
	}
}

// Close stops the script.
func (l *ShaderLive) Close() {
	if l.script != nil {
		l.script.Close()
		l.script = nil
	}
}

// shaderScriptInputs are what a script reads: SSF's uniforms, the mouse,
// and the controls by name.
func shaderScriptInputs(p *shader.Program, f *shader.Frame) map[string][]float64 {
	in := map[string][]float64{}
	f.SSFGlobals(func(name string, v float64) { in[name] = []float64{v} })
	in["_mouse"] = f.Mouse[:]
	click := 0.0
	if f.Mouse[2] > 0 {
		click = 1
	}
	in["_click"] = []float64{click, 0, 0}
	for i, c := range p.Controls {
		if i >= len(f.Values) {
			break
		}
		v := f.Values[i]
		n := 1
		switch c.Type {
		case "vec2":
			n = 2
		case "vec3":
			n = 3
		}
		if c.Type == "" && c.Kind == shader.ControlChoice {
			in[c.Name] = []float64{float64(v.I)}
			continue
		}
		x := make([]float64, n)
		for k := range x {
			x[k] = float64(v.F[k])
		}
		in[c.Name] = x
	}
	return in
}

// Failed is why the script stopped, "" while it runs or where there is none.
func (l *ShaderLive) Failed() string { return l.failed }
