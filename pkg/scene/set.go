//go:build !js

package scene

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Set plays scenes one after another, as a live set does, each fading into
// the next over a crossfade: the picture by its brightness, the sound by
// equal power, so the overlap is neither dimmer nor quieter.
type Set struct {
	players []*Player
	length  []int // frames each scene plays, its fades included
	start   []int // the frame each scene starts on, in one pass
	fade    int
	cycle   bool
	frame   int
	// transition is how one scene gives way to the next, a dissolve when
	// empty: the picture crossed by brightness.
	transition TransitionStep
	canvas     TransitionCanvas
}

// setPart is a scene playing on a frame and its share of it, 0 to 1.
type setPart struct {
	i     int
	share float64
}

// NewSet plays players in order, each for its length in frames, fading
// over fade frames. With cycle the last fades into the first and the set
// plays on, as long as it is asked to.
func NewSet(players []*Player, length []int, fade int, cycle bool) (*Set, error) {
	if len(players) == 0 || len(players) != len(length) {
		return nil, errors.New("a set needs a length for each of its scenes")
	}
	if fade < 0 {
		return nil, errors.New("a crossfade cannot be negative")
	}
	// One scene has nothing to fade into but itself.
	s := &Set{players: players, length: length, fade: fade, cycle: cycle && len(players) > 1}
	at := 0
	for i, n := range length {
		// A scene fades in and out, and the two must not meet.
		if n < 2*fade {
			return nil, fmt.Errorf("scene %d of the set plays %d frames, shorter than its two %d frame crossfades", i+1, n, fade)
		}
		s.start = append(s.start, at)
		at += n - fade
	}
	return s, nil
}

// Frames is how long one pass through the set lasts.
func (s *Set) Frames() int {
	last := len(s.length) - 1
	return s.start[last] + s.length[last]
}

// period is how far apart a cycling set's passes start.
func (s *Set) period() int { return s.Frames() - s.fade }

// Playing is the scene in front on the next frame.
func (s *Set) Playing() *Player {
	parts := s.parts(s.frame)
	best := parts[0]
	for _, p := range parts[1:] {
		if p.share > best.share {
			best = p
		}
	}
	return s.players[best.i]
}

// parts are the scenes playing on frame g, the earlier one first.
func (s *Set) parts(g int) []setPart {
	n := len(s.players)
	pos := g
	if s.cycle && n > 0 {
		pos = g % s.period()
	}
	var out []setPart
	add := func(i, p int) {
		if p < 0 || p >= s.length[i] {
			return
		}
		share := 1.0
		in := i > 0 || (s.cycle && g >= s.period())
		out1 := i < n-1 || s.cycle
		switch {
		case in && p < s.fade:
			share = (float64(p) + 0.5) / float64(s.fade)
		case out1 && p >= s.length[i]-s.fade:
			share = (float64(s.length[i]-p) - 0.5) / float64(s.fade)
		}
		out = append(out, setPart{i: i, share: share})
	}
	// A cycling set's last scene is still fading out at the start of the
	// next pass.
	if s.cycle && g >= s.period() {
		add(n-1, pos+s.period()-s.start[n-1])
	}
	for i := range n {
		add(i, pos-s.start[i])
	}
	if len(out) == 0 {
		// Past the end of a set that does not cycle: the last scene holds.
		out = append(out, setPart{i: n - 1, share: 1})
	}
	return out
}

// Samples is how much of the capture the next frame takes: as much as the
// scene that came first of those playing takes, which keeps the set's clock.
func (s *Set) Samples() int { return s.players[s.parts(s.frame)[0].i].Samples() }

// Frame draws the next frame of the set from l and r, Samples long, and
// returns its RGB pixels and its sound.
func (s *Set) Frame(ctx context.Context, l, r []float32) (px []byte, sl, sr []float32, err error) {
	parts := s.parts(s.frame)
	n := s.Samples()
	if len(parts) == 1 {
		px, sl, sr, err = s.players[parts[0].i].Frame(ctx, l, r)
		s.frame++
		return px, sl, sr, err
	}
	var sum []float32
	var drawn [][]byte
	sl, sr = make([]float32, n), make([]float32, n)
	for _, p := range parts {
		ppx, psl, psr, err := s.players[p.i].Frame(ctx, l, r)
		if err != nil {
			return nil, nil, nil, err
		}
		drawn = append(drawn, ppx)
		if sum == nil {
			sum = make([]float32, len(ppx))
		}
		k := float32(p.share)
		for j, v := range ppx {
			sum[j] += k * float32(v)
		}
		g := float32(math.Sin(p.share * math.Pi / 2))
		for j := range min(n, len(psl)) {
			sl[j] += g * psl[j]
			sr[j] += g * psr[j]
		}
	}
	for j := range n {
		sl[j], sr[j] = max(-1, min(1, sl[j])), max(-1, min(1, sr[j]))
	}
	s.frame++
	switch s.transition.Kind {
	case "", scenekit.TransitionDissolve, scenekit.TransitionMorph:
	case scenekit.TransitionCut:
		if parts[1].share >= 0.5 {
			return drawn[1], sl, sr, nil
		}
		return drawn[0], sl, sr, nil
	default:
		step := s.transition
		step.Progress = parts[1].share
		opt := s.players[parts[1].i].opt
		s.canvas.Blend(drawn[1], drawn[0], opt.Width, opt.Height, step)
		return drawn[1], sl, sr, nil
	}
	px = make([]byte, len(sum))
	for j, v := range sum {
		px[j] = byte(min(v+0.5, 255))
	}
	return px, sl, sr, nil
}

// TransitionSet has each scene give way to the next by tr over the
// crossfade, in place of crossing by brightness. A morph between two
// scenes dissolves.
func (s *Set) TransitionSet(tr scenekit.Transition) error {
	full, err := TransitionOf(&tr)
	if err != nil {
		return err
	}
	s.transition, err = TransitionStepOf(full)
	return err
}
