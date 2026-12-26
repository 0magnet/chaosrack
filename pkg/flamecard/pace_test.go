package flamecard

import "testing"

// The rounds go up while the frames are quick and down when they are late, are
// shared by the pictures, and are few in a page's first frame, whose time is 0.
func TestPace(t *testing.T) {
	var p pace
	p.frame(0)
	if n := p.share(); n != paceFirst {
		t.Fatalf("the first frame has %d rounds", n)
	}
	if p.frame(0) {
		t.Error("the same frame began twice")
	}
	now := 0.0
	run := func(frames, pictures int, long float64) (n int) {
		for range frames {
			now += long
			p.frame(now)
			for range pictures {
				n = p.share()
			}
		}
		return n
	}
	if n := run(200, 1, 16.7); n != paceMost {
		t.Errorf("quick frames come to %d rounds", n)
	}
	if n := run(200, 4, 16.7); n != paceMost/4 {
		t.Errorf("a picture of four has %d rounds", n)
	}
	if n := run(200, 1, 40); n != 1 {
		t.Errorf("late frames come to %d rounds", n)
	}
}
