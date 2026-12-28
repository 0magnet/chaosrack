package dynamics

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestEveryNamedMapIsWholeAndHasItsSource reads each row of the table.
func TestEveryNamedMapIsWholeAndHasItsSource(t *testing.T) {
	keys, sets := map[string]bool{}, map[string]map[string]bool{}
	last := ""
	for _, m := range NamedMaps {
		if keys[m.Key] || m.Key == "" || m.Label == "" || m.Key != strings.ToLower(m.Key) || NamedFlowFor(m.Key) != nil {
			t.Errorf("%s: the key is missing, taken or not in small letters", m.Key)
		}
		keys[m.Key] = true
		if m.Set != last && sets[m.Set] != nil || !slices.ContainsFunc(MapSets, func(s FlowSet) bool { return s.Key == m.Set }) {
			t.Errorf("%s stands apart from the rest of its set %q, or there is none", m.Key, m.Set)
		}
		if sets[m.Set] == nil {
			sets[m.Set] = map[string]bool{}
		}
		if m.Ring == "" || sets[m.Set][m.Ring] {
			t.Errorf("%s: its name on the dial, %q, is missing or taken", m.Key, m.Ring)
		}
		sets[m.Set][m.Ring], last = true, m.Set
		if m.Source == "" || !slices.Contains([]FlowCheck{FlowCheckRead, FlowCheckSecond, FlowCheckPage}, m.Check) ||
			m.Check == FlowCheckPage && !strings.HasPrefix(m.Source, "only on ") ||
			m.Check == FlowCheckSecond && !strings.Contains(m.Source, "; as in ") {
			t.Errorf("%s: no source, or not how it was checked", m.Key)
		}
		used := regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`).FindAllString(strings.Join(m.Equations[:], " "), -1)
		for i, c := range m.Constants {
			if !slices.Contains(used, c.Name) {
				t.Errorf("%s: %s is in none of its equations", m.Key, c.Name)
			}
			p := params[m.Key][i]
			for _, end := range []float32{p.Min, p.Max, p.Step} {
				printed, err := strconv.ParseFloat(strconv.FormatFloat(float64(end), 'g', 5, 32), 32)
				if err != nil || float32(printed) != end {
					t.Errorf("%s: %v prints as %v", p.ID, end, printed)
				}
			}
			if !(c.Least <= c.Value && c.Value <= c.Most && c.Least < c.Most && c.Per > 0) {
				t.Errorf("%s: %s is off its knob", m.Key, c.Name)
			}
		}
	}
	for _, s := range MapSets {
		if len(sets[s.Key]) < 2 {
			t.Errorf("%s has %d members", s.Label, len(sets[s.Key]))
		}
	}
}

// mapExponent is how fast two orbits of m part, per step, and how far they go.
func mapExponent(m MapSys, steps int) (exponent, far float64) {
	const apart, aside = 1e-8, 1e-8 / math.Sqrt2
	a := m.IC
	next := func(p [3]float64) [3]float64 {
		x, y, z := m.Step(p[0], p[1], p[2])
		return [3]float64{x, y, z}
	}
	for range 2000 {
		a = next(a)
	}
	b := [3]float64{a[0] + aside, a[1] + aside, a[2]}
	sum := 0.0
	for range steps {
		a, b = next(a), next(b)
		d := math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
		far = max(far, math.Abs(a[0]), math.Abs(a[1]), math.Abs(a[2]))
		if d == 0 {
			d = 1e-16
		}
		// One that went round the edge of a turn is as near as it was.
		if d > 1e-3 {
			b = [3]float64{a[0] + aside, a[1] + aside, a[2]}
			continue
		}
		sum += math.Log(d / apart)
		for i := range b {
			b[i] = a[i] + (b[i]-a[i])*apart/d
		}
	}
	return sum / float64(steps), far
}

// Every map stays where it is for a long time, and is chaotic from its start as
// it opens unless its row says why not.
func TestNamedMapsStayAndAreChaotic(t *testing.T) {
	for _, m := range NamedMaps {
		sys, _ := MapFor(m.Key)
		l, far := mapExponent(sys, 200000)
		t.Logf("%-16s %.4f, %.3g far", m.Key, l, far)
		if !(far < 1e3) {
			t.Errorf("%s goes %v far", m.Key, far)
		}
		if chaotic := l > 0.01; chaotic != (m.Regular == "") {
			t.Errorf("%s parts by %.4f a step, and its row says %q", m.Key, l, m.Regular)
		}
	}
}

// The exponents that are known exactly: a doubling's, a tent's, and the maps that
// are an angle multiplied.
func TestNamedMapsHaveTheKnownExponent(t *testing.T) {
	for key, want := range map[string]struct {
		constants []float32
		exponent  float64
	}{
		"logisticmap":  {[]float32{4, 0}, math.Ln2},
		"chebyshevmap": {[]float32{3, 0}, math.Log(3)},
		"kaplanyorke":  {[]float32{0.2}, math.Ln2},
		"bakermap":     {[]float32{0.8}, math.Ln2},
		"tentmap":      {[]float32{1.5, 0}, math.Log(1.5)},
	} {
		m := NamedMapFor(key)
		was := slices.Clone(m.values)
		copy(m.values, want.constants)
		sys, _ := MapFor(key)
		if l, _ := mapExponent(sys, 400000); math.Abs(l-want.exponent) > 0.02 {
			t.Errorf("%s: %.4f, known to be %.4f", key, l, want.exponent)
		}
		copy(m.values, was)
	}
}

// The Area-Keeping Maps keep area as they open.
func TestAreaKeepingMapsKeepArea(t *testing.T) {
	for _, m := range NamedMaps {
		if m.Set != "keep" {
			continue
		}
		const h = 1e-6
		x, y := 0.31, 0.17
		x1, y1, _ := m.Step(m.values, x+h, y, 0)
		x0, y0, _ := m.Step(m.values, x-h, y, 0)
		x3, y3, _ := m.Step(m.values, x, y+h, 0)
		x2, y2, _ := m.Step(m.values, x, y-h, 0)
		if area := ((x1-x0)*(y3-y2) - (y1-y0)*(x3-x2)) / (4 * h * h); math.Abs(math.Abs(area)-1) > 1e-6 {
			t.Errorf("%s: a piece becomes %v as large", m.Key, area)
		}
	}
}

// The Chaos Game's figures fill the picture, stay in it, and do not go round.
func TestPointFractals(t *testing.T) {
	was := pointFractalKnobs
	defer func() { pointFractalKnobs = was }()
	for i, f := range PointFractals {
		pointFractalKnobs = [3]float32{float32(i), 1, 0}
		m, _ := MapFor(PointFractalKey)
		p, seen, far := m.IC, map[[3]float64]bool{}, 0.0
		cells := map[[2]int]bool{}
		for n := range 200000 {
			x, y, z := m.Step(p[0], p[1], p[2])
			p = [3]float64{x, y, z}
			if n < 200 {
				continue
			}
			far = max(far, math.Abs(x), math.Abs(y), math.Abs(z))
			cells[[2]int{int(100 * (x + 1.1)), int(100 * (y + 1.1))}] = true
			seen[p] = true
		}
		if far < 0.95 || far > 1.05 {
			t.Errorf("%s goes %.3f far", f.Name, far)
		}
		if len(seen) < 190000 {
			t.Errorf("%s has %d places in 200000 steps", f.Name, len(seen))
		}
		if len(cells) < 900 {
			t.Errorf("%s is seen in %d of 40000 cells", f.Name, len(cells))
		}
		for _, knobs := range [][2]float32{{0.5, 0}, {1.1, 0}, {1.1, 90}, {1, 180}} {
			pointFractalKnobs = [3]float32{float32(i), knobs[0], knobs[1]}
			p = m.IC
			for range 20000 {
				x, y, z := m.Step(p[0], p[1], p[2])
				p = [3]float64{x, y, z}
				if !(max(math.Abs(x), math.Abs(y), math.Abs(z)) < 50) {
					t.Fatalf("%s goes away at %v", f.Name, knobs)
				}
			}
		}
	}
}
