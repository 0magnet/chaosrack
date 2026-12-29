package dynamics

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestEveryNamedFlowIsWholeAndHasItsSource reads each row of the table.
func TestEveryNamedFlowIsWholeAndHasItsSource(t *testing.T) {
	keys, labels := map[string]bool{}, map[string]bool{}
	families, last := map[FlowFamily]bool{}, FlowFamily("")
	for _, f := range NamedFlows {
		if keys[f.Key] || labels[f.Label] || f.Key == "" || f.Label == "" || f.Key != strings.ToLower(f.Key) {
			t.Errorf("%s: the key or label %q is missing, taken or not in small letters", f.Key, f.Label)
		}
		keys[f.Key], labels[f.Label] = true, true
		if f.Family != last && families[f.Family] {
			t.Errorf("%s stands apart from the rest of its family", f.Key)
		}
		families[f.Family], last = true, f.Family
		if f.Source == "" || !slices.Contains([]FlowCheck{FlowCheckRead, FlowCheckSecond, FlowCheckExponent, FlowCheckPage}, f.Check) {
			t.Errorf("%s: no source, or not how it was checked", f.Key)
		}
		if f.Check == FlowCheckPage && !strings.HasPrefix(f.Source, "only on ") {
			t.Errorf("%s: does not say which page it is on", f.Key)
		}
		if f.Check == FlowCheckSecond && !strings.Contains(f.Source, "; as ") {
			t.Errorf("%s: does not say what its second source is", f.Key)
		}
		if f.Check == FlowCheckExponent && FlowPublished[f.Key] == 0 {
			t.Errorf("%s: no published exponent to go by", f.Key)
		}
		used := regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`).FindAllString(strings.Join(f.Equations[:], " "), -1)
		for _, c := range f.Constants {
			if !slices.Contains(used, c.Name) {
				t.Errorf("%s: %s is in none of its equations", f.Key, c.Name)
			}
			if !(c.Least <= c.Value && c.Value <= c.Most && c.Least < c.Most && c.Per > 0) {
				t.Errorf("%s: %s is off its knob", f.Key, c.Name)
			}
		}
	}
	for key := range FlowPublished {
		if !keys[key] {
			t.Errorf("an exponent for %s, which is not in the table", key)
		}
	}
}

// namedFlowRun follows f for steps, beside a second path a hair away, and gives
// the exponent of each third of the way after the first tenth, and its reach
// early and late.
func namedFlowRun(f *NamedFlow, steps int) (exponents [3]float64, early, late float64) {
	const apart, every = 1e-8, 10
	s, _ := FlowFor4(f.Key)
	h := s.Dt()
	at := InitCondFor(f.Key)
	v := [4]float64{float64(at[0]), float64(at[1]), float64(at[2]), s.W0}
	settling := steps / 10
	var sum [3]float64
	var near [4]float64
	for i := range steps {
		if i == settling {
			near = v
			near[0] += apart
		}
		v = RK4x4(s.F, h, v)
		w := v[3]
		if s.Round != 0 { // a phase, which only grows
			w = 0
		}
		reach := math.Max(math.Max(math.Abs(v[0]), math.Abs(v[1])), math.Max(math.Abs(v[2]), math.Abs(w)))
		if !(reach < 1e6) {
			return exponents, early, math.Inf(1)
		}
		if i < steps/8 {
			early = math.Max(early, reach)
		} else {
			late = math.Max(late, reach)
		}
		if i < settling {
			continue
		}
		near = RK4x4(s.F, h, near)
		if (i-settling)%every != every-1 {
			continue
		}
		d := 0.0
		for k := range v {
			d += (near[k] - v[k]) * (near[k] - v[k])
		}
		d = math.Sqrt(d)
		sum[min((i-settling)*3/(steps-settling), 2)] += math.Log(d / apart)
		for k := range v {
			near[k] = v[k] + (near[k]-v[k])*apart/d
		}
	}
	for i := range sum {
		exponents[i] = sum[i] / (float64(steps-settling) / 3 * h)
	}
	return exponents, early, late
}

// TestNamedFlowsStayAndAreChaotic follows every flow of the table a long way:
// it stays on its figure, its paths part in each part of the way, and its
// exponent is the published one, where there is one.
func TestNamedFlowsStayAndAreChaotic(t *testing.T) {
	steps := 3_000_000
	if testing.Short() {
		steps = 600_000
	}
	for _, f := range NamedFlows {
		t.Run(f.Key, func(t *testing.T) {
			t.Parallel()
			l, early, late := namedFlowRun(f, steps)
			mean := (l[0] + l[1] + l[2]) / 3
			t.Logf("%.4f %.4f %.4f, reach %.3g then %.3g", l[0], l[1], l[2], early, late)
			if late > 3*early {
				t.Fatalf("reached %.3g, against %.3g early on", late, early)
			}
			// Below this a loop would do as well, over so long a run.
			if least := 20 / (float64(steps) * f.StepNow()); slices.Min(l[:]) < least {
				t.Errorf("exponents %.5f, a chaotic flow has more than %.5f", l, least)
			}
			if want := FlowPublished[f.Key]; want != 0 && !testing.Short() && math.Abs(mean-want) > 0.2*want {
				t.Errorf("exponent %.4f, published %.4f", mean, want)
			}
		})
	}
}

var (
	flowNumber  = regexp.MustCompile(`\b[0-9]+(\.[0-9]+)?\b`)
	flowWord    = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`)
	flowFigures = regexp.MustCompile(`^(c\*)+|(\*c)+$`)
)

// flowTerms is what a flow's equations are made of: each line's terms with every
// constant alike, and the least of the ways of naming its variables.
func flowTerms(eq [4]string) string {
	best := ""
	for _, order := range []string{"xyz", "xzy", "yxz", "yzx", "zxy", "zyx"} {
		var lines []string
		for i, line := range eq {
			line = strings.ReplaceAll(line, " ", "")
			line = flowWord.ReplaceAllStringFunc(line, func(w string) string {
				if k := strings.Index("xyz", w); k >= 0 && len(w) == 1 {
					return string(order[k])
				}
				if slices.Contains([]string{"w", "sin", "cos", "tan", "exp", "abs", "sign", "tanh", "sqrt"}, w) {
					return w
				}
				return "c"
			})
			var terms []string
			depth, from := 0, 0
			for k := range len(line) + 1 {
				if k < len(line) && line[k] == '(' {
					depth++
				}
				if k < len(line) && line[k] == ')' {
					depth--
				}
				if k == len(line) || depth == 0 && k > 0 && (line[k] == '+' || line[k] == '-') && line[k-1] != '^' && line[k-1] != '*' {
					term := strings.TrimLeft(line[from:k], "+-")
					// Squares keep their 2; other numbers are constants.
					term = strings.ReplaceAll(term, "^2", "^s")
					term = strings.ReplaceAll(term, "^3", "^q")
					term = flowNumber.ReplaceAllString(term, "c")
					term = strings.ReplaceAll(term, "c/c", "c")
					if term = flowFigures.ReplaceAllString(term, ""); term != "" {
						parts := strings.Split(term, "*")
						if !strings.Contains(term, "(") {
							slices.Sort(parts)
						}
						terms = append(terms, strings.Join(parts, "*"))
					}
					from = k
				}
			}
			slices.Sort(terms)
			name := "w"
			if i < 3 {
				name = string(order[i])
			}
			lines = append(lines, name+"="+strings.Join(slices.Compact(terms), "+"))
		}
		slices.Sort(lines)
		if s := strings.Join(lines, "\n"); best == "" || s < best {
			best = s
		}
	}
	return best
}

// flowSignsApart are flows with the terms of another whose signs differ in a way
// that no change of scale undoes: a scale leaves the sign of the z of z′ and of
// the squares in it (Sprott-Jafari), and that of the product of the two terms yz
// and xz (Pehlivan).
var flowSignsApart = map[string]string{"sprottjafari": "se8", "se8": "sprottjafari", "pehlivan": "qichen"}

// TestNamedFlowsAreDifferentFlows: one with the terms of another and other
// constants is the same flow, and is not counted twice.
func TestNamedFlowsAreDifferentFlows(t *testing.T) {
	if flowTerms([4]string{"a*(y - x)", "x*(b - z) - y", "x*y - c*z"}) != flowTerms([4]string{"a*(z - x)", "x*z - 8/3*y", "x*(r - y) - z"}) {
		t.Error("the Lorenz equations with y and z changed about are taken for others")
	}
	seen := map[string]string{}
	for _, f := range NamedFlows {
		terms := flowTerms(f.Equations)
		if other := seen[terms]; other != "" && flowSignsApart[f.Key] != other {
			t.Errorf("%s has the terms of %s", f.Key, other)
		}
		seen[terms] = f.Key
	}
}

// A knob's ends are the numbers printed for them, so that they can be set.
func TestNamedFlowKnobEndsArePrintable(t *testing.T) {
	for _, f := range NamedFlows {
		for _, p := range params[f.Key] {
			for _, end := range []float32{p.Min, p.Max, p.Step} {
				printed, err := strconv.ParseFloat(strconv.FormatFloat(float64(end), 'g', 5, 32), 32)
				if err != nil || float32(printed) != end {
					t.Errorf("%s: %v prints as %v", p.ID, end, printed)
				}
			}
		}
	}
}

// Every set has members, side by side in the table, each with its own name on
// the set's dial.
func TestFlowSetsStandTogether(t *testing.T) {
	for _, set := range FlowSets {
		rings, last := map[string]bool{}, -1
		for i, f := range NamedFlows {
			if f.Set != set.Key {
				continue
			}
			if last >= 0 && i != last+1 {
				t.Errorf("%s stands apart from the rest of %s", f.Key, set.Label)
			}
			if f.Ring == "" || rings[f.Ring] {
				t.Errorf("%s: its name on the dial, %q, is missing or taken", f.Key, f.Ring)
			}
			rings[f.Ring], last = true, i
		}
		if len(rings) < 2 {
			t.Errorf("%s has %d members", set.Label, len(rings))
		}
	}
	for _, f := range NamedFlows {
		if f.Set != "" && !slices.ContainsFunc(FlowSets, func(s FlowSet) bool { return s.Key == f.Set }) {
			t.Errorf("%s is of the set %s, which there is none of", f.Key, f.Set)
		}
	}
}

// TestDrivePhaseComesRound: the phase of a driven flow stays within a turn, and
// the figure is the one it draws when the phase only grows.
func TestDrivePhaseComesRound(t *testing.T) {
	for _, f := range NamedFlows {
		if !f.DrivePhase {
			continue
		}
		s, _ := FlowFor4(f.Key)
		v := [4]float64{float64(f.Start[0]), float64(f.Start[1]), float64(f.Start[2]), 0}
		free := v
		for range 3000 {
			v, free = s.StepAt(v, 0, s.Dt()), RK4x4(s.F, s.Dt(), free)
			if v[3] < 0 || v[3] >= 2*math.Pi {
				t.Fatalf("%s: a phase of %g", f.Key, v[3])
			}
		}
		if free[3] < 4*math.Pi {
			t.Fatalf("%s: the drive went round less than twice", f.Key)
		}
		for i := range 3 {
			if math.Abs(v[i]-free[i]) > 1e-6 {
				t.Errorf("%s: %v with the phase coming round, %v without", f.Key, v, free)
				break
			}
		}
	}
}
