package linedraw

import "math"

// The passes every front end draws a line with: its width, the XY beam's
// halo, the phosphor's color and afterglow and the XY's GLOW. The page and
// the Gio window both read them here, so a wide line, a halo or a fading
// trace is the same on each.

// Pass is one draw of a line: moved X and Y pixels across and up, at Alpha
// of its strength.
type Pass struct{ X, Y, Alpha float32 }

// HaloPasses are the XY beam's passes: dim copies 0.7 pixels round the
// line, then the line itself last, so it sits on top of the halo. 0.7 is
// what the page has drawn (1.4 over the canvas's width in clip space).
var HaloPasses = []Pass{
	{0.7, 0, 0.35}, {-0.7, 0, 0.35}, {0, 0.7, 0.35}, {0, -0.7, 0.35},
	{0.7, 0.7, 0.22}, {-0.7, -0.7, 0.22}, {0.7, -0.7, 0.22}, {-0.7, 0.7, 0.22},
	{0, 0, 1},
}

// WidthPasses draw a line width pixels wide as one pixel lines across and
// down a square brush, the CPU brush rasterview draws with. One pass for a
// width of 1 or less.
func WidthPasses(width int) []Pass {
	n := max(width, 1)
	ps := make([]Pass, 0, n*n)
	for i := range n {
		for j := range n {
			ps = append(ps, Pass{float32(i) - float32(n-1)/2, float32(j) - float32(n-1)/2, 1})
		}
	}
	return ps
}

// PointSize is how many pixels across a point is drawn for a line width:
// the page's 2 for the thinnest, the width past that.
func PointSize(width int) float32 { return float32(max(width, 2)) }

// ClipShift is projection p moved dx, dy in clip space after the divide:
// a pass moved by pixels X, Y on a w by h viewport is ClipShift(p,
// 2X/w, 2Y/h).
func ClipShift(p [16]float32, dx, dy float32) [16]float32 {
	if dx == 0 && dy == 0 {
		return p
	}
	for c := range 4 {
		p[4*c] += dx * p[4*c+3]
		p[4*c+1] += dy * p[4*c+3]
	}
	return p
}

// MeshDrawWide draws m with u as width pixel lines on a w by h viewport,
// one WidthPasses pass each. Points are drawn once at PointSize.
func (d *Drawer) MeshDrawWide(m *Mesh, u Uniforms, width, w, h int) {
	passes := []Pass{{0, 0, 1}}
	if width > 1 && (len(m.Indices) > 0 || m.Strip) && w > 0 && h > 0 {
		passes = WidthPasses(width)
	}
	p := u.P
	for _, ps := range passes {
		u.P = ClipShift(p, 2*ps.X/float32(w), 2*ps.Y/float32(h))
		d.UniformsSet(&u)
		d.MeshDraw(m)
	}
}

// Phosphor is a CRT phosphor: the color a fresh trace glows (TR, TG, TB)
// and the share of each channel left after a sixtieth of a second (KR,
// KG, KB). Unequal shares make a trail change color as it fades, as P7's
// blue flash dies under its green afterglow.
type Phosphor struct {
	Name       string
	TR, TG, TB float64
	KR, KG, KB float64
}

// Phosphors are the Style module's phosphors, in its knob's order: the one
// table the page's CRT look and a native rack's are drawn from. The first
// is none: no CRT look.
var Phosphors = []Phosphor{
	{"— none —", 0, 0, 0, 1, 1, 1},
	{"P31 green", 0.35, 1.00, 0.45, 0.62, 0.62, 0.62},
	{"P1 green", 0.45, 1.00, 0.28, 0.80, 0.80, 0.80},
	{"P2 yel-green", 0.75, 1.00, 0.25, 0.90, 0.90, 0.90},
	{"P3 amber", 1.00, 0.75, 0.15, 0.85, 0.85, 0.85},
	{"P4 white", 0.95, 0.97, 1.00, 0.58, 0.58, 0.58},
	{"P11 blue", 0.30, 0.45, 1.00, 0.60, 0.60, 0.60},
	{"P7 blue→green", 0.45, 0.80, 1.00, 0.58, 0.95, 0.55},
	{"P39 green", 0.55, 1.00, 0.40, 0.94, 0.94, 0.94},
	{"P33 amber", 1.00, 0.50, 0.10, 0.985, 0.985, 0.985},
}

// Color is the trace's color on p: one color, the fresh trace's.
func (p Phosphor) Color() [3]float32 { return [3]float32{float32(p.TR), float32(p.TG), float32(p.TB)} }

// PhosphorLook makes u draw in p's one color.
func (u *Uniforms) PhosphorLook(p Phosphor) {
	u.Colors, u.Base = 1, p.Color()
}

// Keep is the share of each channel left after frames sixtieths of a
// second.
func (p Phosphor) Keep(frames float64) [3]float32 {
	return [3]float32{
		float32(math.Pow(p.KR, frames)),
		float32(math.Pow(p.KG, frames)),
		float32(math.Pow(p.KB, frames)),
	}
}

// FramesSince is seconds as sixtieths of a second, at most 600: how many
// frames of afterglow a tube's retention is applied for.
func FramesSince(seconds float64) float64 {
	return math.Min(math.Max(seconds, 0)*60, 600)
}

// GlowMax is the most of the last frame the XY's GLOW keeps a frame. Below
// 1, so a trace always fades.
const GlowMax = 0.98

// GlowKeep is the share of the last picture the XY's GLOW keeps after
// frames sixtieths of a second: 0 for none, at most GlowMax a frame.
func GlowKeep(glow, frames float64) float64 {
	if !(glow > 0) { // NaN too
		return 0
	}
	return math.Pow(math.Min(glow, GlowMax), frames)
}
