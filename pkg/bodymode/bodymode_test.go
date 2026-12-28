package bodymode

import (
	"math"
	"testing"
)

func TestWhatIsBentAtTheMiddleAndTheRim(t *testing.T) {
	for _, m := range PlateModesLowest {
		if middle := math.Abs(PlateBentAt(m, 0)); m.Lines > 0 && middle > 1e-12 || m.Lines == 0 && middle < 0.9 {
			t.Errorf("%v moves the middle by %v", m, middle)
		}
		if rim := math.Abs(PlateBentAt(m, 1)); m.Circles == 0 && math.Abs(rim-1) > 1e-9 {
			t.Errorf("%v moves the rim by %v", m, rim)
		}
	}
	for l := 2; l < 18; l++ {
		if at := BallBentAt(l, 0); math.Abs(at-1) > 1e-9 {
			t.Errorf("the ball moves by %v where it is struck, in mode %d", at, l)
		}
	}
}
