package keysynth

import (
	"math"
	"strconv"
	"strings"
)

// stateBase is the settings a State leaves out: the panel's own as it opens.
// Links hold states, so it never changes.
var stateBase = Params{
	Str: 1, Part: 12, Tilt: 1.15, Inhm: 2.5, Strk: 0.125, Uni: 0.6, Damp: 0.45,
	Body: BodyString, Rato: 1, Indx: 2.6, Idec: 0.3, Shape: "sine", Det2: 7,
	Nse: 0.5, Tone: 4, Ndec: 0.008, Brgt: 48, Dark: 48, Fdec: 0.5, Reso: 0.7,
	Atk: 0.002, Dec: 3.2, Ktrk: 1, Rel: 0.25, Restrike: RestrikePiano,
	LFO:        LFO{Rate: 5, Shape: "sine", Dest: LFODestPitch},
	Room:       Room{Time: 0.3, Feedback: 0.35, Size: 1.8},
	Tuning:     Tuning{Scale: TuningJust5, Root: TuningChord},
	Stereo:     Stereo{ChorusRate: 0.4, PanRate: 0.1},
	Sway:       SwayDefaults,
	Expression: Expression{Press: SwayRoute{Dest: PressVibrato}},
}

// stateNumbers are the numbers of a State, by their knobs, and the knobs'
// ranges. A link may say anything.
var stateNumbers = []struct {
	id       string
	min, max float64
}{
	{"syn-str", 0, 1},
	{"syn-part", 1, 16},
	{"syn-tilt", 0.3, 3},
	{"syn-inhm", 0, 20},
	{"syn-strk", 0, 0.5},
	{"syn-uni", 0, 5},
	{"syn-damp", 0, 2},
	{"syn-fm", 0, 1},
	{"syn-rato", 0.5, 16},
	{"syn-indx", 0, 10},
	{"syn-idec", 0.01, 3},
	{"syn-wave", 0, 1},
	{"syn-wav2", 0, 1},
	{"syn-det2", -1200, 1200},
	{"syn-nse", 0, 1},
	{"syn-tone", 1, 16},
	{"syn-ndec", 0.002, 0.2},
	{"syn-brgt", 1, 48},
	{"syn-dark", 1, 48},
	{"syn-fdec", 0.01, 5},
	{"syn-reso", 0.1, 12},
	{"syn-atk", 0.001, 1},
	{"syn-dec", 0.05, 10},
	{"syn-ktrk", 0, 2},
	{"syn-sus", 0, 1},
	{"syn-rel", 0.01, 3},
	{"syn-phas", 0, 360},
	{"syn-tune", 0, 1},
	{"syn-lfor", 0.05, 20},
	{"syn-lfod", 0, 1},
	{"syn-echo", 0, 1},
	{"syn-etim", 0.02, 1.5},
	{"syn-efbk", 0, 0.95},
	{"syn-verb", 0, 1},
	{"syn-vsiz", 0.3, 6},
	{"syn-chor", 0, 1},
	{"syn-crat", 0.05, 3},
	{"syn-pan", 0, 1},
	{"syn-prat", 0.01, 1},
	{"syn-fan", 0, 1},
	{"syn-wxd", -1, 1},
	{"syn-wyd", -1, 1},
	{"syn-wzd", -1, 1},
	{"syn-glid", 0, 2},
	{"syn-tch", 0, 1},
	{"syn-atd", -1, 1},
	{"syn-driv", 0, 1},
	{"syn-fold", 0, 1},
	{"syn-sync", 0, 36},
	{"syn-ring", 0, 1},
	{"syn-vowl", 0, 1},
	{"syn-mout", 0, 1},
	{"syn-mrph", 0, 1},
}

// stateWords are its words, by their selectors, and the ones each takes.
var stateWords = []struct{ id, takes string }{
	{"syn-body", " " + strings.Join(Bodies, " ") + " "},
	{"syn-shape", " sine triangle square sawtooth organ noise " + ShapeOutline + " " + ShapeFrozen + " "},
	{"syn-rstk", " " + RestrikePiano + " " + RestrikeStack + " " + RestrikeRandom + " " + RestrikeCut + " "},
	{"syn-lfow", " sine triangle square sawtooth "},
	{"syn-lfot", swayTakes},
	{"syn-lfon", " " + strings.Join(LFONotes, " ") + " "},
	{"syn-enot", " " + strings.Join(EchoNotes, " ") + " "},
	{"syn-wxt", swayTakes},
	{"syn-wyt", swayTakes},
	{"syn-wzt", swayTakes},
	{"syn-att", " " + PressVibrato + swayTakes},
	{"syn-scal", " " + strings.Join(TuningScales, " ") + " "},
	{"syn-root", " " + TuningChord + " c cs d ds e f fs g gs a as b "},
}

// swayTakes are the destinations, as stateWords has them.
var swayTakes = " " + strings.Join(LFODests, " ") + " "

// word is the setting the selector id holds, or nil.
func (p *Params) word(id string) *string {
	switch id {
	case "syn-body":
		return &p.Body
	case "syn-shape":
		return &p.Shape
	case "syn-rstk":
		return &p.Restrike
	case "syn-lfow":
		return &p.LFO.Shape
	case "syn-lfot":
		return &p.LFO.Dest
	case "syn-lfon":
		return &p.LFO.Note
	case "syn-enot":
		return &p.Room.Note
	case "syn-wxt":
		return &p.Sway[0].Dest
	case "syn-wyt":
		return &p.Sway[1].Dest
	case "syn-wzt":
		return &p.Sway[2].Dest
	case "syn-att":
		return &p.Expression.Press.Dest
	case "syn-scal":
		return &p.Tuning.Scale
	case "syn-root":
		return &p.Tuning.Root
	}
	return nil
}

// State is the sound of p as id=value, &-joined, without what is as the panel
// opens. The arpeggiator is no part of it: what it plays is notes already.
func (p Params) State() string {
	base := stateBase
	var out []string
	for _, n := range stateNumbers {
		if v := *p.Field(n.id); v != *base.Field(n.id) {
			out = append(out, n.id+"="+strconv.FormatFloat(v, 'g', -1, 64))
		}
	}
	for _, w := range stateWords {
		if v := *p.word(w.id); v != *base.word(w.id) && v != "" {
			out = append(out, w.id+"="+v)
		}
	}
	return strings.Join(out, "&")
}

// ParamsOfState is the sound a State names. What it names and there is not is
// passed over.
func ParamsOfState(state string) Params {
	p := stateBase
	for kv := range strings.SplitSeq(state, "&") {
		id, v, _ := strings.Cut(kv, "=")
		for _, w := range stateWords {
			if w.id == id && v != "" && strings.Contains(w.takes, " "+v+" ") {
				*p.word(id) = v
			}
		}

		x, err := strconv.ParseFloat(v, 64)
		for _, n := range stateNumbers {
			if n.id == id && err == nil && !math.IsNaN(x) {
				*p.Field(id) = min(max(x, n.min), n.max)
			}
		}
	}
	return p

}

// VelocityOf is the MIDI velocity whose VelocityGain is nearest gain.
func VelocityOf(gain float64) int {
	return min(max(int(math.Round(127*math.Pow(max(gain, 0), 1/1.5))), 1), 127)
}

// voiceLevel is the Keys' level in a Voice, in percent.
const voiceLevel = "keys-lvl"

// Voice is a State with the level the Keys play it at, 0 to 1.
func Voice(p Params, level float64) string {
	out := voiceLevel + "=" + strconv.FormatFloat(math.Round(level*1e4)/100, 'g', -1, 64)
	if s := p.State(); s != "" {
		out += "&" + s
	}
	return out
}

// ParamsOfVoice is the sound and the level a Voice names.
func ParamsOfVoice(voice string) (p Params, level float64) {
	level = 0.8 // the knob's reset
	first, _, _ := strings.Cut(voice, "&")
	if v, ok := strings.CutPrefix(first, voiceLevel+"="); ok {
		if x, err := strconv.ParseFloat(v, 64); err == nil && x >= 0 && x <= 100 {
			level = x / 100
		}
	}
	return ParamsOfState(voice), level
}
