package attractor

import (
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The knobs of the model inside: values of its own, apart from the rack's knobs of the
// same model. Each is a control by the id of the rack's with InsideKnobPrefix before it,
// and is in a link by its name after InsideKnobLink.

// InsideKnobPrefix is before the id of such a knob, and InsideKnobLink before its link key.
const (
	InsideKnobPrefix = "inside-"
	InsideKnobLink   = "ip."
)

// insideKnobsUnplaced are knobs that another knob's buttons set, and have no position.
var insideKnobsUnplaced = []string{"globe-par", "globe-rev"}

// InsideKnobs are the knobs of model as the picture: a flow's constants and its
// integrator, not HOLD and LOOP, which are of the run on the screen. The spectrogram has
// none of its own: the rack has one analysis, whose knobs are at hand under every model.
func InsideKnobs(model string) []ModelKnob {
	if !InsideStands(model) || InsideKnobsShared(model) {
		return nil
	}
	knobs := slices.Clone(ModelOf(model).Knobs)
	for _, p := range dynamics.Params(model) {
		if _, steers := dynamics.SteerParam(p.ID); steers {
			continue
		}
		names, ring := dynamics.ParamNames(p.ID)
		knobs = append(knobs, ModelKnob{ID: p.ID, Label: p.Label, Def: p.Def, Min: p.Min, Max: p.Max, Step: p.Step, Names: names, Ring: ring})
	}
	for i := range knobs {
		knobs[i].ID = InsideKnobPrefix + knobs[i].ID
	}
	return knobs
}

// InsideKnobPlaced reports whether knob id of the model inside has a position.
func InsideKnobPlaced(id string) bool {
	return !slices.Contains(insideKnobsUnplaced, InsideKnobOf(id))
}

// InsideKnobOf is the rack's knob that id is the model inside's of, or "".
func InsideKnobOf(id string) string {
	of, one := strings.CutPrefix(id, InsideKnobPrefix)
	if !one || InsideControl(id) {
		return ""
	}
	return of
}

// InsideKnobKey is the link key of knob id of model inside.
func InsideKnobKey(model, id string) string {
	return InsideKnobLink + strings.TrimPrefix(InsideKnobOf(id), model+"-")
}

// InsideKnobRoutes are those a route of the Mod matrix can turn, as it can the rack's of
// the model: not the integrator.
func InsideKnobRoutes(model string) EffectRoutes {
	out := EffectRoutes{Switch: BankSource, On: videodeck.BandModel}
	for _, k := range InsideKnobs(model) {
		if strings.HasSuffix(k.ID, dynamics.IntegratorSuffix) {
			continue
		}
		k.Label = "in " + k.Label
		out.Knobs = append(out.Knobs, k)
	}
	return out
}

// InsideKnobSets is what a button of the rack's knob sets, for the model inside's.
func InsideKnobSets(sets [][]string) (out [][]string) {
	for _, s := range sets {
		var to []string
		for _, kv := range s {
			to = append(to, InsideKnobPrefix+kv)
		}
		out = append(out, to)
	}
	return out
}

// InsideCategory is the category of the MODEL knob that model inside is of, or "".
func InsideCategory(model string) string {
	for _, g := range InsideGroups {
		if slices.Contains(g.Models, model) {
			return g.Label
		}
	}
	return ""
}
