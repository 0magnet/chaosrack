package attractor

import (
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/reveal"
)

// The Reveal module: what the lines of a model open on the pictures of the Video bay's
// channels (pkg/reveal).

// The module's controls. RevealStart is the switch of TIME's first button.
const (
	RevealEffect = "reveal-effect"
	RevealFrom   = "reveal-from"
	RevealTo     = "reveal-to"
	RevealAmount = "reveal-amount"
	RevealWidth  = "reveal-width"
	RevealTime   = "reveal-time"
	RevealStart  = "reveal-start"
)

// The positions of FROM and TO that are no channel's number.
const (
	RevealVideo = "video"
	RevealNext  = "next"
)

const (
	revealSecondsMost = 30
	revealPercent     = 100
)

// revealEffects are EFFECT's positions, in reveal.Effect's order.
var revealEffects = []string{EffectOff, "iris", "films", "depth", "burn", "sound", "glass", "brush"}

var moduleReveal = RackModule{
	Title: "Reveal", Section: secInside, Page: "play", ID: "reveal-module", Doc: "reveal", Standard: true,
	Cells: []ControlDesc{
		{ID: RevealEffect, Label: "effect", IsSelect: true, SelectDef: EffectOff, PermaKey: "rve", Options: controlOptions(revealEffects, nil)},
		{ID: RevealFrom, Label: "from", IsSelect: true, SelectDef: RevealVideo, PermaKey: "rvf", Options: revealChannelOptions(RevealVideo)},
		{ID: RevealTo, Label: "to", IsSelect: true, SelectDef: RevealNext, PermaKey: "rvt", Options: revealChannelOptions(RevealNext)},

		{ID: RevealAmount, Label: "amount", Max: revealPercent, Step: 1, Def: 50, PermaKey: "rva"},
		{ID: RevealWidth, Label: "width", Max: revealPercent, Step: 1, PermaKey: "rvw"},
		{ID: RevealTime, Label: "time", Max: revealSecondsMost, Step: 0.1, Def: 3, PermaKey: "rvs"},
	},
	Switches: []ModuleSwitch{{ID: RevealStart, Unseen: true}},
}

// revealChannelOptions are first and then the channels' numbers.
func revealChannelOptions(first string) []ControlOption {
	out := []ControlOption{{Value: first, Text: first}}
	for i := range VideoChannels {
		n := strconv.Itoa(i + 1)
		out = append(out, ControlOption{Value: n, Text: n, Doc: "reveal-channel=N", DocWords: []string{"number", n}})
	}
	return out
}

// revealRouting are its knobs that a route of the Mod matrix can turn. They have rows
// there while an effect is on.
var revealRouting = func() EffectRoutes {
	out := EffectRoutes{Rests: []*ControlDesc{moduleReveal.control(RevealEffect)}}
	for _, k := range [][2]string{{RevealAmount, "rev amt"}, {RevealWidth, "rev wide"}, {RevealTime, "rev time"}} {
		d := moduleReveal.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// RevealEffectOf is the effect with EFFECT at choice.
func RevealEffectOf(choice string) reveal.Effect {
	return reveal.Effect(max(slices.Index(revealEffects, choice), 0))
}

// RevealSettingsFrom are the knobs. What the effect opens stays as long as the rack keeps
// lines too: with TRAIL's persist for good, with PERSIST's M for life seconds.
func RevealSettingsFrom(e reveal.Effect, number func(id string) float64, trail, model bool, life float64) reveal.Settings {
	s := reveal.Settings{
		Effect: e, Amount: number(RevealAmount) / revealPercent, Width: number(RevealWidth) / revealPercent,
		Seconds: number(RevealTime), Kept: trail,
	}
	if model {
		s.Life = life
	}
	return s
}

// RevealBetween is which channels the pictures are of, from 0, or -1 for none. from and to
// are where the selectors stand, bay is the channel at the bay's knobs, inside that the model
// is in that one, and has which channels have a picture.
func RevealBetween(from, to string, bay int, inside bool, has func(i int) bool) (first, second int) {
	number := func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > VideoChannels || inside && n-1 == bay || !has(n-1) {
			return -1
		}
		return n - 1
	}
	first = number(from)
	switch {
	case first >= 0:
	case inside:
		first = VideoChannelNext(bay, has)
	case has(bay):
		first = bay
	}
	if first < 0 {
		return -1, -1
	}
	if second = number(to); second < 0 {
		second = VideoChannelNext(first, func(i int) bool { return has(i) && !(inside && i == bay) })
	}
	return first, second
}

// RevealOver is where FROM and TO go once the wipe from first to second is over: back where
// it came from is the next, if TO named a channel. A model by itself has the bay go to second.
func RevealOver(to string, first, second int, inside bool) (from, back string) {
	from, back = RevealVideo, to
	if inside {
		from = strconv.Itoa(second + 1)
	}
	if to != RevealNext {
		back = strconv.Itoa(first + 1)
	}
	return from, back
}

// RevealHears is how many samples of the rack the effect SOUND has each frame.
const RevealHears = 2048

// RevealLevel is how loud they are.
func RevealLevel(left, right []float32) float64 {
	sum := 0.0
	for i, v := range left {
		sum += float64(v)*float64(v) + float64(right[i])*float64(right[i])
	}
	return math.Sqrt(sum / float64(max(2*len(left), 1)))
}

// reveals reports whether r is the module's.
func (r EffectRoutes) reveals() bool {
	return slices.ContainsFunc(r.Rests, func(d *ControlDesc) bool { return d.ID == RevealEffect })
}
