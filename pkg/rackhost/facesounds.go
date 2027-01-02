package rackhost

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The sound of the Video Solids' faces on this rack (attractor/videocubesound.go).

// faceSounds is every channel of the Video bay by its face. The sound's lock guards it.
type faceSounds struct {
	on   bool
	live int                                          // the channel at the knobs
	want [attractor.VideoChannels]attractor.FaceSound // by channel
	at   [attractor.VideoChannels]attractor.FaceSound // as of the last sample
	// banks are the kept channels', two each, or nil.
	banks [attractor.VideoChannels][]*songBank
	bus   songBank // all of them together, which is on the air
}

// faceSoundsFollow has each channel be heard as its face is turned. Called with r.mu
// held, once a frame.
func (r *Rack) faceSoundsFollow() {
	s, v := r.sound, &r.videoChannels
	on, color := r.powered() && attractor.VideoCubeHears(r.model(), r.number), -1
	if c := r.videoChannelsColoring(); !on && r.powered() && c != nil && r.insideColored() {
		color = slices.Index(v.kept[:], c)
	}
	want := attractor.VideoChannelSound(color)
	if on {
		want = v.faces.Heard(attractor.VideoSolidOf(r.number).Sound(attractor.Turn(poseOf(r.viewAngle)),
			r.number(attractor.VideoCubeFocus), r.number(attractor.VideoCubeWidth)))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &s.faces
	f.on, f.live, f.want = on || color >= 0, v.at, want
	for i, k := range v.kept {
		if f.banks[i] = nil; k != nil {
			f.banks[i] = []*songBank{&k.video, &k.tv}
		}
	}
}

// facesTake reads the next n samples of every channel into the bus, and reports whether
// any has a sound to be heard. Called with the sound's lock held.
func (s *sound) facesTake(n int) bool {
	f := &s.faces
	if !f.on || s.video.mute || s.songs.playing() || s.stations.playing() {
		return false
	}
	banks := f.banks
	banks[f.live] = []*songBank{&s.video, &s.tv}
	heard := false
	for _, face := range banks {
		for _, b := range face {
			heard = heard || b.on && !b.pictureOn()
		}
	}
	if !heard {
		return false
	}
	bus := &f.bus
	bus.l, bus.r, bus.heard = grown(bus.l, n), grown(bus.r, n), true
	clear(bus.l)
	clear(bus.r)
	for i, face := range banks {
		from, to := f.at[i], f.want[i]
		f.at[i] = to
		for _, b := range face {
			b.rest(s.nowMS())
			if !b.on {
				continue
			}
			got := b.pass(s.nowMS(), n)
			for j := range got {
				k := float64(j+1) / float64(n)
				level := from.Level + (to.Level-from.Level)*k
				l, r := attractor.PanStereo(float64(b.l[j])*level, float64(b.r[j])*level, from.Pan+(to.Pan-from.Pan)*k)
				bus.l[j] += float32(l)
				bus.r[j] += float32(r)
			}
		}
	}
	s.air = bus
	return true
}
