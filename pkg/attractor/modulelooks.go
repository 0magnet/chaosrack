package attractor

import (
	_ "embed" // the stills of the looks the rack comes with
	"image/color"
	"strconv"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/transition"
)

// The Looks bay: pads that each hold the whole rack as a link has it (pkg/lookdeck),
// a crossfade from one to the next on the beat, and the picture a projector gets.

// The bay's screens, and LooksPad with a number from 1 the buttons over the pads.
const (
	LooksPadScreen = "looks-pads"
	LooksOutScreen = "looks-out"
	LooksPad       = "look-pad-"
)

// The bay's controls.
const (
	LooksBank   = "looks-bank"
	LooksStore  = "looks-store"
	LooksChange = "looks-change"
	LooksLength = "looks-length"
	LooksStart  = "looks-start"
	LooksChain  = "looks-chain"
	LooksEvery  = "looks-every"
	LooksCarry  = "looks-carry"
	LooksOutput = "looks-output"
	LooksShape  = "looks-shape"
	LooksDim    = "looks-dim"
	LooksHold   = "looks-hold"
)

// The positions of STORE.
const (
	LooksPlay  = "play"
	LooksKeep  = "store"
	LooksClear = "clear"
)

// What a pad brings, by CARRY.
const (
	LookAll     = "all"
	LookPicture = "picture"
	LookSound   = "sound"
)

// The positions of OUTPUT and HOLD that are not off.
const (
	LooksOff    = "off"
	LooksWindow = "window"
	LooksHeld   = "hold"
)

// looksLengthMost is the longest crossfade, in beats.
const looksLengthMost = 32

var moduleLooks = RackModule{
	Title: "Looks", Section: secLooks, Page: "looks", ID: "looks-module", Doc: "looks", Standard: true,
	Screens: []ModuleScreen{{ID: LooksPadScreen, Cells: 2 * screenCells}, {ID: LooksOutScreen}},
	Cells: []ControlDesc{
		{ID: LooksBank, Label: "bank", IsSelect: true, SelectDef: "A", PermaKey: "lkb", Options: lookBankOptions()},
		{ID: LooksStore, Label: "store", IsSelect: true, SelectDef: LooksPlay, Unlinked: true, Options: controlOptions([]string{LooksPlay, LooksKeep, LooksClear}, nil)},
		{ID: LooksChange, Label: "change", IsSelect: true, SelectDef: scenekit.TransitionWipe, PermaKey: "lkc", Options: lookChangeOptions()},
		{ID: LooksLength, Label: "length", Max: looksLengthMost, Step: 0.5, Def: 4, PermaKey: "lkl"},

		{ID: LooksStart, Label: "start", IsSelect: true, SelectDef: lookdeck.StartBar, PermaKey: "lks", Options: controlOptions([]string{lookdeck.StartNow, lookdeck.StartBeat, lookdeck.StartBar}, nil)},
		{ID: LooksChain, Label: "chain", IsSelect: true, SelectDef: lookdeck.ChainOff, PermaKey: "lkh", Options: controlOptions([]string{lookdeck.ChainOff, lookdeck.ChainNext, lookdeck.ChainRandom}, nil)},
		{ID: LooksEvery, Label: "every", Min: 1, Max: 64, Step: 1, Def: 8, PermaKey: "lke"},
		{ID: LooksCarry, Label: "carry", IsSelect: true, SelectDef: LookAll, PermaKey: "lkw", Options: controlOptions([]string{LookAll, LookPicture, LookSound}, nil)},

		{ID: LooksOutput, Label: "output", IsSelect: true, SelectDef: LooksOff, Unlinked: true, SkipResetAll: true, Options: controlOptions([]string{LooksOff, LooksWindow}, nil)},
		{ID: LooksShape, Label: "shape", IsSelect: true, SelectDef: lookdeck.ShapeNames[0], PermaKey: "lko", SkipResetAll: true, Options: controlOptions(lookdeck.ShapeNames, nil)},
		{ID: LooksDim, Label: "dim", Max: 100, Step: 1, PermaKey: "lkd", SkipResetAll: true},
		{ID: LooksHold, Label: "hold", IsSelect: true, SelectDef: LooksOff, Unlinked: true, SkipResetAll: true, Options: controlOptions([]string{LooksOff, LooksHeld}, nil)},
	},
}

func lookBankOptions() (out []ControlOption) {
	for i := range lookdeck.Banks {
		letter := string(rune('A' + i))
		out = append(out, ControlOption{Value: letter, Text: letter, Doc: "looks-bank=X", DocWords: []string{"letter", letter}})
	}
	return out
}

// lookChangeOptions are the crossfades a scene has, but the morph, which two models
// have nothing for.
func lookChangeOptions() (out []ControlOption) {
	for _, kind := range transition.Kinds {
		if kind != scenekit.TransitionMorph {
			out = append(out, ControlOption{Value: kind, Text: kind})
		}
	}
	return out
}

// looksRouting is DIM on the Mod matrix, while the projector's window is open.
var looksRouting = func() EffectRoutes {
	d := moduleLooks.control(LooksDim)
	return EffectRoutes{Switch: LooksOutput, On: LooksWindow,
		Knobs: []ModelKnob{modelKnob(d.ID, "out dim", float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step))}}
}()

// LooksSettings are the bay's knobs, by a knob's number and a selector's position.
type LooksSettings struct {
	lookdeck.Settings
	Change string
	Length float64 // beats
	Carry  string
}

// LooksSettingsFrom reads them.
func LooksSettingsFrom(number func(id string) float64, choice func(id string) string) (s LooksSettings) {
	s.Start, s.Chain, s.Every = choice(LooksStart), choice(LooksChain), int(number(LooksEvery))
	if b := choice(LooksBank); len(b) == 1 {
		s.Bank = min(max(int(b[0])-'A', 0), lookdeck.Banks-1)
	}
	s.Change, s.Length, s.Carry = choice(LooksChange), number(LooksLength), choice(LooksCarry)
	return s
}

// Transition is the first step of the crossfade to a look at bpm, no Kind for a cut.
func (s LooksSettings) Transition(bpm float64) transition.Step {
	seconds := s.Length * 60 / max(bpm, 1)
	if s.Change == scenekit.TransitionCut || seconds <= 0 {
		return transition.Step{}
	}
	full, err := transition.Of(&scenekit.Transition{Kind: s.Change, Seconds: seconds})
	if err != nil {
		return transition.Step{}
	}
	step, err := transition.StepOf(full)
	if err != nil {
		return transition.Step{}
	}
	return step
}

// LooksPadOf is the pad of the bank that the button with this id is over, from 0.
func LooksPadOf(id string) (i int, ok bool) {
	text, ok := strings.CutPrefix(id, LooksPad)
	n, err := strconv.Atoi(text)
	return n - 1, ok && err == nil && n >= 1 && n <= lookdeck.BankPads
}

// LooksCaption is what the monitor of the projector's picture says under it: the look
// that is on, where the picture goes, and what is the matter if anything is. where is ""
// while OUTPUT is off.
func LooksCaption(look, where, trouble string, dim float64, held bool) string {
	if where == "" {
		where = "output off"
	}
	parts := []string{where}
	if look != "" {
		parts = []string{look, where}
	}
	if held {
		parts = append(parts, "held")
	}
	if dim > 0 {
		parts = append(parts, "dim "+strconv.Itoa(int(dim+0.5)))
	}
	if trouble != "" {
		parts = []string{trouble}
	}
	return strings.Join(parts, " · ")
}

//go:embed looks.jpg
var looksStills []byte

// looksSilent has a look heard by the rack's own pictures and not by anybody: two
// generators a fifth apart on the rack's signal, and none of them on the speakers.
const looksSilent = "&g1w=0&g2w=0&g1f=45&g2f=52&mx=rl.cl:0,rr.cr:0,rl.g1,rr.g2"

// looksSilentLow is the same two an octave and more down, where the Video Music hears best.
const looksSilentLow = "&g1w=0&g2w=0&g1f=12&g2f=19&mx=rl.cl:0,rr.cr:0,rl.g1,rr.g2"

// looksFactory are the looks the rack comes with, on the first pads of bank A.
var looksFactory = []lookdeck.Look{
	{Name: "aizawa", State: "aizawa&lw=2&gs=3&gc=4"},
	{Name: "butterfly", State: "thinbutterfly&lw=2&gs=5"},
	{Name: "takens", State: "takens&lw=3&gs=0&gc=4&z=20&p.tau=55&p.win=70&p.smooth=1&p.gain=12" + looksSilent},
	{Name: "gyroid", State: "gyroid&lw=2&gc=4"},
	{Name: "rutt-etra", State: "ruttetra&lw=2&gc=8&ar=0&rot=-40,15,0"},
	{Name: "tigan", State: "tigan&lw=2&gs=3&gc=4"},
	{Name: "kisses", State: "kisses&lw=2&gs=3&gc=4"},
	{Name: "circle", State: "remainder&lw=2&p.remainder-seq=5&p.remainder-mod=200"},
	{Name: "diamonds", State: "videomusic&lw=4&gs=3&gc=4&ar=0&rot=0,0,0&p.shape=2&p.horiz=1&p.vert=1&p.gainl=0.75&p.gainr=0.4&p.contl=0.2&p.contr=0.2" + looksSilentLow},
	{Name: "tube", State: "soundtube&lw=2&gs=3&gc=4&p.look=0" + looksSilent},
	{Name: "cube", State: "polyhedron&lw=3&gc=4&p.p=4&p.q=3"},
	{Name: "qi", State: "hyperqi&lw=2"},
	{Name: "curlicue", State: "curlicue&lw=2&z=20&p.curlicue-steps=5000&p.curlicue-fine=0.25"},
	{Name: "ueda", State: "ueda&lw=2&gs=3&gc=4"},
}

// LooksFactory are the looks the rack comes with, with their stills.
var LooksFactory = sync.OnceValue(func() []lookdeck.Look {
	out := append([]lookdeck.Look(nil), looksFactory...)
	for i, still := range lookdeck.Sheet(looksStills, len(out)) {
		out[i].Still = still
	}
	return out
})

// LookName is what a pad with model on it is called until its name is cut to fit.
func LookName(model string) string {
	if name := ModelLabel(model); name != "" {
		return strings.ToLower(name)
	}
	return model
}

// LooksLEDColors are the lit dots of the rack's displays and the ground behind them, for
// position i of the LED color.
func LooksLEDColors(i int) (lit, dark color.RGBA) {
	of := func(hex string) color.RGBA {
		v := colorspace.ParseHex(hex)
		return color.RGBA{uint8(v[0]*255 + 0.5), uint8(v[1]*255 + 0.5), uint8(v[2]*255 + 0.5), 255}
	}
	return of(LEDColors[i].Col), of(LEDColors[i].BG)
}
