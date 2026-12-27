package attractor

import (
	"math"
	"testing"
)

func TestVideoPlaneKeepsThePicturesShapeInItsBox(t *testing.T) {
	for _, size := range [][2]int{{1920, 1080}, {640, 480}, {1080, 1920}, {500, 500}, {2390, 1000}, {3000, 10}} {
		w, h := VideoPlaneHalves(size[0], size[1])
		if want := float64(size[0]) / float64(size[1]); math.Abs(w/h-want) > 1e-9*want {
			t.Errorf("%v is drawn %g by %g", size, w, h)
		}
		if w > VideoPlaneHalfW+1e-9 || h > VideoPlaneHalfH+1e-9 {
			t.Errorf("%v reaches %g by %g, out of the box", size, w, h)
		}
		if w < VideoPlaneHalfW-1e-9 && h < VideoPlaneHalfH-1e-9 {
			t.Errorf("%v is %g by %g, smaller than the box holds it", size, w, h)
		}
	}
}
