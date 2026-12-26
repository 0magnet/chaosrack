package rackhost

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// customLink is what a link says of the Custom model: its equations, their
// constants and step, and whether they are a map, a surface or a flow.
type customLink struct {
	equations string // as the link spells them, a semicolon between two
	kind      attractor.CustomKind
	knobs     [][2]string // control id and value
	constants [][2]string // the same, of what the equations name
	ranges    [][2]string // the same, of a shape's ranges, which have knobs then
}

// kindRead is one of the kinds' own keys.
func (l *customLink) kindRead(k attractor.CustomKind, v string) {
	if v == "1" {
		l.kind = k
	} else if l.kind == k {
		l.kind = attractor.CustomFlow
	}
}

// read takes key k of a link with its value, still escaped, and reports
// whether it is one of Custom's.
func (l *customLink) read(k, v string) bool {
	switch k {
	case "eq":
		l.equations = v
	case "cit":
		l.kindRead(attractor.CustomMap, v)
	case "csf":
		l.kindRead(attractor.CustomSurface, v)
	case "csh":
		l.kindRead(attractor.CustomShape, v)
	case "cex":
		l.knobs = append(l.knobs, [2]string{"custom-extent", v})
	case "cdt":
		l.knobs = append(l.knobs, [2]string{"custom-dt", v})
	case "crk":
		l.knobs = append(l.knobs, [2]string{"custom-int-select", v})
	default:
		for _, s := range attractor.ShapeKnobs {
			if s.LinkKey == k {
				l.ranges = append(l.ranges, [2]string{s.ID, v})
				return true
			}
		}
		name, constant := strings.CutPrefix(k, "cp.")
		if constant {
			l.constants = append(l.constants, [2]string{"custom-" + name, v})
		}
		return constant
	}
	return true
}

// linkNumberSet turns a knob of the Custom model to v, past the knob's ends if
// it says so: the Lorenz system's rho is 28 and the knobs of typed equations stop
// at 10. Called with r.mu held.
func (r *Rack) linkNumberSet(id, v string) {
	n, err := finiteParse(v, 32)
	if j, ok := r.byID[id]; ok && err == nil {
		r.ctls[j].Value = strconv.FormatFloat(n, 'g', -1, 32)
		r.turn(&r.ctls[j])
	}
}

// linkCustomSet puts the Custom model where a link says: the equations before
// their constants, which have no knobs until then.
func (r *Rack) linkCustomSet(l customLink) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.model() != "custom" {
		return
	}
	if l.equations != "" {
		r.custom.KindsForget()
		eqs := strings.Split(l.equations, ";")
		for i, eq := range eqs[:min(len(eqs), 4)] {
			eq = attractor.LinkTextUnescape(eq)
			r.custom.SetEquation(i, eq)
			if j, ok := r.byID["custom-eq-"+strconv.Itoa(i)]; ok {
				r.ctls[j].Value = eq
			}
		}
		r.params.Use(func() { r.custom.SetFlavor(false, false, len(eqs) > 3) })
		r.customKindSet(l.kind)
	}
	if l.kind == attractor.CustomShape { // a range that a link leaves out is once round
		for _, k := range attractor.ShapeKnobs {
			r.linkNumberSet(k.ID, strconv.FormatFloat(float64(k.Def), 'g', -1, 32))
		}
	}
	for _, kv := range l.knobs {
		_ = r.set(kv[0], kv[1]) //nolint:errcheck // what a knob cannot take, it does not
	}
	for _, kv := range append(l.ranges, l.constants...) {
		r.linkNumberSet(kv[0], kv[1])
	}
	r.customKnobs()
	r.refigure.Store(true)
	r.showModelSwitches(r.model())
}
