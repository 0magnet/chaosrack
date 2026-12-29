package rackcanvas

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

func TestAScreensPictureIsDrawnInTheLastOnes(t *testing.T) {
	was := imageOfScene(&rackpic.Image{W: 2, H: 1, Px: []byte{1, 2, 3, 4, 5, 6}})
	now := imageOfSceneInto(was, &rackpic.Image{W: 2, H: 1, Px: []byte{7, 8, 9, 10, 11, 12}})
	if now != was || string(now.Pix) != string([]byte{7, 8, 9, 255, 10, 11, 12, 255}) {
		t.Errorf("drawn %v, in the same picture %v", now.Pix, now == was)
	}
	if larger := imageOfSceneInto(was, &rackpic.Image{W: 1, H: 2, Px: make([]byte, 6)}); larger == was {
		t.Error("one of another size is drawn in it")
	}
}
