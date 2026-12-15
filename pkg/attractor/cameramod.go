package attractor

import "github.com/0magnet/chaosrack/pkg/videoin"

// The camera's modulation sources (docs/camera.md): what the camera sees,
// measured once a frame on a small copy of the picture (videoin.Meter),
// routed in the Mod matrix as the sound's sources are.
const (
	modSrcCamBrightness = "cb" // the picture's mean brightness
	modSrcCamMotion     = "cm" // how much of it changed since the last frame
	modSrcCamX          = "cx" // where it changed, across
	modSrcCamY          = "cy" // and up
)

// isCameraModSource reports whether a route's source is the camera. Like
// the model's, it has no spectrum, so the band EQ is skipped.
func isCameraModSource(name string) bool {
	switch name {
	case modSrcCamBrightness, modSrcCamMotion, modSrcCamX, modSrcCamY:
		return true
	}
	return false
}

// IsCameraModSource is isCameraModSource, for a native rack.
func IsCameraModSource(name string) bool { return isCameraModSource(name) }

// CameraModValue is camera source name's 0..1 from the frame's measures m.
// Y runs up, as the model's y does, where the picture's rows run down.
func CameraModValue(name string, m videoin.Measures) float32 {
	switch name {
	case modSrcCamBrightness:
		return m.Brightness
	case modSrcCamMotion:
		return m.Motion
	case modSrcCamX:
		return m.X
	case modSrcCamY:
		return 1 - m.Y
	}
	return 0
}
