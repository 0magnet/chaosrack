package attractor

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/led"
)

// How a module says that a knob or a selector has a place where its effect is
// off (effectpanel.go).

// EffectOff is that place of a selector.
const EffectOff = "off"

// offUnder has knob d off a step under its lowest, where nothing was, and as the
// rack opens. Between the two places there is nothing.
func offUnder(d ControlDesc) ControlDesc {
	low := d.Min
	d = offAt(d, offRound(low-d.Step))
	d.Min, d.OffApart = d.Def, true
	return d
}

// offAt has knob d off at v, one of its values, and as the rack opens.
func offAt(d ControlDesc, v float64) ControlDesc {
	d.First = controlValue(d.Def)
	d.Def = v
	d.Off = controlValue(v)
	return d
}

// offFirst has selector d off at the bottom, and as the rack opens.
func offFirst(d ControlDesc) ControlDesc {
	d.First, d.SelectDef, d.Off = d.SelectDef, EffectOff, EffectOff
	d.Options = append([]ControlOption{{Value: EffectOff, Text: EffectOff}}, d.Options...)
	return d
}

// offRound is x without the last digits of a sum of tenths.
func offRound(x float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 6, 64), 64) //nolint:errcheck // it was just written
	return v
}

// controlValue is x as a control's value is written.
func controlValue(x float64) string { return strconv.FormatFloat(x, 'g', -1, 64) }

// Lowest is the least value the control's effect is on at.
func (d *ControlDesc) Lowest() float64 {
	if d.OffApart {
		return offRound(d.Min + d.Step)
	}
	return d.Min
}

// Settle is v, or the nearer of off and the lowest where it is between them.
func (d *ControlDesc) Settle(v float64) float64 {
	if low := d.Lowest(); d.OffApart && v < low {
		if v <= (d.Min+low)/2 {
			return d.Min
		}
		return low
	}
	return v
}

// OffValue reports whether the control has its effect off at v.
func (d *ControlDesc) OffValue(v string) bool { return d.Off != "" && sameValue(v, d.Off) }

// Word is what the control's readout says in words at v, "" where it is a number.
func (d *ControlDesc) Word(v float64) string {
	at := controlValue(v)
	if d.OffValue(at) {
		return EffectOff
	}
	for _, w := range d.Words {
		if sameValue(at, w.Value) {
			return w.Text
		}
	}
	return ""
}

// routeLabel is the control's name on the Mod matrix, after its effect's.
func (d *ControlDesc) routeLabel() string {
	if d.Route != "" {
		return d.Route
	}
	return d.Label
}

// readoutValue is the value typed into the control's readout, a number or one of
// its words.
func (d *ControlDesc) readoutValue(text string) (float64, error) {
	word := strings.ToLower(strings.TrimSpace(text))
	if word == EffectOff && d.Off != "" {
		return strconv.ParseFloat(d.Off, 64)
	}
	for _, w := range d.Words {
		if word == w.Text {
			return strconv.ParseFloat(w.Value, 64)
		}
	}
	return led.Parse(text)
}

// SettleText is value as control id holds it where it has an off: that by its
// word, and nothing between it and the lowest. Any other comes back as it is.
func SettleText(id, value string) string {
	d := ModuleControl(id)
	if d == nil || d.IsSelect || d.Off == "" {
		return value
	}
	v, err := d.readoutValue(value)
	if err != nil {
		return value
	}
	return controlValue(d.Settle(min(max(v, d.Min), d.Max)))
}

// Stepped is where one detent from to v leaves the control: in or out of off
// where there is nothing between that and the lowest.
func (d *ControlDesc) Stepped(from, v float64) float64 {
	if !d.OffApart {
		return v
	}
	return switchPot{off: d.Min, low: d.Lowest()}.step(from, v)
}

// Reading is what the control's readout says at v.
func (d *ControlDesc) Reading(v float64) string {
	v = d.Settle(v)
	if w := d.Word(v); w != "" {
		return w
	}
	digits, dec := d.readoutDigits()
	if d.LEDFloat {
		return led.Floating(v, digits, dec, d.Signed)
	}
	return led.Format(v, digits, dec, d.Signed)
}

// effectsSourceTexts are what the display calls SOURCE's two places for the
// machine's sound: whether there is any is for it to say.
func effectsSourceTexts(offered bool) map[string]string {
	if offered {
		return map[string]string{EffectsSystem: "system", EffectsBoth: "all+sys"}
	}
	return map[string]string{EffectsSystem: "no sys", EffectsBoth: "all only"}
}

// EffectsSourceUnrouted are those of a rack that can not route it.
func EffectsSourceUnrouted() map[string]string { return effectsSourceTexts(false) }

// readoutDigits are how many digits the control's readout has before its point and
// after it.
func (d *ControlDesc) readoutDigits() (digits, decimals int) {
	step := d.Step
	if d.LEDStep != 0 {
		step = d.LEDStep
	}
	return led.IntDigits(d.readoutRange()), led.Decimals(step, controlhand.FineRatio)
}

// readoutRange is what the readout shows from and to, which for a knob that is
// mapped, as Speed's, is not the knob's own numbers.
func (d *ControlDesc) readoutRange() (low, high float64) {
	if d.LEDMax != 0 {
		return d.LEDMin, d.LEDMax
	}
	return d.Min, d.Max
}
