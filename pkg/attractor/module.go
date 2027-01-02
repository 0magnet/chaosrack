package attractor

import (
	"cmp"
	"slices"
	"strings"
	"sync"
)

// RackModule describes one module of the rack: where it stands and, for a module
// the page builds from here (moduleface_js.go), what is on it. The page, the
// native rack, links, Reset All, the packer and the module pages read it, so a
// module is described here and nowhere else. AGENTS.md has the steps for adding
// one. What its controls do is the page's (modulePages) and pkg/rackhost's.
type RackModule struct {
	// Title is its header. In lower case it is the key the rack names it by.
	Title   string
	Section string // the bay it belongs in
	Page    string // the page of docs/modules it is on (pkg/uitool)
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

	// ID is its element's id, and Doc its entry in the manual. A module without
	// an ID is in the panel's markup (panelhtml_js.go) or is built by code of
	// its own.
	ID, Doc string
	// Standard is that its cells are the standard cell of the bank (standardCell).
	Standard bool
	// Cells are its knobs and selectors, three to a column.
	Cells []ControlDesc
	// Screens are pictures side by side over its cells, which then stand in one row,
	// screenCells of them under each. Screen is one between its columns, over its
	// Switches and Presses.
	Screens []ModuleScreen
	Screen  ModuleScreen
	// Presses are buttons that work as they go down.
	Switches []ModuleSwitch
	Presses  []ModulePress
}

// ModuleScreen is a module's screen, none without an ID.
type ModuleScreen struct {
	ID    string
	After int    // how many of the module's cells come before it
	Class string // what the stylesheet sizes its column by, beside screen-body
	Cells int    // how many cells it is wide over a row of them, 0 for screenCells
}

// ModuleSwitch is a switch on a module.
type ModuleSwitch struct {
	ID, Label string
	LinkKey   string // none for one no link carries
	Doc       string // its entry in the manual where that is not its ID's
	FirstOn   bool   // on in a rack as it starts, where the others are off
	Kept      bool   // Reset All leaves it as it is
	// Unseen is that the panel has no part for it: links, scenes and scripts name
	// by it what a knob does now (effectpanel.go).
	Unseen bool
	// Cell is its place among the cells, from 1, with one to itself, or 0 under
	// the screen.
	Cell int
}

// ModulePress is a button on a module.
type ModulePress struct{ ID, Label string }

// Key is what the rack names the module by.
func (m *RackModule) Key() string { return strings.ToLower(m.Title) }

// screenCells is how many cells wide one of a row of screens is, if it does not say.
const screenCells = 4

// wide is how many cells s is wide in a row of screens.
func (s ModuleScreen) wide() int { return cmp.Or(s.Cells, screenCells) }

// screensWide is how many cells wide the module's row of screens is.
func (m *RackModule) screensWide() (wide int) {
	for _, s := range m.Screens {
		wide += s.wide()
	}
	return wide
}

// ScreenFeet yields the controls right under the module's screens, each with its
// screen's id, which is how a native rack tells one screen of the panel's picture from
// another.
func (m *RackModule) ScreenFeet(yield func(foot, screen string) bool) {
	cells := m.Cells
	for _, s := range m.Screens {
		under := min(s.wide(), len(cells))
		for i := range cells[:under] {
			if !yield(cells[i].ID, s.ID) {
				return
			}
		}
		cells = cells[under:]
	}
	switch {
	case m.Screen.ID == "":
	case len(m.Switches) > 0:
		yield(m.Switches[0].ID, m.Screen.ID)
	case len(m.Presses) > 0:
		yield(m.Presses[0].ID, m.Screen.ID)
	}
}

// Controls yields the module's knobs and selectors, the inner ones after the ones
// they are in.
func (m *RackModule) Controls(yield func(*ControlDesc) bool) {
	for i := range m.Cells {
		for d := &m.Cells[i]; d != nil; d = d.Inner {
			if !yield(d) {
				return
			}
		}
	}
}

// control is the module's knob or selector id, or nil.
func (m *RackModule) control(id string) *ControlDesc {
	for d := range m.Controls {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// Has reports whether id is one of the module's knobs, selectors and switches.
func (m *RackModule) Has(id string) bool {
	return m.control(id) != nil || slices.ContainsFunc(m.Switches, func(s ModuleSwitch) bool { return s.ID == id })
}

// rackModules are the modules of the rack but for the models' own, bay by bay,
// each bay's in order.
var rackModules = []RackModule{
	// The model's own panel. moduleSection turns secModel into the running
	// model's row.
	{Title: "Equation", Section: secModel, Page: "model", Dragged: true},

	// What places the model on screen, then how it is colored, then the Console,
	// where the model is chosen, in the slot the others leave.
	{Title: "Monitor", Section: secDisplay, Page: "display", Heads: true, Screen: ModuleScreen{ID: "view-preview"}, InAudioRack: true},
	{Title: "View", Section: secDisplay, Page: "display", InAudioRack: true},
	{Title: "Grid", Section: secDisplay, Page: "display", InAudioRack: true},
	{Title: "Display", Section: secDisplay, Page: "display", InAudioRack: true},
	{Title: "Layers · Colors", Section: secDisplay, Page: "display", InAudioRack: true},
	{Title: "Console", Section: secDisplay, Page: "display", InAudioRack: true},

	// The capture monitor leads its bay, as it carries a screen. Then the rack
	// itself, and the meters, with Timing, the rack's own, last.
	moduleLooks,
	{Title: "Record", Section: secConsole, Page: "record-and-measure", Heads: true, Screen: ModuleScreen{ID: "rec-preview"}, InAudioRack: true},
	{Title: "Style", Section: secConsole, Page: "record-and-measure"},
	{Title: "Presets", Section: secConsole, Page: "record-and-measure", InAudioRack: true},
	{Title: "Counter", Section: secConsole, Page: "record-and-measure"},
	{Title: "Distortion", Section: secConsole, Page: "record-and-measure"},
	{Title: "Loudness", Section: secConsole, Page: "record-and-measure", InAudioRack: true},
	{Title: "Wow & Flutter", Section: secConsole, Page: "record-and-measure"},
	{Title: "Features", Section: secConsole, Page: "record-and-measure", InAudioRack: true},
	{Title: "Timing", Section: secConsole, Page: "record-and-measure"},

	// Everything that makes a signal: each scope beside the generator it starts
	// on, the keyboard's synthesizer, and the instruments.
	{Title: "Scope 1", Section: secGen, Page: "scopes-and-generators", Heads: true, Screen: ModuleScreen{ID: "scope-screen"}},
	{Title: "Gen 1", Section: secGen, Page: "scopes-and-generators"},
	{Title: "Scope 2", Section: secGen, Page: "scopes-and-generators", Screen: ModuleScreen{ID: "scope2-screen"}},
	{Title: "Gen 2", Section: secGen, Page: "scopes-and-generators"},
	{Title: "Scope 3", Section: secGen, Page: "scopes-and-generators", Screen: ModuleScreen{ID: "scope3-screen"}},
	{Title: "Gen 3", Section: secGen, Page: "scopes-and-generators"},
	{Title: "Scope 4", Section: secGen, Page: "scopes-and-generators", Screen: ModuleScreen{ID: "scope4-screen"}},
	{Title: "Gen 4", Section: secGen, Page: "scopes-and-generators"},
	moduleSynth,
	moduleString,
	moduleWave,
	moduleNoise,
	moduleFilter,
	moduleAmp,
	moduleKeys,
	{Title: "Matrix", Section: secGen, Page: "play", Leads: true, Dragged: true},
	modulePlayer,
	moduleDrums,
	moduleLooper,
	moduleWander,
	moduleVoice,

	// The Mixer, where every sound goes, beside the Mod matrix, where the rack's
	// signal goes to the controls.
	{Title: "Mixer", Section: secMod, Page: "mix-and-modulate"},
	{Title: "Mod", Section: secMod, Page: "mix-and-modulate"},

	// What is done to the sound on its way out. Which bay comes where is
	// sectionOrder's to say, not this list's.
	moduleEffects,
	moduleWobbulator,
	moduleSweep,
	moduleCrush,
	moduleBlend,
	moduleFreeze,
	moduleDrawnSound,

	// The receiver, the two halves of one bay, then what is done to its picture and
	// what measures it.
	moduleVideo,
	{Title: "Radio", Section: secVideo, Page: "play", InAudioRack: true},
	modulePicture,
	moduleBroadcast,
	moduleSlowScan,
	moduleVideoScope,

	// What measures a room, under everything, and in the room it leaves what the Video's
	// bays have none for.
	moduleMeasure,
	moduleInside,
	moduleFeedback,
	moduleMagnet,
	moduleLevels,
	moduleReveal,
	moduleCubeCamera,

	// The bays of the layers, which the rack editor puts on it.
	{Title: LayerBays[0].View, Section: secLayerOuter, Page: "play"},
	{Title: LayerBays[0].Model, Section: secLayerOuter, Page: "play"},
	{Title: LayerBays[1].View, Section: secLayerInner, Page: "play"},
	{Title: LayerBays[1].Model, Section: secLayerInner, Page: "play"},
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

// RackModules are the modules of the rack but for the models' own.
func RackModules() []RackModule { return rackModules }

// ModuleControl is the knob or selector id of whichever module has it, or nil.
func ModuleControl(id string) *ControlDesc { return moduleControls()[id] }

var moduleControls = sync.OnceValue(func() map[string]*ControlDesc {
	out := map[string]*ControlDesc{}
	for i := range rackModules {
		for d := range rackModules[i].Controls {
			out[d.ID] = d
		}
	}
	return out
})

// ModuleReadoutText is text as the readout of the module control id writes it: a
// standard cell's has eight characters and no leading zeros.
func ModuleReadoutText(id, text string) string {
	for i := range rackModules {
		for d := range rackModules[i].Controls {
			if d.ID == id && rackModules[i].Standard {
				return readoutText(text)
			}
		}
	}
	return text
}

// SmallSelectorIn is the selector on the small knob of control id's standard cell,
// where the others have a step, or "".
func SmallSelectorIn(id string) string {
	d := ModuleControl(id)
	if d == nil || d.Inner == nil || !d.Inner.IsSelect {
		return ""
	}
	for i := range rackModules {
		if rackModules[i].Standard && rackModules[i].control(id) != nil {
			return d.Inner.ID
		}
	}
	return ""
}

// moduleSwitches are the modules' switches, in rack order.
func moduleSwitches() (out []ModuleSwitch) {
	for i := range rackModules {
		out = append(out, rackModules[i].Switches...)
	}
	return out
}
