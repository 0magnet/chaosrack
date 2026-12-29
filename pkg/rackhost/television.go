package rackhost

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's TV on this rack: the public stations of iptv-org's list, as
// videodeck.TVListOf lets them on. The channels marked as adult are left out there,
// and those that want ALL are on the dial only while a hand has it on.

// The Video bay's controls and keys that only TV and addresses have a use for.
const (
	videoCountry = "video-country"
	videoKindOf  = "video-kind"
	videoTune    = "video-list"
	videoFind    = "video-find"
	videoSearch  = "video-search"
	videoAll     = "video-all"
)

// televisionLists is how long the lists may take.
const televisionLists = 60 * time.Second

// television is the stations of the band TV and the one on.
type television struct {
	fetch func(ctx context.Context, address string) ([]byte, error)
	list  []videodeck.TVStation // every station the rack may show
	shown []videodeck.TVStation // those COUNTRY, KIND, FIND and ALL let on
	names map[string]string     // the countries', by code
	asked bool
	// trouble is why there is no list, and told why nothing is on.
	trouble, told string
	dead          videodeck.DeadList
	// at is where the one on or last on is, way which way along the hand went, and
	// station the one itself.
	at, way int
	station videodeck.TVStation
	seen    bool   // it has given a picture
	placed  string // what COUNTRY and KIND were last filled for
	stale   bool   // what lets stations on was turned since
	playing StationPlaying
}

func (r *Rack) televisionKnobs() {
	if _, ok := r.byID[videoBand]; !ok {
		return
	}
	r.receiverKnob("Video", videoCountry, "country", "Country", []string{radioCountryCode}, []string{radioCountryCode}, radioCountryCode, radioCountryCode)
	r.receiverKnob("Video", videoKindOf, "kind", "Kind", []string{""}, []string{"all"}, "", "")
	r.findField("Video", videoFind)
	r.receiverKnob("Video", videoTune, "tune", "Tune", []string{"1"}, []string{""}, "1", "1")
}

// televisionAsk reads the list, once. Called with r.mu held.
func (r *Rack) televisionAsk() {
	v := &r.television
	if v.asked || r.tuner.player == nil {
		return
	}
	v.asked, v.trouble = true, ""
	fetch := v.fetch
	if fetch == nil {
		fetch = r.tuner.get
	}
	ctx, stop := context.WithTimeout(r.tunerContext(), televisionLists)
	go func() {
		defer stop()
		list, names, err := televisionRead(ctx, fetch)
		r.mu.Lock()
		defer r.mu.Unlock()
		if err != nil {
			v.asked, v.trouble = false, "no list: "+err.Error()
			return
		}
		v.list, v.names = list, names
		r.televisionPick()
	}()
}

// televisionRead asks for the three lists.
func televisionRead(ctx context.Context, fetch func(context.Context, string) ([]byte, error)) (list []videodeck.TVStation, names map[string]string, err error) {
	var channels []televisionChannel
	var streams []struct{ Channel, Title, URL, Quality, UserAgent, Referrer *string }
	var countries []struct{ Code, Name string }
	var bound []struct {
		UserAgent *string `json:"user_agent"`
	}
	for _, part := range []struct {
		name string
		into []any
	}{{"channels", []any{&channels}}, {"streams", []any{&streams, &bound}}, {"countries", []any{&countries}}} {
		b, err := fetch(ctx, videodeck.TVSource+part.name+".json")
		if err != nil {
			return nil, nil, err
		}
		for _, into := range part.into {
			if err := json.Unmarshal(b, into); err != nil {
				return nil, nil, errors.New("not as it should be")
			}
		}
	}
	known := make([]videodeck.TVChannel, len(channels))
	for i, c := range channels {
		known[i] = c.channel()
	}
	given := make([]videodeck.TVStream, len(streams))
	for i, s := range streams {
		given[i] = videodeck.TVStream{Channel: textOf(s.Channel), Title: textOf(s.Title), URL: textOf(s.URL), Quality: textOf(s.Quality),
			Bound: textOf(bound[i].UserAgent) != "" || textOf(s.Referrer) != ""}
	}
	names = map[string]string{}
	for _, c := range countries {
		names[c.Code] = c.Name
	}
	return videodeck.TVListOf(known, given, videodeck.TVPage{}), names, nil
}

// televisionChannel is a channel as the list has it.
type televisionChannel struct {
	ID         *string         `json:"id"`
	Name       *string         `json:"name"`
	Also       []*string       `json:"alt_names"`
	Country    *string         `json:"country"`
	Categories json.RawMessage `json:"categories"`
	NSFW       json.RawMessage `json:"is_nsfw"`
}

// channel is c for videodeck, one whose marks are not as they should be being taken
// for an adult one, as on the page.
func (c televisionChannel) channel() videodeck.TVChannel {
	out := videodeck.TVChannel{ID: textOf(c.ID), Name: textOf(c.Name), Country: textOf(c.Country)}
	for _, name := range c.Also {
		out.Also = append(out.Also, textOf(name))
	}
	err := json.Unmarshal(c.Categories, &out.Kinds)
	out.Adult = err != nil || !strings.HasPrefix(string(c.Categories), "[") || string(c.NSFW) != "false"
	return out
}

func textOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// televisionPick puts the stations the controls let on on the dial, and the
// countries and the kinds there are on their knobs. Called with r.mu held.
func (r *Rack) televisionPick() {
	v := &r.television
	v.stale = false
	if len(v.list) == 0 {
		return
	}
	all := r.value(videoAll) == "1"
	if key := r.value(videoCountry) + strconv.FormatBool(all); key != v.placed {
		r.televisionPlaces(all)
		v.placed = r.value(videoCountry) + strconv.FormatBool(all)
	}
	find := r.value(videoFind)
	if mediaaddress.Recognized(find) {
		find = ""
	}
	v.shown = videodeck.TVStations(v.list, videodeck.TVPick{Country: r.value(videoCountry), Kind: r.value(videoKindOf), Find: find, All: all})
	if v.at >= len(v.shown) || v.shown[v.at].URL != v.station.URL {
		v.at = max(slices.IndexFunc(v.shown, func(s videodeck.TVStation) bool { return s.URL == v.station.URL && s.URL != "" }), 0)
	}
	r.televisionTuneFill()
}

// televisionTuneFill puts what TUNE stands on on it: the stations, the videos or the
// patterns have one knob.
func (r *Rack) televisionTuneFill() {
	v := &r.television
	labels := make([]string, 0, len(v.shown))
	for _, s := range v.shown {
		labels = append(labels, s.Name+"  "+cmp.Or(strings.Join(s.Kinds, " "), "TV"))
	}
	r.videoTuneFill(labels, v.at)
}

// televisionPlaces fills COUNTRY and KIND.
func (r *Rack) televisionPlaces(all bool) {
	v := &r.television
	places := videodeck.TVCountries(v.list, all)
	slices.SortStableFunc(places, func(x, y videodeck.TVPlace) int {
		if x.Name == videodeck.TVUnlisted || y.Name == videodeck.TVUnlisted {
			return 0
		}
		return strings.Compare(v.names[x.Name], v.names[y.Name])
	})
	fill := func(id, label, title, captured, home string, places []videodeck.TVPlace, name func(string) string) {
		values, labels := []string{""}, []string{"all"}
		for _, p := range places {
			values, labels = append(values, p.Name), append(labels, name(p.Name))
		}
		value := r.value(id)
		if !slices.Contains(values, value) {
			value = home
		}
		r.receiverKnob("Video", id, label, title, values, labels, value, captured)
	}
	fill(videoCountry, "country", "Country", radioCountryCode, radioCountryCode, places, func(code string) string {
		if code == videodeck.TVUnlisted {
			return "none"
		}
		return radiobrowser.ShortName(v.names[code], code, receiverKnobChars)
	})
	fill(videoKindOf, "kind", "Kind", "", "", videodeck.TVKinds(v.list, r.value(videoCountry), all), func(kind string) string { return kind })
}

// televisionSet puts control id of the bay into TV, and reports whether that is all
// there is to do. Called with r.mu and the sound's lock held.
func (r *Rack) televisionSet(id string) (more [][2]string, done bool) {
	if r.tuner.player == nil {
		return nil, false
	}
	v, b := &r.television, &r.sound.tv
	onTV := r.value(videoBand) == videodeck.BandTV
	switch id {
	case videoBand:
		if onTV {
			r.televisionAsk()
		}
		v.stale, v.told = true, ""
	case videoCountry, videoKindOf:
		v.stale, v.told = true, ""
	case videoAll:
		if r.value(id) != "1" && v.station.Asked {
			b.stop()
			v.station = videodeck.TVStation{}
		}
		v.stale = true
	case videoTune:
		if !onTV {
			return nil, false
		}
		if i, err := strconv.Atoi(r.value(id)); err == nil && i <= len(v.shown) {
			v.dead.Fresh()
			v.way = 1
			r.televisionTune(i-1, false)
		}
	case videoSound:
		b.mute = r.value(id) != "1"
		if b.playing() && !b.mute {
			r.radioQuiet()
		}
		return nil, false
	case videoPower:
		if r.value(id) != "1" {
			b.stop()
			return nil, false
		}
		if b.playing() {
			return nil, true
		}
		if !onTV || r.sound.unpowered {
			return nil, onTV
		}
		if err := r.stationsMissing(); err != nil || len(v.shown) == 0 {
			return [][2]string{{id, "0"}}, true
		}
		v.dead.Fresh()
		v.way = 1
		if !r.televisionStep(r.televisionStood(), 1) {
			return [][2]string{{id, "0"}}, true
		}
	default:
		return nil, false
	}
	return nil, true
}

// televisionStood is where TUNE stands.
func (r *Rack) televisionStood() int {
	i, _ := strconv.Atoi(r.value(videoTune)) //nolint:errcheck // 0 is none
	return max(i-1, 0)
}

// televisionStep puts on the first station from at, going by way, that is not one to
// be passed over, and reports whether there was one.
func (r *Rack) televisionStep(at, way int) bool {
	v := &r.television
	next, ok := v.dead.Next(at, way, len(v.shown), time.Now(), func(i int) string { return v.shown[i].URL })
	if ok {
		r.televisionTune(next, true)
	}
	return ok
}

// televisionTune puts station i on, now or once the knob rests. Called with r.mu and
// the sound's lock held.
func (r *Rack) televisionTune(i int, now bool) {
	r.television.at = i
	r.televisionPlay(r.television.shown[i], now)
}

func (r *Rack) televisionPlay(s videodeck.TVStation, now bool) {
	v, b := &r.television, &r.sound.tv
	v.station, v.seen, v.told = s, false, ""
	if r.sound.unpowered {
		return
	}
	if r.stationsMissing() != nil {
		b.stop()
		return
	}
	r.sound.video.stop()
	r.videoTestStop()
	r.insideStop()
	b.failed = nil
	if now {
		b.stationStart(s.URL)
	} else {
		b.stationTune(s.URL, r.sound.nowMS())
	}
	if b.mute = r.value(videoSound) != "1"; !b.mute {
		r.radioQuiet()
	}
}

// radioQuiet takes the Radio off air for a video with its sound on.
func (r *Rack) radioQuiet() {
	r.sound.songs.stop()
	r.sound.stations.stop()
}

// televisionSync goes on to another station from one that gives no picture, and has
// the camera read the one that is on. Called with r.mu held, once a frame.
func (r *Rack) televisionSync() (on bool) {
	v, s := &r.television, r.sound
	if v.stale && r.value(videoBand) == videodeck.BandTV {
		r.televisionPick()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b := &s.tv
	b.rest(s.nowMS())
	if v.playing != nil && r.videoIn.camera && r.value(CameraSwitch) == "0" {
		b.stop() // by a hand on CAM
	}
	st := b.station()
	if st != nil {
		b.stationNext(s.nowMS())
		st = b.station()
	}
	seen := st != nil && st.Frame() != nil
	if seen && !v.seen {
		v.seen = true
		v.dead.Played(v.station.URL)
	}
	if b.over {
		r.televisionPass(b.failed)
		st = nil
	}
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	if v.playing = nil; seen {
		v.playing = st
	}
	return b.playing()
}

// televisionPass goes on from the station on, which failed because of why, to the
// next one that may give a picture. An address is alone.
func (r *Rack) televisionPass(why error) {
	v, b := &r.television, &r.sound.tv
	b.stop()
	b.over = false
	if len(v.shown) == 0 || v.at >= len(v.shown) || v.shown[v.at].URL != v.station.URL || r.value(videoBand) != videodeck.BandTV {
		v.told = why.Error()
		return
	}
	pass := v.dead.Refused
	var stopped interface{ Refused() bool }
	if errors.As(why, &stopped) && !stopped.Refused() {
		pass = v.dead.Late
	}
	if way := cmp.Or(v.way, 1); !pass(v.station.URL, time.Now()) || !r.televisionStep(v.at+way, way) {
		v.told = "none of these gives a picture"
	}
}

// televisionPress is key id of the bay pressed, and whether it is one of TV's or of
// an address. Called with r.mu held.
func (r *Rack) televisionPress(id string) bool {
	if r.tuner.player == nil {
		return false
	}
	v, s := &r.television, r.sound
	by := map[string]int{"video-prev": -1, "video-next": 1, videoTune + "-prev": -1, videoTune + "-next": 1}[id]
	switch {
	case id == videoSearch:
		r.televisionFind()
		return true
	case id == videoTune+"-power":
		on := map[string]string{"1": "0"}[r.value(videoPower)]
		_ = r.set(videoPower, cmp.Or(on, "1")) //nolint:errcheck // the switch is the rack's own
		return true
	case by == 0:
		return false
	case r.value(videoBand) != videodeck.BandTV:
		return strings.HasPrefix(id, videoTune) && r.videoPress(map[int]string{-1: "video-prev", 1: "video-next"}[by])
	case len(v.shown) == 0:
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v.dead.Fresh()
	v.way = by
	at := r.televisionStood()
	if s.tv.playing() {
		at = v.at
	}
	r.televisionStep(at+by, by)
	return true
}

// televisionFind is the bay's FIND asked for: an address is played, words are looked
// for among the stations, or on HOST in the names of the videos.
func (r *Rack) televisionFind() {
	v, s, text := &r.television, r.sound, strings.TrimSpace(r.value(videoFind))
	v.told = ""
	if mediaaddress.Recognized(text) {
		at, trouble := mediaaddress.Read(text)
		if !trouble.None() {
			v.told = trouble.Short
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		r.televisionPlay(videodeck.TVStation{Name: at.Name(), URL: at.String()}, true)
		return
	}
	if r.value(videoBand) == videodeck.BandTV {
		v.stale = true
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if band := r.value(videoBand); videoListed(band) {
		r.videoListTake(band)
	}
	names := s.video.names
	for i := range names {
		at := (s.video.at + 1 + i) % len(names)
		if text != "" && videoListed(r.value(videoBand)) && strings.Contains(strings.ToLower(names[at]), strings.ToLower(text)) {
			s.tv.stop()
			r.videoStart(func() { s.video.start(at, 0) })
			return
		}
	}
	v.told = "nothing by that name here"
}

// televisionSaid is what the bay says of TV: the name, the status and the note under
// it, whether its lamp is lit, and whether TV has the bay at all.
func (r *Rack) televisionSaid() (title, said, note string, lit, has bool) {
	v, s := &r.television, r.sound
	onTV := r.value(videoBand) == videodeck.BandTV
	s.mu.Lock()
	defer s.mu.Unlock()
	b := &s.tv
	if !b.playing() {
		if v.told != "" {
			return "", v.told, "", false, true
		}
		return "", r.televisionIdle(), "", false, onTV
	}
	size := func(f *videoin.Frame) string {
		if f == nil {
			return ""
		}
		return fmt.Sprintf(" %dx%d", f.W, f.H)
	}
	on := cmp.Or(strings.Join(v.station.Kinds, " "), "TV")
	if st := b.station(); st != nil {
		on += size(st.Frame())
	}
	said, lit = b.stationSaid(on)
	if b.mute && (s.stations.playing() || s.songs.playing()) {
		note = "the Radio has the sound"
	}
	return v.station.Name, said, note, lit || b.failed == nil && lampBlink(s.now()), true
}

// televisionIdle is what TV says with nothing on.
func (r *Rack) televisionIdle() string {
	v := &r.television
	switch {
	case r.tuner.player == nil:
		return stationsNone
	case r.tuner.missing != nil:
		return r.tuner.missing.Error()
	case v.trouble != "":
		return v.trouble
	case len(v.list) == 0:
		return "reading the list"
	case len(v.shown) == 0:
		return "no station like that here"
	}
	return "off"
}
