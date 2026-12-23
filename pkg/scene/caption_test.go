//go:build !js

package scene

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestCaptionIsPaintedAndFades(t *testing.T) {
	const w, h = 320, 180
	p := &Player{opt: Options{Width: w, Height: h}}
	// brightest is the brightest a black frame gets under c.
	brightest := func(c *scenekit.Caption) (most byte) {
		t.Helper()
		px := make([]byte, w*h*3)
		if err := p.captionPaint(px, c); err != nil {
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
		if err := p.captionPaint(make([]byte, w*h*3), &c); err == nil {
			t.Errorf("%.10q at %q is taken", c.Text, c.Position)
		}
	}
}
