package attractor

// The audio rack (?models=audio): the models drawn from sound, and the
// modules they use. For a page that plays a stream (?audio=<url>) and offers
// nothing that does not draw it.

// audioRackModels are the models the audio rack offers: the ones whose
// picture is the sound itself.
var audioRackModels = map[string]bool{
	"spectrogram": true, "fvf": true, "recurrence": true, "rta": true, "xfer": true, "waterfall": true, "pitchspiral": true, "shader": true,
	"takens": true, "stereo": true, "polar": true,
	"xy": true,
}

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
func audioRackGroups() []struct {
	Label string
	Keys  []string
} {
	var out []struct {
		Label string
		Keys  []string
	}
	for _, g := range modeGroups {
		var keys []string
		for _, k := range g.Keys {
			if audioRackModels[k] {
				keys = append(keys, k)
			}
		}
		if len(keys) > 0 {
			out = append(out, struct {
				Label string
				Keys  []string
			}{g.Label, keys})
		}
	}
	return out
}
