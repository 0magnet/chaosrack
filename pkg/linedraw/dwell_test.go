package linedraw

import "testing"

// A slow stretch is brighter than a fast one, and neither is out or past what a trace is.
func TestSlowIsBright(t *testing.T) {
	steps := []float32{9, 1, 1, 0.01, 40}
	StepDwells(steps)
	if steps[0] != 1 || steps[3] != dwellMost || steps[4] > dwellLeast+0.01 || steps[1] <= 1 {
		t.Errorf("the dwells are %v", steps)
	}
	still := []float32{0, 0, 0}
	StepDwells(still)
	if still[1] != dwellMost {
		t.Errorf("a trail that stands still has the dwells %v", still)
	}
	rest := []float32{0}
	StepDwells(rest)
	if rest[0] != 1 {
		t.Errorf("a beam at rest, one point, has the dwell %v", rest)
	}
}
