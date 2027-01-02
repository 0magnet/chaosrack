package rackhost

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

func TestTheFacesHoldThePictureFromWhereTheyWereSeen(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, "2", "auto-rotate", "0")
	turned := func(deg [3]float64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i := range deg {
			r.viewAngle[i] = deg[i] * math.Pi / 180
		}
	}
	outer := func() attractor.Turn {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.insideOuter()
	}
	turned([3]float64{-25, 35, 0})
	from := outer()
	turned([3]float64{-25, 80, 0})
	if outer() == from {
		t.Fatal("window does not follow the cube")
	}
	turned([3]float64{-25, 35, 0})
	set(t, r, attractor.VideoCubeFaces, "4")
	outer()
	turned([3]float64{-25, 80, 0})
	if outer() != from {
		t.Error("held follows the cube")
	}
	if link := r.LinkNow(); !strings.Contains(link, attractor.LinkCubeEye+"=-25,35,0") {
		t.Errorf("the link is %s", link)
	}
}
