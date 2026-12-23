//go:build !js

package subcmds

import (
	"bytes"
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackmcp"
)

// --caption is on the frame it is asked for, fades by the animation's own time
// and leaves the renderer's frame as it was.
func TestCaptionOnFrames(t *testing.T) {
	defer func(a rackmcp.CaptionSetArgs, fps int, out string) {
		renderCaptionArgs, renderFPS, renderOut = a, fps, out
		if err := captionSetUp(); err != nil {
			t.Error(err)
		}
	}(renderCaptionArgs, renderFPS, renderOut)
	const w, h = 160, 90
	renderCaptionArgs, renderFPS, renderOut = rackmcp.CaptionSetArgs{Text: "Hello", Seconds: 1}, 10, "a.png"
	if err := captionSetUp(); err != nil {
		t.Fatal(err)
	}
	bright := func(i int) (sum int) {
		px := make([]byte, 3*w*h)
		for _, v := range captionedRGB(px, w, h, i) {
			sum += int(v)
		}
		if !bytes.Equal(px, make([]byte, len(px))) {
			t.Error("the frame itself was written on")
		}
		return sum
	}
	if whole, half, gone := bright(0), bright(15), bright(20); whole == 0 || half <= whole/3 || half >= whole*2/3 || gone != 0 {
		t.Errorf("light at 0, 1.5 and 2 s is %d, %d and %d", whole, half, gone)
	}
	if m := captioned(image.NewRGBA(image.Rect(0, 0, w, h)), 0); bytes.Equal(m.Pix, rgbaOf(make([]byte, 3*w*h), w, h).Pix) {
		t.Error("nothing written on a still")
	}
	renderOut = "a.svg"
	if captionSetUp() == nil {
		t.Error("a caption taken for an .svg")
	}
}
