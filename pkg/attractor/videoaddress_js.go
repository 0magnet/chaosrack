//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"time"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// An address given to the Video bay's FIND is a video of the FILE band, after
// those loaded: a file, or a stream as the TV band's are.

// videoAddressWait is how long one may go without a first picture: a long file
// may have its index at its end.
const videoAddressWait = 25 * time.Second

// findAddress plays the address in FIND, and reports whether there is one.
func (b *videoBay) findAddress() bool {
	text := b.find.Get("value").String()
	if !mediaaddress.Recognized(text) {
		return false
	}
	a, why := addressRead(text, videoPlaysHLS)
	if !why.None() {
		b.troubleSay(why)
		return true
	}
	b.loaded = append(slices.DeleteFunc(slices.Clone(b.loaded), func(c videoClip) bool { return c.address }),
		videoClip{name: a.Name(), url: a.String(), address: true})
	b.bandChoose(videodeck.BandFile)
	b.way = 1
	b.playing.from = 0
	b.play(len(b.loaded) - 1)
	return true
}

func (b *videoBay) troubleSay(why mediaaddress.Trouble) {
	b.say(why.Short, "fail")
	b.status.Set("title", why.Detail)
}

// addressFallsBack is the browser not having got the address: it goes through
// this page's server, or is shown to a page that does not ask to read it, or the
// status line says why it is not there.
func (b *videoBay) addressFallsBack() {
	p := &b.player
	opened, address := p.opened, b.playing.clip.url
	fail := func(why mediaaddress.Trouble) {
		b.failed(why.Short)
		b.troubleSay(why)
	}
	if p.bare {
		fail(mediaaddress.TroubleShut)
		return
	}
	by, why := addressOtherWay(address, p.relayed)
	if opened != p.opened {
		return
	}
	p.opened++
	switch {
	case by != "":
		p.relayed = true
		p.load(b, by)
		p.wait(b, videoAddressWait)
	case why == mediaaddress.TroubleShut, why == mediaaddress.Refused(mediaaddress.RefusalEncrypted),
		why == mediaaddress.Refused(mediaaddress.RefusalMachine):
		p.bare = true
		p.load(b, address)
		p.wait(b, videoAddressWait)
	default:
		fail(why)
	}
}
