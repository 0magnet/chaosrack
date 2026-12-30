package gifenc

import (
	"bytes"
	"image"
	"image/gif"
	"slices"
	"testing"
	"time"
)

func TestAClipLastsAsLongAsItWasTaken(t *testing.T) {
	start := time.Unix(100, 0)
	var at []time.Time
	var frames []*image.RGBA
	for i := range 24 {
		at = append(at, start.Add(time.Duration(i)*time.Second/12))
		frames = append(frames, gradient(8, 8))
	}
	var b bytes.Buffer
	if err := EncodeTimed(&b, frames, Delays(at, start.Add(2*time.Second))); err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(&b)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, d := range g.Delay {
		total += d
	}
	if total != 200 {
		t.Errorf("two seconds at 12 a second play for %d hundredths", total)
	}
}

func TestALateFrameLeavesTheOneBeforeItUpForLonger(t *testing.T) {
	start := time.Unix(100, 0)
	at := []time.Time{start, start.Add(80 * time.Millisecond), start.Add(time.Second), start.Add(1001 * time.Millisecond)}
	if d := Delays(at, start.Add(1100*time.Millisecond)); !slices.Equal(d, []int{8, 92, 2, 10}) {
		t.Errorf("delays %v", d)
	}
}
