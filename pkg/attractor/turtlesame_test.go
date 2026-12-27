package attractor

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"testing"
)

// The walks every link made before ANGLE and STEP asks for are drawn to the
// last bit as they were then.
func TestTurtleOldWalksStandUnchanged(t *testing.T) {
	for _, c := range []struct {
		k    [11]float32
		want uint64
	}{
		{[11]float32{25, 0, 1, 0, 3, 0, 0, 0, 0, 90, 0}, 0xb6bd5dd54372e0df},
		{[11]float32{30, 0, 1, 0, 2, 0, 0, 0, 0, 90, 0}, 0xacd6e9b3643307df},
		{[11]float32{11, 0, 3, 0, 3, 1, 1, 1, 1, 90, 0}, 0xd64165e04ca07c35},
		{[11]float32{0, 0, 1, 0, 3, 2, 0, 2, 0, 90, 0}, 0x958d5c649e201330},
		{[11]float32{18, 1, 1, 0, 3, 3, 2, 3, 0, 90, 0}, 0xa8690832dc84ba88},
		{[11]float32{40, 2, 1, 0, 2, 4, 0, 0, 1, 90, 0}, 0xf65da89596186440},
		{[11]float32{12, 3, 1, 0, 3, 5, 0, 0, 0, 90, 0}, 0x66b3acd94988078b},
		{[11]float32{50, 4, 1, 600, 3, 6, 0, 0, 0, 90, 0}, 0x586942128740add8},
		{[11]float32{97, 4, 1, 0, 2, 0, 3, 0, 0, 90, 0}, 0xc2a1d7377a29ccaa},
	} {
		var r TurtleRun
		sum := fnv.New64a()
		for range 40 {
			r.Step(c.k, 3000, 1, 3, 1, true, nil, func(x, y, z, tint float32) {
				for _, v := range [4]float32{x, y, z, tint} {
					_, _ = sum.Write(binary.LittleEndian.AppendUint32(nil, math.Float32bits(v)))
				}
			})
		}
		_, _ = sum.Write([]byte(r.Label()))
		if got := sum.Sum64(); got != c.want {
			t.Errorf("knobs %v draw %#x, want %#x", c.k, got, c.want)
		}
	}
}
