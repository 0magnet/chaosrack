package attractor

import "slices"

// Which channel each face of the Video Solids has. A face has the one of its own number
// until ENDLESS or SHATTER gives it another.

// VideoFaces is that, kept from frame to frame.
type VideoFaces struct {
	// Channels are the faces', and Passed how often SHATTER has been at its far end, each
	// time of which gave every face the next channel.
	Channels []int
	Passed   int

	followed bool // it knows where the knobs were
	far      bool // SHATTER is at its far end and has not been back
	kind     int
	endless  bool
	took     []int // what ENDLESS has given each face, before Passed
	away     []bool
	last     int // the one that it gave last
}

// VideoFacesAt are the faces of a link that says how often SHATTER has passed.
func VideoFacesAt(passed int) VideoFaces { return VideoFaces{Passed: max(passed, 0)} }

// A face is turned away when it is turned so far that no lens sees it, and is back a
// little before one might.
const (
	videoFaceAway = -0.2
	videoFaceBack = -0.12
)

// Follow has the faces of s be as the knobs have them, seen at turn. on says which
// channels have something on. endless is ENDLESS, and through that a face can be seen
// through others. each is that the faces have a channel each. It reports whether SHATTER
// has come to its far end where they have not: then the one they all have is to change.
func (f *VideoFaces) Follow(s VideoSolid, endless, through, each bool, turn Turn, on func(channel int) bool) (next bool) {
	passed := s.Shatter >= 1 && !f.far && f.followed
	f.far = s.Shatter >= 1 || f.far && s.Shatter > 0.5
	if passed && each {
		f.Passed++
	}
	endless = endless && each && !s.Free()
	faces := s.Faces()
	began := !f.followed || f.kind != s.Kind || f.endless != endless || len(f.took) != faces
	if began {
		f.took, f.away, f.last = make([]int, faces), make([]bool, faces), faces-1
		for i := range f.took {
			f.took[i] = i
		}
	}
	f.followed, f.kind, f.endless = true, s.Kind, endless
	if endless && !through && s.Open <= 0 && s.Shatter <= 0 {
		f.turned(s, turn, began, on)
	}
	var all []int
	for i := range VideoChannels {
		if on(i) {
			all = append(all, i)
		}
	}
	f.Channels = f.Channels[:0]
	for _, c := range f.took {
		if at := slices.Index(all, c); at >= 0 {
			c = all[(at+f.Passed)%len(all)]
		}
		f.Channels = append(f.Channels, c)
	}
	return passed && !each
}

// turned gives each face that has just turned away the next channel that is on. began is
// that it is the first time, when only those with nothing on get one.
func (f *VideoFaces) turned(s VideoSolid, turn Turn, began bool, on func(channel int) bool) {
	faces := s.faces(turn)
	var gone []int
	for i := range faces {
		z := turn.Of(faces[i].out)[2]
		was := f.away[i]
		f.away[i] = z < videoFaceAway || was && z < videoFaceBack
		if f.away[i] && !was && (!began || !on(f.took[i])) {
			gone = append(gone, i)
		}
	}
	for _, face := range gone {
		free := func(c int) bool { return on(c) && !slices.Contains(f.took, c) }
		hidden := func(c int) bool {
			for i, t := range f.took {
				if t == c && !f.away[i] {
					return false
				}
			}
			return on(c)
		}
		for _, fits := range []func(int) bool{free, hidden} {
			c := videoChannelAfter(f.last, fits)
			if c >= 0 {
				f.took[face], f.last = c, c
			}
			if c >= 0 || on(f.took[face]) {
				break // it goes round with the one it has
			}
		}
	}
}

// videoChannelAfter is the first channel after at that fits, round from the last to the
// first and at itself the last of all, or -1.
func videoChannelAfter(at int, fits func(channel int) bool) int {
	for i := range VideoChannels {
		if c := (at + 1 + i) % VideoChannels; fits(c) {
			return c
		}
	}
	return -1
}

// Shown reports whether channel is on a face.
func (f *VideoFaces) Shown(channel int) bool { return slices.Contains(f.Channels, channel) }

// Linked is Passed for a link, without the whole rounds of the channels that are on.
func (f *VideoFaces) Linked(on func(channel int) bool) int {
	count := 0
	for i := range VideoChannels {
		if on(i) {
			count++
		}
	}
	return f.Passed % max(count, 1)
}

// Heard is how each channel is heard with its faces heard like this.
func (f *VideoFaces) Heard(faces []FaceSound) (out [VideoChannels]FaceSound) {
	for i, s := range faces {
		if i < len(f.Channels) && s.Level > 0 {
			out[f.Channels[i]] = out[f.Channels[i]].with(s)
		}
	}
	return out
}
