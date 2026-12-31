package attractor

import (
	"maps"
	"sync"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// settingNames are what a P-unit's setting display says for each position,
// by selector id, where an option's own name is longer than a display holds
// (bankValChars). The list (ledPick) still has the full names. Not
// paramRingLabels: those are printed round a dial, and held to its limits.
var settingNames = map[string][]string{
	"bg-visual":       {"off", "spectro", "xy scope", "terminal", "anim", "desk", "shader", "video", "ruttetra", "water"},
	"skin-visual":     {"off", "spectro", "terminal", "anim", "desk", "shader", "video"},
	"gradient-colors": {"2-color", "3-color", "hue", "heat", "blue", "gray", "turbo", "viridis", "magma", "diverge"},
}

// Setting is a control whose positions have names: the names, as its list has
// them, and what its display says instead where they are too long, or nil.
type Setting struct {
	Names, Short []string
}

// SettingOf are the names of control id's positions. A model's named dials are
// kept as numbers, the position's, so a front end without the page has their
// names from here. Names is nil where the control has its own (a selector's).
func SettingOf(id string) Setting { return settingsByID()[id] }

var settingsByID = sync.OnceValue(func() map[string]Setting {
	out := map[string]Setting{}
	for id, short := range maps.All(settingNames) {
		out[id] = Setting{Short: short}
	}
	for _, m := range modelsByKey {
		for _, k := range m.Knobs {
			if k.Names != nil {
				out[k.ID] = Setting{k.Names, k.Ring}
			}
		}
	}
	for _, mode := range dynamics.ParamModes() {
		for _, p := range dynamics.Params(mode) {
			if names, ring := dynamics.ParamNames(p.ID); names != nil {
				out[p.ID] = Setting{names, ring}
			}
		}
	}
	for _, k := range dynamics.Keys() {
		out[k+dynamics.IntegratorSuffix] = Setting{Names: dynamics.IntegratorNames}
	}
	return out
})

// Reading is what the setting's display says at position at, cut to its length.
func (s Setting) Reading(at int) string {
	from := s.Short
	if from == nil {
		from = s.Names
	}
	if at < 0 || at >= len(from) {
		return ""
	}
	if name := []rune(from[at]); len(name) > bankValChars {
		return string(name[:bankValChars])
	}
	return from[at]
}
