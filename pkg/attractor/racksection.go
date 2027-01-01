package attractor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/manual"

	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// Which bay a module belongs in.
//
// A rack is not a shelf. Woodson & Conover's panel-layout procedure (Human
// Engineering Guide for Equipment Designers, 2nd ed., §2-131) starts by
// itemizing the components BY RELATED GROUP and only then arranging them,
// and §2-132 says the positions within a group are "determined by the
// sequence in which they are to be read, that is, the operator should be
// able to read in order of sequence from left to right or from the top of
// the panel to the bottom".
//
// chaosrack had neither. Modules sat in whatever order they were declared
// in and packed into units by width alone, so a bay held whatever happened
// to fit — an analyzer beside an oscillator beside the palette. The
// sections below are the blocks of manual/routing.md, in the order the
// signal travels through them, and a bay now holds one section.

// The sections. A unit holds as many as fit; a section too wide for a unit
// continues into the next.
const (
	secConsole = "console" // capture, presets, style and the meters (the Console module is in secDisplay)
	secMod     = "mod"     // routing: the Mixer, and the modulation matrix and its EQ
	secModel   = "model"   // the instrument proper and its per-mode panels
	secDisplay = "display" // how the picture is drawn: pose, color, grid, style
	secLooks   = "looks"   // whole looks on pads, and the picture a projector gets
	secGen     = "gen"     // the signal sources: oscillators, keys, sequencers
	secUtility = "utility" // where a module nobody has placed lands, to be noticed

	secEffects = "effects" // what is done to the rack's sound on its way out
	secVideo   = "video"   // the receiver: pictures and stations to play into the rack
	secRoom    = "room"    // what measures a room or a loudspeaker
	secInside  = "inside"  // the model that is the Video bay's picture
)

// The rack opens with the instrument: the model rows, with the running
// model's own panels after them, then the controls for how a model is drawn
// and the console, then the pictures played into the rack: the visual half.
// Below them is the auditory half, the generators that make
// signals, the sequencers that play them and the meters that measure them,
// headed by the scope, because it is both: a picture whose axes are two
// signals. Its tube and knobs come first in the GENERATORS bay, then the
// oscillators, which is where the thing the generators are most often
// patched into is.

// bayOpeningSections start a bay of their own rather than filling the end of
// the one before. GENERATORS, so the scope has a line to sit on and the
// oscillators are not packed into the model row's spare slots.
//
// METERING was one too, and is empty now: its four meters filled seven slots
// of a twelve-slot bay, while the Console and Generators bays each had five
// spare, so the meters went to those two and the rack lost a bay.
//
// CONSOLE too: the rack's own controls and its meters open their bay rather
// than spilling one module into the spare slot at the end of the display
// modules.
//
// ROUTING, so the Mixer and the Mod matrix stay side by side, whatever the bay
// before them has room for.
//
// LOOKS, one module as wide as the bay, right under what it keeps.
//
// EFFECTS, at the head of the auditory half.
//
// VIDEO, the Video and the Radio as one receiver, at the foot of the visual half.
//
// MEASURE, last, so that no other bay moves for it.
//
// The two LAYERS, each a bay of its own under the model's, where they are on the rack.
var bayOpeningSections = map[string]bool{secLooks: true, secGen: true, secConsole: true, secMod: true, secEffects: true, secVideo: true, secRoom: true, secLayerOuter: true, secLayerInner: true}

// sectionOrder is every bay in the order the rack reads, top to bottom, until
// somebody moves one by its screws (bayorder.go):
//
//	the model rows, then the running model's own panels: the instrument first
//	DISPLAY: the capture monitor and what places and colors the picture
//	LOOKS, which take the place of all of those at once
//	the console
//	VIDEO, the receiver: the Video, whose picture is the camera's, the Radio
//	beside it, and what is done to the picture
//	EFFECTS, what is done to the Radio's sound and to the rest of the rack's
//	GENERATORS (the scope's bay, with two of the meters), then ROUTING,
//	MEASURE, and beside it the model inside the picture,
//	UTILITY
//
// Computed rather than written out, so a category added to modeGroups gets
// its row with no second list to keep in step.
var sectionOrder = buildSectionOrder()

func buildSectionOrder() []string {
	var out []string
	for _, c := range rackRows() {
		out = append(out, categorySection(c))
	}
	out = append(out, secLayerOuter, secLayerInner)
	return append(out, secModel, secDisplay, secLooks, secConsole, secVideo, secEffects, secGen, secMod, secRoom, secInside, secUtility)
}

// sectionTitleOf is what is silkscreened on a bay, including the model
// rows, whose name is the category's own.
func sectionTitleOf(section string) string {
	if t, ok := sectionTitle[section]; ok {
		return t
	}
	if isCategorySection(section) {
		for _, c := range rackRows() {
			if categorySection(c) == section {
				return strings.ToUpper(c)
			}
		}
	}
	return ""
}

// ModuleBayTitle is what is silkscreened on the bay that the module headed
// title stands in. A module no list names is one of the models' own.
func ModuleBayTitle(title string) string {
	key := strings.ToLower(title)
	if rows := rackRows(); ModuleOf(key) == nil && len(rows) > 0 {
		return sectionTitleOf(categorySection(rows[0]))
	}
	return sectionTitleOf(moduleSection(key))
}

// sectionTitle is what is silkscreened on the bay.
var sectionTitle = map[string]string{
	secConsole: "CONSOLE",
	secMod:     "ROUTING",
	secModel:   "MODEL",
	secDisplay: "DISPLAY",
	secLooks:   "LOOKS",
	secRoom:    "MEASURE",
	secInside:  "INSIDE",

	secLayerOuter: "LAYER 1",
	secLayerInner: "LAYER 2",

	secGen:     "GENERATORS",
	secUtility: "UTILITY",

	secEffects: "EFFECTS",
	secVideo:   "VIDEO",
}

// moduleSection is the bay a module belongs in. A module nobody has placed
// goes to UTILITY rather than to the front: an unplaced module is a mistake
// to notice, and the last bay is where it will be noticed without being in
// the way of the signal path.
func moduleSection(key string) string {
	if m := ModuleOf(key); m != nil {
		// The model's own panels go wherever the model is, which is its
		// category's row. secModel in the table is a statement about what the
		// module IS — part of the instrument rather than of the rack — and
		// modelRowSection turns that into which row it is in today.
		if m.Section == secModel {
			return modelRowSection()
		}
		return m.Section
	}
	// A category row names itself: its module's header IS the category, so
	// there is nothing to write in the table above and nothing that can
	// disagree with modeGroups.
	for _, c := range rackRows() {
		if strings.EqualFold(c, key) {
			return categorySection(c)
		}
	}
	return secUtility
}

// sectionRank is a section's place in the stack, for sorting modules into
// the factory order.
func sectionRank(section string) int {
	for i, s := range sectionOrder {
		if s == section {
			return i
		}
	}
	return len(sectionOrder)
}

// The packer itself now lives in pkg/racksurface, which knows how to pack a
// rack and nothing about this one. What stays here is the part that IS about
// this one: which sections exist, what they are called, and which module is
// in which.
//
// It moved because there were two layouts. The page packed modules into bays
// with these rules and the terminal panel wrapped the same modules to the
// terminal's width, so the two surfaces disagreed about what a bay even was.
// One copy, used by both, is the fix — and aliases rather than wrappers, so
// every caller here reads as it did.
type packItem = racksurface.Item

type sectionRun = racksurface.Run

func unitSection(items []packItem, idx []int) string { return racksurface.SectionOf(items, idx) }

func packBySection(items []packItem, capacity int, monitor map[string]int) [][]int {
	return racksurface.Pack(markBayLeads(items), capacity, monitor)
}

// markBayLeads is the items with this rack's own breaks marked: the first
// module with any width in each of bayOpeningSections, and every one of
// the modules that say so. Here rather than where the items are read off the page, so
// the page and every drawing of the rack (rackascii.go) pack the same bays.
func markBayLeads(items []packItem) []packItem {
	out := slices.Clone(items)
	opened := map[string]bool{}
	for i, it := range out {
		if moduleLeads(it.Key) {
			out[i].Break = true
		}
		if bayOpeningSections[it.Section] && !opened[it.Section] && it.Slots > 0 {
			opened[it.Section] = true
			out[i].Break = true
		}
	}
	return out
}

func sectionRuns(items []packItem, idx []int) []sectionRun { return racksurface.Runs(items, idx) }

// bayMonitorSlots is what each section's built-in monitor occupies.
//
// Empty for now, and deliberately: the packer honors it and the invariant is
// tested, but a section only appears here once there is a monitor built to
// put in its bays. Filling it is what puts a screen on the left of every row;
// doing it one section at a time is what keeps that from being one change
// that moves every panel in the rack.
var bayMonitorSlots = map[string]int{}

// sectionOrderOf is the order the packer takes items in: section by section
// in sectionOrder, and anything in no known section last.
//
// Within a section the running model's own panels (a module rackModules files
// under secModel, such as Parameters or Loader) come after the category's
// own modules. Document order put Custom's Parameters BEFORE the Custom
// head, so the module packed into the bay before its head and the head
// started a row of its own.
func sectionOrderOf(items []packItem) []int {
	order := make([]int, 0, len(items))
	for _, s := range sectionOrder {
		for _, panel := range []bool{false, true} {
			from := len(order)
			for i, it := range items {
				if it.Section == s && moduleOfModel(it.Key) == panel {
					order = append(order, i)
				}
			}
			slices.SortStableFunc(order[from:], func(a, b int) int {
				return moduleRank(items[a].Key) - moduleRank(items[b].Key)
			})
		}
	}
	// Anything whose section is not in the order at all still gets placed,
	// at the end: losing a module is worse than putting it last.
	for i, it := range items {
		if sectionRank(it.Section) >= len(sectionOrder) {
			order = append(order, i)
		}
	}
	return order
}

// BayTitle is bay n as its heading names it: its number and its section, as
// the rack groups them, from the first module on it (mods, its page of the
// manual).
func BayTitle(n int, mods []manual.Module) string {
	t := "Bay " + strconv.Itoa(n)
	if len(mods) == 0 {
		return t
	}
	sec := moduleSection(strings.ToLower(strings.TrimSpace(mods[0].Name)))
	if s := sectionTitle[sec]; s != "" {
		return t + " — " + s
	}
	if sec != "" {
		return t + " — " + strings.ToUpper(strings.TrimPrefix(sec, "cat:")) // a category's row names itself
	}
	return t
}
