package rackhost

import (
	"os"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// What a channel has on goes on while the bay is of another, on a face of its own, and is
// at the knobs again when the bay is of it. CUBE_OUT keeps the pictures.
func TestTheVideoChannels(t *testing.T) {
	r := insideRack(t, "globe")
	r.grid.offline = true
	set(t, r, "mode-select", attractor.VideoCubeModel, "auto-rotate", "0", attractor.VideoCubeFaces, "3")
	picture := func(name string) {
		var m *rackpic.Image
		for range 3 {
			m = scenePicture(t, r, 900, 700)
		}
		if dir := os.Getenv("CUBE_OUT"); dir != "" {
			pictureKeep(t, dir+"/"+name+".png", m)
		}
	}
	on := []string{"globe", "lorenz", "torus", "", "aizawa", "polyhedron"}
	set(t, r, attractor.InsideX, "40")
	for i, model := range on[1:] {
		set(t, r, attractor.VideoCubeChannel, string(rune('2'+i)))
		picture("one")
		if model == "" {
			set(t, r, videoBand, videodeck.BandTest)
			set(t, r, videoPower, "0", videoPower, "1")
		} else {
			set(t, r, attractor.InsideModel, model)
		}
	}
	picture("six")
	r.mu.Lock()
	sheet := r.videoChannels.sheet
	r.mu.Unlock()
	for face := range on {
		column, row := attractor.VideoCubeTile(face)
		lit := 0
		for y := row * videoChannelSide; y < (row+1)*videoChannelSide; y++ {
			for x := column * videoChannelSide; x < (column+1)*videoChannelSide; x++ {
				if i := 4 * (y*sheet.W + x); max(sheet.Pix[i], sheet.Pix[i+1], sheet.Pix[i+2]) > 60 {
					lit++
				}
			}
		}
		if lit < 500 {
			t.Errorf("channel %d (%s) lights %d pixels", face+1, on[face], lit)
		}
	}
	set(t, r, attractor.VideoCubeOpen, "1")
	picture("sixflat")
	for i, model := range on {
		set(t, r, attractor.VideoCubeChannel, string(rune('1'+i)))
		picture("back")
		r.mu.Lock()
		band, inside, x, test := r.value(videoBand), r.value(attractor.InsideModel), r.value(attractor.InsideX), r.videoIn.test.on
		r.mu.Unlock()
		if model == "" {
			if band != videodeck.BandTest || !test {
				t.Errorf("channel %d is on %s with test %v", i+1, band, test)
			}
			continue
		}
		if band != videodeck.BandModel || inside != model {
			t.Errorf("channel %d is on %s with %s, not %s", i+1, band, inside, model)
		}
		if i == 0 && x != "40" {
			t.Errorf("the first's model is turned to %s, not 40", x)
		}
	}
	if _, skipped, _, err := r.LinkLoad("#videocube&ivm=globe", false); err != nil || len(skipped) > 0 {
		t.Log(skipped)
		t.Fatal(err)
	}
	picture("linked")
	r.mu.Lock()
	defer r.mu.Unlock()
	if v := &r.videoChannels; v.at != 0 || v.kept != [attractor.VideoChannels]*videoChannelKept{} || r.videoIn.inside.model != "globe" {
		t.Errorf("a link leaves channel %d at the knobs with %s", v.at+1, r.videoIn.inside.model)
	}
}
