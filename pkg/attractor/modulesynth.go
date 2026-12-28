package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// The Synth bay's modules: the parts of the keyboard's engine (pkg/keysynth),
// left to right, and in a row over the keys what plays on every note at once.
// The piano is the default, so it is what every knob's reset returns to.

var moduleSynth = RackModule{
	Title: "Synth", Section: secGen, Page: "synth", Leads: true, ID: "synth-synth", Doc: "synth-synth",
	Cells: []ControlDesc{
		{ID: "syn-preset", Label: "prst", IsSelect: true, SelectDef: "piano", OptionShown: true, PermaKey: "yz", Options: synthPresetOptions()},
		{ID: "keys-lvl", Label: "lvl", Max: 100, Step: 1, Def: 80, PermaKey: "kl"},
		{ID: "syn-rstk", Label: "rstk", IsSelect: true, SelectDef: keysynth.RestrikePiano, PermaKey: "yrs", Options: controlOptions(keysynth.RestrikeModes, nil)},
	},
}

var moduleString = RackModule{
	Title: "String · Stereo", Section: secGen, Page: "synth", ID: "synth-string", Doc: "synth-string",
	Cells: []ControlDesc{
		{ID: "syn-str", Label: "str", Max: 1, Step: 0.01, Def: 1, PermaKey: "ys",
			Inner: &ControlDesc{ID: "syn-body", Label: "body", IsSelect: true, SelectDef: keysynth.BodyString, PermaKey: "yby", Options: controlOptions(keysynth.Bodies, nil)}},
		{ID: "syn-part", Label: "part", Min: 1, Max: 16, Step: 1, Def: 12, PermaKey: "yp"},
		{ID: "syn-tilt", Label: "tilt", Min: 0.3, Max: 3, Step: 0.05, Def: 1.15, PermaKey: "yt"},
		{ID: "syn-inhm", Label: "inhm", Max: 20, Step: 0.1, Def: 2.5, PermaKey: "yi"},
		{ID: "syn-strk", Label: "strk", Max: 0.5, Step: 0.005, Def: 0.125, PermaKey: "yk"},
		{ID: "syn-uni", Label: "uni", Max: 5, Step: 0.1, Def: 0.6, PermaKey: "yu"},
		{ID: "syn-damp", Label: "damp", Max: 2, Step: 0.05, Def: 0.45, PermaKey: "yd"},
		{ID: "syn-chor", Label: "chor", Max: 1, Step: 0.01, PermaKey: "ych",
			Inner: &ControlDesc{ID: "syn-crat", Label: "rate", Min: 0.05, Max: 3, Step: 0.05, Def: 0.4, PermaKey: "ycr"}},
		{ID: "syn-pan", Label: "pan", Max: 1, Step: 0.01, PermaKey: "ypn",
			Inner: &ControlDesc{ID: "syn-prat", Label: "rate", Min: 0.01, Max: 1, Step: 0.01, Def: 0.1, PermaKey: "ypr"}},
	},
}

var moduleWave = RackModule{
	Title: "Wave · FM · Fan", Section: secGen, Page: "synth", ID: "synth-wave", Doc: "synth-wave",
	Cells: []ControlDesc{
		{ID: "syn-shape", Label: "shp", IsSelect: true, SelectDef: "sine", PermaKey: "yw",
			Options: controlOptions(
				[]string{"sine", "triangle", "square", "sawtooth", "organ", "noise", keysynth.ShapeOutline, keysynth.ShapeFrozen},
				[]string{"sine", "tri", "sqr", "saw", "org", "nse", "outl", "frzn"})},
		{ID: "syn-wave", Label: "wave", Max: 1, Step: 0.01, PermaKey: "yv",
			Inner: &ControlDesc{ID: "syn-mrph", Label: "morph", Max: 1, Step: 0.01, PermaKey: "ymph"}},
		{ID: "syn-wav2", Label: "wav2", Max: 1, Step: 0.01, PermaKey: "ywb"},
		{ID: "syn-det2", Label: "det2", Min: -1200, Max: 1200, Step: 1, Def: 7, PermaKey: "ydb", Signed: true},
		{ID: "syn-fm", Label: "fm", Max: 1, Step: 0.01, PermaKey: "yf"},
		{ID: "syn-rato", Label: "rato", Min: 0.5, Max: 16, Step: 0.5, Def: 1, PermaKey: "yr"},
		{ID: "syn-indx", Label: "indx", Max: 10, Step: 0.1, Def: 2.6, PermaKey: "yx"},
		{ID: "syn-idec", Label: "idec", Min: 0.01, Max: 3, Step: 0.01, Def: 0.3, PermaKey: "ye"},
		{ID: "syn-fan", Label: "fan", Max: 1, Step: 0.01, PermaKey: "yfn"},
	},
}

var moduleNoise = RackModule{
	Title: "Noise", Section: secGen, Page: "synth", ID: "synth-noise", Doc: "synth-noise",
	Cells: []ControlDesc{
		{ID: "syn-nse", Label: "nse", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "yn"},
		{ID: "syn-tone", Label: "tone", Min: 1, Max: 16, Step: 0.5, Def: 4, PermaKey: "yo"},
		{ID: "syn-ndec", Label: "ndec", Min: 0.002, Max: 0.2, Step: 0.001, Def: 0.008, PermaKey: "yc"},
	},
}

var moduleFilter = RackModule{
	Title: "Filter · Tune", Section: secGen, Page: "synth", ID: "synth-filter", Doc: "synth-filter",
	Cells: []ControlDesc{
		{ID: "syn-brgt", Label: "brgt", Min: 1, Max: 48, Step: 0.5, Def: 48, PermaKey: "yb"},
		{ID: "syn-dark", Label: "dark", Min: 1, Max: 48, Step: 0.5, Def: 48, PermaKey: "yg"},
		{ID: "syn-fdec", Label: "fdec", Min: 0.01, Max: 5, Step: 0.01, Def: 0.5, PermaKey: "yh"},
		{ID: "syn-reso", Label: "reso", Min: 0.1, Max: 12, Step: 0.1, Def: 0.7, PermaKey: "yq"},
		{ID: "syn-tune", Label: "tune", Max: 1, Step: 0.01, PermaKey: "ytn"},
		{ID: "syn-scal", Label: "scal", IsSelect: true, SelectDef: keysynth.TuningJust5, PermaKey: "ysc", Options: controlOptions(keysynth.TuningScales, nil),
			Inner: &ControlDesc{ID: "syn-root", Label: "root", IsSelect: true, SelectDef: keysynth.TuningChord, PermaKey: "yrt", Options: synthRootOptions()}},
	},
}

var moduleAmp = RackModule{
	Title: "Amp", Section: secGen, Page: "synth", ID: "synth-amp", Doc: "synth-amp",
	Cells: []ControlDesc{
		{ID: "syn-atk", Label: "atk", Min: 0.001, Max: 1, Step: 0.001, Def: 0.002, PermaKey: "ya"},
		{ID: "syn-dec", Label: "dec", Min: 0.05, Max: 10, Step: 0.05, Def: 3.2, PermaKey: "yy"},
		{ID: "syn-ktrk", Label: "ktrk", Max: 2, Step: 0.05, Def: 1, PermaKey: "yj"},
		{ID: "syn-sus", Label: "sus", Max: 1, Step: 0.01, PermaKey: "yl"},
		{ID: "syn-rel", Label: "rel", Min: 0.01, Max: 3, Step: 0.01, Def: 0.25, PermaKey: "ym"},
		{ID: "syn-phas", Label: "phas", Max: 360, Step: 1, PermaKey: "yph"},
	},
}

// moduleKeys is the keyboard, in the panel's markup but for the row of cells
// over its keys.
var moduleKeys = RackModule{
	Title: "Keys", Section: secGen, Page: "play", Leads: true, Dragged: true,
	Cells: []ControlDesc{
		{ID: "syn-arp", Label: "arp", IsSelect: true, SelectDef: keysynth.ArpOff, PermaKey: "yam", Options: controlOptions(keysynth.ArpModes, nil)},
		{ID: "syn-arpr", Label: "div", IsSelect: true, SelectDef: keysynth.ArpRateSixteenths, PermaKey: "yar", Options: controlOptions(keysynth.ArpRates, nil)},
		{ID: "syn-arpo", Label: "oct", IsSelect: true, SelectDef: "1", PermaKey: "yao", Options: controlOptions([]string{"1", "2", "3", "4"}, nil)},
		{ID: "syn-lfor", Label: "lfo", Min: 0.05, Max: 20, Step: 0.05, Def: 5, PermaKey: "ylr"},
		{ID: "syn-lfod", Label: "dpth", Max: 1, Step: 0.01, PermaKey: "yld"},
		{ID: "syn-lfow", Label: "lwav", IsSelect: true, SelectDef: "sine", PermaKey: "ylw",
			Options: controlOptions([]string{"sine", "triangle", "square", "sawtooth"}, []string{"sine", "tri", "sqr", "saw"})},
		{ID: "syn-lfot", Label: "dest", IsSelect: true, SelectDef: keysynth.LFODestPitch, PermaKey: "ylt", Options: controlOptions(keysynth.LFODests, keysynth.LFODestLabels)},
		{ID: "syn-etim", Label: "time", Min: 0.02, Max: 1.5, Step: 0.01, Def: 0.3, PermaKey: "yet"},
		{ID: "syn-efbk", Label: "fbk", Max: 0.95, Step: 0.01, Def: 0.35, PermaKey: "yef"},
		{ID: "syn-echo", Label: "echo", Max: 1, Step: 0.01, PermaKey: "yec"},
		{ID: "syn-vsiz", Label: "size", Min: 0.3, Max: 6, Step: 0.1, Def: 1.8, PermaKey: "yvs"},
		{ID: "syn-verb", Label: "verb", Max: 1, Step: 0.01, PermaKey: "yvb"},
	},
}

// synthPresetOptions are the built-in presets.
func synthPresetOptions() []ControlOption {
	out := make([]ControlOption, len(keysynth.Presets))
	for i, p := range keysynth.Presets {
		out[i] = ControlOption{Value: p.Name, Text: p.Text}
	}
	return out
}

// synthRootOptions are ROOT's positions: the chord, then the keys by name.
func synthRootOptions() []ControlOption {
	out := controlOptions(keysynth.TuningRoots, nil)
	out[0].Text = "chrd"
	for i := range out[1:] {
		out[i+1].Text = noteNames[i]
		out[i+1].Doc, out[i+1].DocWords = "syn-root-key", []string{"key", noteNames[i]}
	}
	return out
}

// noteNames are the twelve notes, from C.
var noteNames = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
