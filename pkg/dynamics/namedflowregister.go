package dynamics

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// namedFlowByKey is NamedFlows by key, filled by namedFlowsRegister.
var namedFlowByKey = map[string]*NamedFlow{}

// NamedFlowFor is the table's flow of that key, or nil.
func NamedFlowFor(key string) *NamedFlow { return namedFlowByKey[key] }

// namedFlowsRegister puts the table's flows in the registries the rest reads.
func namedFlowsRegister() {
	for _, f := range NamedFlows {
		f.register()
	}
}

func (f *NamedFlow) register() {
	f.step = f.Step
	longest := f.StepMax
	if longest == 0 {
		longest = 2 * f.Step
	}
	f.values = make([]float32, len(f.Constants))
	knobs := []Param{{f.Key + "-dt", "dt", &f.step, f.Step, stepPart(f.Step, 5), longest, stepPart(f.Step, 20)}}
	for i, c := range f.Constants {
		f.values[i] = c.Value
		knobs = append(knobs, Param{f.Key + "-" + c.Name, c.Label, &f.values[i], c.Value, c.Least, c.Most, c.Per})
	}
	namedFlowByKey[f.Key] = f
	params[f.Key] = knobs
	InitCond[f.Key] = f.drawnStart()
	if f.Equations[3] == "" {
		registerFlow64(f.Key, &f.step, f.Deriv())
		return
	}
	RegisterFlow4(f.Key, FlowSys4{
		Dt:    func() float64 { return float64(f.step) },
		F:     func(x, y, z, w float64) (float64, float64, float64, float64) { return f.Field(f.values, x, y, z, w) },
		W:     func() float64 { return float64(f.hidden) },
		SetW:  func(w float64) { f.hidden = float32(w) },
		W0:    float64(f.Start[3]),
		Round: f.round(),
	})
}

// round is a full turn of the drive, where the fourth state is its phase.
func (f *NamedFlow) round() float64 {
	if f.DrivePhase {
		return 2 * math.Pi
	}
	return 0
}

// stepPart is step/parts as it is printed: divided as a float32 it can come out
// a bit above that, and then the knob refuses its own lowest value.
func stepPart(step float32, parts float64) float32 {
	printed, err := strconv.ParseFloat(strconv.FormatFloat(float64(step)/parts, 'g', 5, 64), 32)
	if err != nil {
		return step / float32(parts)
	}
	return float32(printed)
}

// StepNow is its step as its knob stands.
func (f *NamedFlow) StepNow() float64 { return float64(f.step) }

// Deriv is its field where it is drawn, for a flow of three variables.
func (f *NamedFlow) Deriv() Deriv {
	if f.RingRadius == 0 {
		return func(x, y, z float64) (float64, float64, float64) {
			dx, dy, dz, _ := f.Field(f.values, x, y, z, 0)
			return dx, dy, dz
		}
	}
	return func(px, py, pz float64) (float64, float64, float64) {
		r := math.Sqrt(px*px + pz*pz)
		if r < 1e-9 {
			return 0, 0, 0
		}
		c, s := px/r, pz/r
		dx, dy, rate, _ := f.Field(f.values, r-f.RingRadius, py, c, s)
		return dx*c - rate*pz, dy, dx*s + rate*px
	}
}

// drawnStart is Start where it is drawn: a ring's at the drive's phase of 0.
func (f *NamedFlow) drawnStart() [3]float32 {
	if f.RingRadius != 0 {
		return [3]float32{f.Start[0] + float32(f.RingRadius), f.Start[1], 0}
	}
	return [3]float32{f.Start[0], f.Start[1], f.Start[2]}
}

// ringSignals is a ring's place as the signals of the oscillator it is of: x,
// y and the drive.
func (f *NamedFlow) ringSignals(px, py, pz float64) [3]float64 {
	r := math.Sqrt(px*px + pz*pz)
	if r < 1e-9 {
		return [3]float64{-f.RingRadius, py, 1}
	}
	return [3]float64{r - f.RingRadius, py, px / r}
}

// EquationsDrawn is its equations of what is drawn: Equations, but for a ring's,
// which are bent round it.
func (f *NamedFlow) EquationsDrawn() [4]string {
	if f.RingRadius == 0 {
		return f.Equations
	}
	const radius = "sqrt(x^2 + z^2)"
	names := map[string]string{"x": "(" + radius + " - " + trimmed(f.RingRadius) + ")", "z": "x/" + radius, "w": "z/" + radius}
	dx, dy, rate := namesReplace(f.Equations[0], names), namesReplace(f.Equations[1], names), f.Equations[2]
	return [4]string{"(" + dx + ")*x/" + radius + " - (" + rate + ")*z", dy, "(" + dx + ")*z/" + radius + " + (" + rate + ")*x", ""}
}

func trimmed(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

// namesReplace puts what names says in the place of whole names of an equation.
func namesReplace(eq string, names map[string]string) string {
	letter := func(c byte) bool { return c == '_' || c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z' }
	var out strings.Builder
	for i := 0; i < len(eq); {
		j := i
		for j < len(eq) && letter(eq[j]) {
			j++
		}
		if j == i {
			j++
		}
		word := eq[i:j]
		if to, ok := names[word]; ok {
			word = to
		}
		out.WriteString(word)
		i = j
	}
	return out.String()
}

// namedFlowsSorted is lists as one, by family, in it by set, and else in their
// order.
func namedFlowsSorted(lists ...[]*NamedFlow) []*NamedFlow {
	order := []FlowFamily{FamilyJerk, FamilyCircuit, FamilyQuadratic, FamilyRest, FamilyPhysics, FamilyLaser, FamilyLife, FamilyFour}
	all := slices.Concat(lists...)
	place := map[*NamedFlow]int{}
	setPlace := map[string]int{}
	for i, f := range all {
		first, begun := setPlace[f.Set]
		if f.Set == "" || !begun {
			first = i
			setPlace[f.Set] = i
		}
		place[f] = slices.Index(order, f.Family)*len(all) + first
	}
	slices.SortStableFunc(all, func(a, b *NamedFlow) int { return place[a] - place[b] })
	return all
}
