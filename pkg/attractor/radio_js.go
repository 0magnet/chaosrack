//go:build js && wasm

package attractor

import (
	"fmt"
	"html"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/scene"
)

// radioTuner is the Radio module: stations from the Radio Browser directory,
// played into the rack in place of the capture.
type radioTuner struct {
	country, state, find, search, list, count, now, status js.Value

	stations []radiobrowser.Station
	playing  int // index into stations, -1 for none
	onAir    radiobrowser.Station
	placed   bool // the countries and states have been asked for
	busy     bool // a search is out
	again    bool // the lists changed while it was, so search once more
	// linked is the station a link named, by directory id, until the module
	// is wired and can put it on air; wired says it is.
	linked string
	wired  bool
}

var radio = radioTuner{playing: -1}

// The storage keys for where the last search looked.
const (
	radioCountryKey = "wasmstuff-radio-country"
	radioStateKey   = "wasmstuff-radio-state"
)

// wireRadioModule finds the module and wires it. Called once from Run. The
// directory is a donated service, so nothing is asked of it until the module
// is in view, or at once on the audio rack, where the Radio is the point.
func (r *radioTuner) wireRadioModule() {
	byID := func(id string) js.Value { return dom.Doc.Call("getElementById", id) }
	mod := byID("radio-module")
	if !mod.Truthy() {
		return
	}
	r.country, r.state, r.find = byID("radio-country"), byID("radio-state"), byID("radio-find")
	r.search, r.list, r.count = byID("radio-search"), byID("radio-list"), byID("radio-count")
	r.now, r.status = byID("radio-now"), byID("radio-status")
	r.placesWhenSeen(mod)
	dom.On(r.country, "change", func(js.Value, []js.Value) any {
		lsSet(radioCountryKey, r.country.Get("value").String())
		lsSet(radioStateKey, "")
		go func() { r.loadStates(""); r.lookup() }()
		return nil
	})
	dom.On(r.state, "change", func(js.Value, []js.Value) any {
		lsSet(radioStateKey, r.state.Get("value").String())
		go r.lookup()
		return nil
	})
	dom.On(r.search, "click", func(js.Value, []js.Value) any { go r.lookup(); return nil })
	dom.On(r.find, "keydown", func(_ js.Value, a []js.Value) any {
		if len(a) > 0 && a[0].Get("key").String() == "Enter" {
			go r.lookup()
		}
		return nil
	})
	dom.On(r.list, "change", func(js.Value, []js.Value) any {
		if i, err := strconv.Atoi(r.list.Get("value").String()); err == nil {
			r.play(i)
		}
		return nil
	})
	dom.On(byID("radio-prev"), "click", func(js.Value, []js.Value) any { r.step(-1); return nil })
	dom.On(byID("radio-next"), "click", func(js.Value, []js.Value) any { r.step(1); return nil })
	dom.On(byID("radio-stop"), "click", func(js.Value, []js.Value) any { r.stop(); return nil })
	js.Global().Call("setInterval", js.FuncOf(func(js.Value, []js.Value) any { r.watch(); return nil }), 1000)
	if audioRack {
		r.places()
	}
	r.wired = true
	if r.linked != "" {
		go r.tuneLinkedNow(r.linked)
	}
}

// places asks for the countries, then the states of the one chosen, then
// the stations there. Once.
func (r *radioTuner) places() {
	if r.placed {
		return
	}
	r.placed = true
	go func() {
		r.loadCountries()
		st, _ := lsGet(radioStateKey)
		r.loadStates(st)
		r.lookup()
	}()
}

// loadCountries fills the country list, keeping the one chosen.
func (r *radioTuner) loadCountries() {
	b, err := radioFetchKept(radiobrowser.CountriesPath())
	if err != nil {
		r.say("the directory did not answer: "+err.Error(), "fail")
		return
	}
	cs, err := radiobrowser.Places(b, 20)
	if err != nil || len(cs) == 0 {
		return
	}
	want, ok := lsGet(radioCountryKey)
	if !ok {
		want = r.country.Get("value").String()
	}
	opts := make([]string, 0, len(cs))
	for _, c := range cs {
		v := c.Code + "|" + c.Name
		sel := ""
		if v == want {
			sel = " selected"
		}
		opts = append(opts, `<option value="`+html.EscapeString(v)+`"`+sel+`>`+html.EscapeString(c.Name)+` (`+strconv.Itoa(c.Stations)+`)</option>`)
	}
	r.country.Set("innerHTML", strings.Join(opts, ""))
}

// loadStates fills the state list for the country chosen, choosing want.
func (r *radioTuner) loadStates(want string) {
	_, name, _ := strings.Cut(r.country.Get("value").String(), "|")
	opts := []string{`<option value="">any state</option>`}
	if b, err := radioFetchKept(radiobrowser.StatesPath(name)); err == nil {
		if ps, err := radiobrowser.Places(b, 3); err == nil {
			for _, p := range ps {
				sel := ""
				if p.Name == want {
					sel = " selected"
				}
				opts = append(opts, `<option value="`+html.EscapeString(p.Name)+`"`+sel+`>`+html.EscapeString(p.Name)+` (`+strconv.Itoa(p.Stations)+`)</option>`)
			}
		}
	}
	r.state.Set("innerHTML", strings.Join(opts, ""))
}

// lookup searches where the lists say for what the find field says: by name
// first, then, finding none, by genre. One asked for while another is out
// runs when that one is done, so the last change is what is shown.
func (r *radioTuner) lookup() {
	if r.busy {
		r.again = true
		return
	}
	r.busy = true
	defer func() {
		r.busy = false
		if r.again {
			r.again = false
			go r.lookup()
		}
	}()
	code, _, _ := strings.Cut(r.country.Get("value").String(), "|")
	q := radiobrowser.Query{CountryCode: code, State: r.state.Get("value").String(), Limit: 200}
	find := strings.TrimSpace(r.find.Get("value").String())
	r.count.Set("textContent", "...")
	found, err := r.searchFor(q, find, false)
	if err == nil && len(found) == 0 && find != "" {
		found, err = r.searchFor(q, find, true)
	}
	if err != nil {
		r.count.Set("textContent", "---")
		r.say("the directory did not answer: "+err.Error(), "fail")
		return
	}
	r.show(found)
}

// searchFor is q narrowed by find, as a name or as a genre, with what this
// page cannot play left out.
func (r *radioTuner) searchFor(q radiobrowser.Query, find string, genre bool) ([]radiobrowser.Station, error) {
	if genre {
		q.Tag = strings.ToLower(find)
	} else {
		q.Name = find
	}
	b, err := radioFetch(radiobrowser.SearchPath(q))
	if err != nil {
		return nil, err
	}
	ss, err := radiobrowser.Stations(b)
	if err != nil {
		return nil, err
	}
	page := radiobrowser.Page{
		Secure: js.Global().Get("location").Get("protocol").String() == "https:",
		HLS:    radioPlaysHLS(),
	}
	return radiobrowser.Playable(ss, page), nil
}

// show puts found in the list, keeping the station on air marked if it is
// among them.
func (r *radioTuner) show(found []radiobrowser.Station) {
	onAir := ""
	if r.playing >= 0 && r.playing < len(r.stations) {
		onAir = r.stations[r.playing].URL
	}
	r.stations, r.playing = found, -1
	opts := make([]string, len(found))
	for i, s := range found {
		sel := ""
		if s.URL == onAir && onAir != "" {
			sel, r.playing = " selected", i
		}
		opts[i] = `<option value="` + strconv.Itoa(i) + `"` + sel + `>` + html.EscapeString(radiobrowser.Label(s)) + `</option>`
	}
	r.list.Set("innerHTML", strings.Join(opts, ""))
	r.count.Set("textContent", fmt.Sprintf("%3d", len(found)))
	if aud.tuned == "" {
		r.say("off", "")
	}
}

// play puts station i of the list on air.
func (r *radioTuner) play(i int) {
	if i < 0 || i >= len(r.stations) {
		return
	}
	r.playing = i
	r.list.Set("value", strconv.Itoa(i))
	r.tune(r.stations[i])
}

// tune puts s on air, and counts the play with the directory.
func (r *radioTuner) tune(s radiobrowser.Station) {
	r.onAir = s
	r.now.Set("textContent", strings.Join(strings.Fields(s.Name), " "))
	r.now.Set("title", s.Homepage)
	r.say("tuning", "")
	aud.tune(s.URL)
	if s.UUID != "" {
		// Counted once, not retried: it is a courtesy to the directory.
		go func() {
			if _, err := scene.Await(js.Global().Call("fetch", radiobrowser.Servers[0]+radiobrowser.ClickPath(s.UUID))); err != nil {
				return // uncounted, which costs the listener nothing
			}
		}()
	}
}

// linkStation is the station on air as a permalink names it, by directory
// id, "" when none is.
func (r *radioTuner) linkStation() string {
	if aud.tuned == "" {
		return ""
	}
	return r.onAir.UUID
}

// tuneLinked puts on air the station a permalink names, once the module is
// wired.
func (r *radioTuner) tuneLinked(uuid string) {
	r.linked = uuid
	if r.wired {
		go r.tuneLinkedNow(uuid)
	}
}

// tuneLinkedNow looks the station up and puts it on air. Like any stream,
// it starts on the first click or key if the browser will not start sound
// before one.
func (r *radioTuner) tuneLinkedNow(uuid string) {
	r.say("looking up the linked station", "")
	b, err := radioFetch(radiobrowser.ByUUIDPath(uuid))
	if err != nil {
		r.say("the directory did not answer: "+err.Error(), "fail")
		return
	}
	ss, err := radiobrowser.Stations(b)
	if err != nil || len(ss) == 0 {
		r.say("the linked station is no longer in the directory", "fail")
		return
	}
	r.tune(ss[0])
}

// step plays the station by from the one on air, round the list.
func (r *radioTuner) step(by int) {
	n := len(r.stations)
	if n == 0 {
		return
	}
	i := r.playing
	if i < 0 {
		i = 0
		if by < 0 {
			i = n - 1
		}
		r.play(i)
		return
	}
	r.play(((i+by)%n + n) % n)
}

// stop takes the station off air, leaving silence.
func (r *radioTuner) stop() {
	if aud.tuned == "" {
		return
	}
	aud.tune("")
	r.now.Set("textContent", "-")
	r.say("off", "")
}

// watch says how the station on air is doing, once a second.
func (r *radioTuner) watch() {
	if aud.tuned == "" || aud.source == nil || !r.status.Truthy() {
		return
	}
	switch src := aud.source; {
	case src.Err() != nil:
		r.say("will not play here: the station does not let other sites read its sound, or is down", "fail")
	case src.Ready():
		r.say(strings.TrimSpace("on air "+radiobrowser.Format(r.onAir)), "on")
	}
}

// say shows msg under the station's name, colored by how: "on", "fail" or
// neither.
func (r *radioTuner) say(msg, how string) {
	if r.status.Get("textContent").String() == msg {
		return
	}
	r.status.Set("textContent", msg)
	cl := r.status.Get("classList")
	cl.Call("toggle", "on", how == "on")
	cl.Call("toggle", "fail", how == "fail")
}

// radioRetries are the pauses before each try after the first. The directory
// sheds load with a 502 or 503 on every mirror at once, for 15 seconds and
// more, and sends those without CORS headers, so the browser sees only a
// failed fetch. Measured 2026-12-08: 6 of 20 one-second samples.
var radioRetries = []time.Duration{2 * time.Second, 3 * time.Second, 5 * time.Second, 8 * time.Second, 12 * time.Second}

// radioRelayed is whether this page's own server relays the directory
// (chaosrack serve does, at radiobrowser.RelayPrefix): 0 until the first
// request finds out, then 1 or -1. A relay waits out the directory's busy
// spells and keeps answers for every page it serves; a static copy of the
// page asks the directory itself.
var radioRelayed int

// radioFetch is the body at path, from this page's server where it relays
// the directory, otherwise from the first of the directory's mirrors that
// answers, trying them all again after each of radioRetries.
func radioFetch(path string) ([]byte, error) {
	if radioRelayed >= 0 {
		b, relayed, err := radioFetchRelayed(path)
		if relayed {
			radioRelayed = 1
			return b, err
		}
		radioRelayed = -1
	}
	err := fmt.Errorf("no server")
	for round := 0; round <= len(radioRetries); round++ {
		if round > 0 {
			if aud.tuned == "" {
				radio.say("the directory is busy, trying again", "")
			}
			time.Sleep(radioRetries[round-1])
		}
		for _, s := range radiobrowser.Servers {
			resp, e := scene.Await(js.Global().Call("fetch", s+path))
			if e != nil {
				err = e
				continue
			}
			if !resp.Get("ok").Bool() {
				err = fmt.Errorf("%s answered %d", s, resp.Get("status").Int())
				continue
			}
			t, e := scene.Await(resp.Call("text"))
			if e != nil {
				err = e
				continue
			}
			return []byte(t.String()), nil
		}
	}
	return nil, err
}

// radioFetchRelayed asks this page's own server for path. relayed is false
// when it does not relay the directory, which an answer without
// radiobrowser.RelayHeader says.
func radioFetchRelayed(path string) (b []byte, relayed bool, err error) {
	resp, err := scene.Await(js.Global().Call("fetch", radiobrowser.RelayPrefix+path))
	if err != nil {
		return nil, radioRelayed == 1, err
	}
	if !resp.Get("headers").Call("get", radiobrowser.RelayHeader).Truthy() {
		return nil, false, nil
	}
	if !resp.Get("ok").Bool() {
		return nil, true, fmt.Errorf("the directory did not answer this page's server")
	}
	t, err := scene.Await(resp.Call("text"))
	if err != nil {
		return nil, true, err
	}
	return []byte(t.String()), true, nil
}

// radioPlacesFor is how long a list of countries or states is kept before
// it is asked for again: they change when someone adds a station somewhere
// new, and are the directory's slowest answers.
const radioPlacesFor = 24 * time.Hour

// radioFetchKept is radioFetch for a list that changes slowly, kept in the
// page's storage for radioPlacesFor.
func radioFetchKept(path string) ([]byte, error) {
	key := "wasmstuff-radio-kept" + path
	if v, ok := lsGet(key); ok {
		if at, body, ok := strings.Cut(v, "\n"); ok {
			if t, err := strconv.ParseInt(at, 10, 64); err == nil && time.Since(time.Unix(t, 0)) < radioPlacesFor {
				return []byte(body), nil
			}
		}
	}
	b, err := radioFetch(path)
	if err == nil {
		lsSet(key, strconv.FormatInt(time.Now().Unix(), 10)+"\n"+string(b))
	}
	return b, err
}

// radioPlaysHLS is whether this browser plays an HLS stream in an audio
// element itself, which Safari does and Chromium does from late 2025. Asked
// of a scratch element; "maybe" is as sure as a browser says.
func radioPlaysHLS() bool {
	a := dom.Doc.Call("createElement", "audio")
	return a.Call("canPlayType", "application/vnd.apple.mpegurl").String() != ""
}

// placesWhenSeen starts places the first time mod comes into view, or on the
// first pointer over it where the browser cannot watch for that.
func (r *radioTuner) placesWhenSeen(mod js.Value) {
	io := js.Global().Get("IntersectionObserver")
	if !io.Truthy() {
		dom.On(mod, "pointerenter", func(js.Value, []js.Value) any { r.places(); return nil })
		return
	}
	var seen js.Func
	seen = js.FuncOf(func(_ js.Value, a []js.Value) any {
		es := a[0]
		for i := range es.Length() {
			if es.Index(i).Get("isIntersecting").Bool() {
				a[1].Call("disconnect")
				seen.Release()
				r.places()
				break
			}
		}
		return nil
	})
	io.New(seen).Call("observe", mod)
}
