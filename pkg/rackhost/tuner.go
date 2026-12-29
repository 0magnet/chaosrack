package rackhost

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// The Radio's stations on this rack: the bands FM, AM and NET as the directory has
// them for the COUNTRY, the AREA and what FIND says (pkg/attractor radio_js.go).

// The Radio's controls and keys that only stations have a use for.
const (
	radioCountry = "radio-country"
	radioArea    = "radio-state"
	radioFind    = "radio-find"
	radioMemory  = "radio-mem"
	radioPreset  = "radio-preset-"
)

// radioPresets is how many preset keys there are, and radioPresetsKey what the
// stations on them are stored under.
const (
	radioPresets    = 6
	radioPresetsKey = "radio-presets.json"
)

// The least stations a country and an area have to be on the knobs, as the page's.
const (
	countryLeast = 20
	areaLeast    = 3
)

// placesKept is how long the directory's lists of places are used again.
const placesKept = 24 * time.Hour

// radioTuner is the Radio's search and what it found.
type radioTuner struct {
	player  StationPlayer
	missing error
	// ctx is that of RadioLookup, once the directory may be asked.
	ctx   context.Context //nolint:containedctx // a knob turned later asks under it
	fetch func(ctx context.Context, path string) ([]byte, error)
	// get asks the web, nil until StationsSet: a page that can play none then
	// leaves the web client out of its download.
	get   func(ctx context.Context, address string) ([]byte, error)
	names map[string]string // the countries', by code
	found []radiobrowser.Station
	// playing is where on the dial the station on air is, or the one TUNE stands
	// on with none, and onAir the station itself.
	playing int
	onAir   radiobrowser.Station
	// searching is a search under way, and again that what it is for has changed.
	searching, again bool
	dropped          bool   // what it finds is not wanted any more
	trouble          string // why there are no stations
	asked            int    // counts the pages asked for and what else was chosen
	// stale is that BAND was turned and the dial is still the one before.
	stale   bool
	counted int // the starts before the station on air, -1 once the directory is told of it
	// presets are the stations on the keys, once read, keys and memory (from 1)
	// their items, and storing that MEM is down.
	presets []radiobrowser.Station
	keys    [radioPresets]int
	memory  int
	storing bool
	lit     string // what the keys were last drawn from
}

// tunerKnobs puts the knobs and FIND of the Radio in the hand.
func (r *Rack) tunerKnobs() {
	var bands []string
	for _, b := range radioBands {
		bands = append(bands, b.String())
	}
	r.receiverKnob("Radio", radioBand, "band", "Band", bands, nil, r.radio.band.String(), bands[0])
	r.receiverKnob("Radio", radioCountry, "country", "Country", []string{radioCountryCode}, []string{radioCountryCode}, radioCountryCode, radioCountryCode)
	r.receiverKnob("Radio", radioArea, "area", "Area", []string{""}, []string{"all"}, "", "")
	r.findField("Radio", radioFind)
	r.tunerDial()
}

// tunerLook asks the directory where there are stations, and then for those of the
// first place. No lock is held.
func (r *Rack) tunerLook(ctx context.Context) error {
	r.mu.Lock()
	r.tuner.ctx = ctx
	r.mu.Unlock()
	b, err := r.placesFetch(ctx, radiobrowser.CountriesPath())
	if err != nil {
		r.mu.Lock()
		r.tuner.trouble = "no directory"
		r.mu.Unlock()
		return err
	}
	places, err := radiobrowser.Places(b, countryLeast)
	if err != nil {
		return err
	}
	codes, labels, names := []string{}, []string{}, map[string]string{}
	for _, p := range places {
		codes, labels = append(codes, p.Code), append(labels, radiobrowser.ShortName(p.Name, p.Code, receiverKnobChars))
		names[p.Code] = p.Name
	}
	r.mu.Lock()
	r.tuner.names = names
	if _, ok := names[r.value(radioCountry)]; ok {
		r.receiverKnob("Radio", radioCountry, "country", "Country", codes, labels, r.value(radioCountry), radioCountryCode)
	}
	r.mu.Unlock()
	r.areasLook(ctx)
	r.mu.Lock()
	r.tunerSearch()
	r.mu.Unlock()
	return nil
}

// areasLook puts the areas of the country chosen on AREA. No lock is held.
func (r *Rack) areasLook(ctx context.Context) {
	r.mu.Lock()
	code := r.value(radioCountry)
	name := r.tuner.names[code]
	r.mu.Unlock()
	values, labels := []string{""}, []string{"all"}
	if b, err := r.placesFetch(ctx, radiobrowser.StatesPath(name)); err == nil && name != "" {
		if places, err := radiobrowser.Places(b, areaLeast); err == nil {
			for _, p := range places {
				values, labels = append(values, p.Name), append(labels, radiobrowser.ShortName(p.Name, "", receiverKnobChars))
			}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.value(radioCountry) == code {
		r.receiverKnob("Radio", radioArea, "area", "Area", values, labels, r.value(radioArea), "")
	}
}

// placesFetch is the directory's list of places at path, from the store where it was
// asked for within a day.
func (r *Rack) placesFetch(ctx context.Context, path string) ([]byte, error) {
	r.mu.Lock()
	store := r.store
	r.mu.Unlock()
	key := "radio-places-" + strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			return c
		}
		return '-'
	}, path)
	key = key[:min(len(key), 120)]
	if store != nil {
		if kept, ok := store.Load(key); ok {
			at, body, _ := strings.Cut(kept, "\n")
			if sec, err := strconv.ParseInt(at, 10, 64); err == nil && time.Since(time.Unix(sec, 0)) < placesKept {
				return []byte(body), nil
			}
		}
	}
	b, err := r.directoryFetch(ctx, path)
	if err == nil && store != nil {
		store.Save(key, strconv.FormatInt(time.Now().Unix(), 10)+"\n"+string(b))
	}
	return b, err
}

func (r *Rack) directoryFetch(ctx context.Context, path string) ([]byte, error) {
	if r.tuner.fetch != nil {
		return r.tuner.fetch(ctx, path)
	}
	if r.tuner.get == nil {
		return nil, errors.New(stationsNone)
	}
	return radioFetch(ctx, r.tuner.get, path)
}

// tunerContext is what a search goes on under. Called with r.mu held.
func (r *Rack) tunerContext() context.Context {
	if r.tuner.ctx != nil {
		return r.tuner.ctx
	}
	return context.Background()
}

// tunerSearch looks for the stations the knobs and FIND say, once the search under
// way is over if there is one. Called with r.mu held.
func (r *Rack) tunerSearch() {
	t := &r.tuner
	if t.searching {
		t.again = true
		return
	}
	t.searching, t.trouble = true, ""
	q := radiobrowser.Query{CountryCode: r.value(radioCountry), State: r.value(radioArea), Limit: 200}
	find := strings.TrimSpace(r.value(radioFind))
	if mediaaddress.Recognized(find) {
		find = "" // an address is told to no search
	}
	ctx := r.tunerContext()
	go func() {
		q.Name = find
		found, err := r.stationsFetch(ctx, q)
		if err == nil && len(found) == 0 && find != "" {
			q.Name, q.Tag = "", strings.ToLower(find)
			found, err = r.stationsFetch(ctx, q)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		t.searching = false
		dropped := t.dropped && !t.again
		t.dropped = false
		switch {
		case dropped: // an address was put on the dial meanwhile
		case t.again:
			t.again = false
			r.tunerSearch()
		case err != nil:
			t.trouble = "no directory"
		default:
			r.tunerFound(radiobrowser.DialOrder(found))
		}
	}()
}

// stationsFetch are the stations of q that this rack plays.
func (r *Rack) stationsFetch(ctx context.Context, q radiobrowser.Query) ([]radiobrowser.Station, error) {
	b, err := r.directoryFetch(ctx, radiobrowser.SearchPath(q))
	if err != nil {
		return nil, err
	}
	ss, err := radiobrowser.Stations(b)
	return radiobrowser.Playable(ss, radiobrowser.Page{HLS: true}), err
}

// tunerFound puts found on the dial: on the band of the station on air if it is
// among them, else on the one BAND is at if it has any, else on the first that has.
func (r *Rack) tunerFound(found []radiobrowser.Station) {
	t := &r.tuner
	t.found = found
	band := r.radio.band
	if band == radiobrowser.BandFile {
		return
	}
	if on := r.stationIndex(found); on >= 0 {
		band = radiobrowser.BandOf(found[on])
	} else if len(radiobrowser.DialBand(found, band)) == 0 {
		band = radioBandFirst(found)
	}
	r.radio.showing = true
	_ = r.set(radioBand, band.String()) //nolint:errcheck // a position it has
	r.radio.showing = false
	r.radio.band = band
	r.tunerDial()
}

// radioBandFirst is the first band with some of found, FM with none.
func radioBandFirst(found []radiobrowser.Station) radiobrowser.Band {
	for _, b := range radioBands {
		if len(radiobrowser.DialBand(found, b)) > 0 {
			return b
		}
	}
	return radiobrowser.BandFM
}

// stationIndex is where the station on air is among stations, or -1.
func (r *Rack) stationIndex(stations []radiobrowser.Station) int {
	s := r.sound
	s.mu.Lock()
	on := s.stations.playing()
	s.mu.Unlock()
	for i := range stations {
		if on && stations[i].URL == r.tuner.onAir.URL {
			return i
		}
	}
	return -1
}

// tunerDial puts the stations of the band, or the songs, on TUNE and on the dial.
// Called with r.mu held, and not the sound's lock.
func (r *Rack) tunerDial() {
	t, rs := &r.tuner, &r.radio
	t.stale = false
	rs.filing = rs.band == radiobrowser.BandFile
	rs.shown, rs.needle = "", ""
	var names []string
	at := 0
	if rs.filing {
		s := r.sound
		s.mu.Lock()
		names, at = append(names, s.songs.names...), s.songs.at
		s.mu.Unlock()
	} else {
		rs.stations = radiobrowser.DialBand(t.found, rs.band)
		t.playing = r.stationIndex(rs.stations)
		for _, s := range rs.stations {
			names = append(names, radiobrowser.Label(s))
		}
		at = max(t.playing, 0)
	}
	options := make([]string, max(len(names), 1))
	for i := range options {
		options[i] = strconv.Itoa(i + 1)
	}
	if len(names) == 0 {
		names = []string{""}
	}
	r.receiverKnob("Radio", radioTune, "tune", "Tune", options, names, options[min(at, len(options)-1)], "1")
	r.receiverKnobText("Radio", "band", rs.band.String())
}

// tunerBandSet puts the band BAND was turned to on the dial.
func (r *Rack) tunerBandSet() {
	if r.tuner.stale {
		r.tunerDial()
	}
}

// tunerDialed is what TUNE's display says for station i of the dial.
func (r *Rack) tunerDialed(i int) string {
	if i < 0 || i >= len(r.radio.stations) {
		return ""
	}
	s := r.radio.stations[i]
	if s.Track {
		return strconv.Itoa(i + 1)
	}
	if b, f := radiobrowser.Frequency(s.Name); b != radiobrowser.BandNet {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return radiobrowser.DialName(s.Name)
}

// tunerSet puts control id of the Radio into the tuner, and reports whether that is
// all there is to do: the songs have the rest. Called with r.mu and the sound's lock
// held.
func (r *Rack) tunerSet(id string) (more [][2]string, done bool) {
	t, st := &r.tuner, &r.sound.stations
	switch id {
	case radioBand:
		for _, b := range radioBands {
			if b.String() == r.value(id) {
				r.radio.band, t.stale = b, true
			}
		}
		return nil, true
	case radioCountry:
		if r.value(radioArea) != "" {
			more = [][2]string{{radioArea, ""}}
		}
		ctx := r.tunerContext()
		go func() {
			r.areasLook(ctx)
			r.mu.Lock()
			defer r.mu.Unlock()
			r.tunerSearch()
		}()
		return more, true
	case radioArea:
		r.tunerSearch()
		return nil, true
	case radioTune:
		if r.radio.filing || r.radio.band == radiobrowser.BandFile {
			return nil, false
		}
		if i, err := strconv.Atoi(r.value(id)); err == nil && i <= len(r.radio.stations) {
			t.playing = i - 1
			r.tunerTune(r.radio.stations[i-1], false)
		}
		return nil, true
	case radioPower:
		if r.value(id) != "1" {
			st.stop()
			return nil, false // the song too
		}
		if r.radio.band == radiobrowser.BandFile || st.playing() || r.sound.songs.playing() {
			return nil, false
		}
		if r.sound.unpowered {
			return nil, true
		}
		if err := r.stationsMissing(); err != nil {
			r.radioTell(err.Error())
			return [][2]string{{id, "0"}}, true
		}
		if t.onAir.URL == "" {
			i, _ := strconv.Atoi(r.value(radioTune)) //nolint:errcheck // 0 is none
			if i < 1 || i > len(r.radio.stations) {
				return [][2]string{{id, "0"}}, true
			}
			t.playing, t.onAir = i-1, r.radio.stations[i-1]
		}
		r.tunerTune(t.onAir, true)
		return nil, true
	case radioPos:
		return nil, st.playing()
	}
	return nil, false
}

// tunerTune puts station s on air, now or once the knob rests. Called with r.mu and
// the sound's lock held.
func (r *Rack) tunerTune(s radiobrowser.Station, now bool) {
	t, b := &r.tuner, &r.sound.stations
	t.onAir = s
	t.asked++
	if r.sound.unpowered {
		return // on the air as the power comes
	}
	if err := r.stationsMissing(); err != nil {
		b.stop()
		r.radioTell(err.Error())
		return
	}
	r.videoQuiet()
	r.sound.songs.stop()
	b.failed, t.counted = nil, b.starts
	if now {
		b.stationStart(s.URL)
	} else {
		b.stationTune(s.URL, r.sound.nowMS())
	}
}

// tunerPress is key id of the Radio pressed with a tuner in the rack, and whether it
// was one of the stations'. Called with r.mu held.
func (r *Rack) tunerPress(id string) bool {
	t := &r.tuner
	switch id {
	case radioSearch:
		r.tunerFind()
		return true
	case radioMemory:
		s := r.sound
		s.mu.Lock()
		t.storing = !t.storing && s.stations.playing()
		s.mu.Unlock()
		return true
	case radioTune + "-power":
		on := map[string]string{"1": "0"}[r.value(radioPower)]
		_ = r.set(radioPower, cmp.Or(on, "1")) //nolint:errcheck // the switch is the rack's own
		return true
	}
	if key, ok := strings.CutPrefix(id, radioPreset); ok {
		if i, err := strconv.Atoi(key); err == nil && i >= 1 && i <= radioPresets {
			r.presetPress(i - 1)
		}
		return true
	}
	by := map[string]int{radioPrev: -1, radioNext: 1, radioTune + "-prev": -1, radioTune + "-next": 1}[id]
	if by == 0 || r.radio.filing || len(r.radio.stations) == 0 {
		return false
	}
	r.stationsStep(by)
	return true
}

// stationsStep seeks the station by along from the one on air, round the dial.
func (r *Rack) stationsStep(by int) {
	t, n := &r.tuner, len(r.radio.stations)
	i := t.playing + by
	if t.playing < 0 {
		i = min(by, 0)
	}
	t.playing = (i%n + n) % n
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	r.tunerTune(r.radio.stations[t.playing], true)
}

// tunerFind is FIND asked for: an address is put on air, and else a name or a genre
// looked for.
func (r *Rack) tunerFind() {
	text := strings.TrimSpace(r.value(radioFind))
	if !mediaaddress.Recognized(text) {
		if r.radio.band == radiobrowser.BandFile {
			_ = r.set(radioBand, radiobrowser.BandFM.String()) //nolint:errcheck // a position it has
		}
		r.tunerSearch()
		return
	}
	at, trouble := mediaaddress.Read(text)
	if !trouble.None() {
		r.radioTell(trouble.Short)
		return
	}
	if !at.Page() {
		r.addressesDial([]radiobrowser.Station{{Name: at.Name(), URL: at.String()}})
		return
	}
	r.tuner.asked++
	asked, ctx := r.tuner.asked, r.tunerContext()
	r.radioTell("asking " + at.Name())
	go func() {
		tracks, err := r.tuner.player.Tracks(ctx, at.String())
		r.mu.Lock()
		defer r.mu.Unlock()
		if asked != r.tuner.asked {
			return // something else was chosen meanwhile
		}
		r.radio.toldUntil = time.Time{}
		if err != nil {
			r.radioTell(err.Error())
			return
		}
		if len(tracks) == 0 {
			tracks = []StationTrack{{at.Name(), at.String()}}
		}
		stations := make([]radiobrowser.Station, len(tracks))
		for i, track := range tracks {
			stations[i] = radiobrowser.Station{Name: cmp.Or(track.Title, at.Name()), URL: track.Address, Track: true}
		}
		r.addressesDial(stations)
	}()
}

// addressesDial puts stations, which are addresses, on the dial in place of what a
// search found, and the first of them on air.
func (r *Rack) addressesDial(stations []radiobrowser.Station) {
	t := &r.tuner
	if t.searching {
		t.dropped = true
	}
	t.found = stations
	band := radiobrowser.BandOf(stations[0])
	r.radio.showing = true
	_ = r.set(radioBand, band.String()) //nolint:errcheck // a position it has
	r.radio.showing = false
	r.radio.band = band
	r.tunerDial()
	t.playing = 0
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	r.tunerTune(stations[0], true)
}

// trackNext plays what follows on the dial once the track before has ended.
func (r *Rack) trackNext() {
	t, s := &r.tuner, r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stations.finished {
		return
	}
	s.stations.finished = false
	if next := t.playing + 1; t.onAir.Track && t.playing >= 0 && !r.radio.filing && next < len(r.radio.stations) {
		t.playing = next
		r.tunerTune(r.radio.stations[next], true)
	}
}

// presetsRead reads the stations on the keys, once.
func (r *Rack) presetsRead() []radiobrowser.Station {
	t := &r.tuner
	if t.presets != nil {
		return t.presets
	}
	t.presets = make([]radiobrowser.Station, radioPresets)
	if r.store != nil {
		var kept []radiobrowser.Station
		if text, ok := r.store.Load(radioPresetsKey); ok && json.Unmarshal([]byte(text), &kept) == nil {
			copy(t.presets, kept)
		}
	}
	return t.presets
}

// presetPress is preset key i: after MEM it stores the station on air, and else puts
// its own on.
func (r *Rack) presetPress(i int) {
	t := &r.tuner
	presets := r.presetsRead()
	if t.storing {
		t.storing = false
		presets[i] = t.onAir
		if b, err := json.Marshal(presets); err == nil && r.store != nil {
			r.store.Save(radioPresetsKey, string(b))
		}
		return
	}
	if presets[i].URL == "" {
		r.radioTell("empty: MEM, then this key, stores the station on air here")
		return
	}
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	r.tunerTune(presets[i], true)
	t.playing = -1
	for k, d := range r.radio.stations {
		if d.URL == presets[i].URL && !r.radio.filing {
			t.playing = k
		}
	}
}

// presetsShow holds down the key of the station on air, and MEM while it is.
func (r *Rack) presetsShow(on bool) {
	t := &r.tuner
	presets := r.presetsRead()
	lit := fmt.Sprint(t.storing, on, t.onAir.URL)
	if t.memory == 0 || lit == t.lit {
		return
	}
	t.lit = lit
	draw := func(i int, down, full bool) {
		if i < 0 {
			return
		}
		it, ok := r.mx.base[i]
		if !ok {
			return
		}
		var like *rackpic.Item
		if full {
			like = r.mx.tabUp
		}
		if down {
			like = r.mx.tabDown
		}
		r.setItemAlways(i, itemShown(&it, like))
	}
	draw(t.memory-1, t.storing, false)
	for k, i := range t.keys {
		draw(i, on && presets[k].URL != "" && presets[k].URL == t.onAir.URL, presets[k].URL != "")
	}
}

// showStations writes how the station on air or on the dial is doing on the Radio.
// Called with r.mu held, each time the panel looks.
func (r *Rack) showStations() {
	r.trackNext()
	t, rs, s := &r.tuner, &r.radio, r.sound
	now := s.now()
	s.mu.Lock()
	b := &s.stations
	b.rest(s.nowMS())
	on := b.playing()
	said, lit := b.stationSaid(strings.TrimSpace("on air " + radiobrowser.Format(t.onAir)))
	waits := on && b.failed == nil && !lit
	starts, note := b.starts, ""
	if st := b.station(); st != nil {
		note = st.Title()
	}
	song, songs := s.songs.playing(), len(s.songs.names)
	s.mu.Unlock()
	if song { // it goes on under another band's dial
		return
	}
	if on && b.on && t.counted >= 0 && starts > t.counted && t.onAir.UUID != "" {
		t.counted = -1
		r.stationCount(t.onAir.UUID)
	}
	name := t.onAir.Name
	if !on {
		said, note, name = r.tunerIdle(), "", ""
	}
	if now.Before(rs.toldUntil) {
		said = rs.told
	}
	rs.showing = true
	if power := map[bool]string{true: "1", false: "0"}[on]; r.value(radioPower) != power {
		_ = r.set(radioPower, power) //nolint:errcheck // the switch is the rack's own
	}
	if !rs.filing && t.playing >= 0 {
		_ = r.set(radioTune, strconv.Itoa(t.playing+1)) //nolint:errcheck // the knob is the rack's own
	}
	rs.showing = false
	count := len(rs.stations)
	at, _ := strconv.Atoi(r.value(radioTune)) //nolint:errcheck // 0 is none
	if shown := fmt.Sprint(on, at, count, name, said, note); shown != rs.shown {
		rs.shown = shown
		r.receiverSay(receiverRadio, attractor.ReceiverNameChars, name)
		r.receiverTell(receiverRadio, said, note)
		if !rs.filing {
			r.receiverKnobText("Radio", "tune", r.tunerDialed(at-1))
			r.receiverCount("Radio", count)
		} else {
			r.receiverCount("Radio", songs)
		}
	}
	lit = lit && on || waits && lampBlink(now)
	needle := -1
	if on && !rs.filing {
		needle = t.playing
	}
	if drawn := fmt.Sprint(lit, needle, count, rs.band); drawn != rs.needle {
		rs.needle = drawn
		r.receiverLamp("Radio", lit)
		if !rs.filing {
			r.radioDial(r.stationsLayout(), needle, on)
		} else {
			r.radioDial(radiobrowser.DialSongs(songs, radiobrowser.DialLabelGap), -1, false)
		}
	}
	r.presetsShow(on)
}

// stationsLayout is the dial of the stations on it: tracks are numbered as songs are.
func (r *Rack) stationsLayout() radiobrowser.Dial {
	if ss := r.radio.stations; len(ss) > 0 && ss[0].Track {
		d := radiobrowser.DialSongs(len(ss), radiobrowser.DialLabelGap)
		d.Spans[0].Band = radiobrowser.BandNet
		return d
	}
	return radiobrowser.DialLayout(r.radio.stations, radiobrowser.DialLabelGap)
}

// tunerIdle is what the status line says with no station on.
func (r *Rack) tunerIdle() string {
	t := &r.tuner
	switch {
	case t.missing != nil:
		return t.missing.Error()
	case t.searching:
		return "searching"
	case t.trouble != "":
		return t.trouble
	case len(t.found) == 0:
		return "no stations"
	case len(r.radio.stations) == 0:
		return "no " + r.radio.band.String() + " stations"
	}
	return "off"
}

// stationCount tells the directory that its station uuid is played, once, as the
// page does.
func (r *Rack) stationCount(uuid string) {
	ctx := r.tunerContext()
	fetch := r.tuner.fetch
	if get := r.tuner.get; fetch == nil && get != nil {
		fetch = func(ctx context.Context, path string) ([]byte, error) {
			return get(ctx, radiobrowser.Servers[0]+path)
		}
	}
	if fetch == nil {
		return
	}
	go fetch(ctx, radiobrowser.ClickPath(uuid)) //nolint:errcheck // uncounted, which costs the listener nothing
}

// dialAct is a hand on the dial's own face: a press tunes to the station nearest to
// it and the wheel by one, up as it turns up. Called with r.mu held.
func (r *Rack) dialAct(x, y float64, kind string, delta float64) bool {
	i := r.itemNamed("The dial — the band")
	if r.tuner.player == nil || i < 0 || kind != "click" && kind != "wheel" {
		return false
	}
	box := *r.pic.Items[i]
	if x < box.X || x > box.X+box.W || y < box.Y || y > box.Y+box.H {
		return false
	}
	c, ok := r.byID[radioTune]
	if !ok {
		return false
	}
	n := len(r.ctls[c].Options)
	at, _ := strconv.Atoi(r.value(radioTune)) //nolint:errcheck // 0 is none
	if kind == "wheel" {
		if delta < 0 {
			at++
		} else {
			at--
		}
	} else {
		d := r.stationsLayout()
		if r.radio.filing {
			d = radiobrowser.DialSongs(n, radiobrowser.DialLabelGap)
		}
		top, bottom := box.Y+radioScale*(1+radioMarksTop), box.Y+box.H-radioScale*(1+radioMarksBottom)
		at = radiobrowser.DialNearest(d.At, (bottom-y)/(bottom-top)) + 1
	}
	if at < 1 || at > n {
		return true
	}
	_ = r.set(radioTune, strconv.Itoa(at)) //nolint:errcheck // a position it has
	return true
}
