package rackhost

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// Each camera of the Video Cube has the model in its part of the picture, and what the
// faces show is by the knob. CUBE_OUT keeps the pictures.
func TestTheVideoCubeInTheWindow(t *testing.T) {
	r := insideRack(t, "globe")
	set(t, r, "mode-select", attractor.VideoCubeModel, "auto-rotate", "0")
	r.grid.offline = true // a picture for each frame
	var before []byte
	for _, at := range [][2]string{{"0", "0"}, {"1", "0"}, {"2", "0"}, {"1", "0.4"}, {"1", "1"}} {
		set(t, r, attractor.VideoCubeFaces, at[0], attractor.VideoCubeOpen, at[1])
		var m *rackpic.Image
		for range 3 {
			m = scenePicture(t, r, 900, 700)
		}
		if bytes.Equal(m.Px, before) {
			t.Errorf("faces %s opened by %s looks as the one before", at[0], at[1])
		}
		before = m.Px
		if dir := os.Getenv("CUBE_OUT"); dir != "" {
			pictureKeep(t, dir+"/"+at[0]+"-"+at[1]+".png", m)
		}
		if at[0] != "1" {
			continue
		}
		r.mu.Lock()
		f := r.videoIn.inside.shown
		r.mu.Unlock()
		for face := range attractor.VideoCubeSides {
			column, row := attractor.VideoCubeTile(face)
			lit := 0
			for y := row * f.H / 2; y < (row+1)*f.H/2; y++ {
				for x := column * f.W / 3; x < (column+1)*f.W/3; x++ {
					if i := 4 * (y*f.W + x); max(f.Pix[i], f.Pix[i+1], f.Pix[i+2]) > 60 {
						lit++
					}
				}
			}
			if lit < 500 {
				t.Errorf("camera %d lights %d pixels", face, lit)
			}
		}
	}
}

func pictureKeep(t *testing.T, name string, m *rackpic.Image) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, m.W, m.H))
	for y := range m.H {
		for x := range m.W {
			img.Set(x, y, m.At(x, y))
		}
	}
	f, err := os.Create(name) //nolint:gosec // where the tester asked for it
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // a picture to look at
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
