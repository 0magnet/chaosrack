//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// An address given to the Video bay's FIND is a video or a picture of the FILE band,
// after those loaded: a file, or a stream as the TV band's are.

// videoAddressWait is how long one may go without a first picture: a long file
// may have its index at its end.
const videoAddressWait = 25 * time.Second

// findAddress plays the address in FIND, and reports whether there is one.
func (b *videoBay) findAddress() bool {
	text := b.find.Get("value").String()
	b.pageAsked++
	if !mediaaddress.Recognized(text) {
		return false
	}
	a, why := addressRead(text, videoPlaysHLS)
	if !why.None() {
		b.troubleSay(why)
		return true
	}
	if addressPaged(a.String()) {
		go b.pageGo(a)
		return true
	}
	b.addressesPlay(videoClip{name: a.Name(), url: a.String(), address: true, picture: videodeck.PictureType(a.Type())})
	return true
}

// addressesPlay puts clips after those loaded, in place of the addresses before, and
// plays the first.
func (b *videoBay) addressesPlay(clips ...videoClip) {
	b.loaded = append(slices.DeleteFunc(slices.Clone(b.loaded), func(c videoClip) bool { return c.address }), clips...)
	b.bandChoose(videodeck.BandFile)
	b.way = 1
	b.playing.from = 0
	b.play(len(b.loaded) - len(clips))
}

// pageGo plays what is on the page a, the videos of a list one after another.
func (b *videoBay) pageGo(a mediaaddress.Address) {
	asked, dialed := b.pageAsked, b.dialed
	b.tellSay("asking "+a.Name(), a.String(), "tuning")
	p, why := pageTracks(a.String())
	if asked != b.pageAsked || dialed != b.dialed {
		return // something else was chosen meanwhile
	}
	if !why.None() {
		b.troubleSay(why)
		return
	}
	clips := make([]videoClip, len(p.Tracks))
	for i, t := range p.Tracks {
		clips[i] = videoClip{name: cmp.Or(t.Title, a.Name()), url: t.URL, address: true}
	}
	b.addressesPlay(clips...)
}

func (b *videoBay) troubleSay(why mediaaddress.Trouble) {
	b.tellSay(why.Short, why.Detail, "fail")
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
		if !b.playing.clip.picture && b.addressPictured(address) && opened == p.opened {
			p.opened++
			p.bare = false
			p.load(b, address)
			p.wait(b, videoAddressWait)
			return
		}
		if opened == p.opened {
			fail(mediaaddress.TroubleShut)
		}
		return
	}
	by, kind, why := addressOtherWay(address, pagelink.KindVideo, videoPlaysHLS, p.relayed)
	if opened != p.opened {
		return
	}
	if !b.playing.clip.picture && videodeck.PictureType(kind) && (by != "" || why == mediaaddress.TroubleKind) {
		b.addressIsPicture()
		if by == "" {
			by = address // the page may read it from there
		}
	}
	p.opened++
	switch {
	case by != "":
		p.relayed = by != address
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

// addressIsPicture marks the address on as a still picture, which its name did not say.
func (b *videoBay) addressIsPicture() {
	b.playing.clip.picture = true
	if at := b.playing.at; at < len(b.loaded) && b.loaded[at].url == b.playing.clip.url {
		b.loaded[at].picture = true
	}
}

// addressPictured asks address itself whether it is a picture, for one that the relay
// does not fetch, and marks it as one.
func (b *videoBay) addressPictured(address string) bool {
	opened := b.player.opened
	said, err := scene.Await(addressHead(address, mediaaddress.RelayRefusal))
	if err != nil || opened != b.player.opened {
		return false
	}
	head := strings.SplitN(said.String(), "\t", 3)
	if !strings.HasPrefix(head[0], "2") || !videodeck.PictureType(mediaaddress.TypeOf(head[1])) {
		return false
	}
	b.addressIsPicture()
	return true
}
