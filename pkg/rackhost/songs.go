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
	radioPower      = "radio-power"
	radioLoop       = "radio-loop"
	radioPos        = "radio-pos"
	radioPrev       = "radio-prev"
	radioNext       = "radio-next"
	radioLoadSongs  = "radio-load-songs"
	radioLoadFolder = "radio-load-folder"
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
	seek    songdeck.SeekHand
	effects *attractor.EffectsSound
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
	s := r.sound
	s.mu.Lock()
	s.songs.names, s.songs.open = names, open
	s.mu.Unlock()
	r.radio.band, r.radio.filing = radiobrowser.BandFile, true
	r.radioText("4.1.1 · Radio / band / reset", r.radio.band.String())
	r.radioBandKeys()
	r.radioCount(len(names))
	r.showSongs()
}

// start puts song i on air, percent of the way through it.
func (b *songBank) start(i int, percent float64) {
	b.stop()
	b.song = b.open(b.names[i], percent)
	b.on, b.at, b.from, b.taken = true, i, percent, 0
	b.failed, b.failing = nil, 0
	b.starts++
}

// stop takes the song off air, to go on from there.
func (b *songBank) stop() {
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

// step puts the song by along on air, round the end of the dial.
func (b *songBank) step(by int) {
	n := len(b.names)
	b.way = by
	if !b.on {
		by = 0 // the one the needle is on
	}
	b.start(((b.at+by)%n+n)%n, 0)
}

// render makes the next n samples of the song at now, in milliseconds, through
// the effects e if they are on the Radio, and reports whether there are any:
// with no song on air, only until the effects have rung out.
func (b *songBank) render(e *attractor.Effects, now float64, n int) bool {
	on := e.On(attractor.EffectsRadio)
	b.heard = b.on || !b.effects.Resting(on) && b.effects.Ringing(e)
	if !b.heard {
		if b.effects.Resting(on) {
			b.effects.Run(e, on, nil, nil)
		}
		return false
	}
	b.l, b.r = grown(b.l, n), grown(b.r, n)
	got := 0
	if b.on {
		if share, rested := b.seek.Rested(now); rested {
			b.start(b.at, share)
		}
		got = b.song.Take(b.l, b.r)
		b.taken += got
		b.next(n)
	}
	if b.mute {
		got = 0
	}
	clear(b.l[got:])
	clear(b.r[got:])
	if b.effects.Resting(on) {
		b.effects.Run(e, on, nil, nil)
	} else {
		b.effects.Run(e, on, b.l, b.r)
	}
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
	if i, ok := songdeck.After(b.at, len(b.names), way); ok {
		b.start(i, 0)
		return
	}
	if b.round && err == nil {
		b.start(0, 0)
		return
	}
	b.stop()
	b.from = 0
}

// sounding reports whether a song, or the end of its echo, is to be heard.
func (b *songBank) sounding(e *attractor.Effects) bool {
	return b.on || e.Heard() != 0 && b.effects.Ringing(e)
}

// songsSet puts control id of the Radio into the songs. Called with r.mu and the
// sound's lock held.
func (r *Rack) songsSet(id string) (more [][2]string) {
	b := &r.sound.songs
	switch {
	case r.radio.showing:
	case id == radioLoop:
		b.loop = r.value(id) == "1"
	case id == radioPower && len(b.names) == 0:
		if r.value(id) == "1" {
			r.radioSay(radioNoSongs)
			return [][2]string{{id, "0"}}
		}
	case id == radioPower:
		if r.value(id) != "1" {
			b.stop()
		} else if !b.on {
			r.videoQuiet()
			b.start(b.at, b.from)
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

func (s *sound) nowMS() float64 { return float64(s.now().UnixNano()) / float64(time.Millisecond) }

// radioNoSongs is what the dial says with no songs, wherever they would start.
const radioNoSongs = "start the rack with --music FOLDER"

// radioPress is key id of the Radio pressed, and whether it is one. Called with
// r.mu held.
func (r *Rack) radioPress(id string) bool {
	by := map[string]int{radioPrev: -1, radioNext: 1}[id]
	switch id {
	case radioLoadSongs, radioLoadFolder:
		r.radioSay(radioNoSongs)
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
		s.songs.step(by)
	}
	return true
}

// showSongs writes where the song on air is on the Radio, and turns POS and
// Power there. Called with r.mu held, each time the panel looks.
func (r *Rack) showSongs() {
	if !r.radio.filing {
		return
	}
	s := r.sound
	s.mu.Lock()
	b := &s.songs
	on, i, n, failed := b.on, b.at, len(b.names), b.failed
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
	r.radio.showing = false

	said := "off"
	switch {
	case n == 0:
		said = "no songs in the folder"
	case failed != nil:
		said = failed.Error()
	case on:
		said = songdeck.Clock(at) + " of " + songdeck.Clock(length)
	}
	if shown := fmt.Sprint(on, i, n, title, said); shown != r.radio.shown {
		r.radio.shown = shown
		r.radioDots(radioNameChars, title)
		r.radioSay(said)
		if n > 0 {
			r.radioText("4.11.2 · Radio / tune / reset", strconv.Itoa(i+1))
		}
		r.radioText("4.11.3 · Radio / pos / reset", songdeck.Clock(at))
	}
	if needle := fmt.Sprint(on, i, n); needle != r.radio.needle {
		r.radio.needle = needle
		r.radioLamp(on && failed == nil)
		r.radioDial(radiobrowser.DialSongs(n, radiobrowser.DialLabelGap), i, on)
	}
}
