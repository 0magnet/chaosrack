package attractor

import "strconv"

// The rack's inputs: the Video bay's channels, chosen one at a time for the knobs, with
// any model on the scene. On one, bay 1 has its SOURCE and the knobs of the model on it,
// the View turns that model, and the Monitor beside it shows it alone.

// InputSelect is the knob under that Monitor.
const InputSelect = "input-select"

// InputScene is its position for what is on the scene, which all others come before.
const InputScene = "scene"

var inputControl = ControlDesc{ID: InputSelect, Label: "input", IsSelect: true, SelectDef: InputScene, Options: func() []ControlOption {
	out := []ControlOption{{Value: InputScene, Text: InputScene}}
	for i := range VideoChannels {
		out = append(out, ControlOption{Value: InputText(i), Text: InputText(i)})
	}
	return out
}()}

// InputControl reports whether id is that knob.
func InputControl(id string) bool { return id == InputSelect }

// InputOptions are its positions.
func InputOptions() []ControlOption { return inputControl.Options }

// InputAt is the channel, from 0, that it has at value, or -1 on the scene.
func InputAt(value string) int {
	if n, err := strconv.Atoi(value); err == nil && n >= 1 && n <= VideoChannels {
		return n - 1
	}
	return -1
}

// InputText is its position for channel at, from 0, or for the scene.
func InputText(at int) string {
	if at < 0 || at >= VideoChannels {
		return InputScene
	}
	return strconv.Itoa(at + 1)
}

// InputAlone reports whether the bank is an input's and has nothing of model, which is on
// the scene and shows none.
func InputAlone(model string, at int) bool { return at >= 0 && !BankSourced(model) }

// InputPageShift is how far the pages of such a bank are from the model's own, on the
// cells that say which page they are of.
const InputPageShift = 100

// InnerKnobs reports whether the View and the bank have the model inside: the hand on the
// scene does (InsideHanded), or it is on the input at the knobs.
func InnerKnobs(model string, inside bool, layer string, input int) bool {
	return InsideHanded(model, inside, layer) || inside && InputAlone(model, input)
}
