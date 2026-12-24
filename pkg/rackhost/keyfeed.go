package rackhost

import "github.com/0magnet/chaosrack/pkg/keysynth"

// keyFeed is the feedback patch (keysynth/feed.go): Model Out's X and Y through
// the Voice module and out of the Keys.
type keyFeed struct {
	on    bool
	sound *keysynth.FeedSound // once it has been on
	l, r  []float32
	made  bool // l and r are the buffer being made's
}

// sounding reports whether anything comes of it.
func (f *keyFeed) sounding() bool {
	return f.on || f.sound != nil && f.sound.Sounding(false)
}

// add puts sample j of the patch, if it is sounding, with the Keys: in both
// sides of keys and their middle.
func (f *keyFeed) add(j int, middle *float64, keys *[2]float64) {
	if !f.made {
		return
	}
	l, r := float64(f.l[j]), float64(f.r[j])
	*middle += (l + r) / 2
	keys[0], keys[1] = keys[0]+l, keys[1]+r
}

// feedRun makes the patch's next n samples, if there are any.
func (s *sound) feedRun(n int) {
	f := &s.feed
	f.made = f.sounding()
	if !f.made {
		return
	}
	if f.sound == nil {
		f.sound = keysynth.NewFeedSound(sampleRate)
	}
	f.l, f.r = grown(f.l, n), grown(f.r, n)
	p := s.keys.p.Voicing
	f.sound.Run(f.on, p.Feed*s.keys.lvl, p, s.mo[0][:n], s.mo[1][:n], f.l, f.r)
}
