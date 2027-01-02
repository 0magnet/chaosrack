package attractor

import "testing"

// A frame's faces are to cost little of the 16 ms that there are.
func BenchmarkFaceFigures(b *testing.B) {
	knob := func(id string) float64 {
		return map[string]float64{VideoCubeFaces: VideoCubeModels, VideoCubeSolid: VideoSolidSphere, VideoCubeSize: 271}[id]
	}
	var r FaceFigures
	for range 300 {
		r.On(Figure{}, knob, turnIdentity, 0)
	}
	b.ResetTimer()
	for range b.N {
		r.On(Figure{}, knob, turnIdentity, 0.01)
	}
}
