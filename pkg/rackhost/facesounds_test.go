package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Two channels are on the air together, each by its face, and SOUND silences both.
func TestTheChannelsAreHeardByTheirFaces(t *testing.T) {
	r, _ := videosOn(t)
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	s.songs.stop()
	s.stations.stop()
	s.video.mute = false
	s.video.open = func(name string, _ float64) SongPlaying {
		return map[string]steadySong{"a.mp4": 0.5, "b.mp4": 0.6}[name]
	}
	s.video.start(0, 0)
	other := s.video
	other.on, other.song = false, nil
	other.start(1, 0)
	f := &s.faces
	f.on = true
	f.banks[1] = []*songBank{&other}
	air := func(front, right attractor.FaceSound) (l, rt float64) {
		f.want = [attractor.VideoCubeSides]attractor.FaceSound{front, right}
		const n = 480
		for range 2 { // the first glides there
			if !s.airTake(n) || s.air != &f.bus {
				t.Fatal("the faces are not on the air")
			}
		}
		return float64(s.air.l[n-1]), float64(s.air.r[n-1])
	}
	l, rt := air(attractor.FaceSound{Level: 1}, attractor.FaceSound{})
	if math.Abs(l-0.5) > 1e-3 || math.Abs(rt-0.5) > 1e-3 {
		t.Errorf("the front face alone is at %.3f and %.3f, not 0.5", l, rt)
	}
	l, rt = air(attractor.FaceSound{Level: 1, Pan: -1}, attractor.FaceSound{Level: 0.5, Pan: 1})
	if math.Abs(l-1) > 1e-3 || math.Abs(rt-0.6) > 1e-3 {
		t.Errorf("one from each side are at %.3f and %.3f, not 1 and 0.6", l, rt)
	}
	s.video.mute = true
	if s.facesTake(480) {
		t.Error("they are heard with SOUND off")
	}
}

// steadySong is level in both ears for good.
type steadySong float32

func (s steadySong) Take(l, r []float32) int {
	for i := range l {
		l[i], r[i] = float32(s), float32(s)
	}
	return len(l)
}
func (steadySong) Length() (length, start float64) { return 1000, 0 }
func (steadySong) Ended() (ended bool, err error)  { return false, nil }
func (steadySong) Close()                          {}
