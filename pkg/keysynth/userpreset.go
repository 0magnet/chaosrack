package keysynth

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/preset"
)

// The presets a person saves: the Synth bay's settings under a name, in the
// store the Presets module's views are kept in (pkg/preset), under a key of
// their own. A preset's state is its controls as id=value, &-joined.

// UserPresetsKey is where the page and the native rack keep them.
const UserPresetsKey = "wasmstuff-synthpresets"

// UserPresetNameMax is how many characters of a name the PRST display shows.
const UserPresetNameMax = 8

// userPresetPrefix tells a saved preset from a built-in one in the preset
// selector's values, whatever it is called.
const userPresetPrefix = "user:"

// UserPresetOption is the preset selector's value for the saved preset name.
func UserPresetOption(name string) string { return userPresetPrefix + name }

// UserPresetName is the saved preset the selector's value names, and
// whether it names one.
func UserPresetName(option string) (string, bool) { return strings.CutPrefix(option, userPresetPrefix) }

// UserPresetHolds reports whether a saved preset keeps control id: all of
// the synth's but the level, the preset selector itself, BEND, and the two
// FREEZE switches, which say whether there is a frozen outline.
func UserPresetHolds(id string) bool {
	return strings.HasPrefix(id, "syn-") && id != "syn-preset" && id != "syn-frz" && id != "syn-frzb" && id != "syn-bend" &&
		id != "syn-feed" && id != FeedSwitch
}

// UserPresetState is the state of the controls named ids, whose values value
// answers.
func UserPresetState(ids []string, value func(id string) string) string {
	var out []string
	for _, id := range ids {
		if UserPresetHolds(id) {
			out = append(out, id+"="+value(id))
		}
	}
	return strings.Join(out, "&")
}

// UserPresetValues is a state's controls and their values.
func UserPresetValues(state string) map[string]string {
	out := map[string]string{}
	for kv := range strings.SplitSeq(state, "&") {
		if id, v, ok := strings.Cut(kv, "="); ok && UserPresetHolds(id) {
			out[id] = v
		}
	}
	return out
}

// UserPresetSaveName is the name a save goes under: the one asked for, or
// with none the saved preset the selector is on, which is saved over, or the
// first free of "user 1", "user 2" and on.
func UserPresetSaveName(asked, option string, saved preset.List) string {
	name := preset.CleanName(asked)
	if r := []rune(name); len(r) > UserPresetNameMax {
		name = preset.CleanName(string(r[:UserPresetNameMax]))
	}
	if name != "" {
		return name
	}
	if name, ok := UserPresetName(option); ok {
		return name
	}
	for n := 1; ; n++ {
		name = "user " + strconv.Itoa(n)
		if _, taken := saved.Find(name); !taken {
			return name
		}
	}
}
