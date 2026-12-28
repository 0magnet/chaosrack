package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// toneHz is the pitch of the plain tone in x, which is about near: the turns
// of phase between its two halves say how far off it is.
func toneHz(x []float32, near float64) float64 {
	half := len(x) / 2
	phase := func(from int) float64 {
		var re, im float64
		for i := range half {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(half))
			sin, cos := math.Sincos(2 * math.Pi * near * float64(from+i) / sampleRate)
			re += w * float64(x[from+i]) * cos
			im -= w * float64(x[from+i]) * sin
		}
		return math.Atan2(im, re)
	}
	turn := math.Remainder(phase(half)-phase(0), 2*math.Pi)
	return near + turn/(2*math.Pi)*sampleRate/float64(half)
}

// Every key of every scale sounds at its ratio over the root, as the file it
// is from has it, to a hundredth of a cent.
func TestEveryScaleSoundsAtItsRatios(t *testing.T) {
	quarter := func(top, under float64, n int) float64 { return top * math.Pow(2, float64(n)/4) / under }
	for scale, ratios := range map[string][12]float64{
		keysynth.TuningJust5:       {1, 16. / 15, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 45. / 32, 3. / 2, 8. / 5, 5. / 3, 9. / 5, 15. / 8},
		keysynth.TuningPythagorean: {1, 256. / 243, 9. / 8, 32. / 27, 81. / 64, 4. / 3, 1024. / 729, 3. / 2, 128. / 81, 27. / 16, 16. / 9, 243. / 128},
		keysynth.TuningJust7:       {1, 21. / 20, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 7. / 5, 3. / 2, 8. / 5, 5. / 3, 7. / 4, 15. / 8},
		keysynth.TuningHarmonics:   {1, 17. / 16, 9. / 8, 19. / 16, 5. / 4, 21. / 16, 11. / 8, 3. / 2, 13. / 8, 27. / 16, 7. / 4, 15. / 8},
		keysynth.TuningSuperJust:   {1, 17. / 16, 9. / 8, 6. / 5, 5. / 4, 4. / 3, 11. / 8, 3. / 2, 13. / 8, 5. / 3, 7. / 4, 15. / 8},
		keysynth.TuningWellTuned:   {1, 567. / 512, 9. / 8, 147. / 128, 21. / 16, 1323. / 1024, 189. / 128, 3. / 2, 49. / 32, 7. / 4, 441. / 256, 63. / 32},
		keysynth.TuningWerckmeister: {1, 256. / 243, quarter(64, 81, 2), 32. / 27, quarter(256, 243, 1), 4. / 3, 1024. / 729,
			quarter(8, 9, 3), 128. / 81, quarter(1024, 729, 1), 16. / 9, quarter(128, 81, 1)},
	} {
		worst := 0.0
		root := 0.0
		for step, ratio := range ratios {
			k := tunedBank("sine", keysynth.Tuning{Amount: 1, Scale: scale, Root: "c"})
			k.down(60+step, 0)
			x := bankRender(k, sampleRate)
			want := keysynth.Hz(60) * ratio
			off := 1200 * math.Log2(toneHz(x[sampleRate/4:], want)/want)
			// A tone some hertz off could read as none: then it is not at want.
			level := toneLevel(x[sampleRate/4:], want)
			if step == 0 {
				root = level
			}
			if level < 0.95*root {
				t.Errorf("%s: %d keys up is %.3f of the root", scale, step, level/root)
			}
			worst = max(worst, math.Abs(off))
			if math.Abs(off) > 0.01 {
				t.Errorf("%s: %d keys up is %.4f cents off", scale, step, off)
			}
		}
		t.Logf("%s: %.5f cents off at most", scale, worst)
	}
}

// toneLevel is how strong the tone at hz is in x.
func toneLevel(x []float32, hz float64) float64 {
	var re, im float64
	for i, v := range x {
		w := 1 - math.Cos(2*math.Pi*float64(i)/float64(len(x)))
		sin, cos := math.Sincos(2 * math.Pi * hz * float64(i) / sampleRate)
		re, im = re+w*float64(v)*cos, im+w*float64(v)*sin
	}
	return 2 * math.Hypot(re, im) / float64(len(x))
}
