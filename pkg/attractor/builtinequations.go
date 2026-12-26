package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// The "Edit equations" seeds: parseable (explicit-operator) forms of the
// built-in systems, each in its model's descriptor (modelflows.go). Untagged
// so the native guard in chaos_test.go can compare each seed against the
// mode's actual vector field — transcription drift here used to be invisible
// (the sprott seed kept pre-fix periodic parameters, and aizawa/dadras used a
// parameter named e, which the engine reads as Euler's constant). Note: e /
// pi / tau are RESERVED constant names — never use them as a parameter in a
// seed.

type builtinEq struct {
	eq     [4]string
	params map[string]float32
	useW   bool
	dt     float32
}

// kind is what mode's equations are read as.
func (builtinEq) kind(mode string) CustomKind {
	if dynamics.IsMap(mode) {
		return CustomMap
	}
	return CustomFlow
}

// builtinEquations are the seeds by mode. Not every mode is here; missing
// ones fall back to the default template.
var builtinEquations = func() map[string]builtinEq {
	out := map[string]builtinEq{}
	for k, m := range modelsByKey {
		if m.Equations.eq[0] != "" {
			out[k] = m.Equations
		}
	}
	return out
}()
