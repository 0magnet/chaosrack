package attractor

import "math"

// The sound of the faces of the Video Solids: each channel is as loud as its face is turned to
// the viewer, and stands where that face is.

// The positions of VideoCubeHear.
const (
	VideoCubeHearChannel = iota // the channel at the knobs alone
	VideoCubeHearFaces          // every channel by its face
)

// FaceSound is how a face's channel is heard: its level from 0 to 1, and where it stands
// from -1 at the left to 1 at the right.
type FaceSound struct{ Level, Pan float64 }

// Sound is how each face is heard with the solid seen at turn. focus narrows it to the
// face most turned to the viewer, 0 having all in sight alike, and width is how far apart
// they stand.
func (s VideoSolid) Sound(turn Turn, focus, width float64) []FaceSound {
	out := make([]FaceSound, s.Faces())
	seen, total := 0., 0.
	for i, f := range s.faces(turn) {
		facing, pan := turn.Of(f.out)[2], turn.Of(f.out)[0]
		switch {
		case s.Free(): // each faces the viewer, and the nearer ones are louder
			at := turn.Of(f.mid)
			facing, pan = (1+at[2]/videoStandWide)/2, at[0]/videoStandWide
		case s.Kind <= VideoSolidCube:
			wider := videoCubeOpened(s.Open).wider
			pan = turn.Of(f.mid)[0] * max((1-s.Open)*wider, 1) // the opened sheet is no wider than its faces are far
		}
		if facing <= 1e-6 {
			continue
		}
		out[i].Level = math.Pow(facing, focus)
		out[i].Pan = min(max(pan*width, -1), 1)
		seen += facing * facing
		total += out[i].Level * out[i].Level
	}
	if total == 0 {
		return out
	}
	// The cosines of a cube's faces have the squares 1 between them: it is as loud
	// however it is turned, and only a flat sheet seen from its edge fades.
	if seen *= VideoCubeSides / float64(len(out)); s.Free() {
		seen = 1
	}
	k := math.Sqrt(min(seen, 1) / total)
	for i := range out {
		out[i].Level *= k
	}
	return out
}

// with is s and t heard together, which are of one channel.
func (s FaceSound) with(t FaceSound) FaceSound {
	a, b := s.Level*s.Level, t.Level*t.Level
	return FaceSound{Level: math.Sqrt(a + b), Pan: (s.Pan*a + t.Pan*b) / max(a+b, 1e-12)}
}

// VideoChannelSound is channel at alone, in the middle and whole.
func VideoChannelSound(at int) (out [VideoChannels]FaceSound) {
	if at >= 0 && at < len(out) {
		out[at].Level = 1
	}
	return out
}

// VideoCubeHears reports whether the faces of model are heard each by itself.
func VideoCubeHears(model string, knob func(id string) float64) bool {
	return VideoChannelled(VideoCubeShows(model, true, knob)) && knobInt(knob(VideoCubeHear)) == VideoCubeHearFaces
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
