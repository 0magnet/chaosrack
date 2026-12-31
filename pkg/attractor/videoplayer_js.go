//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// videoPlayer is the element the Video bay plays in. Each clip has one of its
// own, and the one before stays on, still, until the next has a picture. That of a
// still picture is a canvas (videostill_js.go).
type videoPlayer struct {
	el, next js.Value // on the monitor, and still without a picture
	object   string   // the address the browser reads a picked file from
	opened   int      // counts clips opened, to tell a later one is on
	bare     bool     // next is asked for as a picture the page may not read
	relayed  bool     // it comes through this page's server (videoaddress_js.go)
	still    bool     // el is a still picture
	reading  bool     // a still picture is being read to be next
	readable bool
	missed   int // files that would not play since one did

	stream js.Value // the shared screen's
	silent bool     // a shared screen whose sound is not taken
	node   js.Value // the element's sound, once wanted, and what keeps it running
	keep   js.Value

	moved   float64 // currentTime when it last moved, and when that was, for a station
	movedAt float64

	heard js.Func
}

// How long a station may go without a first picture, and stand still later.
const (
	videoWait  = 15 * time.Second
	videoStall = 12_000 // ms
	videoAgain = 60_000 // ms between two times a station that stopped is asked for again
)

// videoReadable reports whether the page may read media: a picture from another
// site that does not say so is there to be seen alone. Asked in JS, as the
// browser throws.
var videoReadable = videoJS("media", `
var c = document.createElement("canvas"); c.width = c.height = 1;
try { var g = c.getContext("2d"); g.drawImage(media, 0, 0, 1, 1); g.getImageData(0, 0, 1, 1); return true; } catch (e) { return false; }`)

// open plays clip c in place of what is on.
func (p *videoPlayer) open(b *videoBay, c videoClip) {
	p.opened++
	p.nextDrop()
	if p.el.Truthy() && !p.still {
		p.el.Call("pause")
	}
	p.streamStop()
	was := p.object
	addr := c.url
	if c.file.Truthy() {
		p.object = js.Global().Get("URL").Call("createObjectURL", c.file).String()
		addr = p.object
	} else {
		p.object = ""
	}
	p.bare, p.relayed = false, false
	if c.address {
		addr, p.relayed = addressSource(addr, pagelink.KindVideo, videoPlaysHLS)
	}
	p.load(b, addr)
	if was != "" {
		js.Global().Get("URL").Call("revokeObjectURL", was)
	}
	switch {
	case c.about != "":
		p.wait(b, videoWait)
	case c.address:
		p.wait(b, videoAddressWait)
	}
}

// wait gives up on what was opened if it has no picture after long.
func (p *videoPlayer) wait(b *videoBay, long time.Duration) {
	opened := p.opened
	go func() {
		time.Sleep(long)
		if opened == p.opened && p.coming() {
			b.passOver("no picture in time", false)
		}
	}()
}

// coming reports whether something asked for has no picture yet.
func (p *videoPlayer) coming() bool { return p.reading || p.next.Truthy() }

// load has a new element read addr.
func (p *videoPlayer) load(b *videoBay, addr string) {
	p.nextDrop()
	if b.playing.clip.picture {
		p.stillLoad(b, addr)
		return
	}
	v := p.element(b)
	if !p.bare {
		v.Set("crossOrigin", "anonymous")
	}
	v.Set("src", addr)
	p.next = v
	b.loopSync()
	videoPlay(v)
}

// element is a new one, silent until its sound is on the air.
func (p *videoPlayer) element(b *videoBay) js.Value {
	if p.heard.IsUndefined() {
		p.heard = js.FuncOf(func(_ js.Value, a []js.Value) any {
			b.heard(a[0].Get("type").String(), a[0].Get("target"))
			return nil
		})
	}
	v := dom.Doc.Call("createElement", "video")
	v.Set("muted", true)
	v.Set("playsInline", true)
	v.Set("disableRemotePlayback", true)
	v.Set("preload", "auto")
	for _, event := range []string{"loadeddata", "resize", "timeupdate", "ended", "error"} {
		v.Call("addEventListener", event, p.heard)
	}
	return v
}

// videoPlay starts v. A refusal is told by the element's own events.
var videoPlay = videoJS("v", `var p = v.play(); if (p && p.catch) p.catch(function () {});`)

// nextDrop lets go of a clip that has no picture yet.
func (p *videoPlayer) nextDrop() {
	p.reading = false
	if p.next.Truthy() {
		videoDrop(p.next)
	}
	p.next = js.Undefined()
}

// videoDrop stops v and has the browser let go of what it reads, or of what it shows.
func videoDrop(v js.Value) {
	if v.Get("pause").IsUndefined() { // a still picture: its canvas holds megabytes
		v.Set("width", 0)
		return
	}
	v.Call("pause")
	v.Set("srcObject", js.Null())
	v.Call("removeAttribute", "src")
	v.Call("load")
}

// shut takes everything off.
func (p *videoPlayer) shut(b *videoBay) {
	p.opened++
	p.nextDrop()
	p.soundLeave()
	cam.take()
	if videoTests.on || insides.on {
		videoTests.on = false
		insides.off()
		b.faceShow(js.Undefined())
	}
	if p.el.Truthy() {
		b.faceShow(js.Undefined())
		videoDrop(p.el)
	}
	p.el, p.node, p.still = js.Undefined(), js.Undefined(), false
	p.streamStop()
	if p.object != "" {
		js.Global().Get("URL").Call("revokeObjectURL", p.object)
		p.object = ""
	}
}

func (p *videoPlayer) streamStop() {
	if p.stream.Truthy() {
		camStreamStop(p.stream)
	}
	p.stream, p.silent = js.Undefined(), false
}

// heard is an event of the element v.
func (b *videoBay) heard(event string, v js.Value) {
	p := &b.player
	if p.next.Truthy() && v.Equal(p.next) {
		switch {
		case event == "error" && v.Get("error").Truthy():
			if b.playing.clip.address {
				go b.addressFallsBack()
				return
			}
			if b.playing.clip.about != "" && !p.bare {
				p.bare = true // it may be shown to a page that does not ask to read it
				p.load(b, b.playing.clip.url)
				return
			}
			b.failed("it does not play here")
		case event != "error" && v.Get("readyState").Int() >= 2 && v.Get("videoWidth").Int() > 0:
			b.arrived()
		case event == "loadeddata" && b.playing.clip.about == "" && b.playing.band != videodeck.BandScreen:
			b.failed("there is no picture in it")
		}
		return
	}
	if !p.el.Truthy() || !v.Equal(p.el) || p.coming() {
		return
	}
	switch event {
	case "error":
		if v.Get("error").Truthy() {
			b.lapsed("it stopped playing")
		}
	case "ended":
		if b.playing.band == videodeck.BandScreen || b.playing.clip.about != "" {
			b.lapsed("it ended")
			return
		}
		b.follows()
	case "timeupdate":
		if !v.Get("paused").Bool() { // one comes late from what was on before
			b.timeShow()
		}
	}
}

// arrived is the clip asked for having a picture: it goes on the monitor, to the
// models and on the air.
func (b *videoBay) arrived() {
	p := &b.player
	was := p.el
	p.el, p.next, p.node = p.next, js.Undefined(), js.Undefined()
	p.still = b.playing.clip.picture
	videoTests.on = false
	insides.off()
	b.faceShow(p.el)
	if was.Truthy() {
		videoDrop(was)
	}
	p.missed = 0
	if b.playing.band == videodeck.BandTV {
		b.tv.dead.Played(b.playing.clip.url)
	}
	p.moved, p.movedAt = -1, perfNowMS()
	if from := b.playing.from; from > 0 && !p.still {
		if length := p.el.Get("duration").Float(); length > 0 {
			p.el.Set("currentTime", from/100*length)
		}
		b.playing.from = 0
	}
	b.shown()
}

// shown gives the picture on the monitor to the models, and its sound to the air.
func (b *videoBay) shown() {
	p := &b.player
	b.faceShow(p.el)
	// Brave 156 lets the picture of an HLS stream like that be read, but gives no sound.
	p.readable = !(p.bare && b.playing.clip.address) && videoReadable(p.el).Bool()
	switch {
	case p.readable && p.still:
		cam.giveStill(p.el)
	case p.readable:
		cam.give(p.el)
	default:
		cam.bar()
	}
	if p.still {
		b.positionStart()
		b.stillSay()
	} else {
		b.onSay()
	}
	b.soundSync()
}

// onSay says what is on: its size and, for a station, what it is.
func (b *videoBay) onSay() {
	p := &b.player
	msg := strconv.Itoa(p.el.Get("videoWidth").Int()) + "x" + strconv.Itoa(p.el.Get("videoHeight").Int())
	if about := b.playing.clip.about; about != "" {
		msg = about + " " + msg
	}
	b.say(msg, "on")
}

// barred is the browser no longer letting the page read what is on.
func (b *videoBay) barred() {
	b.player.readable = false
	b.soundSync()
}

// videoSkipAfter is how long the status line says a clip will not play.
const videoSkipAfter = 1500 * time.Millisecond

// lapsed is what is on having stopped, for the reason why. A station is asked for
// once more: a live stream often comes back at once.
func (b *videoBay) lapsed(why string) {
	p := &b.player
	now := perfNowMS()
	if b.playing.clip.about == "" || b.playing.againAt > 0 && now-b.playing.againAt < videoAgain {
		b.passOver(why, false)
		return
	}
	b.playing.againAt = now
	b.say(why+", asking again", "tuning")
	p.open(b, b.playing.clip)
}

// failed is what was asked for refusing to play, for the reason why.
func (b *videoBay) failed(why string) { b.passOver(why, true) }

// passOver says why what was asked for is not on, and goes on to the next one. A
// station that refused is left out for longer than one that was only late.
func (b *videoBay) passOver(why string, refused bool) {
	p := &b.player
	station := b.playing.clip.about != ""
	if b.playing.band == videodeck.BandScreen {
		b.stop()
		return
	}
	if b.playing.clip.address {
		b.stop()
		b.say(why, "fail")
		return
	}
	b.say(why, "fail")
	another := true
	switch {
	case station && !js.Global().Get("navigator").Get("onLine").Bool():
		b.stop()
		b.say("no network", "fail")
		return
	case station:
		if refused {
			another = b.tv.dead.Refused(b.playing.clip.url, time.Now())
		} else {
			another = b.tv.dead.Late(b.playing.clip.url, time.Now())
		}
	default:
		p.missed++
		another = p.missed < len(b.clipsOf(b.playing.band))
	}
	p.nextDrop()
	p.opened++
	tried, band, at, way := p.opened, b.playing.band, b.playing.at, b.way
	next := at + way
	if !station && !b.playing.clip.picture {
		if video, ok := b.videoFollows(b.clipsOf(band), way); ok {
			next = video
		}
	}
	go func() {
		if !station {
			time.Sleep(videoSkipAfter)
		}
		if tried != p.opened {
			return
		}
		if another && b.band == band && b.stepOn(next, way) {
			return
		}
		b.stop()
		if station {
			why = "none of these gives a picture"
		}
		b.say(why, "fail")
	}()
}

// videoFollows is the next video of clips after the one on, going by way.
func (b *videoBay) videoFollows(clips []videoClip, way int) (next int, ok bool) {
	return videodeck.VideoNext(b.playing.at, way, len(clips), func(i int) bool { return clips[i].picture })
}

// follows is a video at its end: the next one starts, and after the last the
// first. Pictures are passed by, as one would stay for good.
func (b *videoBay) follows() {
	clips := b.clipsOf(b.playing.band)
	next, ok := b.videoFollows(clips, 1)
	if !ok {
		videoPlay(b.player.el)
		return
	}
	if b.band == b.playing.band {
		b.play(next)
		return
	}
	b.playing.at, b.playing.clip = next, clips[next]
	b.nameShow(clips[next])
	b.player.open(b, clips[next])
}

// clipsOf are the files of band.
func (b *videoBay) clipsOf(band string) []videoClip {
	if band == videodeck.BandHost {
		return b.served
	}
	return b.loaded
}

// loopSync has the browser play the one on again by itself where nothing else
// would follow it, which leaves no gap.
func (b *videoBay) loopSync() {
	clips := b.clipsOf(b.playing.band)
	_, follows := b.videoFollows(clips, 1)
	loop := checkedOn(videoLoop) || len(clips) > 0 && !follows
	for _, v := range []js.Value{b.player.el, b.player.next} {
		if v.Truthy() {
			v.Set("loop", loop && b.playing.clip.about == "")
		}
	}
}

// soundSync puts the sound of what is on on the air, or takes it off: the
// Radio's place, so one of them sounds at a time.
func (b *videoBay) soundSync() {
	p := &b.player
	if !p.el.Truthy() {
		return
	}
	switch {
	case !p.readable:
		p.soundLeave()
		b.barredSay()
		return
	case p.silent, p.still:
		p.soundLeave()
		return
	case !checkedOn(videoSound):
		p.soundLeave()
		b.noteSay("")
		return
	case aud.video && p.node.Truthy():
		return
	}
	if radio.airing() {
		radio.stop()
	}
	ctx := acquireAudioCtx("stream")
	if !ctx.Truthy() {
		return
	}
	p.nodeMake(ctx)
	p.keepOn()
	if !p.stream.Truthy() {
		p.el.Set("muted", false)
	}
	if faceSounds.on {
		return // which plays it from its next frame on
	}
	aud.tuneNode(p.node)
	mixSpreadHearsRadio()
	b.noteSay("")
}

// nodeMake makes the node that has the element's sound, once.
func (p *videoPlayer) nodeMake(ctx js.Value) {
	switch {
	case p.node.Truthy():
	case p.stream.Truthy():
		p.node = ctx.Call("createMediaStreamSource", p.stream)
	default:
		p.node = ctx.Call("createMediaElementSource", p.el)
		p.keep = ctx.Call("createGain")
		p.keep.Get("gain").Set("value", 0)
		p.keep.Call("connect", ctx.Get("destination"))
	}
}

// keepOn has the element's sound pulled whether or not it is heard: the picture
// goes by it.
func (p *videoPlayer) keepOn() {
	if p.keep.Truthy() && !p.stream.Truthy() {
		p.node.Call("connect", p.keep)
	}
}

// soundLeave takes the sound off the air.
func (p *videoPlayer) soundLeave() {
	if !aud.video || faceSounds.on {
		return
	}
	aud.tune("")
	p.soundQuiet()
}

func (p *videoPlayer) soundQuiet() {
	if p.node.Truthy() && !p.stream.Truthy() {
		p.el.Set("muted", true)
		p.keepOn()
	}
}

// soundTurned is SOUND turned by hand.
func (b *videoBay) soundTurned() {
	b.soundSync()
	if b.player.still && b.player.readable {
		b.noteSay(map[bool]string{true: "a picture has no sound"}[checkedOn(videoSound)])
	}
}

// soundTaken is the Radio going on air: the video goes on, and its switch says
// that it is not heard.
func (b *videoBay) soundTaken() {
	b.player.soundQuiet()
	dom.Doc.Call("getElementById", videoSound).Set("checked", false)
	b.noteSay("the Radio has the sound")
}

// watch looks after what is on, once a second.
func (b *videoBay) watch() {
	p := &b.player
	if !p.el.Truthy() || p.still || p.coming() || b.playing.clip.about == "" && !(b.playing.clip.address && b.lasting() == 0) {
		return
	}
	now := perfNowMS()
	if at := p.el.Get("currentTime").Float(); at != p.moved {
		p.moved, p.movedAt = at, now
		return
	}
	if dom.Doc.Get("hidden").Bool() {
		p.movedAt = now
		return
	}
	if now-p.movedAt > videoStall {
		b.lapsed("the stream stopped")
	}
}

// wirePosition builds POS, which is where the video is.
func (b *videoBay) wirePosition() {
	registerControl(ControlDesc{ID: "video-pos", Label: "pos", Max: 100, Step: 1, SkipResetAll: true}, "video")
	b.position = dom.Doc.Call("getElementById", "video-pos")
	b.clock = radioRangeKnob(dom.Doc.Call("getElementById", "video-pos-hold"), b.position)
	b.clockShow(0)
	dom.On(b.position, "input", func(js.Value, []js.Value) any {
		b.seekTo(dom.Num(b.position))
		return nil
	})
	dom.On(dom.Doc.Call("getElementById", "rst-video-pos"), "click", func(js.Value, []js.Value) any {
		b.position.Set("value", "0")
		dom.Fire(b.position, "input")
		return nil
	})
}

// lasting is the length of the file on, 0 for a station and for nothing.
func (b *videoBay) lasting() float64 {
	if !b.player.el.Truthy() || b.player.still || b.playing.clip.about != "" || b.playing.band == videodeck.BandScreen {
		return 0
	}
	if length := b.player.el.Get("duration").Float(); length > 0 && length < 1e9 {
		return length
	}
	return 0
}

// seekTo is POS turned to share percent: the video goes there once the knob
// rests.
func (b *videoBay) seekTo(share float64) {
	length := b.lasting()
	if length > 0 {
		b.clockShow(share / 100 * length)
	}
	b.seek.Turn(share, perfNowMS())
	go func() {
		time.Sleep((songdeck.SeekRest + 5) * time.Millisecond)
		share, ok := b.seek.Rested(perfNowMS())
		if !ok {
			return
		}
		if length := b.lasting(); length > 0 {
			b.player.el.Set("currentTime", share/100*length)
			return
		}
		if b.player.still {
			b.positionStart() // there is nowhere else in it
			return
		}
		b.playing.from = share
	}()
}

// timeShow turns POS to where the video is, and says the time.
func (b *videoBay) timeShow() {
	length := b.lasting()
	if length == 0 {
		return
	}
	at := b.player.el.Get("currentTime").Float()
	if !b.seek.On(perfNowMS()) && !knobTurned(func(k *knobTurn) bool { return k.slider.Equal(b.position) }) {
		if share := strconv.FormatFloat(songdeck.Share(at, length), 'f', 1, 64); b.position.Get("value").String() != share {
			b.position.Set("value", share)
			knobRefresh["video-pos"]()
		}
		b.clockShow(at)
	}
	if msg := songdeck.Clock(at) + " of " + songdeck.Clock(length); msg != b.said {
		b.say(msg, "on")
		b.said = msg
	}
}

func (b *videoBay) clockShow(at float64) {
	if text := songdeck.Clock(at); b.clock.Truthy() && b.clocked != text {
		b.clocked = text
		setDotText(b.clock, text)
	}
}

// placeNote remembers where the video on is, for POWER to go on from.
func (p *videoPlayer) placeNote(b *videoBay) {
	if length := b.lasting(); length > 0 {
		b.playing.from = songdeck.Share(p.el.Get("currentTime").Float(), length)
	}
}

// tuneNode puts node on in place of the capture as tune does a stream's sound.
// What plays into it is the Video bay's.
func (au *audioModes) tuneNode(node js.Value) {
	if au.source != nil {
		au.source.Close()
	}
	ctx := acquireAudioCtx("stream")
	mixEnsure(ctx)
	au.source = audiosrc.NewNode(node, audiosrc.MicOptions{Context: ctx, Also: mixOut.spk, Way: effects.stationJoin})
	au.sourceTried, au.tuned, au.video = true, "video", true
	mixOutSync()
}

// barredSay says that the page may not read what is on, if so, and what goes
// without it.
func (b *videoBay) barredSay() {
	p, from := &b.player, "station"
	if b.playing.clip.address {
		from = "site"
	}
	switch {
	case !p.el.Truthy() || p.readable:
	case pictures.up():
		b.noteTell("no effects: no page may read it", "no effects on it: the "+from+" lets no page read it")
	default:
		b.noteTell("shown here only: no page may read it", "shown here only: the "+from+" lets no page read it")
	}
}
