package attractor

import "strings"

// RackModule describes one module of the rack: which bay it stands in, and where
// there. The packer, the audio rack and every drawing of the rack read it.
type RackModule struct {
	// Title is its header. In lower case it is the key the rack names it by.
	Title   string
	Section string // the bay it belongs in
	// Leads is that it starts a bay, however much room the one before has.
	Leads bool
	// Dragged is that the modules of its bay with it stand as they were last
	// dragged. The others always stand in rackModules' order.
	Dragged bool

	// Heads is that its screen heads a bay, as a model row's does
	// (racksurface.Item's Lead).
	Heads bool
	// InAudioRack is that the audio rack keeps it.
	InAudioRack bool

	// Screen is the id of the picture on it, if any.
	Screen string
}

// Key is what the rack names the module by.
func (m *RackModule) Key() string { return strings.ToLower(m.Title) }

// rackModules are the modules of the rack but for the models' own, bay by bay,
// each bay's in order.
var rackModules = []RackModule{
	// The model's own panel. moduleSection turns secModel into the running
	// model's row.
	{Title: "Equation", Section: secModel, Dragged: true},

	// What places the model on screen, then how it is colored, then the Console,
	// where the model is chosen, in the slot the others leave.
	{Title: "Monitor", Section: secDisplay, Heads: true, Screen: "view-preview", InAudioRack: true},
	{Title: "View", Section: secDisplay, InAudioRack: true},
	{Title: "Grid", Section: secDisplay, InAudioRack: true},
	{Title: "Display", Section: secDisplay, InAudioRack: true},
	{Title: "Layers · Colors", Section: secDisplay, InAudioRack: true},
	{Title: "Console", Section: secDisplay, InAudioRack: true},

	// The capture monitor leads its bay, as it carries a screen. Then the rack
	// itself, and the meters, with Timing, the rack's own, last.
	{Title: "Record", Section: secConsole, Heads: true, Screen: "rec-preview", InAudioRack: true},
	{Title: "Style", Section: secConsole},
	{Title: "Presets", Section: secConsole, InAudioRack: true},
	{Title: "Counter", Section: secConsole},
	{Title: "Distortion", Section: secConsole},
	{Title: "Loudness", Section: secConsole, InAudioRack: true},
	{Title: "Wow & Flutter", Section: secConsole},
	{Title: "Features", Section: secConsole, InAudioRack: true},
	{Title: "Timing", Section: secConsole},

	{Title: "Radio", Section: secRadio, Dragged: true, InAudioRack: true},

	// Everything that makes a signal: each scope beside the generator it starts
	// on, the keyboard's synthesizer, and the instruments.
	{Title: "Scope 1", Section: secGen, Heads: true, Screen: "scope-screen"},
	{Title: "Gen 1", Section: secGen},
	{Title: "Scope 2", Section: secGen, Screen: "scope2-screen"},
	{Title: "Gen 2", Section: secGen},
	{Title: "Scope 3", Section: secGen, Screen: "scope3-screen"},
	{Title: "Gen 3", Section: secGen},
	{Title: "Scope 4", Section: secGen, Screen: "scope4-screen"},
	{Title: "Gen 4", Section: secGen},
	{Title: "Synth", Section: secGen, Leads: true},
	{Title: "String · Stereo", Section: secGen},
	{Title: "Wave · FM · Fan", Section: secGen},
	{Title: "Noise", Section: secGen},
	{Title: "Filter · Tune", Section: secGen},
	{Title: "Amp", Section: secGen},
	{Title: "Keys", Section: secGen, Leads: true, Dragged: true},
	{Title: "Matrix", Section: secGen, Leads: true, Dragged: true},
	{Title: "Player", Section: secGen, Leads: true, Dragged: true},
	{Title: "Drums", Section: secGen, Dragged: true},
	{Title: "Looper", Section: secGen, Leads: true, Dragged: true},
	{Title: "Wander", Section: secGen, Leads: true, Dragged: true},
	{Title: "Voice", Section: secGen, Dragged: true},

	// The Mixer, where every sound goes, beside the Mod matrix, where the rack's
	// signal goes to the controls.
	{Title: "Mixer", Section: secMod},
	{Title: "Mod", Section: secMod},

	// What is done to the sound on its way out, after the bays before so that they
	// keep their numbers.
	{Title: "Effects", Section: secEffects, Dragged: true},
	{Title: "Wobbulator", Section: secEffects, Dragged: true},
}

// modulePlaces are the modules' places in rackModules, by key.
var modulePlaces = func() map[string]int {
	out := make(map[string]int, len(rackModules))
	for i := range rackModules {
		out[rackModules[i].Key()] = i
	}
	return out
}()

// ModuleOf is module key's descriptor, or nil.
func ModuleOf(key string) *RackModule {
	if i, ok := modulePlaces[key]; ok {
		return &rackModules[i]
	}
	return nil
}

// moduleRank is a module's place among those of its bay, or after them all for
// one that stands where it was dragged.
func moduleRank(key string) int {
	if i, ok := modulePlaces[key]; ok && !rackModules[i].Dragged {
		return i
	}
	return len(rackModules)
}

// moduleLeads reports whether module key starts a bay.
func moduleLeads(key string) bool {
	m := ModuleOf(key)
	return m != nil && m.Leads
}

// moduleHeads reports whether module key's screen heads a bay.
func moduleHeads(key string) bool {
	m := ModuleOf(key)
	return m != nil && m.Heads
}

// moduleOfModel reports whether module key is the running model's own.
func moduleOfModel(key string) bool {
	m := ModuleOf(key)
	return m != nil && m.Section == secModel
}
