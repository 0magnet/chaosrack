package attractor

import "math"

// The sound of the Video Cube's faces: each channel is as loud as its face is turned to
// the viewer, and stands where that face is.

// The positions of VideoCubeHear.
const (
	VideoCubeHearChannel = iota // the channel at the knobs alone
	VideoCubeHearFaces          // every channel by its face
)

// FaceSound is how a face's channel is heard: its level from 0 to 1, and where it stands
// from -1 at the left to 1 at the right.
type FaceSound struct{ Level, Pan float64 }

// VideoCubeSound is how each face is heard with the cube opened by open and seen at turn.
// focus narrows it to the face most turned to the viewer, 0 having all in sight alike,
// and width is how far apart they stand.
func VideoCubeSound(open float64, turn Turn, focus, width float64) (out [VideoCubeSides]FaceSound) {
	cube := videoCubeOpened(open)
	shut := (1 - open) * cube.wider // the opened sheet is no wider than its faces are far
	seen, total := 0., 0.
	for face := range out {
		mid := cube.place(face, 0, 0)
		var across, up [3]float64
		a, b := cube.place(face, 1, 0), cube.place(face, 0, 1)
		for i := range mid {
			across[i], up[i] = (a[i]-mid[i])*cube.wider, (b[i]-mid[i])*cube.wider
		}
		facing := turn.Of([3]float64{
			across[1]*up[2] - across[2]*up[1],
			across[2]*up[0] - across[0]*up[2],
			across[0]*up[1] - across[1]*up[0],
		})[2]
		if facing <= 1e-6 {
			continue
		}
		s := &out[face]
		s.Level = math.Pow(facing, focus)
		s.Pan = min(max(turn.Of(mid)[0]*max(shut, 1)*width, -1), 1)
		seen += facing * facing
		total += s.Level * s.Level
	}
	if total == 0 {
		return out
	}
	// The cosines of a cube's faces have the squares 1 between them: it is as loud
	// however it is turned, and only a flat sheet seen from its edge fades.
	k := math.Sqrt(min(seen, 1) / total)
	for face := range out {
		out[face].Level *= k
	}
	return out
}

// VideoChannelSound is channel at alone, in the middle and whole.
func VideoChannelSound(at int) (out [VideoCubeSides]FaceSound) {
	if at >= 0 && at < len(out) {
		out[at].Level = 1
	}
	return out
}

// VideoCubeHears reports whether the faces of model are heard each by itself.
func VideoCubeHears(model string, knob func(id string) float64) bool {
	return VideoCubeShows(model, true, knob) == VideoCubeChannels && knobInt(knob(VideoCubeHear)) == VideoCubeHearFaces
}

// PanStereo is l and r standing at pan, by the StereoPannerNode of Web Audio.
func PanStereo(l, r, pan float64) (left, right float64) {
	if pan <= 0 {
		s, c := math.Sincos((pan + 1) * math.Pi / 2)
		return l + r*c, r * s
	}
	s, c := math.Sincos(pan * math.Pi / 2)
	return l * c, r + l*s
}
