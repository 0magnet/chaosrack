//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// An address given to the Radio's FIND is a station that is not in the
// directory, by itself on the dial. A file has POS and LOOP as a song has.

// radioAddress is what an address has beside a station.
type radioAddress struct {
	// waiting is the one a link named, which is not asked for until a hand turns
	// it on: whoever made the link chose it.
	waiting string
	last    string // the one on air last, for POWER to go on from where it was
	relayed bool
	opened  int // counts those put on, to tell a later one is
	// instead is that a search is out which an address has taken the place of.
	instead bool
	asked   int     // counts the pages asked about, to tell a later one is
	refused float64 // when FIND last said why it does not play one
	heard   js.Func
}

// radioRefusedFor is how long that stays there while the dial goes on, in
// milliseconds.
const radioRefusedFor = 5000

func (a *radioAddress) refusing() bool {
	return a.refused > 0 && perfNowMS()-a.refused < radioRefusedFor
}

// findName is what FIND searches the directory for.
func (r *radioTuner) findName() string { return findName(r.find) }

// findGo is Enter in FIND, or SEARCH: an address goes on air, and a name to the
// directory.
func (r *radioTuner) findGo() {
	r.address.refused = 0
	r.address.asked++
	text := r.find.Get("value").String()
	if !mediaaddress.Recognized(text) {
		go r.lookup()
		return
	}
	a, why := addressRead(text, radioPlaysHLS)
	if !why.None() {
		r.say(why.Short, why.Detail, "fail")
		r.address.refused = perfNowMS()
		return
	}
	r.songs.addressFrom = 0
	if addressPaged(a.String()) {
		go r.pageGo(a)
		return
	}
	r.addressDial(a)
	r.play(0)
}

// pageGo puts what is on the page a on the dial, an album's tracks in their order,
// and the first of them on air.
func (r *radioTuner) pageGo(a mediaaddress.Address) {
	asked, opened := r.address.asked, r.address.opened
	r.say("asking "+a.Name(), a.String(), "tuning")
	p, why := pageTracks(a.String())
	if asked != r.address.asked || opened != r.address.opened {
		return // something else was chosen meanwhile
	}
	if !why.None() {
		r.say(why.Short, why.Detail, "fail")
		r.address.refused = perfNowMS()
		return
	}
	tracks := make([]radiobrowser.Station, len(p.Tracks))
	for i, t := range p.Tracks {
		tracks[i] = radiobrowser.Station{Name: cmp.Or(t.Title, a.Name()), URL: t.URL, Track: true}
	}
	r.stationsDial(tracks)
	r.play(0)
}

// trackNext plays what follows on the dial, for an album, and reports whether
// anything does.
func (r *radioTuner) trackNext() bool {
	next := r.playing + 1
	if !r.onAir.Track || r.playing < 0 || r.filing() || next >= len(r.stations) {
		return false
	}
	r.songs.addressFrom = 0
	r.play(next)
	return true
}

// addressDial puts a on the dial, by itself, in place of what a search now out
// would find.
func (r *radioTuner) addressDial(a mediaaddress.Address) {
	r.stationsDial([]radiobrowser.Station{{Name: a.Name(), URL: a.String()}})
}

func (r *radioTuner) stationsDial(s []radiobrowser.Station) {
	r.address.instead, r.again = r.busy, false
	r.found, r.band = s, radiobrowser.BandOf(s[0])
	r.showBand()
}

// radioAddressed reports whether s is an address and not one of the directory's.
func radioAddressed(s radiobrowser.Station) bool { return s.UUID == "" && s.URL != "" }

// addressOn reports whether an address is on air.
func (r *radioTuner) addressOn() bool { return r.stationURL() != "" && radioAddressed(r.onAir) }

// addressTuned is station s put on air, which may be an address.
func (r *radioTuner) addressTuned(s radiobrowser.Station) {
	a, songs := &r.address, &r.songs
	a.opened++
	a.waiting = ""
	_, a.relayed = addressSource(s.URL, pagelink.KindSound, radioPlaysHLS)
	songs.addressed = radioAddressed(s)
	if !songs.addressed {
		return
	}
	if a.last != s.URL {
		songs.addressFrom = 0
	}
	a.last, songs.length = s.URL, 0
	if songs.addressFrom == 0 {
		songs.follow(0, 0)
	}
	if a.heard.IsUndefined() {
		a.heard = js.FuncOf(func(_ js.Value, e []js.Value) any {
			r.addressHeard(e[0].Get("type").String(), e[0].Get("target"))
			return nil
		})
	}
	m := audiosrc.StreamMedia(aud.source)
	if !m.Truthy() {
		return
	}
	m.Set("loop", checkedOn(radioLoop))
	for _, event := range []string{"playing", "timeupdate", "durationchange", "ended", "error"} {
		m.Call("addEventListener", event, a.heard)
	}
}

// addressHeard is an event of the element media.
func (r *radioTuner) addressHeard(event string, media js.Value) {
	if m := audiosrc.StreamMedia(aud.source); !r.addressOn() || !m.Truthy() || !m.Equal(media) {
		return // it went off air
	}
	switch event {
	case "error":
		if media.Get("error").Truthy() {
			go r.addressFallsBack()
		}
	case "ended":
		if r.trackNext() {
			return
		}
		r.stop()
		r.songs.addressFrom = 0
		r.songs.follow(0, 0)
	default:
		if songdeck.Known(media.Get("duration").Float()) {
			r.songPlaced(event, media)
			return
		}
		const msg = "on air"
		if media.Get("readyState").Int() >= 3 && r.songs.said != msg && !r.address.refusing() {
			r.songs.length = 0
			r.say(msg, r.onAir.URL, "on")
			r.songs.said = msg
		}
	}
}

// addressFallsBack is the browser not having got the address on air: it goes
// through this page's server, or the status line says why not.
func (r *radioTuner) addressFallsBack() {
	a, opened := &r.address, r.address.opened
	by, _, why := addressOtherWay(r.onAir.URL, pagelink.KindSound, radioPlaysHLS, a.relayed)
	switch {
	case opened != a.opened || !r.addressOn():
	case by != "":
		a.relayed = true
		audiosrc.StreamTurn(aud.source, by)
		aud.tuned = by
	default:
		r.stop()
		r.say(why.Short, why.Detail, "fail")
	}
}

// linkAddress is the address on air, or waiting, as a link names it, "" for none.
func (r *radioTuner) linkAddress() string {
	at := r.address.waiting
	if r.airing() {
		at = ""
		if r.addressOn() {
			at = r.onAir.URL
		}
	}
	if !mediaaddress.Linkable(at) {
		return ""
	}
	return at
}

// addressLinked puts the address a link names on the dial, for POWER to play.
func (r *radioTuner) addressLinked(text string) {
	if !mediaaddress.Linkable(text) || r.addressOn() && r.onAir.URL == text {
		return
	}
	r.address.waiting = text
	if !r.wired {
		return
	}
	a, why := addressRead(text, radioPlaysHLS)
	if !why.None() {
		r.address.waiting = ""
		r.say(why.Short, why.Detail, "fail")
		return
	}
	r.stop()
	r.addressDial(a)
	r.onAir = r.found[0]
	r.now.write(r.onAir.Name, r.onAir.URL)
}

// addressWaits says how to play the address waiting.
func (r *radioTuner) addressWaits() {
	r.say("from the link: POWER plays it", r.address.waiting, "")
}
