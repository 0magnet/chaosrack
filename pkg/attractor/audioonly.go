package attractor

// The audio rack (?models=audio): the models drawn from sound, and the
// modules they use. For a page that plays a stream (?audio=<url>) and offers
// nothing that does not draw it.

// audioRackModel reports whether the audio rack offers mode: the models whose
// picture is the sound itself.
func audioRackModel(mode string) bool { return ModelOf(mode).Sound }

// audioRackStartModel is the model the audio rack starts on.
const audioRackStartModel = "spectrogram"

// audioRackModules are the modules the audio rack keeps, by header: the
// models and their bank, how the picture is drawn, the console, saving and
// recording, and the meters that read a program rather than a test signal.
// The generators, the synth, the scopes, the Mixer and the Mod matrix are
// what makes or routes a signal, and the stream is the signal.
var audioRackModules = map[string]bool{ //nolint:unused // only the js build has a panel
	"visual": true, "visual · model": true,
	"monitor": true, "view": true, "grid": true, "display": true, "layers · colors": true,
	"console": true, "record": true, "presets": true,
	"loudness": true, "features": true, "radio": true,
}

// audioRackGroups is modeGroups with only the audio rack's models, and the
// groups left empty dropped.
func audioRackGroups() (out []modeGroup) {
	for _, g := range modeGroups {
		var keys []string
		for _, k := range g.Keys {
			if audioRackModel(k) {
				keys = append(keys, k)
			}
		}
		if len(keys) > 0 {
			out = append(out, modeGroup{g.Label, keys})
		}
	}
	return out
}
