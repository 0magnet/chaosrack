package attractor

import (
	"math"
	"testing"
)

// A face turned to the viewer is heard alone, one that turns away fades while the next
// comes up, and all of them together are as loud however the cube is turned.
func TestTheVideoCubeIsHeardByItsFaces(t *testing.T) {
	at := func(x, y, z float64) []FaceSound {
		return VideoSolid{}.Sound(TurnOf([3]float64{x, y, z}), 1, 1)
	}
	front := at(0, 0, 0)
	for face, s := range front {
		if want := map[bool]float64{true: 1}[face == 0]; math.Abs(s.Level-want) > 1e-6 {
			t.Errorf("face %d is at %.3f with the front one to the viewer", face, s.Level)
		}
	}
	before := front[0].Level
	for step := 1; step < 18; step++ {
		s := at(0, float64(step)*math.Pi/36, 0)
		if s[0].Level >= before {
			t.Errorf("the front face is at %.3f turned away by %d degrees, and was at %.3f", s[0].Level, step*5, before)
		}
		before = s[0].Level
	}
	for _, focus := range []float64{0, 1, 3, 8} {
		for _, turn := range [][3]float64{{0.3, 1, 0}, {0.6154797, math.Pi / 4, 0}, {2, -1, 0.5}} {
			power, seen := 0., 0
			for _, s := range (VideoSolid{}).Sound(TurnOf(turn), focus, 1) {
				power += s.Level * s.Level
				if s.Level > 0 {
					seen++
				}
			}
			if math.Abs(power-1) > 1e-6 || seen > 3 {
				t.Errorf("focus %v at %v: the power is %.4f from %d faces", focus, turn, power, seen)
			}
		}
	}
}

// A face is heard from the side it is on, and a sheet seen from behind not at all.
func TestTheFacesOfTheVideoCubeStandWhereTheyAre(t *testing.T) {
	turn := TurnOf([3]float64{0, -math.Pi / 4, 0})
	s := VideoSolid{}.Sound(turn, 1, 1)
	if s[0].Pan*s[1].Pan >= 0 || s[0].Pan >= s[1].Pan {
		t.Errorf("the front face is at %.2f and the right one at %.2f", s[0].Pan, s[1].Pan)
	}
	if s := (VideoSolid{}).Sound(turn, 1, 0); s[0].Pan != 0 || s[1].Pan != 0 {
		t.Errorf("with no width they are at %.2f and %.2f", s[0].Pan, s[1].Pan)
	}
	for face, s := range (VideoSolid{Open: 1}).Sound(turnIdentity, 1, 1) {
		if s.Level < 0.3 {
			t.Errorf("face %d of the sheet is at %.2f", face, s.Level)
		}
	}
	for face, s := range (VideoSolid{Open: 1}).Sound(TurnOf([3]float64{0, math.Pi, 0}), 1, 1) {
		if s.Level != 0 {
			t.Errorf("face %d of the sheet is heard from behind", face)
		}
	}
	if l, r := PanStereo(1, 1, 0); math.Abs(l-1) > 1e-9 || math.Abs(r-1) > 1e-9 {
		t.Errorf("in the middle both are heard at %v and %v", l, r)
	}
}
