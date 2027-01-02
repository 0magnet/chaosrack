package attractor

import (
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/measure"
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

// As many faces have a station as asked, each one of its own, and they are spread evenly.
func TestTheStationsAreSpreadOverTheFaces(t *testing.T) {
	for _, c := range [][2]int{{271, 0}, {271, 1}, {271, 40}, {271, 271}, {12, 5}, {20, 500}} {
		had, half := map[int]bool{}, 0
		for i, f := range FacesShown(c[0], c[1]) {
			if !f.TV {
				continue
			}
			if had[f.Station] = true; i < c[0]/2 {
				half++
			}
		}
		want := min(c[1], c[0])
		if len(had) != want || want > 0 && !had[want-1] {
			t.Errorf("%d of %d faces have a station, want %d", len(had), c[0], want)
		}
		if d := 2*half - want; d > 2 || d < -2 {
			t.Errorf("%d of %d stations are on the first half of %d faces", half, want, c[0])
		}
	}
}

func TestAStationIsOnTheFacesOnce(t *testing.T) {
	got := faceStationsMixed([]videoStation{{"One 720p", "a"}, {"One 1080p", "b"}, {"Two", "c"}, {"Two", "c"}, {"HD p", "d"}})
	if len(got) != 3 {
		t.Errorf("there are %v, want One, Two and HD p once each", got)
	}
}

// A press in the middle of a face that is turned to the eye is on that face, and one
// beside the solid is on none.
func TestAPressIsOnTheFaceThere(t *testing.T) {
	see := func(p measure.P) (x, y float64, ok bool) { return 400 + 100*p[0], 300 - 100*p[1], true }
	for _, kind := range []int{VideoSolidCube, VideoSolidSphere} {
		s, pressed := VideoSolid{Kind: kind, Count: 271}, 0
		for i, f := range s.faces(turnIdentity) {
			if f.out[2] <= 0.1 {
				continue
			}
			x, y, _ := see(measure.P(f.mid))
			pressed++
			if got, on := s.FaceAt(turnIdentity, see, x, y); !on || got != i {
				t.Errorf("solid %d: a press on face %d is on %d, %v", kind, i, got, on)
			}
		}
		if pressed == 0 {
			t.Errorf("solid %d has no face to press", kind)
		}
		if _, on := s.FaceAt(turnIdentity, see, 790, 20); on {
			t.Errorf("solid %d: a press beside it is on a face", kind)
		}
	}
}
