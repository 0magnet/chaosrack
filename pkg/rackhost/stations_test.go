package rackhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// airMade is a station of one steady level that is not a real one.
type airMade struct {
	address string
	level   float32
	frame   *videoin.Frame

	mu     sync.Mutex
	err    error // what it ended with
	closed bool
	over   bool // it came to its end
}

func (a *airMade) Take(l, r []float32) int {
	if ended, _ := a.Ended(); ended { //nolint:errcheck // a test's
		return 0
	}
	for i := range l {
		l[i], r[i] = a.level, a.level
	}
	return len(l)
}
func (a *airMade) Length() (length, start float64) { return 0, 0 }
func (a *airMade) Ended() (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.over || a.err != nil, a.err
}
func (a *airMade) finish() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.over = true
}
func (a *airMade) end(err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.err = err
}
func (a *airMade) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed = true
}
func (a *airMade) Frame() *videoin.Frame { return a.frame }
func (a *airMade) Title() string         { return "Now " + a.address[len(a.address)-1:] }

// refusedError is a station that never plays.
type refusedError struct{ error }

func (refusedError) Refused() bool { return true }

// playerMade opens them: one whose address has "dead" in it does not play.
type playerMade struct {
	missing error
	opened  []*airMade
}

func (p *playerMade) Missing() error { return p.missing }
func (p *playerMade) Open(address string, picture bool) StationPlaying {
	a := &airMade{address: address, level: 0.25}
	if picture {
		a.level = 0.5
		a.frame = &videoin.Frame{W: 4, H: 4, Seq: uint64(1000 + len(p.opened)), Pix: make([]byte, 4*4*4)}
	}
	if strings.Contains(address, "dead") {
		a.err, a.frame = refusedError{errors.New("it does not play here")}, nil
	}
	p.opened = append(p.opened, a)
	return a
}

// sounding are the stations opened that are not closed.
func (p *playerMade) sounding() (on []string) {
	for _, a := range p.opened {
		a.mu.Lock()
		if !a.closed {
			on = append(on, a.address)
		}
		a.mu.Unlock()
	}
	return on
}

const channelsMade = `[
{"id":"News.us","name":"News One","alt_names":[],"country":"US","categories":["news"],"is_nsfw":false},
{"id":"Dead.us","name":"Nothing","alt_names":[],"country":"US","categories":["news"],"is_nsfw":false},
{"id":"Toon.us","name":"Toon","alt_names":[],"country":"US","categories":["kids"],"is_nsfw":false},
{"id":"Swim.us","name":"Adult Swim","alt_names":[],"country":"US","categories":["animation"],"is_nsfw":false},
{"id":"Bare.us","name":"Bare","alt_names":[],"country":"US","categories":["xxx"],"is_nsfw":false},
{"id":"Marked.us","name":"Marked","alt_names":[],"country":"US","categories":["movies"],"is_nsfw":true},
{"id":"Odd.us","name":"Odd","alt_names":[],"country":"US","categories":["movies"]},
{"id":"Uno.es","name":"Uno","alt_names":[],"country":"ES","categories":["news"],"is_nsfw":false}]`

const streamsMade = `[
{"channel":"News.us","title":"News One","url":"https://a.example/n.m3u8","quality":"480p","user_agent":null,"referrer":null},
{"channel":"Dead.us","title":"Nothing","url":"https://b.example/dead.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Toon.us","title":"Toon","url":"https://c.example/t.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Swim.us","title":"Adult Swim","url":"https://d.example/s.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Bare.us","title":"Bare","url":"https://e.example/b.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Marked.us","title":"Marked","url":"https://f.example/m.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Odd.us","title":"Odd","url":"https://g.example/o.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Uno.es","title":"Uno","url":"https://h.example/u.m3u8","quality":null,"user_agent":null,"referrer":null},
{"channel":"Uno.es","title":"Uno","url":"https://i.example/v.m3u8","quality":null,"user_agent":"x","referrer":null},
{"channel":null,"title":"Something","url":"https://j.example/x.m3u8","quality":null,"user_agent":null,"referrer":null}]`

// stationsOn is a rack with stations of a directory and a list that are the test's.
func stationsOn(t *testing.T) (*Rack, *playerMade, *[]string) {
	t.Helper()
	r, p, asked := newRack(t), &playerMade{}, &[]string{}
	var mu sync.Mutex
	r.tuner.fetch = func(_ context.Context, path string) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		*asked = append(*asked, path)
		switch {
		case strings.HasPrefix(path, "/json/countries"):
			return []byte(`[{"name":"The United States Of America","iso_3166_1":"US","stationcount":100},{"name":"Austria","iso_3166_1":"AT","stationcount":50}]`), nil
		case strings.HasPrefix(path, "/json/states"):
			return []byte(`[{"name":"Texas","stationcount":9}]`), nil
		case strings.HasPrefix(path, "/json/url"):
			return nil, nil
		}
		var ss []radiobrowser.Station
		add := func(name, url string) {
			ss = append(ss, radiobrowser.Station{UUID: "id-" + name, Name: name, URL: url, Codec: "MP3", Bitrate: 128})
		}
		switch {
		case strings.Contains(path, "countrycode=AT"):
			add("Wien 88.8 FM", "http://w.example/1")
		case strings.Contains(path, "name=jazz"):
		case strings.Contains(path, "jazz"):
			add("Jazz 99.1 FM", "http://j.example/9")
		default:
			add("One 90.1 FM", "http://a.example/1")
			add("Two 95.5 FM", "http://a.example/2")
			add("Three 101.3 FM", "http://a.example/3")
			add("Talk 810 AM", "http://a.example/4")
			add("Only Here", "http://a.example/dead")
		}
		return json.Marshal(ss)
	}
	r.television.fetch = func(_ context.Context, address string) ([]byte, error) {
		return []byte(map[string]string{
			videodeck.TVSource + "channels.json":  channelsMade,
			videodeck.TVSource + "streams.json":   streamsMade,
			videodeck.TVSource + "countries.json": `[{"code":"US","name":"United States"},{"code":"ES","name":"Spain"}]`,
		}[address]), nil
	}
	r.StationsSet(p)
	if _, ok := r.byID[radioTune]; !ok {
		t.Skip("the catalog has no Radio like this one's yet")
	}
	if err := r.RadioLookup(t.Context()); err != nil {
		t.Fatal(err)
	}
	r.settles(t, func() bool { return !r.tuner.searching && len(r.tuner.found) > 0 })
	return r, p, asked
}

// settles waits for ok, which is asked with the rack's lock held.
func (r *Rack) settles(t *testing.T, ok func() bool) {
	t.Helper()
	for range 2000 {
		r.mu.Lock()
		done := ok()
		r.mu.Unlock()
		if done {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("it does not come")
}

// looked has the panel looked at, and answers what a half's lines say.
func looked(t *testing.T, r *Rack, half int) (name, said, note string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.camSync()
	r.showSongs()
	r.showVideo()
	text := func(chars int) (string, string) {
		a, b := r.receiverLines(half, chars)
		if a < 0 {
			t.Fatal("no lines")
		}
		return r.pic.Items[a].Text, r.pic.Items[b].Text
	}
	name, _ = text(attractor.ReceiverNameChars)
	said, note = text(attractor.ReceiverStatusChars)
	return name, said, note
}

func onDisplay(text string) string { return attractor.DisplayText(text) }

func pressed(r *Rack, id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.press("btn " + id)
}

func TestAStationPlaysOnceTheKnobRests(t *testing.T) {
	r, p, asked := stationsOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	if _, said, _ := looked(t, r, receiverRadio); said != "off" || peakOf(fill(r, 0.1)) != 0 {
		t.Errorf("it says %q before a hand comes", said)
	}
	radioTurn(t, r, radioTune, "2")
	radioTurn(t, r, radioTune, "3")
	fill(r, 0.01)
	if len(p.opened) != 0 {
		t.Fatal("a station is opened with the knob turning")
	}
	if name, said, _ := looked(t, r, receiverRadio); name != onDisplay("Three 101.3 FM") || said != "tuning" || r.value(radioPower) != "1" {
		t.Errorf("it says %q %q", name, said)
	}
	now = now.Add(time.Second)
	if peak := peakOf(fill(r, 0.2)); math.Abs(peak-0.25) > 1e-3 {
		t.Errorf("it peaks at %g", peak)
	}
	if name, said, note := looked(t, r, receiverRadio); name != onDisplay("Three 101.3 FM") || said != onDisplay("on air 128k mp3") || note != onDisplay("Now 3") {
		t.Errorf("it says %q %q %q", name, said, note)
	}
	looked(t, r, receiverRadio)
	r.settles(t, func() bool {
		return strings.Contains(strings.Join(*asked, " "), radiobrowser.ClickPath("id-Three 101.3 FM"))
	})
	pressed(r, radioNext)
	fill(r, 0.01)
	if on := p.sounding(); len(on) != 1 || on[0] != "http://a.example/1" {
		t.Errorf("%v are open after NEXT at the end of the dial", on)
	}
	radioTurn(t, r, radioPower, "0")
	if on := p.sounding(); len(on) != 0 || peakOf(fill(r, 0.1)) != 0 {
		t.Errorf("%v are open with the power off", on)
	}
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	if on := p.sounding(); len(on) != 1 || on[0] != "http://a.example/1" {
		t.Errorf("%v are open with it on again", on)
	}
}

func TestBANDAndCOUNTRYChooseTheStations(t *testing.T) {
	r, p, _ := stationsOn(t)
	radioTurn(t, r, radioBand, "AM")
	if n := len(r.radio.stations); n != 1 || r.radio.stations[0].Name != "Talk 810 AM" {
		t.Fatalf("%d on AM", n)
	}
	looked(t, r, receiverRadio)
	if i := r.itemNamed("Radio / load / LED readout"); strings.TrimSpace(r.pic.Items[i].Text) != "1" {
		t.Errorf("the count is %q", r.pic.Items[i].Text)
	}
	radioTurn(t, r, radioBand, "NET")
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	if _, said, _ := looked(t, r, receiverRadio); said != onDisplay("it does not play here") || len(p.opened) != 1 {
		t.Errorf("a dead one says %q after %d starts", said, len(p.opened))
	}
	radioTurn(t, r, radioPower, "0")
	radioTurn(t, r, radioCountry, "AT")
	r.settles(t, func() bool { return !r.tuner.searching && len(r.tuner.found) == 1 })
	if r.value(radioBand) != "FM" || r.radio.stations[0].Name != "Wien 88.8 FM" {
		t.Errorf("BAND is at %s with %v", r.value(radioBand), r.radio.stations)
	}
}

func TestFINDLooksForANameThenAGenreAndNeverForAnAddress(t *testing.T) {
	r, p, asked := stationsOn(t)
	if err := r.Set(radioFind, "jazz"); err != nil {
		t.Fatal(err)
	}
	r.settles(t, func() bool { return !r.tuner.searching && len(r.tuner.found) == 1 })
	before := len(*asked)
	if err := r.Set(radioFind, "https://s.example/live/me.mp3"); err != nil {
		t.Fatal(err)
	}
	fill(r, 0.1)
	if name, _, _ := looked(t, r, receiverRadio); name != "me" || len(p.opened) != 1 || p.opened[0].address != "https://s.example/live/me.mp3" {
		t.Errorf("an address shows %q", name)
	}
	if len(*asked) != before {
		t.Errorf("the directory is asked for %v", (*asked)[before:])
	}
	if err := r.Set(radioFind, "file:///etc/passwd"); err != nil {
		t.Fatal(err)
	}
	if _, said, _ := looked(t, r, receiverRadio); said != onDisplay("only http and https addresses play") || len(p.opened) != 1 {
		t.Errorf("a file's says %q", said)
	}
}

func TestAStationThatStopsIsAskedAgainOnceAMinute(t *testing.T) {
	r, p, _ := stationsOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	p.opened[0].end(errors.New("it stopped playing"))
	fill(r, 0.1)
	if len(p.opened) != 2 || len(p.sounding()) != 1 {
		t.Fatalf("%d starts, %v open", len(p.opened), p.sounding())
	}
	p.opened[1].end(errors.New("it stopped playing"))
	fill(r, 0.1)
	if _, said, _ := looked(t, r, receiverRadio); len(p.opened) != 2 || said != onDisplay("it stopped playing") || r.value(radioPower) != "1" {
		t.Errorf("%d starts within a minute, and it says %q", len(p.opened), said)
	}
	now = now.Add(61 * time.Second)
	fill(r, 0.1)
	if len(p.opened) != 3 {
		t.Errorf("%d starts after a minute", len(p.opened))
	}
}

func TestAPresetKeepsItsStation(t *testing.T) {
	r, p, _ := stationsOn(t)
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	pressed(r, radioMemory)
	pressed(r, radioPreset+"2")
	pressed(r, radioNext)
	fill(r, 0.1)
	pressed(r, radioPreset+"1")
	if _, said, _ := looked(t, r, receiverRadio); !strings.HasPrefix(said, "empty") {
		t.Errorf("an empty key says %q", said)
	}
	pressed(r, radioPreset+"2")
	fill(r, 0.1)
	if on := p.sounding(); len(on) != 1 || on[0] != "http://a.example/1" || r.tuner.playing != 0 {
		t.Errorf("the key puts on %v", on)
	}
}

func TestASongAndAStationAreNotBothOn(t *testing.T) {
	r, p, _ := stationsOn(t)
	var songs []*songMade
	r.SongsSet([]string{"a.wav", "b.wav"}, func(string, float64) SongPlaying {
		s := &songMade{level: 0.1, length: 9, left: 9 * sampleRate}
		songs = append(songs, s)
		return s
	})
	if r.value(radioBand) != "FILE" {
		t.Fatalf("BAND is at %s with songs", r.value(radioBand))
	}
	radioTurn(t, r, radioPower, "1")
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.1) > 1e-3 {
		t.Errorf("the song peaks at %g", peak)
	}
	radioTurn(t, r, radioBand, "FM")
	if name, _, _ := looked(t, r, receiverRadio); name != "a" || peakOf(fill(r, 0.1)) == 0 {
		t.Errorf("the song goes off as BAND turns, or the dial says %q", name)
	}
	pressed(r, radioNext)
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.25) > 1e-3 || !songs[0].closed {
		t.Errorf("the station peaks at %g", peak)
	}
	radioTurn(t, r, radioBand, "FILE")
	if name, _, _ := looked(t, r, receiverRadio); name != onDisplay(r.tuner.onAir.Name) || r.value(radioPower) != "1" {
		t.Errorf("under FILE the dial says %q", name)
	}
	pressed(r, radioNext)
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.1) > 1e-3 || len(p.sounding()) != 0 {
		t.Errorf("the next song peaks at %g with %v open", peak, p.sounding())
	}
}

func TestWithNoFFmpegTheDisplaysSaySo(t *testing.T) {
	r, p, _ := stationsOn(t)
	p.missing = errors.New("needs a program")
	radioTurn(t, r, radioPower, "1")
	radioTurn(t, r, videoBand, videodeck.BandTV)
	r.settles(t, func() bool { return len(r.television.list) > 0 })
	radioTurn(t, r, videoPower, "1")
	for _, half := range []int{receiverRadio, receiverVideo} {
		if _, said, _ := looked(t, r, half); said != onDisplay("needs a program") {
			t.Errorf("half %d says %q", half, said)
		}
	}
	if r.value(radioPower) != "0" || r.value(videoPower) != "0" || len(p.opened) != 0 {
		t.Error("the power is on with nothing to play")
	}
}

// televisionOn is a stationsOn rack with TV's list read.
func televisionOn(t *testing.T) (*Rack, *playerMade) {
	t.Helper()
	r, p, _ := stationsOn(t)
	radioTurn(t, r, videoBand, videodeck.BandTV)
	r.settles(t, func() bool { return len(r.television.list) > 0 })
	return r, p
}

func televisionNames(r *Rack) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.camSync()
	var names []string
	for _, s := range r.television.shown {
		names = append(names, s.Name)
	}
	return strings.Join(names, ", ")
}

func TestTVHasNoAdultChannelsWhateverALLIsAt(t *testing.T) {
	r, _ := televisionOn(t)
	if r.value(videoAll) != "0" {
		t.Fatal("ALL is on at first")
	}
	if got := televisionNames(r); got != "News One 480p, Nothing, Toon" {
		t.Errorf("with ALL off there are %s", got)
	}
	radioTurn(t, r, videoAll, "1")
	if got := televisionNames(r); got != "Adult Swim, News One 480p, Nothing, Toon" {
		t.Errorf("with ALL on there are %s", got)
	}
	radioTurn(t, r, videoCountry, "")
	if got := televisionNames(r); got != "Adult Swim, News One 480p, Nothing, Something, Toon, Uno" {
		t.Errorf("of every country there are %s", got)
	}
	radioTurn(t, r, videoKindOf, "news")
	if got := televisionNames(r); got != "News One 480p, Nothing, Uno" {
		t.Errorf("of news there are %s", got)
	}
	if err := r.Set(videoFind, "uno"); err != nil {
		t.Fatal(err)
	}
	if got := televisionNames(r); got != "Uno" {
		t.Errorf("FIND leaves %s", got)
	}
}

func TestATVStationIsSeenAndHeardAndADeadOnePassed(t *testing.T) {
	r, p := televisionOn(t)
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	radioTurn(t, r, videoPower, "1")
	name, said, _ := looked(t, r, receiverVideo)
	if name != onDisplay("News One 480p") || said != onDisplay("news 4x4") || r.value(CameraSwitch) != "1" || r.camFrame() == nil {
		t.Errorf("it says %q %q", name, said)
	}
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.5) > 1e-3 || len(p.sounding()) != 1 {
		t.Errorf("it peaks at %g with %v open", peak, p.sounding())
	}
	radioTurn(t, r, videoSound, "0")
	if peakOf(fill(r, 0.1)) != 0 {
		t.Error("it is heard with SOUND off")
	}
	radioTurn(t, r, videoSound, "1")
	pressed(r, "video-next") // to the dead one, which is passed
	looked(t, r, receiverVideo)
	looked(t, r, receiverVideo)
	if name, _, _ := looked(t, r, receiverVideo); name != "Toon" || len(p.sounding()) != 1 {
		t.Errorf("after the dead one it is %q with %v open", name, p.sounding())
	}
	pressed(r, radioNext) // the Radio takes the sound and leaves the picture
	fill(r, 0.1)
	if _, _, note := looked(t, r, receiverVideo); note != onDisplay("the Radio has the sound") || r.value(videoSound) != "0" || r.camFrame() == nil {
		t.Errorf("with the Radio on it notes %q", note)
	}
	radioTurn(t, r, CameraSwitch, "0")
	looked(t, r, receiverVideo)
	if r.value(videoPower) != "0" || len(p.sounding()) != 1 {
		t.Errorf("with CAM off %v are open", p.sounding())
	}
}

func TestALLTurnedOffTakesWhatWantsItOff(t *testing.T) {
	r, p := televisionOn(t)
	radioTurn(t, r, videoAll, "1")
	televisionNames(r)
	radioTurn(t, r, videoPower, "1")
	if name, _, _ := looked(t, r, receiverVideo); name != onDisplay("Adult Swim") {
		t.Fatalf("it is %q", name)
	}
	radioTurn(t, r, videoAll, "0")
	looked(t, r, receiverVideo)
	if len(p.sounding()) != 0 || r.value(videoPower) != "0" {
		t.Errorf("%v are open", p.sounding())
	}
}

func TestTheRackEndingEndsItsStations(t *testing.T) {
	r, p := televisionOn(t)
	radioTurn(t, r, videoPower, "1")
	radioTurn(t, r, videoSound, "0")
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	if n := len(p.sounding()); n != 2 {
		t.Fatalf("%d are open", n)
	}
	r.Close()
	if on := p.sounding(); len(on) != 0 {
		t.Errorf("%v are open after Close", on)
	}
}

func TestTUNEHasTheVideosAndThePatternsToo(t *testing.T) {
	r, _ := televisionOn(t)
	radioTurn(t, r, videoBand, videodeck.BandTest)
	looked(t, r, receiverVideo)
	radioTurn(t, r, videoTune, "3")
	looked(t, r, receiverVideo)
	if !r.videoIn.test.on || int(r.videoIn.test.pattern) != 2 {
		t.Errorf("pattern %d is on %v", r.videoIn.test.pattern, r.videoIn.test.on)
	}
	if c := r.ctls[r.byID[videoTune]]; len(c.Options) < 3 || strconv.Itoa(len(c.Options)) != strings.TrimSpace(fmt.Sprint(len(c.Labels))) {
		t.Errorf("TUNE has %d places and %d names", len(c.Options), len(c.Labels))
	}
}

func TestThePanelsKeysOfTheStationsAreFound(t *testing.T) {
	r, _, _ := stationsOn(t)
	marks := map[string]bool{}
	for _, it := range r.pic.Items {
		if it != nil {
			marks[it.Mark] = true
		}
	}
	for _, want := range []string{radioSearch, videoSearch, radioMemory, radioPreset + "1", radioPreset + "6", radioTune + "-next", radioTune + "-power", radioTune + "-prev", videoTune + "-next"} {
		if !marks["btn "+want] {
			t.Errorf("no button is %s", want)
		}
	}
	for _, id := range []string{radioFind, videoFind, radioCountry, radioArea, videoCountry, videoKindOf, videoTune} {
		if _, ok := r.pic.Ctls[id]; !ok {
			t.Errorf("%s has no place on the panel", id)
		}
	}
}

func (p *playerMade) Tracks(_ context.Context, address string) ([]StationTrack, error) {
	if !strings.Contains(address, "bandcamp.com") {
		return nil, nil
	}
	return []StationTrack{{"First", "https://x.bandcamp.com/1"}, {"Second", "https://x.bandcamp.com/2"}}, nil
}

func TestAPagesTracksStandOnTheDialAndFollow(t *testing.T) {
	r, p, _ := stationsOn(t)
	if err := r.Set(radioFind, "https://x.bandcamp.com/album/y"); err != nil {
		t.Fatal(err)
	}
	r.settles(t, func() bool { return len(p.opened) == 1 })
	fill(r, 0.1)
	if name, _, _ := looked(t, r, receiverRadio); name != onDisplay("First") || len(r.radio.stations) != 2 {
		t.Errorf("it is %q of %d", name, len(r.radio.stations))
	}
	p.opened[0].finish()
	fill(r, 0.1)
	looked(t, r, receiverRadio)
	fill(r, 0.1)
	if name, _, _ := looked(t, r, receiverRadio); name != onDisplay("Second") || len(p.sounding()) != 1 {
		t.Errorf("after it there is %q", name)
	}
	p.opened[1].finish()
	fill(r, 0.1)
	looked(t, r, receiverRadio)
	if r.value(radioPower) != "0" || len(p.sounding()) != 0 {
		t.Error("the power is on after the last")
	}
}
