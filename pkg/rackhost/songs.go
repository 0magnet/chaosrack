package rackhost

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// The Radio's FILE band on this rack: the songs in a folder, from chaosrack
// tui --music. While one is on air it is what the Mixer's CAP is, as a station
// is on the page, and the machine's own sound is not, so nothing is in it twice.

// The Radio's controls, and its keys, as the page has them.
const (
	radioBand       = "radio-band"
	radioTune       = "radio-list"
	radioPower      = "radio-power"
	radioLoop       = "radio-loop"
	radioShuffle    = "radio-shuffle"
	radioPos        = "radio-pos"
	radioPrev       = "radio-prev"
	radioNext       = "radio-next"
	radioLoadSongs  = "radio-load-songs"
	radioLoadFolder = "radio-load-folder"
	radioSearch     = "radio-search"
)

// SongPlaying is a song being read (pkg/songplay's Song).
type SongPlaying interface {
	// Take fills l and r with the next samples and answers how many there were.
	Take(l, r []float32) int
	// Length is how long it is and where in it the reading began, in seconds.
	Length() (length, start float64)
	// Ended is whether all of it has been taken, and what cut it short.
	Ended() (ended bool, err error)
	Close()
}

// songBank is the songs and the one on air. The sound's lock guards it.
type songBank struct {
	names []string
	open  func(name string, percent float64) SongPlaying
	on    bool
	at    int     // the one on air, or the next to be
	from  float64 // where in it the power goes on, in percent
	loop  bool
	song  SongPlaying
	taken int // samples of it played
	// failed is why the song on air does not play, and failing for how many
	// samples it has said so.
	failed  error
	failing int
	way     int // which way along the dial the hand went last
	starts  int // counts the starts, for the Video bay's picture to follow
	mute    bool
	round   bool // after the last the first is played, as the Video bay does
	// shuffled is SHUFFLE on, which the Video bay has not, and order its order.
	shuffled bool
	order    songdeck.Shuffle
	// tuning is TUNE turned to at, which goes on air once the knob rests.
	tuning  bool
	tuned   songdeck.SeekHand
	seek    songdeck.SeekHand
	effects *attractor.EffectsSound
	// live is a bank of one station, without an end: came is that it has played,
	// over that it is not asked for again yet, finished that it came to its end, and
	// againAt when it was last asked for again.
	live, came, over, finished bool
	againAt                    float64
	// l and r are the samples made last, and heard whether there are any.
	l, r  []float32
	heard bool
}

// songSkipAfter is how long the dial says why a song does not play, in samples,
// before the next one is tried.
const songSkipAfter = 2 * sampleRate

// SongsSet puts songs on the Radio's FILE band, by their paths in the order of
// the dial. open starts reading one, percent of the way through it.
func (r *Rack) SongsSet(names []string, open func(name string, percent float64) SongPlaying) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.songsPut(names, open)
}

func (r *Rack) songsPut(names []string, open func(name string, percent float64) SongPlaying) {
	s := r.sound
	s.mu.Lock()
	s.songs.names, s.songs.open = names, open
	s.songs.order.Fresh(len(names), -1)
	s.mu.Unlock()
	r.radio.band, r.radio.filing = radiobrowser.BandFile, true
	if r.tuner.player != nil {
		r.radio.showing = true
		_ = r.set(radioBand, r.radio.band.String()) //nolint:errcheck // a position it has
		r.radio.showing = false
		r.tunerDial()
	} else {
		r.radioKnobs(len(names))
	}
	r.receiverKnobText("Radio", "band", r.radio.band.String())
	r.receiverCount("Radio", len(names))
	r.showSongs()
}

// radioKnobs puts BAND, and TUNE with n songs, in the hand. The page reads them
// off its own lists, so the catalog has no control for either.
func (r *Rack) radioKnobs(n int) {
	bands, songs := []string{}, make([]string, n)
	for _, b := range radioBands {
		bands = append(bands, b.String())
	}
	for i := range songs {
		songs[i] = strconv.Itoa(i + 1)
	}
	r.receiverKnob("Radio", radioBand, "band", "Band", bands, nil, radiobrowser.BandFile.String(), bands[0])
	if n > 0 {
		r.receiverKnob("Radio", radioTune, "tune", "Tune", songs, nil, songs[0], songs[0])
	}
}

// songsClose takes the song off air and the songs off the rack.
func (r *Rack) songsClose() {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range []*songBank{&s.songs, &s.video, &s.stations, &s.tv} {
		b.stop()
		b.names, b.open = nil, nil
		b.order.Fresh(0, -1)
	}
}

// start puts song i on air, percent of the way through it.
func (b *songBank) start(i int, percent float64) {
	b.stop()
	if b.picture(i) {
		percent, b.song = 0, stillPlaying{}
	} else {
		b.song = b.open(b.names[i], percent)
	}
	b.on, b.at, b.from, b.taken = true, i, percent, 0
	b.starts++
	b.failed, b.failing, b.tuning, b.over = nil, 0, false, false
	b.order.On(i)
}

// tune turns the needle to song i at now, in milliseconds.
func (b *songBank) tune(i int, now float64) {
	b.stop()
	b.at, b.from, b.way, b.failed, b.tuning = i, 0, 1, nil, true
	b.tuned.Turn(0, now)
}

// powerOn puts the song on air that was, or with Shuffle and none yet the first
// of its order.
func (b *songBank) powerOn() {
	if b.shuffled && !b.order.Begun() {
		b.step(1)
		return
	}
	b.start(b.at, b.from)
}

// playing reports whether a song is on air or about to be.
func (b *songBank) playing() bool { return b.on || b.tuning }

// stop takes the song off air, to go on from there.
func (b *songBank) stop() {
	b.tuning = false
	if b.song == nil {
		return
	}
	if at, length := b.place(); length > 0 { // else it is still where it started
		b.from = songdeck.Share(at, length)
	}
	b.song.Close()
	b.on, b.song = false, nil
}

// place is where the song on air is, and how long it is, in seconds.
func (b *songBank) place() (at, length float64) {
	if b.song == nil {
		return 0, 0
	}
	length, start := b.song.Length()
	return start + float64(b.taken)/sampleRate, length
}

// step puts the song by along on air, round the end of the dial, or with Shuffle
// the one before or after in that order.
func (b *songBank) step(by int) {
	if b.shuffled {
		turn := b.order.Next
		if by < 0 {
			turn = b.order.Prev
		}
		if i, ok := turn(); ok {
			b.start(i, 0)
		}
		return
	}
	n := len(b.names)
	b.way = by
	if !b.on {
		by = 0 // the one the needle is on
	}
	b.start(((b.at+by)%n+n)%n, 0)
}

// take reads the next n samples of the song at now, in milliseconds, and reports
// whether there are any: with none on air, only until the effects e ring out.
func (b *songBank) take(e *attractor.Effects, now float64, n int) bool {
	b.rest(now)
	on := e.On(attractor.EffectsRadio)
	b.heard = b.playing() || !b.effects.Resting(on) && b.effects.Ringing(e)
	if !b.heard {
		if b.effects.Resting(on) {
			b.effects.Run(e, on, nil, nil)
		}
		return false
	}
	b.l, b.r = grown(b.l, n), grown(b.r, n)
	got := 0
	if b.on {
		// A file read from that has not said how long it is has nowhere to go to.
		_, length := b.place()
		if share, rested := b.seek.Rested(now); rested && !b.live && (length > 0 || b.taken == 0) {
			b.start(b.at, share)
		}
		got = b.song.Take(b.l, b.r)
		b.taken += got
		if got > 0 {
			b.order.Heard()
		}
		if b.live {
			b.stationNext(now)
		} else {
			b.next(n)
		}
	}
	if b.mute {
		got = 0
	}
	clear(b.l[got:])
	clear(b.r[got:])
	return true
}

// beside is l and r with sample j of the song on them.
func (b *songBank) beside(j int, l, r float64) (left, right float64) {
	if !b.heard {
		return l, r
	}
	return l + float64(b.l[j]), r + float64(b.r[j])
}

// next has the song after the one on air follow it, once that has ended or has
// said for long enough why it does not play. n samples have passed.
func (b *songBank) next(n int) {
	ended, err := b.song.Ended()
	way := 1
	switch {
	case !ended:
		return
	case err != nil:
		b.failed, b.failing = err, b.failing+n
		if b.failing < songSkipAfter {
			return
		}
		way = b.way
	case b.loop:
		b.start(b.at, 0)
		return
	}
	if b.round {
		// Past the end only from a video that played, or a list of broken ones has no end.
		switch i, ok := b.videoAfter(way); {
		case err == nil && !ok:
			b.start(b.at, 0)
			return
		case err == nil, ok && (i-b.at)*way > 0:
			b.start(i, 0)
			return
		}
	}
	i, ok := b.after(way, err != nil || b.taken == 0 && b.from == 0)
	if ok {
		b.start(i, 0)
		return
	}
	b.stop()
	b.from = 0
}

// after is the song to go on to from the one on air: along the dial by way, or
// with Shuffle the one after it in that order, or in place of one that is dead.
func (b *songBank) after(way int, dead bool) (i int, ok bool) {
	switch {
	case !b.shuffled:
		return songdeck.After(b.at, len(b.names), way)
	case dead:
		return b.order.Dead()
	}
	return b.order.Next()
}

// songsSet puts control id of the Radio into the songs. Called with r.mu and the
// sound's lock held.
func (r *Rack) songsSet(id string) (more [][2]string) {
	b := &r.sound.songs
	if r.radio.showing {
		return nil
	}
	if r.tuner.player != nil {
		if more, done := r.tunerSet(id); done {
			return more
		}
	}
	switch {
	case id == radioBand:
		if r.value(id) != radiobrowser.BandFile.String() {
			r.radioTell(radioFileOnly)
			return [][2]string{{id, radiobrowser.BandFile.String()}}
		}
	case id == radioTune:
		if i, err := strconv.Atoi(r.value(id)); err == nil && i <= len(b.names) {
			r.videoQuiet()
			r.sound.stations.stop()
			if r.sound.unpowered {
				b.at, b.from = i-1, 0 // on the air as the power comes
				b.order.On(b.at)
				return nil
			}
			b.tune(i-1, r.sound.nowMS())
		}
	case id == radioLoop:
		b.loop = r.value(id) == "1"
		r.sound.stations.loop = b.loop
	case id == radioShuffle:
		on := r.value(id) == "1"
		if on && !b.shuffled {
			b.order.Round() // the song on air plays on
		}
		b.shuffled, b.way = on, 1
	case id == radioPower && len(b.names) == 0:
		if r.value(id) == "1" {
			r.radioTell(radioNoSongs)
			return [][2]string{{id, "0"}}
		}
	case id == radioPower:
		if r.value(id) != "1" {
			b.stop()
		} else if !b.on && !r.sound.unpowered {
			r.videoQuiet()
			r.sound.stations.stop()
			b.powerOn()
		}
	case id == radioPos && len(b.names) > 0:
		share := r.number(id)
		if b.on {
			b.seek.Turn(share, r.sound.nowMS())
		} else {
			b.from = share
		}
	}
	return nil
}

// radioTold is how long the dial says what a hand on the Radio cannot do.
const radioTold = 3 * time.Second

// radioTell says that on the status line, before what it says of the song again.
func (r *Rack) radioTell(said string) {
	r.radio.told, r.radio.toldUntil = said, r.sound.now().Add(radioTold)
	r.radioSay(said)
}

func (s *sound) nowMS() float64 { return float64(s.now().UnixNano()) / float64(time.Millisecond) }

// radioNoSongs is what the dial says with no songs, wherever they would start.
const radioNoSongs = "start the rack with --music FOLDER"

// radioFileOnly is what it says of the other bands with nothing to play stations with.
const radioFileOnly = stationsNone

// radioPress is key id of the Radio pressed, and whether it is one. Called with
// r.mu held.
func (r *Rack) radioPress(id string) bool {
	if r.tuner.player != nil && r.tunerPress(id) {
		return true
	}
	by := map[string]int{radioPrev: -1, radioNext: 1}[id]
	switch id {
	case radioLoadSongs, radioLoadFolder:
		r.loadAsk(false, id == radioLoadFolder)
		return true
	case radioSearch: // FIND's names and addresses are the page's
		r.radioTell(radioFileOnly)
		return true
	case radioPrev, radioNext:
	default:
		return false
	}
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.songs.names) > 0 {
		r.videoQuiet()
		s.stations.stop()
		s.songs.step(by)
	}
	return true
}

// showSongs writes where the song on air is on the Radio, and turns POS and
// Power there. Called with r.mu held, each time the panel looks.
func (r *Rack) showSongs() {
	s := r.sound
	s.mu.Lock()
	stations := r.tuner.player != nil && (!r.radio.filing || s.stations.playing())
	song := s.songs.playing()
	s.mu.Unlock()
	if stations {
		r.showStations()
	}
	if !r.radio.filing && !(song && stations) || stations && !song {
		return
	}
	s.mu.Lock()
	b := &s.songs
	on, tuning, i, n, failed := b.playing(), b.tuning, b.at, len(b.names), b.failed
	at, length := b.place()
	hand := b.seek.On(s.nowMS())
	share := b.from
	if on {
		share = songdeck.Share(at, length)
	}
	title := ""
	if on || failed != nil {
		title = songdeck.Title(b.names[i])
	}
	s.mu.Unlock()

	r.radio.showing = true
	if power := map[bool]string{true: "1", false: "0"}[on]; r.value(radioPower) != power {
		_ = r.set(radioPower, power) //nolint:errcheck // the switch is the rack's own
	}
	if _, ok := r.byID[radioPos]; ok && !hand {
		_ = r.set(radioPos, strconv.Itoa(int(math.Round(share)))) //nolint:errcheck // the knob is the rack's own
	}
	if _, ok := r.byID[radioTune]; ok && n > 0 && r.radio.filing {
		_ = r.set(radioTune, strconv.Itoa(i+1)) //nolint:errcheck // the knob is the rack's own
	}
	r.radio.showing = false

	said := "off"
	switch {
	case r.sound.now().Before(r.radio.toldUntil):
		said = r.radio.told
	case n == 0:
		said = "no songs in the folder"
	case failed != nil:
		said = failed.Error()
	case tuning:
		said = "tuning"
	case on:
		said = songdeck.Times(at, length)
	}
	if shown := fmt.Sprint(on, i, n, title, said); shown != r.radio.shown {
		r.radio.shown = shown
		r.receiverSay(receiverRadio, attractor.ReceiverNameChars, title)
		r.radioSay(said)
		if n > 0 && r.radio.filing {
			r.receiverKnobText("Radio", "tune", strconv.Itoa(i+1))
		} else if !r.radio.filing {
			dialed, _ := strconv.Atoi(r.value(radioTune)) //nolint:errcheck // 0 is none
			r.receiverKnobText("Radio", "tune", r.tunerDialed(dialed-1))
			r.receiverCount("Radio", len(r.radio.stations))
		}
		r.receiverKnobText("Radio", "pos", songdeck.Clock(at))
	}
	if needle := fmt.Sprint(on, tuning, i, n); needle != r.radio.needle {
		r.radio.needle = needle
		r.receiverLamp("Radio", on && !tuning && failed == nil)
		if r.radio.filing {
			r.receiverCount("Radio", n)
			r.radioDial(radiobrowser.DialSongs(n, radiobrowser.DialLabelGap), i, on)
		} else {
			r.radioDial(r.stationsLayout(), -1, false)
		}
	}
}
