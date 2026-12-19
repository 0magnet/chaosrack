// Package scenemask draws a scene's masks (scenekit.Mask): a grayscale
// level from 0 to 1 at each pixel, as a luma wipe uses one. A threshold
// swept over the level is a transition, and a threshold held still splits
// the screen between layers.
//
// The level is worked out from Uniforms, by Level on the CPU and by GLSL's
// maskLevel on the GPU, with the same float32 steps, so render, the page and
// the player draw the same mask. Only where a shape steps, at a cell's edge,
// may the two land on different sides.
package scenemask

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Shapes are the shapes a mask may be, in the order the shader numbers
// them.
var Shapes = []string{
	scenekit.MaskBars, scenekit.MaskBarnDoor, scenekit.MaskChecker,
	scenekit.MaskMatrixZigzag, scenekit.MaskMatrixSpiral, scenekit.MaskIris,
	scenekit.MaskDiamond, scenekit.MaskStar, scenekit.MaskPolygon,
	scenekit.MaskClock, scenekit.MaskFan, scenekit.MaskSpiral, scenekit.MaskHex,
	scenekit.MaskNoise, scenekit.MaskRadial, scenekit.MaskImage,
}

// The shapes' numbers, as Uniforms.Shape holds them.
const (
	shapeBars int32 = iota
	shapeBarnDoor
	shapeChecker
	shapeMatrixZigzag
	shapeMatrixSpiral
	shapeIris
	shapeDiamond
	shapeStar
	shapePolygon
	shapeClock
	shapeFan
	shapeSpiral
	shapeHex
	shapeNoise
	shapeRadial
	shapeImage
)

// countDefaults are each shape's Count when a mask gives 0.
var countDefaults = map[int32]int{
	shapeBars: 1, shapeChecker: 8, shapeMatrixZigzag: 8, shapeMatrixSpiral: 8,
	shapeStar: 5, shapePolygon: 6, shapeClock: 1, shapeFan: 1, shapeSpiral: 3,
	shapeHex: 12, shapeNoise: 4,
}

// softHard is the softness of an edge asked to be hard: smoothstep needs
// its two ends apart.
const softHard = 1e-4

// Uniforms are a mask on a w by h frame as the shader takes them. Every
// length is in the frame's pixels, with y down.
type Uniforms struct {
	Shape int32
	Count float32
	// Turn is the cosine and sine of the mask's Angle.
	Turn [2]float32
	// Center is the shape's middle and Size the frame's.
	Center, Size [2]float32
	// Half is how far the frame reaches either way along the turned x axis
	// from Center, for bars and barn doors.
	Half float32
	// Reach is the round shapes' measure at the frame's farthest corner,
	// so the level is 1 there.
	Reach float32
	// Cells is the matrix's columns and rows, and Cell a cell's side, or
	// the hex cells' and noise features' spacing.
	Cells [2]float32
	Cell  float32
	Seed  int32
	// Invert is 1 to turn the level over, 0 not.
	Invert float32
	// Soft is the edge's softness in level units.
	Soft float32
}

// Check says what is wrong with m, or nil.
func Check(m scenekit.Mask) error {
	if !slices.Contains(Shapes, m.Shape) {
		return fmt.Errorf("mask shape %q is not one of %s", m.Shape, strings.Join(Shapes, ", "))
	}
	if m.Shape == scenekit.MaskImage && m.Image == "" {
		return fmt.Errorf("an image mask names no image")
	}
	if m.Count < 0 {
		return fmt.Errorf("mask count %d is below 0", m.Count)
	}
	return nil
}

// UniformsOf is m on a w by h frame.
func UniformsOf(m scenekit.Mask, w, h int) Uniforms {
	shape := int32(max(slices.Index(Shapes, m.Shape), 0)) //nolint:gosec // one of sixteen
	n := m.Count
	if n <= 0 {
		n = max(countDefaults[shape], 1)
	}
	fw, fh := float64(w), float64(h)
	cx, cy := fw/2+m.Center[0]*fw, fh/2+m.Center[1]*fh
	c, s := math.Cos(m.Angle), math.Sin(m.Angle)
	u := Uniforms{
		Shape: shape, Count: float32(n),
		Turn:   [2]float32{float32(c), float32(s)},
		Center: [2]float32{float32(cx), float32(cy)},
		Size:   [2]float32{float32(w), float32(h)},
		Seed:   int32(m.Seed), //nolint:gosec // only its bits pick the noise
	}
	if m.Invert {
		u.Invert = 1
	}
	switch {
	case m.Soft < 0:
		u.Soft = softHard
	case m.Soft == 0:
		u.Soft = scenekit.MaskSoftDefault
	default:
		u.Soft = float32(m.Soft)
	}
	switch shape {
	case shapeChecker, shapeMatrixZigzag, shapeMatrixSpiral:
		side := max(fw, fh) / float64(n)
		if shape != shapeChecker {
			side = fw / float64(n)
		}
		u.Cell = float32(side)
		u.Cells = [2]float32{float32(n), float32(max(math.Ceil(fh/side-1e-9), 1))}
	case shapeHex, shapeNoise:
		u.Cell = float32(fw / float64(n))
	}
	// The farthest corner along each measure, so the level reaches 1 there.
	u.Reach = 1
	for _, k := range [4][2]float64{{0, 0}, {fw, 0}, {0, fh}, {fw, fh}} {
		dx, dy := k[0]-cx, k[1]-cy
		tx, ty := dx*c+dy*s, -dx*s+dy*c
		u.Half = max(u.Half, float32(math.Abs(tx)))
		var d float64
		switch shape {
		case shapeDiamond:
			d = math.Abs(tx) + math.Abs(ty)
		case shapeStar:
			d = math.Hypot(tx, ty) / starRadius(tx, ty, float64(n))
		case shapePolygon:
			d = polygonMeasure(tx, ty, float64(n))
		default:
			d = math.Hypot(tx, ty)
		}
		u.Reach = max(u.Reach, float32(d))
	}
	u.Half = max(u.Half, 1)
	if shape == shapeHex {
		u.Reach = float32(math.Hypot(fw, fh)) / 2
	}
	return u
}

// starRadius is how far a star of n points reaches toward tx, ty, 1 at a
// point and 0.5 between two.
func starRadius(tx, ty, n float64) float64 {
	turn := turnOf(float32(tx), float32(ty))
	a := float64(turn) * n
	return 0.5 + 0.5*math.Abs((a-math.Floor(a))*2-1)
}

// polygonMeasure is the distance of tx, ty from the middle of an n sided
// polygon toward its nearest side.
func polygonMeasure(tx, ty, n float64) float64 {
	sector := 2 * math.Pi / n
	th := float64(turnOf(float32(tx), float32(ty))) * 2 * math.Pi
	phi := th - sector*math.Floor(th/sector) - sector/2
	return math.Hypot(tx, ty) * math.Cos(phi)
}

// Threshold is where a mask cuts at phase, 0 to 1, with soft edges: from
// below every level to above every level, edges and all.
func Threshold(phase float64, soft float32) float32 {
	s := float64(soft)
	return float32(-s + phase*(1+2*s))
}

// Lit is how lit a pixel of level is when the mask cuts at threshold: 1
// above it, 0 below, with soft edges, as GLSL's maskLit.
func Lit(level, threshold, soft float32) float32 {
	return smoothstep(threshold-soft, threshold+soft, level)
}

func smoothstep(a, b, x float32) float32 {
	t := min(max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}
