//go:build !js

package scene

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestCaptionIsPaintedAndFades(t *testing.T) {
	const w, h = 320, 180
	p := &Player{opt: Options{Width: w, Height: h}}
	// brightest is the brightest a black frame gets under c.
	brightest := func(c *scenekit.Caption) (most byte) {
		t.Helper()
		px := make([]byte, w*h*3)
		if err := p.captionPaint(px, 0, c); err != nil {
			t.Fatal(err)
		}
		for _, v := range px {
			most = max(most, v)
		}
		return most
	}
	full := brightest(&scenekit.Caption{Text: "Words"})
	half := brightest(&scenekit.Caption{Text: "Words", Fade: 0.5})
	if full < 250 || half < 90 || half > 160 {
		t.Errorf("shown the words are at %d, half faded at %d", full, half)
	}
	if got := brightest(&scenekit.Caption{Text: "Words", Fade: 1}); got != 0 {
		t.Errorf("faded out they are at %d", got)
	}
	if got := brightest(nil); got != 0 {
		t.Errorf("no caption paints %d", got)
	}
	for _, c := range []scenekit.Caption{{Text: "a", Position: "left"}, {Text: strings.Repeat("a", scenekit.CaptionMost+1)}} {
		if err := p.captionPaint(make([]byte, w*h*3), 0, &c); err == nil {
			t.Errorf("%.10q at %q is taken", c.Text, c.Position)
		}
	}
}

// Over a panel that is up, the words stand above it and grow into the room.
func TestCaptionStaysAboveThePanel(t *testing.T) {
	const w, h, covers = 320, 180, 120
	p := &Player{opt: Options{Width: w, Height: h}}
	px := make([]byte, w*h*3)
	if err := p.captionPaint(px, covers, &scenekit.Caption{Text: "Words", Position: scenekit.CaptionMiddle}); err != nil {
		t.Fatal(err)
	}
	rows := 0
	for y := range h {
		lit := false
		for _, v := range px[y*w*3 : (y+1)*w*3] {
			lit = lit || v > 128
		}
		if lit && y >= h-covers {
			t.Fatalf("words on row %d, on the panel", y)
		}
		if lit {
			rows++
		}
	}
	if rows < 5 {
		t.Errorf("the words are %d rows high, want them to have grown", rows)
	}
	for _, c := range []struct{ size, room, want float64 }{{1, 1, 1}, {1.5, 0.5, 3}, {1.5, 0.2, 3.6}, {5, 0.5, 5}, {1, 0, 1}} {
		if got := CaptionInRoom(racklink.Caption{Size: c.size}, c.room).Size; got != c.want {
			t.Errorf("size %v in %v of the picture is %v, want %v", c.size, c.room, got, c.want)
		}
	}
}
