package rackhost

import (
	"bytes"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// insideDrawn is the picture of the model inside, of a figure that stands still.
func insideDrawn(r *Rack) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.colorsModelFollow()
	r.videoIn.inside.last = 0
	return bytes.Clone(r.videoIn.inside.draw(r, 0.05).Pix)
}

// MAP colors the model inside with the Rutt-Etra's COLOR on model, and its lines on lines.
func TestTheColorsGoToTheModelInsideOrTheLines(t *testing.T) {
	for _, at := range []string{"0", "1"} {
		r := insideRack(t, "nestedcube", "mode-select", "ruttetra", attractor.RuttHeight, "2", attractor.RuttColor, at)
		insidePicture(t, r)
		set(t, r, "gradient-source", "2", "gradient-colors", "8")
		before := insideDrawn(r)
		set(t, r, "gradient-colors", "2", "gradient-reverse", "1")
		changed := !bytes.Equal(before, insideDrawn(r))
		r.mu.Lock()
		fig, _ := r.ruttFigure()
		r.mu.Unlock()
		if pictured := len(fig.Colors) == len(fig.Points); changed != (at == "0") || pictured != (at == "0") {
			t.Errorf("with COLOR at %s MAP changes the model inside: %v, and the lines have its colors: %v", at, changed, pictured)
		}
	}
}

// SRC and MAP follow the model inside while they are its, and a link says where COLOR is.
func TestTheRingsFollowTheModelInside(t *testing.T) {
	r := insideRack(t, "takens", "mode-select", "ruttetra")
	insidePicture(t, r)
	insidePicture(t, r)
	own, lines := attractor.ModelColorsNow("takens", true), attractor.ModelColorsNow("ruttetra", true)
	if got := r.value("gradient-source"); got != own.Src {
		t.Errorf("SRC is at %s with Takens inside, want %s", got, own.Src)
	}
	set(t, r, attractor.RuttColor, "1")
	insidePicture(t, r)
	if got := r.value("gradient-source"); got != lines.Src {
		t.Errorf("SRC is at %s with COLOR on lines, want %s", got, lines.Src)
	}
	if link := r.LinkNow(); !strings.Contains(link, "&p."+attractor.RuttColor+"=1") {
		t.Errorf("the link %s does not say where COLOR is", link)
	}
}

// SRC on VIDEO colors the model inside by the next channel's picture, which PERIOD sizes,
// and a link has both.
func TestAnotherChannelsPictureColorsTheModelInside(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, "2")
	insidePicture(t, r)
	set(t, r, "gradient-source", "14")
	alone := insideDrawn(r)
	r.mu.Lock()
	r.videoChannelsFill(attractor.VideoChannelSources{1: "TEST1"})
	r.mu.Unlock()
	insidePicture(t, r)
	barred := insideDrawn(r)
	if bytes.Equal(alone, barred) {
		t.Error("the color bars on channel 2 do not color the globe on channel 1")
	}
	set(t, r, "rainbow-freq", "3")
	if bytes.Equal(barred, insideDrawn(r)) {
		t.Error("PERIOD does not size the picture on it")
	}
	behind := insideDrawn(r)
	set(t, r, "gradient-source", "17")
	if bytes.Equal(behind, insideDrawn(r)) {
		t.Error("WRAP has the picture behind the globe")
	}
	if link := r.LinkNow(); !strings.Contains(link, "globe,TEST1") {
		t.Errorf("the link %s does not say what is on the channels", link)
	}
}
