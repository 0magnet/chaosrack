package attractor

import (
	"math"
	"testing"
	"time"
)

func TestEveryFaceModelHasAFigure(t *testing.T) {
	from, n := time.Now(), 0
	for _, m := range FaceModels {
		f := FaceFigureOf(m)
		if len(f.Points) < 12 {
			t.Errorf("%s has %d points", m, len(f.Points))
		}
		n += len(f.Points)
	}
	t.Log(len(FaceModels), "models", n, "points", time.Since(from))
}

func TestTheSphereHasAsManyFlatFacesAsAsked(t *testing.T) {
	for _, count := range []int{videoSphereLeast, 20, 32, 100, 271, 357, VideoSphereMost} {
		from := time.Now()
		faces := videoSphereFaces(count)
		sides, smallest, largest, corners := map[int]int{}, math.Inf(1), 0., 0
		for i := range faces {
			f := &faces[i]
			sides[len(f.corners)]++
			corners += len(f.corners)
			size := f.fits() * f.half[0] * vecLength(f.across)
			smallest, largest = min(smallest, size), max(largest, size)
		}
		// Each corner is of three faces, so that by Euler's rule there are 6 n - 12 in all.
		if len(faces) != count || corners != 6*count-12 {
			t.Errorf("%d faces with %d corners for %d", len(faces), corners, count)
		}
		if largest > 1.6*smallest {
			t.Errorf("of %d the largest is %.2f times the smallest", count, largest/smallest)
		}
		t.Log(count, sides, largest/smallest, time.Since(from))
	}
}
