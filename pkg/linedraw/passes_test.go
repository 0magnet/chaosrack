package linedraw

import (
	"math"
	"testing"
)

func TestWidthPassesAreTheSquareBrush(t *testing.T) {
	if ps := WidthPasses(1); len(ps) != 1 || ps[0] != (Pass{0, 0, 1}) {
		t.Fatalf("width 1 is %v, want one pass in place", ps)
	}
	ps := WidthPasses(3)
	if len(ps) != 9 {
		t.Fatalf("width 3 has %d passes, want 9", len(ps))
	}
	var sx, sy float32
	for _, p := range ps {
		sx, sy = sx+p.X, sy+p.Y
		if p.X < -1 || p.X > 1 || p.Y < -1 || p.Y > 1 {
			t.Errorf("pass %v is outside the 3 pixel brush", p)
		}
	}
	if sx != 0 || sy != 0 {
		t.Errorf("the brush is not centered: %v, %v", sx, sy)
	}
}

func TestClipShiftMovesAfterTheDivide(t *testing.T) {
	p := Projection(Frame{W: 200, H: 100, Scale: 1, Aspect: 2, Dist: 5})
	s := ClipShift(p, 0.1, -0.2)
	x, y, z := float32(0.3), float32(-0.2), float32(0.5)
	clip := func(m [16]float32) (float32, float32) {
		cx := m[0]*x + m[4]*y + m[8]*z + m[12]
		cy := m[1]*x + m[5]*y + m[9]*z + m[13]
		cw := m[3]*x + m[7]*y + m[11]*z + m[15]
		return cx / cw, cy / cw
	}
	ax, ay := clip(p)
	bx, by := clip(s)
	if math.Abs(float64(bx-ax-0.1)) > 1e-5 || math.Abs(float64(by-ay+0.2)) > 1e-5 {
		t.Errorf("moved by %v, %v, want 0.1, -0.2", bx-ax, by-ay)
	}
}

func TestPhosphorKeepFollowsTime(t *testing.T) {
	p := Phosphors[1]
	one, two := p.Keep(1), p.Keep(2)
	if math.Abs(float64(one[0])-p.KR) > 1e-6 || math.Abs(float64(two[0])-p.KR*p.KR) > 1e-6 {
		t.Errorf("keep %v and %v, want %v a frame", one, two, p.KR)
	}
	if FramesSince(1.0/60) != 1 || FramesSince(100) != 600 || FramesSince(-1) != 0 {
		t.Error("FramesSince is not sixtieths of a second up to 600")
	}
	var u Uniforms
	u.PhosphorLook(p)
	if u.Colors != 1 || u.Base != p.Color() {
		t.Errorf("look %d %v, want one color %v", u.Colors, u.Base, p.Color())
	}
}

func TestGlowKeepStopsShortOfOne(t *testing.T) {
	if GlowKeep(0, 1) != 0 || GlowKeep(math.NaN(), 1) != 0 {
		t.Error("no glow keeps something")
	}
	if GlowKeep(1, 1) != GlowMax {
		t.Errorf("full glow keeps %v a frame, want %v", GlowKeep(1, 1), GlowMax)
	}
	if got := GlowKeep(0.5, 2); math.Abs(got-0.25) > 1e-12 {
		t.Errorf("half over two frames is %v, want 0.25", got)
	}
}

func TestEffectsCompositeOf(t *testing.T) {
	c := EffectsCompositeOf(2, 0, 0.1, true, false, true)
	if c.Keep != 1 || c.Zoom != 1 || c.Fold != [2]float32{1, 0} {
		t.Errorf("got %+v", c)
	}
	if c := EffectsCompositeOf(0.5, 1.1, 0, false, true, false); c.Keep != 0 || c.Zoom != 1.1 || c.Fold != [2]float32{0, 1} {
		t.Errorf("with no last frame got %+v", c)
	}
	if w, h := EffectsGlowSize(1921, 1); w != 481 || h != 1 {
		t.Errorf("glow size %d by %d", w, h)
	}
}
