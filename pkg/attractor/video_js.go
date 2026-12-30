//go:build js && wasm && !canvasonly

package attractor

import (
	"html"
	"slices"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// videoBay is the Video module: the Radio's controls with a monitor in place of
// its dial. What is on is the camera's picture to all that reads the camera
// (webcam_js.go), and its sound is on the air as a station's is.
type videoBay struct {
	bandSel, country, kind, list, find, power js.Value
	face, count, lamp                         js.Value
	now, status                               linePair

	band           string
	quiet          bool // the module moves a selector itself
	dark           bool // MONITOR is off
	loaded, served []videoClip
	tv             videoTV

	playing   videoPlaying
	player    videoPlayer
	dialed    int // counts turns of TUNE, to act on the last
	pageAsked int // counts what FIND was given
	way       int // which way along the list the hand went last

	seek     songdeck.SeekHand
	still    struct{ wide, high int } // the size of the picture that is on
	position js.Value
	clock    js.Value
	clocked  string
	said     string // the time on the status line, while that is what is there

	told, note string // what the two lines under the name say
	tip        string // and what a mouse over the first says
	noteTip    string // and over the second
}

// videoClip is something to play: a file picked or dropped, one of the server's,
// an address or a station's stream.
type videoClip struct {
	name string
	file js.Value
	url  string
	// picture is that it is a still one (videostill_js.go).
	picture bool
	// address is that FIND was given url (videoaddress_js.go).
	address bool
	// about is what the list says of a station.
	about string
}

// videoPlaying is what is on: a clip of a band, the screen or the camera.
type videoPlaying struct {
	againAt float64 // when it had stopped and was last asked for again, for a station
	band    string  // "" for nothing
	at      int     // the clip, or the one that was on last
	clip    videoClip
	from    float64 // where in the clip to start, in percent
}

var video videoBay

// wireVideoModule finds the module and wires it. Called once from Run, before
// camBoot.
func (b *videoBay) wireVideoModule() {
	byID := func(id string) js.Value { return dom.Doc.Call("getElementById", id) }
	mod := byID("video-module")
	if !mod.Truthy() {
		return
	}
	b.bandSel, b.country, b.kind, b.list = byID("video-band"), byID("video-country"), byID("video-kind"), byID("video-list")
	b.find, b.power, b.face, b.count = byID("video-find"), byID(videoPower), byID("video-face"), byID("video-count")
	b.lamp = byID("video-tuned")
	b.now = linePairByID("video-now", "video-now-more", ReceiverNameChars)
	b.status = linePairByID("video-status", "video-note", ReceiverStatusChars)
	b.band, b.way = videodeck.BandFile, 1
	chosen := func(sel js.Value) func() string {
		return func() string {
			if o := sel.Get("selectedOptions"); o.Truthy() && o.Length() > 0 {
				return displayText(o.Index(0).Get("textContent").String())
			}
			return ""
		}
	}
	toFile := func() { b.bandChoose(videodeck.BandFile) }
	radioKnob(byID("video-band-hold"), b.bandSel, chosen(b.bandSel),
		radioStepTrio(b.bandSel, "the next source", "FILE, videos and pictures of your own", "the source before", toFile), toFile)
	toUS := func() { radioSelect(b.country, videoCountryFirst) }
	radioKnob(byID("video-country-hold"), b.country, chosen(b.country),
		radioStepTrio(b.country, "the next country", "the United States", "the country before", toUS), toUS)
	toAll := func() { radioSelect(b.kind, "") }
	radioKnob(byID("video-kind-hold"), b.kind, chosen(b.kind),
		radioStepTrio(b.kind, "the next kind", "every kind", "the kind before", toAll), toAll)
	radioKnob(byID("video-tune-hold"), b.list, b.tuneReadout, b.tuneTrio(), func() { b.dial(0) })
	// Listed as the rack's other selectors are, so that a native rack turns it
	// and Reset All puts it back. It has no link key: no link chooses a band.
	adoptDescControl(ControlDesc{ID: "video-band", Label: "source", IsSelect: true, SelectDef: videodeck.BandFile})
	b.wirePosition()
	wireTrios()
	syncTriosIn(mod, ".trio")
	b.now.write("", "")
	b.noteSay("")
	changed := func(sel js.Value, do func()) {
		dom.On(sel, "change", func(js.Value, []js.Value) any {
			if !b.quiet {
				do()
			}
			return nil
		})
	}
	changed(b.bandSel, func() { b.bandChoose(b.bandSel.Get("value").String()) })
	changed(b.country, func() { b.tv.countryKeep(b); b.show() })
	changed(b.kind, b.show)
	changed(b.list, func() {
		if i, err := strconv.Atoi(b.list.Get("value").String()); err == nil {
			b.dial(i)
		}
	})
	press := func(id string, do func()) {
		dom.On(byID(id), "click", func(js.Value, []js.Value) any { do(); return nil })
	}
	press("video-prev", func() { b.step(-1) })
	press("video-next", func() { b.step(1) })
	press("video-share", b.share)
	press("video-search", b.search)
	dom.On(b.find, "keydown", func(_ js.Value, a []js.Value) any {
		if a[0].Get("key").String() == "Enter" {
			b.search()
		}
		return nil
	})
	dom.On(b.power, "change", func(js.Value, []js.Value) any {
		if b.power.Get("checked").Bool() {
			b.resume()
		} else {
			b.stop()
		}
		return nil
	})
	dom.On(byID(videoAll), "change", func(js.Value, []js.Value) any { b.allSet(checkedOn(videoAll)); return nil })
	dom.On(byID(videoSound), "change", func(js.Value, []js.Value) any { b.soundTurned(); return nil })
	dom.On(byID(videoLoop), "change", func(js.Value, []js.Value) any { b.loopSync(); return nil })
	onShown(b.list, "inside", func() {
		if b.band == videodeck.BandModel {
			insides.own.tunedFollow()
		}
	})
	b.wireMonitor()
	b.wireFiles()
	js.Global().Call("setInterval", js.FuncOf(func(js.Value, []js.Value) any { b.watch(); return nil }), 1000)
	b.show()
}

// bandChoose turns SOURCE to band. What is on stays on until something is put on
// from there.
func (b *videoBay) bandChoose(band string) {
	b.band = band
	defer modMxDestsFollow() // LEVEL and RATE have rows on TEST, and X, Y, Z and SIZE on MODEL
	if b.bandSel.Get("value").String() != band {
		b.setQuietly(b.bandSel, band)
	}
	insides.kindsFill(b)
	defer bankPaging.follow()
	if band == videodeck.BandTV {
		b.tv.ask(b)
	}
	b.show()
}

// setQuietly sets sel to value and fires its change for the knob that follows it,
// without the module taking it for a turn.
func (b *videoBay) setQuietly(sel js.Value, value string) {
	b.quiet = true
	sel.Set("value", value)
	dom.Fire(sel, "change")
	b.quiet = false
}

// clips are what the band has to play.
func (b *videoBay) clips() []videoClip {
	switch b.band {
	case videodeck.BandTV:
		return b.tv.shown
	case videodeck.BandFile:
		return b.loaded
	case videodeck.BandHost:
		return b.served
	case videodeck.BandTest:
		return videoTestClips
	case videodeck.BandModel:
		return insides.clips(b.kind.Get("value").String())
	}
	return nil
}

// show puts what the band has on TUNE, and says how it stands.
func (b *videoBay) show() {
	if b.band == videodeck.BandTV {
		b.tv.pick(b)
	}
	clips := b.clips()
	if b.band == videodeck.BandModel && b.playing.band == b.band { // KIND may have made it another list
		b.playing.at = max(slices.IndexFunc(clips, func(c videoClip) bool { return c.url == b.playing.clip.url }), 0)
	}
	var opts strings.Builder
	for i, c := range clips {
		at := strconv.Itoa(i)
		opts.WriteString(`<option value="` + at + `" label="` + html.EscapeString(c.label(i)) + `">` + strconv.Itoa(i+1) + `</option>`)
	}
	b.list.Set("innerHTML", opts.String())
	at := 0
	if b.playing.at < len(clips) && clips[b.playing.at].name == b.playing.clip.name {
		at = b.playing.at
	}
	if len(clips) > 0 {
		b.setQuietly(b.list, strconv.Itoa(at))
	} else {
		b.setQuietly(b.list, "")
	}
	b.count.Set("textContent", radioCount(len(clips)))
	if b.playing.band == "" {
		b.say(b.idle(), "")
	}
}

// label is clip c in TUNE's list.
func (c videoClip) label(i int) string {
	if c.about != "" {
		return c.name + "  " + c.about
	}
	return strconv.Itoa(i+1) + "  " + c.title()
}

// title is what the displays call c.
func (c videoClip) title() string {
	if c.about != "" || c.address {
		return c.name
	}
	return songdeck.Title(c.name)
}

// idle is what the status line says of the band with nothing on.
func (b *videoBay) idle() string {
	switch b.band {
	case videodeck.BandTV:
		return b.tv.idle()
	case videodeck.BandScreen:
		return "press SHARE, then choose what to show"
	case videodeck.BandCamera:
		return "POWER turns the camera on"
	case videodeck.BandTest:
		return "TUNE or POWER puts a pattern on"
	case videodeck.BandModel:
		return "TUNE or POWER puts a model on"
	case videodeck.BandHost:
		if len(b.served) == 0 {
			return "start chaosrack serve with --videos FOLDER"
		}
	case videodeck.BandFile:
		if len(b.loaded) == 0 {
			return "LOAD or drop videos or pictures"
		}
	}
	return "off"
}

// tuneReadout is TUNE's display: the number of what it stands on, or a station's or a
// pattern's name.
func (b *videoBay) tuneReadout() string {
	i, clips := b.list.Get("selectedIndex").Int(), b.clips()
	if i < 0 || i >= len(clips) {
		return ""
	}
	if b.band == videodeck.BandTV || b.band == videodeck.BandTest || b.band == videodeck.BandModel {
		return displayText(clips[i].name)
	}
	return strconv.Itoa(i + 1)
}

// tuneTrio is TUNE's buttons: the next one, the power, and the one before.
func (b *videoBay) tuneTrio() trioProgram {
	return trioProgram{
		help: []string{"the next one", "power: what is on, or off", "the one before"},
		press: func(i int) {
			switch i {
			case 0:
				b.step(1)
			case 1:
				b.power.Set("checked", !b.power.Get("checked").Bool())
				dom.Fire(b.power, "change")
			default:
				b.step(-1)
			}
		},
		lit: func() int {
			if b.playing.band != "" {
				return 1
			}
			return -1
		},
	}
}

// dial stands TUNE on clip i, which goes on once the knob rests there.
func (b *videoBay) dial(i int) {
	clips := b.clips()
	if i < 0 || i >= len(clips) {
		return
	}
	if b.list.Get("value").String() != strconv.Itoa(i) {
		b.setQuietly(b.list, strconv.Itoa(i))
	}
	b.nameShow(clips[i])
	b.say("tuning", "tuning")
	b.way = 1
	b.dialed++
	turn := b.dialed
	go func() {
		time.Sleep(radioSettle)
		if turn == b.dialed {
			b.tv.dead.Fresh()
			b.play(i)
		}
	}()
}

// step puts on the clip by from the one on, round the list.
func (b *videoBay) step(by int) {
	if len(b.clips()) == 0 {
		return
	}
	b.way = by
	b.tv.dead.Fresh()
	b.stepOn(b.placeNow()+by, by)
}

// placeNow is where on the band's list what is on is, or where TUNE stands.
func (b *videoBay) placeNow() int {
	if b.playing.band == b.band {
		return b.playing.at
	}
	return max(b.list.Get("selectedIndex").Int(), 0)
}

// stepOn plays the first clip from at, going by, that is not a dead station.
func (b *videoBay) stepOn(at, by int) bool {
	clips := b.clips()
	next, ok := b.tv.dead.Next(at, by, len(clips), time.Now(), func(i int) string { return clips[i].url })
	if ok {
		b.play(next)
	}
	return ok
}

// play puts clip i of the band on.
func (b *videoBay) play(i int) {
	clips := b.clips()
	if i < 0 || i >= len(clips) {
		return
	}
	from := 0.0
	if b.playing.band == "" && b.playing.at == i && b.playing.clip.name == clips[i].name {
		from = b.playing.from
	}
	if !rackPowered() {
		b.setQuietly(b.list, strconv.Itoa(i))
		b.powerShow(true) // on as the rack's power comes
		return
	}
	b.dialed++
	b.playing = videoPlaying{band: b.band, at: i, clip: clips[i], from: from}
	b.setQuietly(b.list, strconv.Itoa(i))
	b.nameShow(clips[i])
	b.powerShow(true)
	b.say("reading", "tuning")
	b.noteSay("")
	if b.band == videodeck.BandTest {
		videoTests.show(b, testpattern.Pattern(i))
		return
	}
	if b.band == videodeck.BandModel {
		insides.show(b, clips[i].url)
		return
	}
	b.player.open(b, clips[i])
}

// search finds stations by name, or on another band the next clip whose name has
// what FIND says.
func (b *videoBay) search() {
	if b.findAddress() {
		return
	}
	find := strings.ToLower(strings.TrimSpace(b.find.Get("value").String()))
	if b.band == videodeck.BandTV {
		b.show()
		return
	}
	clips := b.clips()
	for i := range clips {
		at := (b.placeNow() + 1 + i) % len(clips)
		if find != "" && strings.Contains(strings.ToLower(clips[at].name), find) {
			b.play(at)
			return
		}
	}
	b.say("nothing by that name here", "fail")
}

// resume is POWER turned on.
func (b *videoBay) resume() {
	if !rackPowered() {
		return
	}
	switch b.band {
	case videodeck.BandScreen:
		b.powerShow(b.playing.band != "")
		b.say(b.idle(), "")
	case videodeck.BandCamera:
		setSwitch(camSwitch, false) // a file given with ?camera= or a clip
		setSwitch(camSwitch, true)
		if cam.on && b.playing.band == "" {
			b.powerShow(true)
			b.say("asking for the camera", "tuning")
		}
	default:
		i := b.list.Get("selectedIndex").Int()
		if i < 0 || i >= len(b.clips()) {
			b.powerShow(false)
			b.say(b.idle(), "")
			return
		}
		b.tv.dead.Fresh()
		b.stepOn(i, 1)
	}
}

// stop takes what is on off, the camera too.
func (b *videoBay) stop() {
	b.dialed++
	b.player.placeNote(b)
	b.player.shut(b)
	setSwitch(camSwitch, false)
	b.offShow()
}

// clear lets go of what the bay plays, for the camera or a picture by its address.
func (b *videoBay) clear() {
	b.player.shut(b)
	if b.playing.band != "" && b.face.Truthy() {
		b.offShow()
	}
}

// cameraFailed says why the camera asked for here is not on.
func (b *videoBay) cameraFailed(why string) {
	if b.face.Truthy() && b.band == videodeck.BandCamera {
		b.offShow()
		b.say(why, "fail")
	}
}

// offShow is nothing being on.
func (b *videoBay) offShow() {
	b.playing.band = ""
	b.powerShow(false)
	b.faceShow(js.Undefined())
	b.noteSay("")
	b.say(b.idle(), "")
}

// cameraShown is the camera, or a picture given to the page as one, on the
// monitor: CAM, ?camera= and a picture dropped on the page go by webcam_js.go.
func (b *videoBay) cameraShown(media js.Value, name string) {
	if !b.face.Truthy() {
		return
	}
	b.playing = videoPlaying{band: videodeck.BandCamera, at: b.playing.at, clip: videoClip{name: name}}
	if b.band != videodeck.BandCamera {
		b.bandChoose(videodeck.BandCamera)
	}
	b.faceShow(media)
	b.nameShow(b.playing.clip)
	b.powerShow(true)
	b.noteSay("")
	b.say("on", "on")
}

// cameraGone is that picture going away.
func (b *videoBay) cameraGone() {
	if b.playing.band == videodeck.BandCamera && b.face.Truthy() {
		b.offShow()
	}
}

// faceShow lays media over the monitor's dark glass, in place of what was there.
func (b *videoBay) faceShow(media js.Value) {
	if !b.face.Truthy() {
		return
	}
	if was := b.face.Call("querySelector", "video,img,.video-pattern"); was.Truthy() && !was.Equal(media) {
		was.Call("remove")
	}
	if media.Truthy() && !b.face.Equal(media.Get("parentNode")) {
		b.face.Call("appendChild", media)
	}
}

// powerShow has POWER say whether something is on.
func (b *videoBay) powerShow(on bool) {
	b.power.Set("checked", on)
	lightTrios("video-list")
}

func (b *videoBay) nameShow(c videoClip) {
	name := c.title()
	b.now.write(name, strings.TrimSpace(name+"\n"+c.about))
}

// say writes msg on the status line, and lights the lamp by how, as the Radio's
// say does.
func (b *videoBay) say(msg, how string) {
	b.tellSay(msg, msg, how)
}

// tellSay is say with tip as the line's tooltip.
func (b *videoBay) tellSay(msg, tip, how string) {
	b.said, b.told, b.tip = "", msg, tip
	b.linesShow()
	cl := b.lamp.Get("classList")
	cl.Call("toggle", "lit", how == "on")
	cl.Call("toggle", "blink", how == "tuning")
	b.status.first.Get("classList").Call("toggle", "fail", how == "fail")
}

// noteSay writes msg on the line under it, which stays until the next picture.
func (b *videoBay) noteSay(msg string) { b.noteTell(msg, msg) }

// noteTell is noteSay with tip as the line's tooltip.
func (b *videoBay) noteTell(msg, tip string) {
	b.note, b.noteTip = msg, tip
	b.linesShow()
}

// linesShow writes the status over the note, or over the rest of itself where
// there is no note.
func (b *videoBay) linesShow() {
	b.status.write(b.told, b.tip)
	if b.note != "" {
		setDotText(b.status.second, displayText(b.note))
		b.status.second.Set("title", b.noteTip)
	}
}
