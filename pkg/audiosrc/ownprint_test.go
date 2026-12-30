package audiosrc

import (
	"math"
	"math/rand"
	"testing"
)

// printSound is seconds of a sound of a kind at rate, from time from.
func printSound(kind string, from, seconds float64, rate int) []float32 {
	noise := rand.New(rand.NewSource(int64(len(kind)))) //nolint:gosec // a test's
	var hz, phase [40]float64
	for i := range hz {
		hz[i], phase[i] = 60+noise.Float64()*1500, 2*math.Pi*noise.Float64()
	}
	x := make([]float32, int(seconds*float64(rate)))
	for i := range x {
		t := from + float64(i)/float64(rate)
		switch kind {
		case "low sine":
			x[i] = float32(0.3 * math.Sin(2*math.Pi*55*t))
		case "sine":
			x[i] = float32(0.3 * math.Sin(2*math.Pi*440*t))
		case "sine near it":
			x[i] = float32(0.3 * math.Sin(2*math.Pi*450*t))
		case "saw":
			x[i] = float32(0.3 * (2*math.Mod(110*t, 1) - 1))
		default:
			for k := range hz {
				x[i] += float32(0.03 * math.Sin(2*math.Pi*hz[k]*t+phase[k]))
			}
		}
	}
	return x
}

func printStereo(l []float32, gain float32) []float32 {
	x := make([]float32, 2*len(l))
	for i, v := range l {
		x[2*i], x[2*i+1] = gain*v, gain*v
	}
	return x
}

func TestAPrintIsKnownInItsOwnSoundAlone(t *testing.T) {
	kinds := []string{"low sine", "sine", "sine near it", "saw", "some music", "some other music"}
	for _, rate := range []int{44100, 48000} {
		for _, own := range kinds {
			x := printSound(own, 1, 0.2, rate)
			p, ok := OwnPrintOf(x, x, rate)
			if !ok {
				t.Fatalf("no print of %s", own)
			}
			sent, ok := OwnPrintFrom(OwnWordFromPage([]byte(p.Word().FromPage())))
			if !ok {
				t.Fatalf("the print of %s does not come back as said", own)
			}
			if n := len(p.Word().FromPage()); n > 1000 {
				t.Fatalf("a print of %d bytes does not fit in a datagram", n)
			}
			for _, other := range kinds {
				got := sent.Likeness(printStereo(printSound(other, 0.51237, 1.5, 48000), 0.2), 48000)
				if other == own && got < 0.985 || other != own && got > 0.9 {
					t.Errorf("a print of %s at %d Hz is %.3f like %s", own, rate, got, other)
				}
			}
		}
	}
}

func TestAPrintIsOfTheLouderSide(t *testing.T) {
	x := printSound("sine", 0, 0.2, 48000)
	p, ok := OwnPrintOf(make([]float32, len(x)), x, 48000)
	if !ok || !p.Right {
		t.Errorf("a sound on the right gives %v, right %v", ok, p.Right)
	}
	if _, ok := OwnPrintOf(make([]float32, len(x)), make([]float32, len(x)), 48000); ok {
		t.Error("silence gives a print")
	}
	if _, ok := OwnPrintOf(x[:100], x[:100], 48000); ok {
		t.Error("too short a sound gives a print")
	}
}

func BenchmarkOwnPrintLikeness(b *testing.B) {
	x := printSound("music", 1, 0.2, 48000)
	p, _ := OwnPrintOf(x, x, 48000)
	y := printStereo(printSound("music", 0.5, 1.6, 48000), 1)
	for b.Loop() {
		p.Likeness(y, 48000)
	}
}
