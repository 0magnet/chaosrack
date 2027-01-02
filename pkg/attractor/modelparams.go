package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// A model's parameters as a rack without the page names them: in the order
// the page lists them (attractorParams), with the labels its knobs carry.
// The Mod matrix's rows are a model's parameters in this order, so a native
// rack needs it; the ranges are the controls' own. The flows' come from
// pkg/dynamics, as the page's do; the rest are here, held to the page's
// tables by a test.

// ModelParam is one of a model's parameters: its control and its label.
type ModelParam struct{ ID, Label string }

// ModelUnrouted reports whether the parameter id of model has no row in the Mod matrix,
// which has room for 18 and has the model inside's after the model's own.
func ModelUnrouted(model, id string) bool {
	for _, k := range ModelOf(model).Knobs {
		if k.ID == id {
			return k.Unrouted
		}
	}
	return false
}

// ModelParams are model's parameters in the page's order; Custom's are
// whatever its equations name, and are not here.
func ModelParams(model string) (out []ModelParam) {
	for _, k := range ModelOf(model).Knobs {
		out = append(out, ModelParam{k.ID, k.Label})
	}
	for _, p := range dynamics.Constants(model) {
		out = append(out, ModelParam{p.ID, p.Label})
	}
	return out
}
