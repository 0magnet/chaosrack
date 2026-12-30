package attractor

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Every model inside has knobs with ids, keys and ranges of their own, none of which is
// a control of the Inside module.
func TestInsideKnobsAreApartFromTheRacks(t *testing.T) {
	for _, model := range InsideModels("") {
		keys := map[string]bool{}
		for _, k := range InsideKnobs(model) {
			of := InsideKnobOf(k.ID)
			if of == "" || InsideControl(k.ID) || ModuleControl(k.ID) != nil {
				t.Errorf("%s: %q is no knob of a model inside", model, k.ID)
			}
			if !strings.HasSuffix(of, dynamics.IntegratorSuffix) && !slices.ContainsFunc(ModelParams(model), func(p ModelParam) bool { return p.ID == of }) {
				t.Errorf("%s has no %q", model, of)
			}
			key := InsideKnobKey(model, k.ID)
			if keys[key] || !strings.HasPrefix(key, InsideKnobLink) || LookPartOf(key) != LookPartPicture {
				t.Errorf("%s: link key %q", model, key)
			}
			keys[key] = true
		}
	}
	if InsideKnobs(modelSpectrogram.Key) != nil {
		t.Error("the spectrogram inside has knobs beside the rack's")
	}
	if InsideKnobs("bogus") != nil {
		t.Error("no model has knobs")
	}
}

// A flow inside has its constants and its integrator, and not HOLD and LOOP.
func TestInsideKnobsOfAFlow(t *testing.T) {
	var ids []string
	for _, k := range InsideKnobs("lorenz") {
		ids = append(ids, k.ID)
	}
	if !slices.Contains(ids, "inside-lorenz-r") || !slices.Contains(ids, "inside-lorenz-intg") || slices.Contains(ids, "inside-lorenz-hold") {
		t.Errorf("Lorenz inside has %v", ids)
	}
	for _, k := range InsideKnobRoutes("lorenz").Knobs {
		if strings.HasSuffix(k.ID, "-intg") {
			t.Error("a route can turn the integrator")
		}
	}
}
