package attractor

import (
	"slices"
	"testing"
)

// runPerSecond is how far a trail n points long runs on in a second of
// frames at hz, each frame timed as the clock reports it.
func runPerSecond(n int, hz float64) int {
	var p TrailPace
	total := 0
	for range int(hz) {
		total += p.Points(n, FramesElapsed(1000/hz))
	}
	return total
}

func TestTrailPaceRunsAWholeTrailEachSixtyHertzFrame(t *testing.T) {
	var p TrailPace
	for f := range 600 {
		if got := p.Points(3000, FramesElapsed(1000.0/60)); got != 3000 {
			t.Fatalf("60 Hz frame %d ran on %d points, want the whole Trail, 3000", f, got)
		}
	}
}

// The property the pace exists for: the trail runs on as far in a second
// however the second is cut into frames.
func TestTrailPaceRunsTheSameDistanceASecondAtAnyRate(t *testing.T) {
	const n = 3000
	want := 60 * n
	for _, hz := range []float64{30, 50, 60, 75, 120, 144, 240} {
		if got := runPerSecond(n, hz); got < want-1 || got > want+1 {
			t.Errorf("at %v Hz the trail ran on %d points a second, want %d", hz, got, want)
		}
	}
}

// A short trail on a fast display runs on less than a point some frames:
// what is left over is carried, not lost.
func TestTrailPaceCarriesPartsOfAPoint(t *testing.T) {
	if got := runPerSecond(2, 144); got < 119 || got > 121 {
		t.Errorf("a 2 point trail at 144 Hz ran on %d points a second, want 120", got)
	}
}

func TestTrailPaceCatchesUpNoMoreThanTheClamp(t *testing.T) {
	var p TrailPace
	if got := p.Points(1000, FramesElapsed(30000)); got != 6000 {
		t.Errorf("after a 30 s gap the trail ran on %d points, want the clamp's 6000", got)
	}
}

func TestTrailSlideKeepsTheWindowsLength(t *testing.T) {
	win := []int{0, 1, 2, 3, 4}
	from, skip := TrailSlide(win, 2)
	if from != 3 || skip != 0 || !slices.Equal(win[:3], []int{2, 3, 4}) {
		t.Errorf("a slide of 2 gave from %d skip %d window %v, want from 3 skip 0 and 2 3 4 kept first", from, skip, win)
	}
	if from, skip := TrailSlide(win, 5); from != 0 || skip != 0 {
		t.Errorf("a slide of the whole window gave from %d skip %d, want 0 0", from, skip)
	}
	if from, skip := TrailSlide(win, 12); from != 0 || skip != 7 {
		t.Errorf("a slide of 12 over 5 gave from %d skip %d, want 0 7", from, skip)
	}
	if from, skip := TrailSlide(win, 0); from != 5 || skip != 0 {
		t.Errorf("a slide of 0 gave from %d skip %d, want 5 0", from, skip)
	}
}
