package attractor

import "math"

// The Video model: what the Video bay has on, or the camera, with the bay's
// effects on it, on a plane that turns, zooms and is moved as the
// Spectrogram's is. The page draws it in videoplane_js.go and the native rack
// in rackhost. With nothing on it shows the test picture that Rutt-Etra scans.

// VideoPlaneHalfW and VideoPlaneHalfH are half the sides of the box that every
// picture is fitted into, as wide as most video is. The view is framed to it, so
// that a picture of another shape does not move the view.
const (
	VideoPlaneHalfW = 8.0 / 3
	VideoPlaneHalfH = 1.5
)

var modelVideo = Model{Key: "video", Label: "Video", Class: ClassGeometry, Plane: true, Native: NativePicture}

// VideoPlaneHalves is half the width and height of a w by h picture as large as
// the box holds it, at its own shape.
func VideoPlaneHalves(w, h int) (halfW, halfH float64) {
	if w <= 0 || h <= 0 {
		return VideoPlaneHalfW, VideoPlaneHalfH
	}
	aspect := float64(w) / float64(h)
	halfH = math.Min(VideoPlaneHalfH, VideoPlaneHalfW/aspect)
	return halfH * aspect, halfH
}

// videoPlaneOutline is the box's corners, for the view to be fitted to.
var videoPlaneOutline = [][3]float64{
	{-VideoPlaneHalfW, -VideoPlaneHalfH, 0}, {VideoPlaneHalfW, -VideoPlaneHalfH, 0},
	{-VideoPlaneHalfW, VideoPlaneHalfH, 0}, {VideoPlaneHalfW, VideoPlaneHalfH, 0},
}

// planeFills reports whether F, BEHIND's first button, has model mode fill the
// screen face-on.
func planeFills(mode string) bool { return isSpectroSurface(mode) || mode == modelVideo.Key } //nolint:unused // only the js build has the button
