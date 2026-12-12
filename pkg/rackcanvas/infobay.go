package rackcanvas

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The Info window's manual is about the bay last pressed in, or before any
// press the bay most in view, as the page's (pkg/attractor infomanual_js.go
// watchInfoBay). The Info switch is not a bay's, so a press on it is not one.

// infoBayFollow makes the bay of a pressed control the manual's.
func (c *Canvas) infoBayFollow(ctl *racktui.Control) {
	if ctl.ID == infoSwitch {
		return
	}
	if b := bayOf(ctl.Loc); b > 0 {
		c.infoBay = b
	}
}

// infoBayNow is the bay the manual is about: the last pressed, else the one
// with the most controls in view, else the first.
func (c *Canvas) infoBayNow() int {
	if c.infoBay > 0 {
		return c.infoBay
	}
	seen := map[int]int{}
	best, most := 1, 0
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		b := bayOf(ctl.Loc)
		if b <= 0 {
			continue
		}
		box, ok := c.surf.Picture.Ctls[ctl.ID]
		if !ok || !c.pageToDevice(box[0], box[1], box[2], box[3]).Overlaps(c.content) {
			continue
		}
		seen[b]++
		if seen[b] > most || seen[b] == most && b < best {
			best, most = b, seen[b]
		}
	}
	return best
}

// bayOf is the bay an address such as "1.3.2" is in, or 0.
func bayOf(loc string) int {
	b, err := strconv.Atoi(strings.SplitN(loc, ".", 2)[0])
	if err != nil {
		return 0
	}
	return b
}
