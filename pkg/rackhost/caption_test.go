package rackhost

import (
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// litRows counts the rows of m with a pixel brighter than half.
func litRows(m *rackpic.Image) (first, last, n int) {
	first = -1
	for y := range m.H {
		for x := range m.W {
			if m.Px[3*(y*m.W+x)] > 128 {
				if first < 0 {
					first = y
				}
				last = y
				n++
				break
			}
		}
	}
	return first, last, n
}

func TestCaptionDrawsAtItsPositionAndFades(t *testing.T) {
	r := &Rack{}
	blank := func() *rackpic.Image { return &rackpic.Image{W: 320, H: 180, Px: make([]byte, 3*320*180)} }
	if err := r.CaptionSet(racklink.Caption{Text: "the Lorenz attractor", Position: "bottom", Size: 1}); err != nil {
		t.Fatal(err)
	}
	m := blank()
	r.captionDraw(m)
	first, _, n := litRows(m)
	if n == 0 || first < 180/2 {
		t.Fatalf("bottom caption lit %d rows from row %d", n, first)
	}
	captionSetOK(t, r, racklink.Caption{Text: "the Lorenz attractor", Position: "top", Size: 1})
	m = blank()
	r.captionDraw(m)
	if _, last, n := litRows(m); n == 0 || last > 180/2 {
		t.Fatalf("top caption lit %d rows to row %d", n, last)
	}
	captionSetOK(t, r, racklink.Caption{Text: "gone soon", Seconds: 0.01, Size: 1})
	time.Sleep(10*time.Millisecond + captionFade + 50*time.Millisecond)
	m = blank()
	r.captionDraw(m)
	if _, _, n := litRows(m); n != 0 {
		t.Fatalf("a caption past its time and fade lit %d rows", n)
	}
	captionSetOK(t, r, racklink.Caption{Text: "x", Size: 1})
	captionSetOK(t, r, racklink.Caption{})
	m = blank()
	r.captionDraw(m)
	if _, _, n := litRows(m); n != 0 {
		t.Fatalf("a cleared caption lit %d rows", n)
	}
}

func captionSetOK(t *testing.T, r *Rack, c racklink.Caption) {
	t.Helper()
	if err := r.CaptionSet(c); err != nil {
		t.Fatal(err)
	}
}
