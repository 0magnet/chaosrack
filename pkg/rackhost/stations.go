package rackhost

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The stations of this rack: the Radio's bands (tuner.go) and the Video bay's TV
// (television.go). What plays one is given by the program round the rack
// (pkg/stationplay), as a rack in a browser has nothing to play one with. Each is
// a songBank of one song that has no end.

// StationPlaying is a station that is played, or is about to be.
type StationPlaying interface {
	// Take, Length, Ended and Close are a song's (SongPlaying).
	Take(l, r []float32) int
	Length() (length, start float64)
	Ended() (ended bool, err error)
	Close()
	// Frame is the picture that goes with the sound heard now, nil for none.
	Frame() *videoin.Frame
	// Title is what the stream says it plays, or "".
	Title() string
}

// StationPlayer plays what is at an address.
type StationPlayer interface {
	Open(address string, picture bool) StationPlaying
	// Missing is what this machine lacks to play any, nil for nothing.
	Missing() error
	// Tracks are those of the web page at address, none where it is not one.
	Tracks(ctx context.Context, address string) ([]StationTrack, error)
}

// StationTrack is a sound that a web page has, and the address of its own page.
type StationTrack struct{ Title, Address string }

// stationAgain is how long after a station that stopped was asked for again it may
// be once more, in milliseconds, as the page has it.
const stationAgain = 60_000

// stationsNone is what the Radio and TV say on a rack with nothing to play one with.
const stationsNone = "no stations here: they play on the page"

// StationsSet has the Radio and TV play stations by p.
func (r *Rack) StationsSet(p StationPlayer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.sound
	s.mu.Lock()
	s.stations.open = func(address string, _ float64) SongPlaying { return p.Open(address, false) }
	s.tv.open = func(address string, _ float64) SongPlaying { return p.Open(address, true) }
	s.mu.Unlock()
	r.tuner.player, r.tuner.get, r.tuner.playing, r.tuner.missing = p, radioGet, -1, p.Missing()
	r.stationKeysMark()
	r.tunerKnobs()
	r.televisionKnobs()
	r.showSongs()
	r.showVideo()
}

// stationsMissing is why no station can play, looked for anew.
func (r *Rack) stationsMissing() error {
	if r.tuner.player == nil {
		return errors.New(stationsNone)
	}
	r.tuner.missing = r.tuner.player.Missing()
	return r.tuner.missing
}

// stationTune puts the station at address on once the knob rests, and stationStart
// at once.
func (b *songBank) stationTune(address string, now float64) {
	b.stationSet(address)
	b.tune(0, now)
}

func (b *songBank) stationStart(address string) {
	b.stationSet(address)
	b.start(0, 0)
}

func (b *songBank) stationSet(address string) {
	b.stop()
	b.names, b.came, b.finished, b.againAt = []string{address}, false, false, 0
}

// rest puts on what TUNE was turned to, once it rests at now.
func (b *songBank) rest(now float64) {
	if _, rested := b.tuned.Rested(now); rested && b.tuning {
		b.start(b.at, 0)
	}
}

// station is the one on, or nil.
func (b *songBank) station() StationPlaying {
	s, _ := b.song.(StationPlaying) //nolint:errcheck // nil is none
	return s
}

// stationNext looks after the station on at now, in milliseconds: one that stops
// after it played is asked for again, once a minute at most.
func (b *songBank) stationNext(now float64) {
	s := b.station()
	if s == nil {
		return
	}
	ended, err := s.Ended()
	switch {
	case !ended && (b.taken > 0 || s.Frame() != nil):
		b.came, b.failed = true, nil
		return
	case !ended:
		return
	case err == nil && b.loop:
		b.start(0, 0)
		return
	case err == nil:
		b.stop()
		b.finished = true
		return
	}
	if b.came && (b.againAt == 0 || now-b.againAt >= stationAgain) {
		b.start(0, 0)
		b.failed, b.againAt = errors.New(err.Error()+", asking again"), now
		return
	}
	b.failed, b.over = err, true
}

// receiverKnob makes module's cell under label, titled title, the selector id at
// value. captured is where the page stood when the panel was drawn.
func (r *Rack) receiverKnob(module, id, label, title string, options, labels []string, value, captured string) {
	reset := r.itemNamed(module + " / " + label + " / reset")
	if reset < 0 {
		return
	}
	loc := r.itemPlace(reset)
	at := r.itemTitled(loc + " · " + title + " — ")
	if at < 0 {
		return
	}
	i, ok := r.byID[id]
	if !ok {
		i = len(r.ctls)
		r.byID[id] = i
		r.ctls = append(r.ctls, racktui.Control{Loc: loc, PUnit: true})
	}
	home := value
	if ok {
		home = r.ctls[i].SelectDef
	}
	r.ctls[i].ControlInfo = controlspec.ControlInfo{ID: id, Label: label, IsSelect: true, SelectDef: home, Module: strings.ToLower(module)}
	r.ctls[i].Options, r.ctls[i].Labels, r.ctls[i].Value = options, labels, value
	if !ok {
		it := r.pic.Items[at]
		r.controlPlace(id, [4]float64{it.X, it.Y, it.W, it.H})
		r.calib[id] = captured
		r.calibrate(0, r.outside, func(c string) bool { return c == id }, func(*racktui.Control) string { return captured })
	}
	r.turn(&r.ctls[i])
	r.pic.Gen++
	r.full = r.pic.Gen
}

// controlPlace has control id stand in box on the panel.
func (r *Rack) controlPlace(id string, box [4]float64) {
	r.outsideBox[id] = box
	r.pic.Ctls = maps.Clone(r.pic.Ctls)
	r.pic.Ctls[id] = box
}

// findField makes the field of module's FIND the text control id.
func (r *Rack) findField(module, id string) {
	field := r.findItem(module)
	if field < 0 {
		return
	}
	r.addControl(racktui.Control{Loc: r.itemPlace(field), ControlInfo: controlspec.ControlInfo{ID: id, Label: "find", IsText: true, Module: strings.ToLower(module)}})
	it := r.pic.Items[field]
	r.controlPlace(id, [4]float64{it.X, it.Y, it.W, it.H})
}

// findItem is the item of module's field, which the catalog has right over its
// Search button, or -1.
func (r *Rack) findItem(module string) int {
	search := r.itemNamed(findSearchTitles[module])
	if search < 0 {
		return -1
	}
	s, prefix := r.pic.Items[search], r.itemPlace(search)+" · Find — "
	best := -1
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && strings.HasPrefix(it.Title, prefix) && it.Y < s.Y && it.H < 2*s.H && (best < 0 || it.H <= r.pic.Items[best].H) {
			best = i
		}
	}
	return best
}

// findSearchTitles begin the titles of the two Search buttons.
var findSearchTitles = map[string]string{"Radio": "Search — look for stations", "Video": "Search — look for what FIND"}

// findShow writes text in the field of module's FIND.
func (r *Rack) findShow(module, text string) {
	i := r.findItem(module)
	if i < 0 || text == "" && r.fieldHintShow(i) {
		return
	}
	it := *r.pic.Items[i]
	ink := fieldInk
	it.Text, it.Ink, it.FontFace, it.FontSize = "", &ink, "chakra", it.H*0.55
	if text != "" {
		it.Text = " " + textEnd(text, int(it.W/(it.FontSize*0.55))-1)
	}
	r.setItemAlways(i, &it)
}

// fieldHintShow puts back what the empty field of item i says in its place, as the page
// has it, and reports whether it says anything.
func (r *Rack) fieldHintShow(i int) bool {
	if i >= len(r.cat.Picture.Items) {
		return false
	}
	hint := r.cat.Picture.Items[i]
	if hint == nil || strings.TrimSpace(hint.Text) == "" {
		return false
	}
	it := *r.pic.Items[i]
	it.Text, it.Ink, it.FontFace, it.FontSize = hint.Text, hint.Ink, hint.FontFace, hint.FontSize
	r.setItemAlways(i, &it)
	return true
}

// textEnd is the last n characters of text, which is where an address says which
// one it is.
func textEnd(text string, n int) string {
	if rs := []rune(text); len(rs) > n {
		return string(rs[len(rs)-max(n, 0):])
	}
	return text
}

// itemMark says that item i is the button mark, for one the catalog has no mark on.
func (r *Rack) itemMark(i int, mark string) {
	if i < 0 || r.pic.Items[i].Mark == mark {
		return
	}
	it := *r.pic.Items[i]
	it.Mark = mark
	if base, ok := r.mx.base[i]; ok {
		base.Mark = mark
		r.mx.base[i] = base
	} else {
		r.mx.base[i] = it
		r.mx.marked = append(r.mx.marked, i)
	}
	r.setItemAlways(i, &it)
}

// stationKeysMark says on the panel's items which button is which: the catalog has
// no marks on those that only the page used.
func (r *Rack) stationKeysMark() {
	mark := r.itemMark
	mark(r.itemNamed(findSearchTitles["Radio"]), "btn "+radioSearch)
	mark(r.itemNamed(findSearchTitles["Video"]), "btn "+videoSearch)
	if keys := r.itemNamed("Presets — six stations"); keys >= 0 {
		box := r.pic.Items[keys]
		r.tuner.keys = [radioPresets]int{-1, -1, -1, -1, -1, -1}
		for i, it := range r.pic.Items[:r.outside] {
			if it == nil || it.X < box.X-1 || it.X+it.W > box.X+box.W+2 || it.Y < box.Y-1 || it.Y+it.H > box.Y+box.H+2 {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(it.Text), "mem") {
				mark(i, "btn "+radioMemory)
				r.tuner.memory = i + 1
			}
			for k := range radioPresets {
				if strings.TrimSpace(it.Text) == string(rune('1'+k)) {
					mark(i, "btn "+radioPreset+string(rune('1'+k)))
					r.tuner.keys[k] = i
				}
			}
		}
	}
	for _, m := range []struct{ module, label, name, list string }{{"Radio", "band", radioBand, radioTune}, {"Video", videoSourceLabel, videoBand, videoTune}} {
		for step, word := range map[string]string{"@next": "-next", "@home": "-power", "@previous": "-prev"} {
			mark(r.tuneButton(m.module, m.label, "set "+m.name+"="+step), "btn "+m.list+word)
		}
	}
}

// tuneButton is the button of module's TUNE that stands in its cell where the one
// marked like stands in the cell under label, or -1.
func (r *Rack) tuneButton(module, label, like string) int {
	band, tune, from := r.itemNamed(module+" / "+label+" / reset"), r.itemNamed(module+" / tune / reset"), -1
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && it.Mark == like {
			from = i
		}
	}
	if band < 0 || tune < 0 || from < 0 {
		return -1
	}
	b, u, f := r.pic.Items[band], r.pic.Items[tune], r.pic.Items[from]
	x, y := u.X+f.X-b.X, u.Y+f.Y-b.Y
	near := func(a, b float64) bool { return a-b < 2 && b-a < 2 }
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && near(it.X, x) && near(it.Y, y) && near(it.W, f.W) && near(it.H, f.H) {
			return i
		}
	}
	return -1
}

// stationSaid is what the status line says of the station on b, "" for what it is
// having to be told by the band.
func (b *songBank) stationSaid(on string) (said string, lit bool) {
	switch {
	case b.failed != nil:
		return b.failed.Error(), false
	case b.tuning || !b.came:
		return "tuning", false
	}
	return on, true
}

// receiverTell writes said on half's status line, with note on the line under it.
func (r *Rack) receiverTell(half int, said, note string) {
	r.receiverSay(half, attractor.ReceiverStatusChars, said)
	if _, second := r.receiverLines(half, attractor.ReceiverStatusChars); second >= 0 && note != "" {
		it := *r.pic.Items[second]
		it.Text, _ = attractor.DisplayLines(note, attractor.ReceiverStatusChars)
		r.setItemAlways(second, &it)
	}
}

// lampBlink is whether a lamp that waits is lit at now.
func lampBlink(now time.Time) bool { return now.UnixMilli()/400%2 == 0 }

// itemShown is a copy of item i with its colors as like has them.
func itemShown(it, like *rackpic.Item) *rackpic.Item {
	shown := *it
	if like != nil {
		shown.Fill, shown.Border, shown.Ink = like.Fill, like.Border, like.Ink
	}
	return &shown
}

// radioControls are the Radio's that its songs and its stations read.
var radioControls = []string{radioPower, radioLoop, radioShuffle, radioPos, radioBand, radioTune, radioCountry, radioArea}

// bankPlaying reports whether anything of the Radio's or the Video bay's is on.
func (s *sound) bankPlaying() bool {
	return s.video.playing() || s.songs.playing() || s.stations.playing() || s.tv.playing()
}
