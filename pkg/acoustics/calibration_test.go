package acoustics

import (
	"math"
	"strings"
	"testing"
)

func TestCalibrationParse(t *testing.T) {
	for name, text := range map[string]string{
		"miniDSP":          "\"Sens Factor =-1.378dB, SERNO: 7000000\"\n20.00\t-1.0\n200.00\t1.0\n20000.0\t3.0\n",
		"spaces":           "* a comment\r\n  20  -1\r\n  200   1.0\r\n  20000 3\r\n",
		"commas":           "# Hz, dB, degrees\n20, -1, 10\n200, 1, -20\n20000, 3, 0\n",
		"semicolons":       "; made by hand\n20;-1\n200;1\n20000;3\n",
		"a heading":        "Freq(Hz) SPL(dB)\n20 -1\n200 1\n20000 3",
		"byte order mark":  "\ufeff20 -1\n200 1\n20000 3",
		"old line endings": "20 -1\r200 1\r20000 3\r",
		"exponents":        "2e1 -1e0\n2.0E2 1\n2e4 +3\n\n",
	} {
		c, err := CalibrationParse(text)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for f, want := range map[float64]float64{5: -1, 20: -1, math.Sqrt(20 * 200): 0, 200: 1, 2000: 2, 20000: 3, 40000: 3} {
			if db, _ := c.At(f); math.Abs(db-want) > 1e-9 {
				t.Errorf("%s: %g dB at %g Hz, not %g", name, db, f, want)
			}
		}
	}
	c, _ := CalibrationParse("20 0 170\n200 0 -170\n") //nolint:errcheck // parsed above
	if _, degrees := c.At(math.Sqrt(20 * 200)); math.Abs(math.Abs(degrees)-180) > 1e-9 {
		t.Errorf("between 170 and -170 degrees is %g", degrees)
	}
	if db, degrees := (&Calibration{}).At(100); db != 0 || degrees != 0 {
		t.Error("no calibration takes something off")
	}
}

func TestCalibrationRefused(t *testing.T) {
	for name, text := range map[string]string{
		"empty":        "",
		"words":        "this is\nnot a calibration\n",
		"one line":     "20 1\n",
		"one column":   "20\n30\n",
		"four columns": "20 1 2 3\n30 1 2 3\n",
		"falling":      "200 1\n20 1\n",
		"twice":        "20 1\n20 1\n",
		"below 0":      "-20 1\n20 1\n",
		"loud":         "20 1\n200 900\n",
		"broken":       "20 1\n200 x\n",
		"not even":     "20 1\n200 1 3\n",
		"NaN":          "20 1\n200 NaN\n",
		"a picture":    "\x89PNG\r\n\x1a\n\x00\x00",
		"radio":        "1000000 1\n2000000 1\n",
		"huge":         strings.Repeat("# x\n", CalibrationBytesMost/4+1),
	} {
		c, err := CalibrationParse(text)
		if err == nil || !c.Empty() {
			t.Errorf("%s is taken", name)
			continue
		}
		t.Logf("%s: %v", name, err)
	}
}

func TestCalibrationTaken(t *testing.T) {
	s := LogSweepFor(-20, responseRate)
	r := responseTest(t, sweepPlayed(s, responseRate, 0.1, nil), responseRate, s)
	mic, err := CalibrationParse("20 -6 30\n1000 0 0\n20000 4 -40\n")
	if err != nil {
		t.Fatal(err)
	}
	c := r.Curve.CalibrationTake(&mic)
	db, degrees := curveOff(&c, 30, 18000, func(f float64) (float64, float64) {
		d, p := mic.At(f)
		return -d, -p
	})
	if db > 0.1 || degrees > 2 {
		t.Errorf("off by %g dB and %g degrees", db, degrees)
	}
}
