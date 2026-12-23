package rackhost

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// customLink is what a link says of the Custom model: its equations, their
// constants and step, and whether they are a map, a surface or a flow.
type customLink struct {
	equations        string // as the link spells them, a semicolon between two
	iterate, surface bool
	knobs            [][2]string // control id and value
	constants        [][2]string // the same, of what the equations name
}

// read takes key k of a link with its value, still escaped, and reports
// whether it is one of Custom's.
func (l *customLink) read(k, v string) bool {
	switch k {
	case "eq":
		l.equations = v
	case "cit":
		l.iterate = v == "1"
	case "csf":
		l.surface = v == "1"
	case "cex":
		l.knobs = append(l.knobs, [2]string{"custom-extent", v})
	case "cdt":
		l.knobs = append(l.knobs, [2]string{"custom-dt", v})
	case "crk":
		l.knobs = append(l.knobs, [2]string{"custom-int-select", v})
	default:
		name, constant := strings.CutPrefix(k, "cp.")
		if constant {
			l.constants = append(l.constants, [2]string{"custom-" + name, v})
		}
		return constant
	}
	return true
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
		eqs := strings.Split(l.equations, ";")
		for i, eq := range eqs[:min(len(eqs), 4)] {
			eq = attractor.LinkTextUnescape(eq)
			r.custom.SetEquation(i, eq)
			if j, ok := r.byID["custom-eq-"+strconv.Itoa(i)]; ok {
				r.ctls[j].Value = eq
			}
		}
		r.params.Use(func() {
			r.custom.SetFlavor(l.iterate, l.surface && !l.iterate, len(eqs) > 3)
		})
		r.customControls()
	}
	for _, kv := range l.knobs {
		_ = r.set(kv[0], kv[1]) //nolint:errcheck // what a knob cannot take, it does not
	}
	for _, kv := range l.constants {
		v, err := finiteParse(kv[1], 32)
		if j, ok := r.byID[kv[0]]; ok && err == nil {
			// Past the knob's ends if it says so: the Lorenz system's rho is
			// 28 and the knobs of typed equations stop at 10.
			r.ctls[j].Value = strconv.FormatFloat(v, 'g', -1, 32)
			r.turn(&r.ctls[j])
		}
	}
	r.customKnobs()
	r.refigure.Store(true)
	r.showModelSwitches(r.model())
}
