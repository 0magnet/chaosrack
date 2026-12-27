//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"html"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// The Radio's FILE band: songs in place of stations, from LOAD, dropped on the
// page, or in the folder of chaosrack serve --music. A song goes on air as a
// station does, so the Mixer and the Effects have it alike.

// radioSong is a song on the FILE band.
type radioSong struct {
	name string   // its path, which it is sorted and named by
	file js.Value // what was picked or dropped, undefined for one of the server's
}

// radioSongs are the songs and the one on air.
type radioSongs struct {
	loaded, served []radioSong
	onAir          bool // what the Radio has on air is a song
	at             int  // the one on air, or taken off it last, -1 for none
	way            int  // which way along the dial the hand went last
	// object is the address the browser reads the picked song on air from,
	// given back once the next one is on.
	object string
	// from is where in the song it is to start, in percent, until it has.
	from    float64
	started int // counts the songs put on, to tell a later one is on
	// addressed is that POS and LOOP are those of an address on air, or last on
	// it, addressFrom where that is to start (radioaddress_js.go).
	addressed   bool
	addressFrom float64

	shuffled bool // SHUFFLE is on
	order    songdeck.Shuffle

	seek     songdeck.SeekHand
	length   float64  // of the song on air, or taken off it last, in seconds
	position js.Value // POS
	clock    js.Value // its display
	clocked  string   // what that says
	said     string   // the time on the status line, while that is what is there
	heard    js.Func  // the song's events
}

// radioSongSkipAfter is how long the dial says a song will not play before the
// next one is tried.
const radioSongSkipAfter = 2 * time.Second

// songsNow are the songs on the dial: those loaded, then the server's.
func (s *radioSongs) songsNow() []radioSong { return slices.Concat(s.loaded, s.served) }

func (s *radioSongs) count() int { return len(s.loaded) + len(s.served) }

func (s *radioSongs) song(i int) radioSong {
	if i < len(s.loaded) {
		return s.loaded[i]
	}
	return s.served[i-len(s.loaded)]
}

// filing reports whether the dial shows songs.
func (r *radioTuner) filing() bool { return r.band == radiobrowser.BandFile }

// airing reports whether a station or a song is on air. The Video bay plays by the
// same way.
func (r *radioTuner) airing() bool { return aud.tuned != "" && !aud.video }

// stationURL is the station on air, "" for none and for a song.
func (r *radioTuner) stationURL() string {
	if !r.airing() || r.songs.onAir {
		return ""
	}
	return r.onAir.URL
}

// wireSongs wires LOAD, POS and the drop of songs on the page, and asks for the
// server's folder.
func (r *radioTuner) wireSongs() {
	s := &r.songs
	s.at, s.way = -1, 1
	s.heard = js.FuncOf(func(_ js.Value, a []js.Value) any {
		r.songHeard(a[0].Get("type").String(), a[0].Get("target"))
		return nil
	})
	for button, picker := range map[string]string{"radio-load-songs": "radio-songs-pick", "radio-load-folder": "radio-folder-pick"} {
		pick := dom.Doc.Call("getElementById", picker)
		dom.On(dom.Doc.Call("getElementById", button), "click", func(js.Value, []js.Value) any {
			pick.Call("click")
			return nil
		})
		dom.On(pick, "change", func(js.Value, []js.Value) any {
			picked := js.Global().Get("Array").Call("from", pick.Get("files"))
			pick.Set("value", "") // so that picking the same again is a change
			go r.songsPicked(picked)
			return nil
		})
	}
	// For the native rack and chaosrack ctl. It is where the song is and not a
	// setting, so no link carries it and Reset All leaves it.
	registerControl(ControlDesc{ID: "radio-pos", Label: "pos", Max: 100, Step: 1, SkipResetAll: true}, "radio")
	s.position = dom.Doc.Call("getElementById", "radio-pos")
	s.clock = radioRangeKnob(dom.Doc.Call("getElementById", "radio-pos-hold"), s.position)
	s.clockShow(0)
	dom.On(s.position, "input", func(js.Value, []js.Value) any {
		r.songSeek(dom.Num(s.position))
		return nil
	})
	dom.On(dom.Doc.Call("getElementById", "rst-radio-pos"), "click", func(js.Value, []js.Value) any {
		s.position.Set("value", "0")
		dom.Fire(s.position, "input")
		return nil
	})
	dom.On(dom.Doc.Call("getElementById", radioLoop), "change", func(js.Value, []js.Value) any {
		if m := s.media(); m.Truthy() {
			m.Set("loop", checkedOn(radioLoop))
		}
		return nil
	})
	dom.On(dom.Doc.Call("getElementById", radioShuffle), "change", func(js.Value, []js.Value) any {
		s.shuffle(checkedOn(radioShuffle))
		return nil
	})
	dom.Doc.Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, a []js.Value) any {
		dt := a[0].Get("dataTransfer")
		if !dt.Truthy() || len(droppedFolders(dt)) > 0 { // folders come by foldersDropped
			return nil
		}
		songs := songsAmong(dt.Get("files"), false)
		if len(songs) == 0 {
			return nil
		}
		a[0].Call("preventDefault")
		r.songsLoad(songs)
		return nil
	}))
	if js.Global().Get("__crMusic").Truthy() {
		go r.songsServed()
	}
}

// radioFilesRead answers the paths and types of the files from a up to b, in
// turn: one call for hundreds of files, as each one costs more than the reading.
var radioFilesRead = sync.OnceValue(func() js.Value {
	return js.Global().Get("Function").New("files", "a", "b", `
var out = [];
for (; a < b && a < files.length; a++) out.push(files[a].webkitRelativePath || files[a].name, files[a].type);
return out.join("\0");`)
})

// radioFilesAtOnce is how many files are read before the page may draw.
const radioFilesAtOnce = 500

// songsAmong are the songs among files, a list of them, letting the page draw as
// it goes through thousands if it may pause.
func songsAmong(files js.Value, pause bool) (songs []radioSong) {
	for from, n := 0, files.Length(); from < n; from += radioFilesAtOnce {
		if pause && from > 0 {
			time.Sleep(time.Millisecond)
		}
		read := strings.Split(radioFilesRead().Invoke(files, from, from+radioFilesAtOnce).String(), "\x00")
		for i := 0; i+1 < len(read) && len(songs) < songdeck.SongsMost; i += 2 {
			if songdeck.Song(read[i], read[i+1]) {
				songs = append(songs, radioSong{name: read[i], file: files.Index(from + i/2)})
			}
		}
	}
	return songs
}

// songsPicked loads the songs among files, an array.
func (r *radioTuner) songsPicked(files js.Value) {
	if files.Length() == 0 {
		return
	}
	songs := songsAmong(files, true)
	if len(songs) == 0 {
		r.say("no songs in what was picked", "", "fail")
		return
	}
	r.songsLoad(songs)
}

// foldersFiles are the files in folders dropped on the page, by their paths, the
// first of them read already as first, and loose, dropped with them.
func foldersFiles(folders []js.Value, first, loose map[string]js.Value) map[string]js.Value {
	all := map[string]js.Value{}
	add := func(files map[string]js.Value, in string) {
		for name, f := range files {
			all[in+name] = f
		}
	}
	add(loose, "")
	add(first, folders[0].Get("name").String()+"/")
	for _, folder := range folders[1:] {
		files := map[string]js.Value{}
		if err := folderFiles(folder, "", files); err != nil {
			continue // one that cannot be read leaves the others
		}
		add(files, folder.Get("name").String()+"/")
	}
	return all
}

// foldersDropped loads the songs among files, by path, of folders dropped on the
// page. It answers whether there were any.
func (r *radioTuner) foldersDropped(files map[string]js.Value) bool {
	var songs []radioSong
	for name, f := range files {
		if len(songs) < songdeck.SongsMost && songdeck.Song(name, f.Get("type").String()) {
			songs = append(songs, radioSong{name: name, file: f})
		}
	}
	if len(songs) == 0 {
		return false
	}
	r.songsLoad(songs)
	return true
}

// songsLoad puts songs on the FILE band in place of those loaded before, and one
// of them on air.
func (r *radioTuner) songsLoad(songs []radioSong) {
	songdeck.Sort(songs, func(s radioSong) string { return s.name })
	r.songs.loaded, r.songs.at, r.songs.from = songs, -1, 0
	r.songs.order.Fresh(r.songs.count(), -1)
	r.chooseBand(radiobrowser.BandFile)
	r.playFirst()
}

// playFirst puts on air the first song of the dial, or of Shuffle's order.
func (r *radioTuner) playFirst() {
	i := 0
	if r.songs.shuffled {
		i, _ = r.songs.order.Next()
	}
	r.play(i)
}

// shuffle is SHUFFLE turned. The song on air plays on.
func (s *radioSongs) shuffle(on bool) {
	if on && !s.shuffled {
		s.order.Round()
	}
	s.shuffled, s.way = on, 1
}

// shuffledTo is the song before or after the one on air, by Shuffle.
func (s *radioSongs) shuffledTo(by int) (i int, ok bool) {
	if by < 0 {
		return s.order.Prev()
	}
	return s.order.Next()
}

// songsServed asks the page's server for the songs of its folder.
func (r *radioTuner) songsServed() {
	resp, err := scene.Await(js.Global().Call("fetch", songdeck.ServedPath))
	if err != nil || !resp.Get("ok").Bool() {
		return
	}
	text, err := scene.Await(resp.Call("text"))
	if err != nil {
		return
	}
	var list songdeck.Listing
	if json.Unmarshal([]byte(text.String()), &list) != nil {
		return
	}
	for _, name := range list.Songs {
		r.songs.served = append(r.songs.served, radioSong{name: name})
	}
	r.songs.order.Fresh(r.songs.count(), r.songs.at)
	if r.filing() {
		r.showBand()
		return
	}
	r.lightBands()
}

// showSongs puts the songs on the dial and on the tuning knob, the needle on the
// one on air.
func (r *radioTuner) showSongs() {
	s := &r.songs
	r.playing = -1
	if s.onAir {
		r.playing = s.at
	}
	var opts strings.Builder
	for i, song := range s.songsNow() {
		n := strconv.Itoa(i + 1)
		opts.WriteString(`<option value="` + strconv.Itoa(i) + `" label="` + html.EscapeString(n+"  "+songdeck.Title(song.name)) + `">` + n + `</option>`)
	}
	r.list.Set("innerHTML", opts.String())
	if s.count() > 0 {
		r.setQuietly(r.list, strconv.Itoa(max(s.at, 0)))
	}
	r.count.Set("textContent", radioCount(s.count()))
	r.drawScale()
	r.lightBands()
	switch {
	case r.airing():
	case s.count() == 0:
		r.say("press LOAD, or drop songs here", "songs or a folder of them from this device; nothing is sent anywhere", "")
	default:
		r.say("off", "", "")
	}
}

// address is where the browser reads song i from. The one before is given back
// once the browser has let go of it.
func (s *radioSongs) address(i int) (addr string, release func()) {
	urls, was := js.Global().Get("URL"), s.object
	release = func() {
		if was != "" {
			urls.Call("revokeObjectURL", was)
		}
	}
	song := s.song(i)
	if song.file.Truthy() {
		s.object = urls.Call("createObjectURL", song.file).String()
		return s.object, release
	}
	s.object = ""
	parts := strings.Split(song.name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return songdeck.ServedPath + strings.Join(parts, "/"), release
}

// startsOver reports whether song i starts at its beginning, and not where POS
// or the last Power off left the one the needle is on: the first, before any.
func (s *radioSongs) startsOver(i int) bool { return s.onAir || i != max(s.at, 0) }

// playSong puts song i on air, from its start or from where the power went off.
func (r *radioTuner) playSong(i int) {
	s := &r.songs
	s.order.On(i)
	if s.startsOver(i) {
		s.from = 0
	}
	if !rackPowered() {
		s.at = i
		r.power.Set("checked", true) // on the air as the rack's power comes
		return
	}
	addr, release := s.address(i)
	if s.onAir && audiosrc.StreamTurn(aud.source, addr) {
		aud.tuned = addr
	} else {
		aud.tune(addr)
		m := audiosrc.StreamMedia(aud.source)
		for _, event := range []string{"timeupdate", "durationchange", "ended", "error"} {
			if m.Truthy() {
				m.Call("addEventListener", event, s.heard)
			}
		}
	}
	release()
	s.onAir, s.at, s.started, s.addressed = true, i, s.started+1, false
	if m := s.media(); m.Truthy() {
		m.Set("loop", checkedOn(radioLoop))
	}
	mixSpreadHearsRadio()
	if s.from == 0 {
		s.follow(0, 0)
	}
	name := songdeck.Title(s.song(i).name)
	setDotText(r.now, displayText(name))
	r.now.Set("title", name)
	r.say("reading", "", "tuning")
	r.power.Set("checked", true)
	r.lightPresets()
}

// songsLeave is a song going off air, for a station or for nothing.
func (s *radioSongs) songsLeave() {
	if !s.onAir {
		return
	}
	s.onAir = false
	if s.object != "" {
		js.Global().Get("URL").Call("revokeObjectURL", s.object)
		s.object = ""
	}
}

// media is the element the song on air plays in, undefined with none.
func (s *radioSongs) media() js.Value {
	if !s.onAir && !(s.addressed && aud.tuned != "" && !aud.video) {
		return js.Undefined()
	}
	return audiosrc.StreamMedia(aud.source)
}

// songHeard is an event of the element media.
func (r *radioTuner) songHeard(event string, media js.Value) {
	s := &r.songs
	if m := s.media(); !m.Truthy() || !m.Equal(media) {
		return // it went off air
	}
	switch event {
	case "error":
		if media.Get("error").Truthy() {
			r.songFailed()
		}
	case "ended":
		if r.songGoesOn(s.songAfter(1, !(media.Get("currentTime").Float() > 0))) { // one with no sound in it is dead
			return
		}
		r.stop()
		s.from = 0
		s.follow(0, 0)
	default:
		r.songPlaced(event, media)
	}
}

// songPlaced has POS and the status line say where in media it is, and starts it
// where it was to start.
func (r *radioTuner) songPlaced(event string, media js.Value) {
	s := &r.songs
	at, length := media.Get("currentTime").Float(), media.Get("duration").Float()
	s.length = 0
	if songdeck.Known(length) {
		s.length = length
		if from := s.fromNow(); *from > 0 {
			at, *from = *from/100*length, 0
			media.Set("currentTime", at)
		}
	}
	if !s.seek.On(perfNowMS()) && !knobTurned(func(k *knobTurn) bool { return k.slider.Equal(s.position) }) {
		s.follow(at, length)
	}
	if event == "timeupdate" {
		if at > 0 && !s.addressed {
			s.order.Heard()
		}
		if msg := songdeck.Times(at, length); msg != s.said {
			r.say(msg, "", "on")
			s.said = msg
		}
	}
}

// fromNow is where what POS is of is to start.
func (s *radioSongs) fromNow() *float64 {
	if s.addressed {
		return &s.addressFrom
	}
	return &s.from
}

// stopNote remembers where the song on air is, for the power to go on from.
func (s *radioSongs) stopNote() {
	if m := s.media(); m.Truthy() {
		*s.fromNow() = songdeck.Share(m.Get("currentTime").Float(), m.Get("duration").Float())
	}
}

// songFailed says that this browser cannot play the song on air, and goes on to
// the next one the way the hand was going.
func (r *radioTuner) songFailed() {
	s := &r.songs
	const msg = "this browser cannot play this file"
	why := songdeck.Title(s.song(s.at).name) + ": not a kind of sound this browser decodes, or damaged, or gone"
	r.say(msg, why, "fail")
	tried := s.started
	go func() {
		time.Sleep(radioSongSkipAfter)
		if tried != s.started || !s.onAir {
			return
		}
		if r.songGoesOn(s.songAfter(s.way, true)) {
			return
		}
		r.stop()
		r.say(msg, why, "fail")
	}()
}

// songAfter is the song to go on to from the one on air: along the dial by, or
// with Shuffle the one after it in that order, or in place of one that is dead.
func (s *radioSongs) songAfter(by int, dead bool) (next int, ok bool) {
	switch {
	case !s.shuffled:
		return songdeck.After(s.at, s.count(), by)
	case dead:
		return s.order.Dead()
	}
	return s.order.Next()
}

// songGoesOn puts song next on, if there is one, whatever band the dial has been
// turned to meanwhile.
func (r *radioTuner) songGoesOn(next int, ok bool) bool {
	switch {
	case !ok:
	case r.filing():
		r.play(next)
	default:
		r.playSong(next)
	}
	return ok
}

// follow turns POS to where the song is.
func (s *radioSongs) follow(at, length float64) {
	share := strconv.FormatFloat(songdeck.Share(at, length), 'f', 1, 64)
	if s.position.Get("value").String() != share {
		s.position.Set("value", share)
		knobRefresh["radio-pos"]()
	}
	s.clockShow(at)
}

// clockShow writes the time on POS's display.
func (s *radioSongs) clockShow(at float64) {
	if text := songdeck.Clock(at); s.clock.Truthy() && s.clocked != text {
		s.clocked = text
		setDotText(s.clock, text)
	}
}

// songSeek is POS turned to share percent: the song goes there once the knob
// rests, or starts there if it is off.
func (r *radioTuner) songSeek(share float64) {
	s := &r.songs
	if s.length > 0 {
		s.clockShow(share / 100 * s.length)
	}
	s.seek.Turn(share, perfNowMS())
	go func() {
		time.Sleep((songdeck.SeekRest + 5) * time.Millisecond)
		share, ok := s.seek.Rested(perfNowMS())
		if !ok {
			return
		}
		length := math.NaN()
		if m := s.media(); m.Truthy() {
			if length = m.Get("duration").Float(); songdeck.Known(length) {
				m.Set("currentTime", share/100*length)
				return
			}
		}
		if !math.IsInf(length, 1) { // else there is nowhere to go, and the knob follows the song again
			*s.fromNow() = share
		}
	}()
}

// radioLoop is LOOP, and radioShuffle SHUFFLE.
const (
	radioLoop    = "radio-loop"
	radioShuffle = "radio-shuffle"
)

// radioCount is n as the count's three figures show it.
func radioCount(n int) string {
	if n > 999 {
		return "999"
	}
	return strings.Repeat(" ", 3-len(strconv.Itoa(n))) + strconv.Itoa(n)
}

// radioRangeKnob builds the cell of slider as radioKnob builds a selector's, and
// answers its display.
func radioRangeKnob(holder, slider js.Value) (display js.Value) {
	cell := holder.Call("closest", ".punit")
	holder.Call("appendChild", makeKnob(slider, js.Undefined(), true, false, true))
	trioPrograms[slider.Get("id").String()] = trioNone
	cell.Call("setAttribute", "data-stops", "") // the song's start and its end
	standardCell(cell, radioLabelChars)
	return cell.Call("querySelector", ".dmdval")
}
