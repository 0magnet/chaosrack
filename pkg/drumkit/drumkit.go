// Package drumkit is the Drums bay's sound, shared by the page and the
// native rack: which General MIDI percussion note is which voice, how each
// voice is made, the knobs that tune them, and the computer keys that play
// them. A hit is rendered once into samples here (Render), and each front end
// plays those samples at the hit's velocity, so both hear the same drum.
//
// The voices extend the Matrix's drum lanes (rhythm_js.go): a bass drum is a
// sine swept down fast, a snare is noise above 1.2 kHz with a 190 Hz
// triangle, a hat is the same noise above 6.5 kHz, a cymbal a longer wash.
package drumkit

import "math"

// Voice is how a hit is made.
type Voice int

// The voices.
const (
	Kick Voice = iota
	Snare
	Rim
	Clap
	Tom
	HatClosed
	HatPedal
	HatOpen
	Crash
	Splash
	China
	Ride
	Bell
	Cowbell
	Tambourine
	Shaker
	Clave
	Triangle
)

// Group is which pair of TUNE and DEC knobs a voice follows.
type Group int

// The knob groups, in the bay's order.
const (
	GroupKick Group = iota
	GroupSnare
	GroupTom
	GroupHat
	GroupCymbal
	GroupCount
)

// GroupNames are the groups' short names, which the knobs' ids are built
// from: drm-kick-tune, drm-kick-dec and so on.
var GroupNames = [GroupCount]string{"kick", "snr", "tom", "hat", "cym"}

// Hit is what a note plays: the voice, its pitch or filter in hertz before
// TUNE, and how long it rings in seconds before DEC.
type Hit struct {
	Voice Voice
	Hz    float64
	Decay float64
	Name  string
}

// Group is the knobs that tune the hit.
func (h Hit) Group() Group {
	switch h.Voice {
	case Kick:
		return GroupKick
	case Snare, Rim, Clap:
		return GroupSnare
	case Tom:
		return GroupTom
	case HatClosed, HatPedal, HatOpen, Tambourine, Shaker:
		return GroupHat
	}
	return GroupCymbal
}

// gm is the General MIDI percussion map (GM 1 Sound Set, Percussion Key Map,
// notes 35 to 81) as far as these voices can play it.
var gm = map[int]Hit{
	35: {Kick, 130, 0.34, "acoustic bass drum"},
	36: {Kick, 150, 0.28, "bass drum"},
	37: {Rim, 1700, 0.03, "side stick"},
	38: {Snare, 190, 0.18, "acoustic snare"},
	39: {Clap, 1200, 0.16, "hand clap"},
	40: {Snare, 230, 0.16, "electric snare"},
	41: {Tom, 80, 0.45, "low floor tom"},
	42: {HatClosed, 6500, 0.05, "closed hi-hat"},
	43: {Tom, 98, 0.42, "high floor tom"},
	44: {HatPedal, 6500, 0.09, "pedal hi-hat"},
	45: {Tom, 117, 0.4, "low tom"},
	46: {HatOpen, 6500, 0.4, "open hi-hat"},
	47: {Tom, 139, 0.38, "low-mid tom"},
	48: {Tom, 165, 0.36, "hi-mid tom"},
	49: {Crash, 4000, 1.3, "crash cymbal 1"},
	50: {Tom, 196, 0.34, "high tom"},
	51: {Ride, 7000, 0.9, "ride cymbal 1"},
	52: {China, 3000, 1.0, "chinese cymbal"},
	53: {Bell, 3000, 0.7, "ride bell"},
	54: {Tambourine, 7000, 0.22, "tambourine"},
	55: {Splash, 5000, 0.5, "splash cymbal"},
	56: {Cowbell, 540, 0.3, "cowbell"},
	57: {Crash, 4500, 1.5, "crash cymbal 2"},
	59: {Ride, 6000, 1.0, "ride cymbal 2"},
	60: {Tom, 400, 0.18, "hi bongo"},
	61: {Tom, 300, 0.2, "low bongo"},
	62: {Tom, 330, 0.08, "mute hi conga"},
	63: {Tom, 320, 0.25, "open hi conga"},
	64: {Tom, 240, 0.28, "low conga"},
	65: {Tom, 360, 0.2, "high timbale"},
	66: {Tom, 270, 0.22, "low timbale"},
	67: {Cowbell, 800, 0.2, "high agogo"},
	68: {Cowbell, 600, 0.22, "low agogo"},
	69: {Shaker, 6000, 0.08, "cabasa"},
	70: {Shaker, 8000, 0.06, "maracas"},
	75: {Clave, 2500, 0.06, "claves"},
	76: {Clave, 1800, 0.08, "hi wood block"},
	77: {Clave, 1300, 0.09, "low wood block"},
	80: {Triangle, 4500, 0.25, "mute triangle"},
	81: {Triangle, 4500, 1.6, "open triangle"},
}

// HitOf is what note plays, and whether the kit has it.
func HitOf(note int) (Hit, bool) {
	h, ok := gm[note]
	return h, ok
}

// Pads are the notes the bay has a pad for, in the pads' order: four rows
// of six, the drums, the toms, the hats and cymbals, then the rest.
var Pads = []int{
	35, 36, 37, 38, 39, 40,
	41, 43, 45, 47, 48, 50,
	42, 44, 46, 49, 51, 53,
	52, 54, 55, 56, 57, 59,
}

// PadColumns is how many pads a row of the bay holds.
const PadColumns = 6

// Chokes is the notes a hit of note cuts short: a closed or pedal hat
// closes the open one, as one pair of cymbals cannot be both.
func Chokes(note int) []int {
	switch note {
	case 42, 44:
		return []int{46}
	}
	return nil
}

// VelocityGain is the gain of a hit at MIDI velocity v (1..127): a power
// curve, so a soft hit is quiet and not merely a little less loud.
func VelocityGain(v int) float64 {
	v = min(max(v, 0), 127)
	return math.Pow(float64(v)/127, 1.5)
}

// Params is the bay's settings: the level, and each group's TUNE, in
// semitones, and DEC, a factor on how long its hits ring.
type Params struct {
	Level float64
	Tune  [GroupCount]float64
	Decay [GroupCount]float64
}

// Default is every knob at its reset.
func Default() Params {
	p := Params{Level: 0.8}
	for g := range p.Decay {
		p.Decay[g] = 1
	}
	return p
}

// The knobs' ranges.
const (
	TuneMin  = -12.0
	TuneMax  = 12.0
	TuneStep = 0.5
	DecMin   = 0.25
	DecMax   = 4.0
	DecStep  = 0.05
)

// Field is the setting the knob id holds, or nil.
func (p *Params) Field(id string) *float64 {
	if id == "drm-lvl" {
		return &p.Level
	}
	for g, n := range GroupNames {
		switch id {
		case "drm-" + n + "-tune":
			return &p.Tune[g]
		case "drm-" + n + "-dec":
			return &p.Decay[g]
		}
	}
	return nil
}

// LevelID is the level knob's id; the other knobs are TuneID and DecayID.
const LevelID = "drm-lvl"

// FlowID is the knob for how many hits a minute the model's flow plays on the
// Drums (pkg/flowdrum), 0 for none.
const FlowID = "drm-flow"

// TuneID is group g's TUNE knob.
func TuneID(g Group) string { return "drm-" + GroupNames[g] + "-tune" }

// DecayID is group g's DEC knob.
func DecayID(g Group) string { return "drm-" + GroupNames[g] + "-dec" }

// Headroom is the gain under the level knob: a kick alone peaks near 0.9,
// and a fill puts several voices on one beat.
const Headroom = 0.5

// Keypad is the numeric keypad's drums, by KeyboardEvent.code: the kick
// and snare under the right hand's strongest fingers, the hats above them,
// the toms across the top and the cymbals on the right. One table, so a
// map of the player's own can replace it.
var Keypad = map[string]int{
	"Numpad0":        36, // kick
	"NumpadDecimal":  35, // acoustic kick
	"Numpad1":        38, // snare
	"Numpad2":        40, // electric snare
	"Numpad3":        37, // side stick
	"Numpad4":        42, // closed hat
	"Numpad5":        44, // pedal hat
	"Numpad6":        46, // open hat
	"Numpad7":        41, // low floor tom
	"Numpad8":        45, // low tom
	"Numpad9":        48, // hi-mid tom
	"NumpadDivide":   50, // high tom
	"NumpadMultiply": 39, // clap
	"NumpadSubtract": 51, // ride
	"NumpadAdd":      49, // crash
	"NumpadEnter":    57, // crash 2
}

// KeypadNote is the note the key with code plays, and whether it plays one.
func KeypadNote(code string) (int, bool) {
	n, ok := Keypad[code]
	return n, ok
}

// KeypadVelocity is a computer key's hit: a key has no velocity, so a
// firm one.
const KeypadVelocity = 100

// PadLabels is what each pad has printed on it.
var PadLabels = map[int]string{
	35: "kick 2", 36: "kick", 37: "rim", 38: "snare", 39: "clap", 40: "snr 2",
	41: "tom 1", 43: "tom 2", 45: "tom 3", 47: "tom 4", 48: "tom 5", 50: "tom 6",
	42: "hat", 44: "pedal", 46: "open", 49: "crash", 51: "ride", 53: "bell",
	52: "china", 54: "tamb", 55: "splash", 56: "cowbl", 57: "crash 2", 59: "ride 2",
}

// KeypadKeyOf is the keypad key that plays note, as printed on it, or "".
func KeypadKeyOf(note int) string {
	best := ""
	for code, n := range Keypad {
		if n != note {
			continue
		}
		k := keypadPrinted[code]
		if best == "" || k < best {
			best = k
		}
	}
	return best
}

// keypadPrinted is what is printed on each keypad key.
var keypadPrinted = map[string]string{
	"Numpad0": "0", "Numpad1": "1", "Numpad2": "2", "Numpad3": "3", "Numpad4": "4",
	"Numpad5": "5", "Numpad6": "6", "Numpad7": "7", "Numpad8": "8", "Numpad9": "9",
	"NumpadDecimal": ".", "NumpadDivide": "/", "NumpadMultiply": "*",
	"NumpadSubtract": "-", "NumpadAdd": "+", "NumpadEnter": "ent",
}
