package harmony

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The most a sphere can keep is still one line's points.
func TestSphereBeamFitsALine(t *testing.T) {
	s := NewSphere()
	s.Keep = 16
	var path beampath.Path
	most := 0
	for i := range 40 {
		s.Press([]int{48 + i%12, 49 + i%12 + i%5, 60 + i%7}, nil)
		for range 40 {
			s.Advance(1.0 / 60)
		}
		s.Beam(&path)
		most = max(most, path.Len())
	}
	if most > 65535 || most < 10000 {
		t.Errorf("%d points at most", most)
	}
	t.Log(most)
}
