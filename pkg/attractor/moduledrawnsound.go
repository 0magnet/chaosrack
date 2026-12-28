package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/drawnsound"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Drawn sound: the Video bay's picture played as the ANS plays its score
// (pkg/drawnsound), low to high being pitch and left to right time.

// The module's controls.
const (
	DrawnSoundPlay     = "drawn-play"
	drawnSoundTime     = "drawn-time"
	drawnSoundPosition = "drawn-pos"
	drawnSoundLow      = "drawn-low"
	drawnSoundHigh     = "drawn-high"
	drawnSoundRows     = "drawn-rows"
	drawnSoundInk      = "drawn-ink"
	drawnSoundFloor    = "drawn-floor"
	drawnSoundLevel    = "drawn-level"
)

// drawnSoundOff is PLAY at rest, and drawnSoundBeat where it keeps the clock's time.
const (
	drawnSoundOff  = "off"
	drawnSoundBeat = "beat"
)

// drawnSoundMotions are the positions of PLAY.
var drawnSoundMotions = map[string]int{
	drawnSoundOff: drawnsound.MotionOff, "scan": drawnsound.MotionScan, "back": drawnsound.MotionBack,
	"swing": drawnsound.MotionSwing, drawnSoundBeat: drawnsound.MotionScan, "hold": drawnsound.MotionHold,
}

// The second positions of the module's two other selectors.
const (
	drawnSoundHertz = "hertz"
	drawnSoundDark  = "dark"
)

// drawnSoundPitch is the ends of LOW and HIGH, in semitones over A0: to 19.9 kHz.
const drawnSoundPitch = 114

var moduleDrawnSound = RackModule{
	Title: "Drawn sound", Section: secEffects, Page: "play", Dragged: true, ID: "drawn-module", Doc: "drawn-sound", Standard: true,
	Cells: []ControlDesc{
		{ID: DrawnSoundPlay, Label: "play", IsSelect: true, SelectDef: drawnSoundOff, PermaKey: "dsp",
			Options: controlOptions([]string{drawnSoundOff, "scan", "back", "swing", drawnSoundBeat, "hold"}, nil)},
		{ID: drawnSoundTime, Label: "time", Min: -1, Max: 2, Step: 0.01, Def: 1, PermaKey: "dst",
			SliderToVal: drawnSoundSeconds, ValToSlider: math.Log10, LEDMax: 100, LEDStep: 1, LEDFloat: true},
		{ID: drawnSoundPosition, Label: "position", Max: 100, Step: 0.1, PermaKey: "dsx"},

		drawnSoundPitchCell(drawnSoundLow, "low", 12, "dsl"),
		drawnSoundPitchCell(drawnSoundHigh, "high", 96, "dsh"),
		{ID: drawnSoundRows, Label: "rows", IsSelect: true, SelectDef: "notes", PermaKey: "dsr", Options: controlOptions([]string{"notes", drawnSoundHertz}, nil)},

		{ID: drawnSoundInk, Label: "ink", IsSelect: true, SelectDef: "light", PermaKey: "dsi", Options: controlOptions([]string{"light", drawnSoundDark}, nil)},
		{ID: drawnSoundFloor, Label: "floor", Max: 99, Step: 1, Def: 15, PermaKey: "dsf"},
		{ID: drawnSoundLevel, Label: "level", Max: 100, Step: 1, Def: 30, PermaKey: "dsv"},
	},
}

func drawnSoundPitchCell(id, label string, at float64, key string) ControlDesc {
	return ControlDesc{ID: id, Label: label, Max: drawnSoundPitch, Step: 1, Def: at, PermaKey: key,
		SliderToVal: FreqFromKnob, ValToSlider: knobFromFreq, LEDMax: 20000, LEDStep: 1, LEDFloat: true}
}

// drawnSoundSeconds is how long TIME at v is.
func drawnSoundSeconds(v float64) float64 { return math.Pow(10, v) }

// drawnSoundRouting are its knobs that a route of the Mod matrix can turn. They have
// rows there while it plays.
var drawnSoundRouting = func() EffectRoutes {
	out := EffectRoutes{Switch: DrawnSoundPlay, On: "hold", Rests: []*ControlDesc{moduleDrawnSound.control(DrawnSoundPlay)}}
	for _, k := range [][2]string{
		{drawnSoundTime, "drw time"}, {drawnSoundPosition, "drw pos"}, {drawnSoundLow, "drw low"},
		{drawnSoundHigh, "drw high"}, {drawnSoundFloor, "drw flor"}, {drawnSoundLevel, "drw levl"},
	} {
		d := moduleDrawnSound.control(k[0])
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// DrawnSoundControl reports whether control id is the module's.
func DrawnSoundControl(id string) bool { return moduleDrawnSound.Has(id) }

// DrawnSoundPlays reports whether PLAY at position at plays anything.
func DrawnSoundPlays(at string) bool { return drawnSoundMotions[at] != drawnsound.MotionOff }

// DrawnSoundSettings is the player as the module's knobs are, by a knob's number and a
// selector's position, with the rack's clock at c.
func DrawnSoundSettings(number func(id string) float64, choice func(id string) string, c keysynth.Clock) drawnsound.Settings {
	s := drawnsound.Settings{
		Motion: drawnSoundMotions[choice(DrawnSoundPlay)], Seconds: drawnSoundSeconds(number(drawnSoundTime)),
		Position: number(drawnSoundPosition) / 100, Low: FreqFromKnob(number(drawnSoundLow)), High: FreqFromKnob(number(drawnSoundHigh)),
		Hertz: choice(drawnSoundRows) == drawnSoundHertz, Level: number(drawnSoundLevel) / 100,
	}
	if beats := drawnSoundBeats(s.Seconds, c); choice(DrawnSoundPlay) == drawnSoundBeat && beats > 0 {
		s.Seconds = 60 / c.BPM * beats
	}
	return s
}

// drawnSoundBeats is how many beats of clock c a pass of about seconds takes: a bar, or
// it doubled or halved, down to a quarter.
func drawnSoundBeats(seconds float64, c keysynth.Clock) float64 {
	if c.BPM <= 0 {
		return 0
	}
	bar := float64(max(c.PerBar, 1))
	return bar * math.Exp2(max(math.Round(math.Log2(seconds*c.BPM/60/bar)), -2))
}

// drawnSoundLate is how far off the clock a pass may be, in seconds, before it is put
// right.
const drawnSoundLate = 0.02

// DrawnSoundOnBeat is where a pass that is at run has to be to keep clock c's time,
// with PLAY at position at and passes of seconds, and whether it has to be moved there.
func DrawnSoundOnBeat(at string, seconds, run float64, c keysynth.Clock) (to float64, move bool) {
	if at != drawnSoundBeat || !c.Running || seconds <= 0 {
		return run, false
	}
	to = c.Beats * 60 / c.BPM / seconds
	to -= math.Floor(to)
	off := math.Abs(to - run)
	return to, min(off, 1-off)*seconds > drawnSoundLate
}

// DrawnSoundInk is what of the picture is heard.
func DrawnSoundInk(number func(id string) float64, choice func(id string) string) drawnsound.Ink {
	return drawnsound.Ink{Dark: choice(drawnSoundInk) == drawnSoundDark, Floor: number(drawnSoundFloor) / 100}
}

// DrawnSoundEvery is how often a moving picture is read, in seconds.
const DrawnSoundEvery = 0.1
