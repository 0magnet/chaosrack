package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/shader"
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
