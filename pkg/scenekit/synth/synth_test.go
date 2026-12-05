package synth

import (
	"math"
	"slices"
	"testing"
)

func TestPitchNamesNotes(t *testing.T) {
	for name, want := range map[string]float64{"c4": 60, "a4": 69, "eb2": 39, "f#3": 54, "b-1": 11, "C4": 60} {
		if got, ok := Pitch(name); !ok || got != want {
			t.Errorf("Pitch(%q) = %v, %v, want %v", name, got, ok, want)
		}
	}
	for _, bad := range []string{"", "h2", "c", "cx"} {
		if _, ok := Pitch(bad); ok {
			t.Errorf("Pitch(%q) was taken", bad)
		}
	}
}

func TestScoresBecomeNotes(t *testing.T) {
	s := Steps("x..X", 36, 0.25)
	if len(s) != 2 || s[1].At != 0.75 || s[1].Vel != 1 || s[0].Vel >= 1 {
		t.Errorf("Steps: %+v", s)
	}
	m := Melody("c2 . eb2 - - g2", 0.5)
	if len(m) != 3 || m[1].At != 1 || m[1].Len != 1.5 || m[2].At != 2.5 {
		t.Errorf("Melody: %+v", m)
	}
}

func song() *Song {
	return &Song{BPM: 120, Beats: 4, Parts: []*Part{
		{Name: "kick", Patch: Kick(), Notes: Steps("x...", 36, 1)},
		{Name: "bass", Patch: Bass(), Notes: Melody("a1 c2 e2 g2", 1)},
		{Name: "hat", Patch: Hat(), Notes: Steps("xxxx", 70, 1)},
	}, Delay: Delay{Beats: 0.5, Feedback: 0.3, Mix: 0.3}, Reverb: Reverb{Size: 0.5, Mix: 0.2}}
}

func render(s *Song, at int64, n int) []float32 {
	l, r := make([]float32, n), make([]float32, n)
	s.Render(at, 48000, l, r)
	return append(l, r...)
}

func TestSongIsTheSameEveryTime(t *testing.T) {
	a, b := render(song(), 0, 48000), render(song(), 0, 48000)
	if !slices.Equal(a, b) {
		t.Error("two renders of one song differ")
	}
	var peak float64
	for _, v := range a {
		peak = max(peak, math.Abs(float64(v)))
	}
	if peak < 0.1 || peak >= 1 {
		t.Errorf("the song peaks at %v", peak)
	}
}

// TestSongWrapsOnItsLength renders across the song's end: the kick at beat 0
// sounds again where the second time round begins.
func TestSongWrapsOnItsLength(t *testing.T) {
	s := &Song{BPM: 120, Beats: 4, Parts: []*Part{{Name: "kick", Patch: Kick(), Notes: Steps("x...", 36, 1)}}}
	size := int64(4 * 48000 / 2) // four beats at 120 BPM
	render(s, 0, int(size)-100)
	if s.Since("kick") < 1.5 {
		t.Fatalf("the kick sounded %v s ago, before the song's end", s.Since("kick"))
	}
	render(s, size-100, 200)
	if since := s.Since("kick"); since < 0 || since > 0.01 {
		t.Errorf("across the wrap the kick sounded %v s ago, want just now", since)
	}
	if s.Level("kick") <= 0 {
		t.Error("the kick's level is 0 just after it sounded")
	}
}

func TestMutedPartIsSilent(t *testing.T) {
	s := &Song{BPM: 120, Parts: []*Part{{Name: "kick", Patch: Kick(), Notes: Steps("x", 36, 1), Mute: true}}}
	for _, v := range render(s, 0, 4800) {
		if v != 0 {
			t.Fatal("a muted part sounded")
		}
	}
	if s.Since("kick") != -1 {
		t.Error("a muted part counts its note as heard")
	}
}
