package scenemask

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// testMasks are a mask of every shape, some turned, moved or inverted.
func testMasks() []scenekit.Mask {
	var out []scenekit.Mask
	for _, s := range Shapes {
		out = append(out, scenekit.Mask{Shape: s, Image: "m.png"})
	}
	return append(out,
		scenekit.Mask{Shape: scenekit.MaskBars, Count: 7, Angle: 0.6},
		scenekit.Mask{Shape: scenekit.MaskIris, Center: [2]float64{0.2, -0.1}, Invert: true},
		scenekit.Mask{Shape: scenekit.MaskStar, Count: 7, Angle: 0.3},
		scenekit.Mask{Shape: scenekit.MaskPolygon, Count: 3},
		scenekit.Mask{Shape: scenekit.MaskClock, Count: 4, Angle: 1},
		scenekit.Mask{Shape: scenekit.MaskMatrixSpiral, Count: 11},
		scenekit.Mask{Shape: scenekit.MaskHex, Count: 9, Seed: 3},
		scenekit.Mask{Shape: scenekit.MaskNoise, Count: 6, Seed: 42, Angle: 0.4},
	)
}

// testImage is a mask image: a ramp across with rings.
func testImage() *Image {
	m := &Image{W: 40, H: 30, Gray: make([]uint8, 40*30)}
	for y := range m.H {
		for x := range m.W {
			r := math.Hypot(float64(x-20), float64(y-15))
			m.Gray[y*m.W+x] = uint8(127 + 60*math.Sin(r/2) + float64(x))
		}
	}
	return m
}

func TestLevelStaysWithinZeroToOneAndReachesBothEnds(t *testing.T) {
	img := testImage()
	for _, m := range testMasks() {
		u := UniformsOf(m, 160, 90)
		lo, hi := float32(1), float32(0)
		for y := range 90 {
			for x := range 160 {
				l := u.Level(float32(x)+0.5, float32(y)+0.5, img)
				if l < 0 || l > 1 || math.IsNaN(float64(l)) {
					t.Fatalf("%+v: level %v at %d,%d", m, l, x, y)
				}
				lo, hi = min(lo, l), max(hi, l)
			}
		}
		if hi-lo < 0.6 {
			t.Errorf("%+v: levels only span %v to %v", m, lo, hi)
		}
	}
}

func TestIrisIsZeroAtItsMiddleAndOneAtTheFarthestCorner(t *testing.T) {
	u := UniformsOf(scenekit.Mask{Shape: scenekit.MaskIris}, 200, 100)
	if l := u.Level(100, 50, nil); l != 0 {
		t.Errorf("middle %v", l)
	}
	if l := u.Level(0, 0, nil); math.Abs(float64(l)-1) > 1e-6 {
		t.Errorf("corner %v", l)
	}
}

func TestInvertedMasksShareTheScreen(t *testing.T) {
	for _, m := range testMasks() {
		inv := m
		inv.Invert = !m.Invert
		u, v := UniformsOf(m, 64, 36), UniformsOf(inv, 64, 36)
		th := Threshold(0.5, u.Soft)
		thInv := Threshold(0.5, v.Soft)
		for y := range 36 {
			for x := range 64 {
				a := Lit(u.Level(float32(x)+0.5, float32(y)+0.5, testImage()), th, u.Soft)
				b := Lit(v.Level(float32(x)+0.5, float32(y)+0.5, testImage()), thInv, v.Soft)
				if math.Abs(float64(a+b)-1) > 1e-4 {
					t.Fatalf("%+v at %d,%d: %v and %v", m, x, y, a, b)
				}
			}
		}
	}
}

func TestThresholdSweepsPastEveryLevel(t *testing.T) {
	soft := float32(0.05)
	if Lit(0, Threshold(0, soft), soft) < 1-1e-5 || Lit(1, Threshold(1, soft), soft) > 1e-5 {
		t.Error("a sweep does not start all lit and end all dark")
	}
}

func TestMatrixSpiralVisitsEveryCellOnce(t *testing.T) {
	for _, d := range [][2]int32{{8, 5}, {5, 8}, {7, 7}, {1, 4}, {6, 1}} {
		seen := map[int32]bool{}
		for j := range d[1] {
			for i := range d[0] {
				at := matrixSpiral(i, j, d[0], d[1])
				if at < 0 || at >= d[0]*d[1] || seen[at] {
					t.Fatalf("%v: cell %d,%d at %d", d, i, j, at)
				}
				seen[at] = true
			}
		}
		// The spiral steps from each cell to a neighbor.
		pos := map[int32][2]int32{}
		for j := range d[1] {
			for i := range d[0] {
				pos[matrixSpiral(i, j, d[0], d[1])] = [2]int32{i, j}
			}
		}
		for k := int32(1); k < d[0]*d[1]; k++ {
			a, b := pos[k-1], pos[k]
			if abs(a[0]-b[0])+abs(a[1]-b[1]) != 1 {
				t.Fatalf("%v: step %d jumps from %v to %v", d, k, a, b)
			}
		}
	}
}

func abs(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

func TestCheckRefusesAnUnknownShape(t *testing.T) {
	if Check(scenekit.Mask{Shape: "blob"}) == nil || Check(scenekit.Mask{Shape: scenekit.MaskImage}) == nil {
		t.Error("accepted")
	}
	if err := Check(scenekit.Mask{Shape: scenekit.MaskHex}); err != nil {
		t.Error(err)
	}
}
