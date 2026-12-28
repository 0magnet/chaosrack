package rackhost

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/bodymode"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// bodyBank is a keyboard whose string layer is body, a plain struck one.
func bodyBank(body string) *keyBank {
	k := newKeyBank()
	k.p = keysynth.ParamsOfState("syn-body=" + body + "&syn-nse=0&syn-uni=0&syn-strk=0&syn-part=16")
	k.lvl = 1
	return &k
}

// Every body is heard at the overtones its source gives, to a cent, and they are
// as strong as TILT has them.
func TestBodiesAreHeardAtTheirOvertones(t *testing.T) {
	bessel := func(zeros ...float64) (out []float64) {
		for _, z := range zeros {
			out = append(out, z/2.404826)
		}
		return out
	}
	turns := func(first float64, of ...float64) (out []float64) {
		for _, b := range of {
			out = append(out, first*b*b/of[0]/of[0])
		}
		return out
	}
	var plate []float64 // held to its source in pkg/vibration
	for _, m := range bodymode.PlateModesLowest[:8] {
		plate = append(plate, bodymode.PlatePitch(m)/bodymode.PlatePitch(bodymode.PlateModesLowest[0]))
	}
	for body, ratios := range map[string][]float64{
		keysynth.BodyString: {1, 2, 3, 4, 5, 6, 7, 8},
		// The roots of cos x cosh x = 1, and from the fourth on.
		keysynth.BodyBar:  turns(1, 4.730041, 7.853205, 10.995608, 14.137165, 17.278760),
		keysynth.BodyTube: turns(2, 14.137165, 17.278760, 20.420352, 23.561945),
		keysynth.BodyBell: {0.5, 1, 1.183, 1.506, 2, 2.514, 2.662, 3.011, 4.166, 5.433, 6.796, 8.215},
		// The zeros of J0, J1, J2 and so on (Abramowitz and Stegun, table 9.5).
		keysynth.BodyDrum:  bessel(2.404826, 3.831706, 5.135622, 5.520078, 6.380162, 7.015587, 7.588342, 8.417244),
		keysynth.BodyPlate: plate,
		keysynth.BodyBall:  {1, math.Sqrt(30. / 8), 3, math.Sqrt(140. / 8), math.Sqrt(240. / 8)},
	} {
		k := bodyBank(body)
		k.p.Sus, k.p.Inhm = 1, 0
		k.down(60, 0)
		x := bankRender(k, 2*sampleRate)[sampleRate/2:]
		worst, first := 0.0, 0.0
		for i, ratio := range ratios {
			hz := keysynth.Hz(60) * ratio
			cents := 1200 * math.Log2(toneHz(x, hz)/hz)
			worst = max(worst, math.Abs(cents))
			level := toneLevel(x, hz)
			far := ratio
			if body == keysynth.BodyTube {
				far /= 2
			}
			if i == 0 {
				first = level
			}
			if want := math.Pow(max(far, 1), -1.15); math.Abs(cents) > 1 || math.Abs(level/first/want-1) > 0.05 {
				t.Errorf("%s: the overtone at %.3f is %.2f cents off, at %.3f of the first, want %.3f", body, ratio, cents, level/first, want)
			}
		}
		t.Logf("%s: %.3f cents off at most", body, worst)
	}
}

// Whatever rings, a chord is no louder than the string's, starts and stops with
// no click, and STRK, DAMP and TILT change it.
func TestBodiesKeepTheStringsLevel(t *testing.T) {
	play := func(state string) (peak, power float64, out []float32) {
		k := newKeyBank()
		k.p, k.lvl = keysynth.ParamsOfState(state), 1
		for _, m := range []int{48, 55, 60, 64} {
			k.down(m, 0)
		}
		out = bankRender(&k, sampleRate)
		for _, m := range []int{48, 55, 60, 64} {
			k.up(m)
		}
		out = append(out, bankRender(&k, sampleRate/2)...)
		for i := 1; i < len(out); i++ {
			peak = max(peak, math.Abs(float64(out[i])))
			power += float64(out[i]) * float64(out[i])
		}
		return peak, math.Sqrt(power / float64(len(out))), out
	}
	for _, more := range []string{"&syn-nse=0", "&syn-nse=0&syn-tilt=0.3&syn-part=16", "&syn-nse=0&syn-strk=0", "&syn-nse=0&syn-strk=0.5&syn-damp=2"} {
		most, loud, _ := play("syn-str=1" + more)
		for _, body := range keysynth.Bodies[1:] {
			peak, power, out := play("syn-body=" + body + more)
			t.Logf("%-6s%s: peak %.2f of the string's, %.1f dB", body, more, peak/most, 20*math.Log10(power/loud))
			if begun, ended := math.Abs(float64(out[5])), math.Abs(float64(out[len(out)-1])); begun > 0.1*peak || ended > 1e-3 {
				t.Errorf("%s%s jumps to %.3f, and stops at %.4f", body, more, begun, ended)
			}
			if peak > 1.25*most {
				t.Errorf("%s%s peaks at %.2f, the string at %.2f", body, more, peak, most)
			}
		}
	}
	for _, body := range keysynth.Bodies[1:] {
		_, _, was := play("syn-nse=0&syn-body=" + body)
		for _, turned := range []string{"syn-strk=0.4", "syn-damp=2", "syn-tilt=3", "syn-part=3", "syn-dec=0.3", "syn-uni=5"} {
			if _, _, now := play("syn-nse=0&syn-body=" + body + "&" + turned); slices.Equal(was, now) {
				t.Errorf("%s: %s does nothing", body, turned)
			}
		}
	}
}

// BODY from the panel reaches the notes, a built-in preset puts the string
// back, and a saved one keeps the body.
func TestBodyFromThePanel(t *testing.T) {
	r := newRack(t)
	if _, ok := r.byID["syn-body"]; !ok {
		t.Skip("the catalog is from before BODY")
	}
	set(t, r, "syn-body", keysynth.BodyBell)
	if got := r.sound.keys.p.Body; got != keysynth.BodyBell {
		t.Fatalf("the keys have %q", got)
	}
	set(t, r, "syn-preset", "hpschd")
	if got := r.sound.keys.p.Body; got != keysynth.BodyString {
		t.Errorf("a preset leaves %q", got)
	}
}
