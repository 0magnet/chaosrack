package attractor

import (
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// An angle of the model inside, or of the camera at the cube, with its speed in one cell as the View module's have:
// the knob turns the angle, and its cap and the small knob the speed.

// The speeds of the Inside module's X, Y and Z, in the units of the View module's.
const (
	InsideRateX = "inside-rate-x"
	InsideRateY = "inside-rate-y"
	InsideRateZ = "inside-rate-z"
)

// InsideAngles are the angles, and InsideRates the speed of each.
var (
	InsideAngles = [3]string{InsideX, InsideY, InsideZ}
	InsideRates  = [3]string{InsideRateX, InsideRateY, InsideRateZ}
)

// angleRates are the speeds of all such angles, by their ids.
var angleRates = func() map[string]string {
	out := map[string]string{}
	for i := range 3 {
		out[InsideAngles[i]], out[CubeCameraAngles[i]] = InsideRates[i], CubeCameraRates[i]
	}
	return out
}()

// AngleRate is the speed of the angle id, or "" where id is no such angle.
func AngleRate(id string) string { return angleRates[id] }

// AngleRated reports whether id is such a speed.
func AngleRated(id string) bool {
	return slices.Contains(InsideRates[:], id) || slices.Contains(CubeCameraRates[:], id)
}

// AngleTurned is the angle deg after seconds at rate, over -180 to 180.
func AngleTurned(deg, rate, seconds float64) float64 {
	return controlhand.Circled(deg+rate*SpinPerUnit*seconds*180/math.Pi, -180, 180)
}

// AngleRead is what the display of the angle deg says: 0 to 359, as the View's.
func AngleRead(deg float64) float64 {
	return math.Mod(math.Round(controlhand.Circled(deg, 0, 360)), 360)
}

// AngleText is that in its three digits.
func AngleText(deg float64) string {
	return strconv.Itoa(1000 + int(AngleRead(deg)))[1:]
}

// angleRing is the ring round such a knob, which lights where it points.
var angleRing = turnSpec{kind: turnWrap, lo: 0, hi: 360}

// angleControl is the angle id about axis label, with its speed.
func angleControl(id, label, key, rateKey string) ControlDesc {
	return ControlDesc{ID: id, Label: label, Min: -180, Max: 180, Step: 1, PermaKey: key,
		SliderToVal: AngleRead, LEDMin: 0, LEDMax: 359, LEDStep: 10,
		ValToSlider: func(v float64) float64 { return controlhand.Circled(v, -180, 180) },
		Inner:       &ControlDesc{ID: AngleRate(id), Label: "ω", Min: -1, Max: 1, Step: 0.1, Signed: true, PermaKey: rateKey}}
}
