package attractor

import "testing"

// A HOLD turned up changes the trail over a second or more and not in one
// frame, waits for the flow to come near, and then gives the trail back its
// own pace. A trail that starts out held is not slowed.
func TestTrailCatchShowsTheLoopForming(t *testing.T) {
	const n = 10000
	var c TrailCatch
	if _, on := c.Points(n, 1, 2, true); on {
		t.Error("a trail that opened held is slowed")
	}
	if _, on := c.Points(n, 1, 0, false); !on {
		t.Error("letting go is not shown")
	}
	c = TrailCatch{}
	c.Points(n, 1, 0, false)
	frames, run := 0, 0
	for ; frames < 1000; frames++ {
		k, on := c.Points(n, 1, 1, frames >= 60)
		if !on {
			break
		}
		if k > n/50 {
			t.Fatalf("%d points in a frame of %d", k, n)
		}
		if frames >= 60 {
			run += k
		}
	}
	if frames < 140 || frames > 160 || run < n {
		t.Errorf("caught after 60 frames, it took %d frames and ran %d points, want about 150 and the whole trail", frames, run)
	}
	if _, on := c.Points(n, 1, 1, true); on {
		t.Error("still slowed once settled")
	}
	c.Points(n, 1, 2, false)
	for range trailCatchMost {
		c.Points(n, 1, 2, false)
	}
	if _, on := c.Points(n, 1, 2, false); on {
		t.Error("a loop the flow never comes near slows the trail for good")
	}
}
