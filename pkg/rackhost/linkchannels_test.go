package rackhost

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A link with channels brings them over those of the link before as it does on a rack that
// has none on, however often it is loaded.
func TestALinkBringsItsChannelsAgain(t *testing.T) {
	r := newRack(t)
	insideControls(r)
	const link = "#videocube&ivm=globe&ar=0&p.faces=2&gs=14&vc=1.globe,TEST1&rot=345,35,0"
	for i := range 4 {
		_, _, _, err := r.LinkLoad(link, false)
		if err != nil {
			t.Fatal(err)
		}
		for range 3 {
			scenePicture(t, r, 80, 60)
			r.mu.Lock()
			r.panelRun()
			r.mu.Unlock()
		}
		r.mu.Lock()
		on, inside, band := r.videoIn.inside.on, r.videoIn.inside.model, r.value(videoBand)
		r.mu.Unlock()
		if !on || inside != "globe" {
			t.Errorf("load %d: the globe is not on (%v, %q, SOURCE %s)", i+1, on, inside, band)
		}
		if now := r.LinkNow(); !strings.Contains(now, attractor.LinkVideoChannels+"=1.globe,TEST1") {
			t.Errorf("load %d: the link is now %s", i+1, now)
		}
	}
}
