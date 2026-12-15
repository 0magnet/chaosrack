package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

func TestVideoLetterboxKeepsTheShape(t *testing.T) {
	if w, h := fitSize(780, 52, 640, 360); w != 640 || h != 42 {
		t.Errorf("a wide strip fits as %dx%d", w, h)
	}
	m := &rackpic.Image{W: 2, H: 2, Px: []byte{9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9}}
	out := letterbox(m, 4, 2)
	if out.Px[0] != 0 || out.Px[3] != 9 || out.Px[9] != 0 {
		t.Errorf("a square in 4x2: %v", out.Px)
	}
}
