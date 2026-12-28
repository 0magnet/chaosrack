package scene

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/transition"
)

func rgbFrame(w, h int, fill byte) []byte {
	px := make([]byte, w*h*3)
	for i := range px {
		px[i] = fill
	}
	return px
}

func pixelAt(px []byte, w, x, y int) byte { return px[(y*w+x)*3] }

func setPixel(px []byte, w, x, y int, v byte) {
	o := (y*w + x) * 3
	px[o], px[o+1], px[o+2] = v, v, v
}

func TestEffectsMirrorFoldsTheFrame(t *testing.T) {
	const w, h = 8, 6
	var e frameEffects
	px := rgbFrame(w, h, 0)
	setPixel(px, w, 1, 1, 200)
	if err := e.apply(px, w, h, &scenekit.Effects{Mirror: scenekit.MirrorXY}); err != nil {
		t.Fatal(err)
	}
	for _, p := range [][2]int{{1, 1}, {6, 1}, {1, 4}, {6, 4}} {
		if v := pixelAt(px, w, p[0], p[1]); v != 200 {
			t.Errorf("pixel %v is %d, not the mirrored 200", p, v)
		}
	}
	if err := e.apply(px, w, h, &scenekit.Effects{Mirror: "z"}); err == nil {
		t.Error("mirror z was taken")
	}
}

// A dot shown once fades frame by frame under feedback, and a background
// kept by feedback stays as it is.
func TestEffectsFeedbackDecaysAndKeepsTheBackground(t *testing.T) {
	const w, h, back = 9, 9, 30
	var e frameEffects
	fx := &scenekit.Effects{Feedback: 0.8}
	px := rgbFrame(w, h, back)
	setPixel(px, w, 4, 4, 250)
	if err := e.apply(px, w, h, fx); err != nil {
		t.Fatal(err)
	}
	last := 250
	for range 5 {
		px = rgbFrame(w, h, back)
		if err := e.apply(px, w, h, fx); err != nil {
			t.Fatal(err)
		}
		v := int(pixelAt(px, w, 4, 4))
		if v >= last || v < back {
			t.Fatalf("the dot went from %d to %d", last, v)
		}
		last = v
		if c := pixelAt(px, w, 0, 0); c != back {
			t.Fatalf("the background went from %d to %d", back, c)
		}
	}
}

func TestEffectsWarpZoomsAboutTheCenter(t *testing.T) {
	const w, h = 21, 21
	src := rgbFrame(w, h, 0)
	setPixel(src, w, 15, 10, 255)
	dst := transition.FrameWarp(nil, src, w, h, 2, 0)
	// At zoom 2 the dot 5 right of the center lands 10 right of it.
	if v := pixelAt(dst, w, 20, 10); v != 255 {
		t.Errorf("the zoomed dot is %d at x=20", v)
	}
	if v := pixelAt(dst, w, 15, 10); v != 0 {
		t.Errorf("x=15 kept %d", v)
	}
}

func TestEffectsBloomGlowsAroundBrightOnly(t *testing.T) {
	const w, h = 64, 64
	var e frameEffects
	dim := rgbFrame(w, h, 80)
	if err := e.apply(dim, w, h, &scenekit.Effects{Bloom: 1}); err != nil {
		t.Fatal(err)
	}
	if v := pixelAt(dim, w, 32, 32); v != 80 {
		t.Errorf("a dim frame bloomed to %d", v)
	}
	px := rgbFrame(w, h, 0)
	for y := 28; y < 36; y++ {
		for x := 28; x < 36; x++ {
			setPixel(px, w, x, y, 255)
		}
	}
	if err := e.apply(px, w, h, &scenekit.Effects{Bloom: 1}); err != nil {
		t.Fatal(err)
	}
	if v := pixelAt(px, w, 40, 32); v == 0 {
		t.Error("nothing glows beside the bright square")
	}
	if v := pixelAt(px, w, 2, 2); v != 0 {
		t.Errorf("the far corner glows %d", v)
	}
}

func BenchmarkEffects1080p(b *testing.B) {
	const w, h = 1920, 1080
	var e frameEffects
	fx := &scenekit.Effects{Feedback: 0.9, Zoom: 1.02, Turn: 0.006, Mirror: scenekit.MirrorXY, Bloom: 1}
	px := rgbFrame(w, h, 100)
	for b.Loop() {
		if err := e.apply(px, w, h, fx); err != nil {
			b.Fatal(err)
		}
	}
}
