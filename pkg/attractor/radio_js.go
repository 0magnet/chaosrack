//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// radioTuner is the Radio module, the receiver's right half: a dial on end with
// a needle across it, the selectors, the tuning knob, seek, preset keys and
// power. The station on air plays into the rack in place of the capture.
type radioTuner struct {
	country, state, find, search, list, count           js.Value
	scale, marks, needle, lamp, power, presets, bandSel js.Value
	now, status                                         linePair

	found    []radiobrowser.Station // every station the search found, in dial order
	band     radiobrowser.Band      // the band the dial shows
	stations []radiobrowser.Station // those of found on band: the dial
	dialAt   []float64              // where each station stands, a fraction of the dial
	playing  int                    // index into stations, -1 for none
	onAir    radiobrowser.Station
	placed   bool // the countries and states have been asked for
	busy     bool // a search is out
	again    bool // the lists changed while it was, so search once more
	// quiet is set while the module moves a selector itself, so the change
	// that moves the selector's knob and readout is not taken for a hand.
	quiet bool
	// dialed counts turns of the dial: a station is put on air only once
	// the dial has rested on it for radioSettle.
	dialed int
	// storing is set by MEM: the next preset key stores the station on air.
	storing bool
	// linked is the station a link named, by directory id, until the module
	// is wired and can put it on air; wired says it is.
	linked string
	wired  bool
	// linking is set while the station a link named is put on air.
	linking bool
	songs   radioSongs   // the FILE band's
	address radioAddress // one given to FIND (radioaddress_js.go)
}

var radio = radioTuner{playing: -1}

// The storage keys for where the last search looked, and the preset keys.
const (
	radioCountryKey = "wasmstuff-radio-country"
	radioStateKey   = "wasmstuff-radio-state"
	radioPresetsKey = "wasmstuff-radio-presets"
	radioBandKey    = "wasmstuff-radio-band"
)

// radioBands are the band keys, left to right.
var radioBands = []radiobrowser.Band{radiobrowser.BandFM, radiobrowser.BandAM, radiobrowser.BandNet, radiobrowser.BandFile}

// radioPresetCount is how many preset keys the tuner has.
const radioPresetCount = 6

// radioSettle is how long the dial rests on a station before it is put on
// air, so turning past forty stations does not open forty streams.
const radioSettle = 400 * time.Millisecond

// radioReadoutChars is the width of the knobs' readouts.
const radioReadoutChars = bankValChars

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
	r.now = linePairByID("radio-now", "radio-now-more", ReceiverNameChars)
	r.status = linePairByID("radio-status", "radio-status-more", ReceiverStatusChars)
	r.scale, r.marks, r.needle = byID("radio-scale"), byID("radio-marks"), byID("radio-needle")
	r.lamp, r.power, r.presets = byID("radio-tuned"), byID("radio-power"), byID("radio-presets")

	r.bandSel = byID("radio-band")
	optionText := func(sel js.Value) func() string {
		return func() string {
			if o := sel.Get("selectedOptions"); o.Truthy() && o.Length() > 0 {
				return displayText(o.Index(0).Get("textContent").String())
			}
			return ""
		}
	}
	toFirst := func() { r.chooseBand(r.firstBand()) }
	radioKnob(byID("radio-band-hold"), r.bandSel, optionText(r.bandSel),
		radioStepTrio(r.bandSel, "the next band", "the first band with stations found", "the band before", toFirst), toFirst)
	radioKnob(byID("radio-country-hold"), r.country, optionText(r.country),
		radioStepTrio(r.country, "the next country", "the United States, where the directory has the most stations", "the country before",
			func() { radioSelect(r.country, "US|") }),
		func() { radioSelect(r.country, "US|") })
	radioKnob(byID("radio-state-hold"), r.state, optionText(r.state),
		radioStepTrio(r.state, "the next area", "every area: the whole country", "the area before",
			func() { radioSelect(r.state, "") }),
		func() { radioSelect(r.state, "") })
	radioKnob(byID("radio-tune-hold"), r.list, r.tuneReadout, r.tuneTrio(), func() { r.turn(-r.dialCount()) })
	r.wireSongs()
	wireTrios()
	syncTriosIn(mod, ".trio")
	r.now.write("", "")
	r.say("off", "", "")
	r.drawScale()
	if v, ok := lsGet(radioBandKey); ok {
		for _, b := range radioBands {
			if b.String() == v {
				r.band = b
			}
		}
	}
	r.buildPresets()

	r.placesWhenSeen(mod)
	dom.On(r.bandSel, "change", func(js.Value, []js.Value) any {
		if !r.quiet {
			r.chooseBand(radioBands[max(r.bandSel.Get("selectedIndex").Int(), 0)])
		}
		return nil
	})
	dom.On(r.country, "change", func(js.Value, []js.Value) any {
		if r.quiet {
			return nil
		}
		lsSet(radioCountryKey, r.country.Get("value").String())
		lsSet(radioStateKey, "")
		go func() { r.loadStates(""); r.lookup() }()
		return nil
	})
	dom.On(r.state, "change", func(js.Value, []js.Value) any {
		if r.quiet {
			return nil
		}
		lsSet(radioStateKey, r.state.Get("value").String())
		go r.lookup()
		return nil
	})
	dom.On(r.search, "click", func(js.Value, []js.Value) any { r.findGo(); return nil })
	dom.On(r.find, "keydown", func(_ js.Value, a []js.Value) any {
		if len(a) > 0 && a[0].Get("key").String() == "Enter" {
			r.findGo()
		}
		return nil
	})
	dom.On(r.list, "change", func(js.Value, []js.Value) any {
		if r.quiet {
			return nil
		}
		if i, err := strconv.Atoi(r.list.Get("value").String()); err == nil {
			r.dial(i)
		}
		return nil
	})
	r.wireScale()
	dom.On(byID("radio-prev"), "click", func(js.Value, []js.Value) any { r.seek(-1); return nil })
	dom.On(byID("radio-next"), "click", func(js.Value, []js.Value) any { r.seek(1); return nil })
	dom.On(r.power, "change", func(js.Value, []js.Value) any {
		if r.power.Get("checked").Bool() {
			r.resume()
		} else {
			r.stop()
		}
		return nil
	})
	js.Global().Call("setInterval", js.FuncOf(func(js.Value, []js.Value) any { r.watch(); return nil }), 1000)
	if audioRack {
		r.places()
	}
	r.wired = true
	if r.linked != "" {
		go r.tuneLinkedNow(r.linked)
	}
	if r.address.waiting != "" {
		r.addressLinked(r.address.waiting)
	}
}

// setQuietly sets sel to value and fires its change for the knob and the
// readout that follow it, without the module taking it for a turn.
func (r *radioTuner) setQuietly(sel js.Value, value string) {
	r.quiet = true
	sel.Set("value", value)
	dom.Fire(sel, "change")
	r.quiet = false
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
		if r.address.waiting == "" && !r.addressOn() {
			r.lookup()
		}
	}()
}

// radioOption is one position of the BAND or AREA selector: short on the
// readout, the whole name in the list its display opens.
func radioOption(value, short, long string) string {
	return `<option value="` + html.EscapeString(value) + `" label="` + html.EscapeString(long) + `">` +
		html.EscapeString(short) + `</option>`
}

// loadCountries fills the BAND selector, keeping the one chosen.
func (r *radioTuner) loadCountries() {
	b, err := radioFetchKept(radiobrowser.CountriesPath())
	if err != nil {
		r.say("no directory", "the directory did not answer: "+err.Error(), "fail")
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
		opts = append(opts, radioOption(c.Code+"|"+c.Name,
			radiobrowser.ShortName(c.Name, c.Code, radioReadoutChars),
			c.Name+" ("+strconv.Itoa(c.Stations)+")"))
	}
	r.country.Set("innerHTML", strings.Join(opts, ""))
	r.setQuietly(r.country, want)
	if r.country.Get("selectedIndex").Int() < 0 {
		r.setQuietly(r.country, r.country.Get("options").Index(0).Get("value").String())
	}
}

// loadStates fills the AREA selector for the country chosen, choosing want.
func (r *radioTuner) loadStates(want string) {
	_, name, _ := strings.Cut(r.country.Get("value").String(), "|")
	opts := []string{radioOption("", "all", "any state")}
	if b, err := radioFetchKept(radiobrowser.StatesPath(name)); err == nil {
		if ps, err := radiobrowser.Places(b, 3); err == nil {
			for _, p := range ps {
				opts = append(opts, radioOption(p.Name,
					radiobrowser.ShortName(p.Name, "", radioReadoutChars),
					p.Name+" ("+strconv.Itoa(p.Stations)+")"))
			}
		}
	}
	r.state.Set("innerHTML", strings.Join(opts, ""))
	r.setQuietly(r.state, want)
	if r.state.Get("selectedIndex").Int() < 0 {
		r.setQuietly(r.state, "")
	}
}

// lookup searches where BAND and AREA say for what FIND says: by name
// first, then, finding none, by genre. One asked for while another is out
// runs when that one is done, so the last change is what is shown.
func (r *radioTuner) lookup() {
	if r.busy {
		r.again = true
		return
	}
	r.busy = true
	defer func() {
		r.busy, r.address.instead = false, false
		if r.again {
			r.again = false
			go r.lookup()
		}
	}()
	code, _, _ := strings.Cut(r.country.Get("value").String(), "|")
	q := radiobrowser.Query{CountryCode: code, State: r.state.Get("value").String(), Limit: 200}
	find := r.findName()
	if !r.filing() {
		r.count.Set("textContent", "...")
		if !r.airing() {
			r.say("searching", "", "")
		}
	}
	found, err := r.searchFor(q, find, false)
	if err == nil && len(found) == 0 && find != "" {
		found, err = r.searchFor(q, find, true)
	}
	if r.address.instead {
		return // an address was put on the dial meanwhile
	}
	if err != nil {
		if !r.filing() {
			r.count.Set("textContent", "---")
			r.say("no directory", "the directory did not answer: "+err.Error(), "fail")
		}
		return
	}
	r.show(radiobrowser.DialOrder(found))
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

// show keeps found and puts one band of it on the dial: the band of the
// station on air if it is among them, else the band last chosen if it has
// stations, else the first band that has. The songs stay on it.
func (r *radioTuner) show(found []radiobrowser.Station) {
	r.found = found
	if r.filing() {
		r.lightBands()
		return
	}
	have := func(b radiobrowser.Band) bool { return len(radiobrowser.DialBand(found, b)) > 0 }
	switch {
	case radioHas(found, r.stationURL()):
		r.band = radiobrowser.BandOf(r.onAir)
	case have(r.band):
	default:
		r.band = r.firstBand()
	}
	r.showBand()
}

// radioHas reports whether url is the stream of one of stations.
func radioHas(stations []radiobrowser.Station, url string) bool {
	for _, s := range stations {
		if url != "" && s.URL == url {
			return true
		}
	}
	return false
}

// chooseBand puts band on the dial, as its key does.
func (r *radioTuner) chooseBand(b radiobrowser.Band) {
	r.band = b
	lsSet(radioBandKey, b.String())
	r.showBand()
}

// showBand puts the stations found on r.band on the dial and on the tuning
// knob, keeping the needle on the station on air if it is among them.
func (r *radioTuner) showBand() {
	if r.filing() {
		r.showSongs()
		return
	}
	onAir := r.stationURL()
	on := radiobrowser.DialBand(r.found, r.band)
	r.stations, r.playing = on, -1
	opts := make([]string, len(on))
	for i, s := range on {
		if s.URL == onAir && onAir != "" {
			r.playing = i
		}
		opts[i] = `<option value="` + strconv.Itoa(i) + `" label="` + html.EscapeString(radiobrowser.Label(s)) + `">` +
			html.EscapeString(strings.Join(strings.Fields(s.Name), " ")) + `</option>`
	}
	r.list.Set("innerHTML", strings.Join(opts, ""))
	if r.playing >= 0 {
		r.setQuietly(r.list, strconv.Itoa(r.playing))
	} else if len(on) > 0 {
		r.setQuietly(r.list, "0")
	}
	r.count.Set("textContent", fmt.Sprintf("%3d", len(on)))
	r.drawScale()
	r.lightBands()
	switch {
	case r.airing():
	case r.address.waiting != "":
		r.addressWaits()
	case len(r.found) == 0:
		r.say("no stations", "nothing found here that this page can play", "")
	case len(on) == 0:
		r.say("no "+r.band.String()+" stations", "none of the stations found here gives its frequency on this band", "")
	default:
		r.say("off", "", "")
	}
}

// lightBands turns the BAND knob to the band on the dial, and says on each
// band's place in its list how many stations were found there.
func (r *radioTuner) lightBands() {
	if !r.bandSel.Truthy() {
		return
	}
	opts := r.bandSel.Get("options")
	for i := range opts.Length() {
		b := radioBands[i]
		found := len(radiobrowser.DialBand(r.found, b))
		if b == radiobrowser.BandFile {
			found = r.songs.count()
		}
		opts.Index(i).Set("label", fmt.Sprintf("%s (%d found)", radioBandTitle[b], found))
	}
	if r.bandSel.Get("value").String() != r.band.String() {
		r.setQuietly(r.bandSel, r.band.String())
	}
}

// radioBandTitle is what each band holds, for its place in the BAND list.
var radioBandTitle = map[radiobrowser.Band]string{
	radiobrowser.BandFM:   "FM, the stations whose names give an FM frequency",
	radiobrowser.BandAM:   "AM, the stations whose names give an AM frequency",
	radiobrowser.BandNet:  "NET, the internet-only stations",
	radiobrowser.BandFile: "FILE, songs of your own",
}

// radioKnob builds sel's cell as a standard cell whose three buttons prog
// programs. name says the setting; reset is what the reset button does.
func radioKnob(holder, sel js.Value, name func() string, prog trioProgram, reset func()) {
	selectorReadoutBy(holder, sel, name)
	cell := holder.Call("closest", ".punit")
	if !cell.Truthy() {
		return
	}
	trioPrograms[sel.Get("id").String()] = prog
	standardCell(cell, radioLabelChars)
	if rst := cell.Call("querySelector", ".rst:not(.steprst)"); rst.Truthy() {
		dom.On(rst, "click", func(js.Value, []js.Value) any { reset(); return nil })
	}
}

// tuneTrio is TUNE's three buttons: the next station, the power, lit while
// a station is on air, and the station before.
func (r *radioTuner) tuneTrio() trioProgram {
	return trioProgram{
		help: []string{"the next station on the dial", "power: the station on air, or off", "the station before on the dial"},
		press: func(i int) {
			switch i {
			case 0:
				r.step(1)
			case 1:
				r.power.Set("checked", !r.power.Get("checked").Bool())
				dom.Fire(r.power, "change")
			default:
				r.step(-1)
			}
		},
		lit: func() int {
			if r.airing() {
				return 1
			}
			return -1
		},
	}
}

// firstBand is the first band with stations found, FM when none has.
func (r *radioTuner) firstBand() radiobrowser.Band {
	for _, b := range radioBands {
		if len(radiobrowser.DialBand(r.found, b)) > 0 {
			return b
		}
	}
	return radiobrowser.BandFM
}

// radioStep turns sel by one position, round its list, as a hand would.
func radioStep(sel js.Value, by int) {
	n := sel.Get("options").Length()
	if n == 0 {
		return
	}
	sel.Set("selectedIndex", ((sel.Get("selectedIndex").Int()+by)%n+n)%n)
	dom.Fire(sel, "change")
}

// radioSelect sets sel to the first option whose value starts with prefix,
// as a hand would.
func radioSelect(sel js.Value, prefix string) {
	opts := sel.Get("options")
	for i := range opts.Length() {
		if strings.HasPrefix(opts.Index(i).Get("value").String(), prefix) {
			sel.Set("selectedIndex", i)
			dom.Fire(sel, "change")
			return
		}
	}
}

// radioStepTrio is the + 0 − program of a selector whose 0 is a setting
// of its own: + and − step through the list, 0 goes to home.
func radioStepTrio(sel js.Value, next, home, prev string, toHome func()) trioProgram {
	return trioProgram{
		help: []string{next, home, prev},
		sets: selectStepSets(sel.Get("id").String()),
		press: func(i int) {
			switch i {
			case 0:
				radioStep(sel, 1)
			case 1:
				toHome()
			default:
				radioStep(sel, -1)
			}
		},
		lit: func() int { return -1 },
	}
}

// radioLabelChars is how long the knobs' label displays are: the longest
// label, COUNTRY, so the four are one length.
const radioLabelChars = 7

// tuneReadout is what the TUNE knob's display says for the station the
// needle is on: its frequency on FM and AM, its name on NET, and a song's number.
func (r *radioTuner) tuneReadout() string {
	i := r.list.Get("selectedIndex").Int()
	if r.filing() && i >= 0 {
		return strconv.Itoa(i + 1)
	}
	if i < 0 || i >= len(r.stations) {
		return ""
	}
	s := r.stations[i]
	if s.Track {
		return strconv.Itoa(i + 1)
	}
	if b, f := radiobrowser.Frequency(s.Name); b != radiobrowser.BandNet {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return displayText(radiobrowser.DialName(s.Name))
}

// drawScale prints the dial from the bottom up: the band's stretch of the scale,
// named over its top end, a tick for every station, and beside them the
// frequencies (or, on NET, the letters); and the needle. Songs are numbered.
func (r *radioTuner) drawScale() {
	var d radiobrowser.Dial
	if r.filing() {
		d = radiobrowser.DialSongs(r.songs.count(), radiobrowser.DialLabelGap)
	} else if len(r.stations) > 0 && r.stations[0].Track {
		d = radiobrowser.DialSongs(len(r.stations), radiobrowser.DialLabelGap)
		d.Spans[0].Band = radiobrowser.BandNet
	} else {
		d = radiobrowser.DialLayout(r.stations, radiobrowser.DialLabelGap)
	}
	r.dialAt = d.At
	pc := func(x float64) string { return strconv.FormatFloat(100*x, 'f', 2, 64) + "%" }
	var b strings.Builder
	for _, sp := range d.Spans {
		b.WriteString(`<i class="radio-span" style="bottom:` + pc(sp.From) + `;height:` + pc(sp.To-sp.From) + `"></i>`)
		b.WriteString(`<b class="radio-band">` + sp.Band.String() + radioBandUnit[sp.Band] + `</b>`)
	}
	for _, at := range d.Ticks {
		b.WriteString(`<i class="radio-tick" style="bottom:` + pc(at) + `"></i>`)
	}
	for _, f := range d.Figures {
		b.WriteString(`<i class="radio-tick radio-tick-major" style="bottom:` + pc(f.At) + `"></i>`)
		b.WriteString(`<b class="radio-mark" style="bottom:` + pc(f.At) + `">` + f.Text + `</b>`)
	}
	r.marks.Set("innerHTML", b.String())
	r.moveNeedle(r.playing)
}

// radioBandUnit is printed after each band's name, as a dial prints it.
var radioBandUnit = map[radiobrowser.Band]string{radiobrowser.BandFM: " MHz", radiobrowser.BandAM: " kHz"}

// moveNeedle stands the needle at station i, or parks it at the foot of the
// scale, unlit, for none.
func (r *radioTuner) moveNeedle(i int) {
	lit := i >= 0 && i < len(r.dialAt)
	bottom := "0%"
	if lit {
		bottom = strconv.FormatFloat(100*r.dialAt[i], 'f', 2, 64) + "%"
	}
	r.needle.Get("style").Set("bottom", bottom)
	r.needle.Get("classList").Call("toggle", "lit", lit)
}

// wireScale lets a hand tune on the dial itself: press or drag along it to
// move the needle to the nearest station, or turn the wheel over it a
// station at a time, up the dial as it turns up.
func (r *radioTuner) wireScale() {
	down := false
	at := func(e js.Value) {
		rc := r.marks.Call("getBoundingClientRect")
		up := (rc.Get("bottom").Float() - e.Get("clientY").Float()) / rc.Get("height").Float()
		i := radiobrowser.DialNearest(r.dialAt, up)
		if i < 0 {
			return
		}
		if strconv.Itoa(i) != r.list.Get("value").String() {
			r.setQuietly(r.list, strconv.Itoa(i))
			r.dial(i)
		}
	}
	dom.On(r.scale, "pointerdown", func(_ js.Value, a []js.Value) any {
		e := a[0]
		e.Call("preventDefault")
		r.scale.Call("setPointerCapture", e.Get("pointerId"))
		down = true
		at(e)
		return nil
	})
	dom.On(r.scale, "pointermove", func(_ js.Value, a []js.Value) any {
		if down {
			at(a[0])
		}
		return nil
	})
	for _, ev := range []string{"pointerup", "pointercancel"} {
		dom.On(r.scale, ev, func(js.Value, []js.Value) any { down = false; return nil })
	}
	dom.On(r.scale, "wheel", func(_ js.Value, a []js.Value) any {
		e := a[0]
		e.Call("preventDefault")
		if e.Get("deltaY").Float() < 0 {
			r.turn(1)
		} else {
			r.turn(-1)
		}
		return nil
	})
}

// dialCount is how many stations, or songs, are on the dial.
func (r *radioTuner) dialCount() int {
	if r.filing() {
		return r.songs.count()
	}
	return len(r.stations)
}

// turn moves the dial by stations, as the wheel does, stopping at the ends.
func (r *radioTuner) turn(by int) {
	n := r.dialCount()
	if n == 0 {
		return
	}
	i, err := strconv.Atoi(r.list.Get("value").String())
	if err != nil {
		i = 0
	}
	i = min(max(i+by, 0), n-1)
	r.setQuietly(r.list, strconv.Itoa(i))
	r.dial(i)
}

// dial moves the needle to station i and shows its name, and puts it on air
// once the dial has rested there for radioSettle.
func (r *radioTuner) dial(i int) {
	if i < 0 || i >= r.dialCount() {
		return
	}
	r.moveNeedle(i)
	name := ""
	if r.filing() {
		name = songdeck.Title(r.songs.song(i).name)
	} else {
		name = r.stations[i].Name
	}
	r.now.write(name, name)
	r.say("tuning", "", "tuning")
	r.songs.way = 1
	r.dialed++
	turn := r.dialed
	go func() {
		time.Sleep(radioSettle)
		if turn == r.dialed {
			r.play(i)
		}
	}()
}

// play puts station i, or song i on the FILE band, on air.
func (r *radioTuner) play(i int) {
	if i < 0 || i >= r.dialCount() {
		return
	}
	r.playing = i
	r.setQuietly(r.list, strconv.Itoa(i))
	r.moveNeedle(i)
	if r.filing() {
		r.playSong(i)
		return
	}
	r.tune(r.stations[i])
}

// tune puts s on air, and counts the play with the directory.
func (r *radioTuner) tune(s radiobrowser.Station) {
	r.onAir = s
	if !rackPowered() {
		r.power.Set("checked", true) // on the air as the rack's power comes
		return
	}
	r.now.write(s.Name, strings.TrimSpace(s.Name+"\n"+s.Homepage))
	r.say("tuning", "", "tuning")
	at := s.URL
	if radioAddressed(s) {
		at, _ = addressSource(at, pagelink.KindSound, radioPlaysHLS)
	}
	aud.tune(at)
	r.songs.songsLeave()
	r.addressTuned(s)
	if !r.linking {
		mixSpreadHearsRadio()
	}
	r.power.Set("checked", true)
	r.lightPresets()
	if s.UUID != "" {
		// Counted once, not retried: it is a courtesy to the directory.
		go func() {
			if _, err := scene.Await(js.Global().Call("fetch", radiobrowser.Servers[0]+radiobrowser.ClickPath(s.UUID))); err != nil {
				return // uncounted, which costs the listener nothing
			}
		}()
	}
}

// tuneStation puts s on air, with the dial on its band and the needle on it
// if the search found it.
func (r *radioTuner) tuneStation(s radiobrowser.Station) {
	if b := radiobrowser.BandOf(s); b != r.band && radioHas(r.found, s.URL) {
		r.band = b
		r.showBand()
	}
	for i, d := range r.stations {
		if d.URL == s.URL {
			r.play(i)
			return
		}
	}
	r.playing = -1
	r.moveNeedle(-1)
	r.tune(s)
}

// linkStation is the station on air as a permalink names it, by directory
// id, "" when none is. A song is never in a link.
func (r *radioTuner) linkStation() string {
	if r.stationURL() == "" {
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
	r.say("looking up", "looking up the linked station", "tuning")
	b, err := radioFetch(radiobrowser.ByUUIDPath(uuid))
	if err != nil {
		r.say("no directory", "the directory did not answer: "+err.Error(), "fail")
		return
	}
	ss, err := radiobrowser.Stations(b)
	if err != nil || len(ss) == 0 {
		r.say("gone", "the linked station is no longer in the directory", "fail")
		return
	}
	r.linking = true // the link has the pins as they were
	r.tuneStation(ss[0])
	r.linking = false
}

// seek is Prev or Next: along the dial, or with Shuffle through its order.
func (r *radioTuner) seek(by int) {
	if !r.filing() || !r.songs.shuffled {
		r.step(by)
		return
	}
	if i, ok := r.songs.shuffledTo(by); ok {
		r.play(i)
	}
}

// step seeks the station by from the one on air, round the dial.
func (r *radioTuner) step(by int) {
	n := r.dialCount()
	if n == 0 {
		return
	}
	r.songs.way = by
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

// resume is the power switch turned on: the station last on air, or the
// one the needle stands on.
func (r *radioTuner) resume() {
	switch {
	case !rackPowered():
	case r.airing():
	case r.onAir.URL != "" && !r.filing():
		r.tuneStation(r.onAir)
	case r.filing() && r.songs.shuffled && !r.songs.order.Begun() && r.songs.count() > 0:
		r.playFirst()
	default:
		i, err := strconv.Atoi(r.list.Get("value").String())
		if err != nil || i < 0 || i >= r.dialCount() {
			r.power.Set("checked", false)
			return
		}
		r.play(i)
	}
}

// stop takes the station off air, leaving silence.
func (r *radioTuner) stop() {
	r.dialed++ // a dial still settling is not put on air after the power is off
	r.power.Set("checked", false)
	if !r.airing() {
		return
	}
	r.songs.stopNote()
	aud.tune("")
	r.songs.songsLeave()
	r.say("off", "", "")
	r.lightPresets()
}

// watch says how the station on air is doing, once a second.
func (r *radioTuner) watch() {
	if !rackPowered() || r.stationURL() == "" || aud.source == nil || !r.status.first.Truthy() {
		return
	}
	switch src := aud.source; {
	case r.addressOn(): // its own events say
	case src.Err() != nil:
		r.say("will not play here", "the station does not let other sites read its sound, or is down", "fail")
	case src.Ready():
		r.say(strings.TrimSpace("on air "+radiobrowser.Format(r.onAir)), "", "on")
	}
}

// say writes msg on the status lines under the name, with detail as its
// tooltip, and lights the TUNED lamp by how: "on" lit, "tuning" blinking,
// "fail" or "" dark.
func (r *radioTuner) say(msg, detail, how string) {
	if !r.status.first.Truthy() || (how == "on" || how == "") && r.address.refusing() {
		return
	}
	r.songs.said = ""
	lightTrios("radio-list") // TUNE's 0 is the power, lit while on air
	if detail == "" {
		detail = msg
	}
	r.status.write(msg, detail)
	cl := r.lamp.Get("classList")
	cl.Call("toggle", "lit", how == "on")
	cl.Call("toggle", "blink", how == "tuning")
	r.status.failShow(how == "fail")
}

// buildPresets puts the preset keys under SEEK: MEM, then one key for
// each preset. MEM then a key stores the station on air there; a key alone
// puts its station on air.
func (r *radioTuner) buildPresets() {
	key := func(text, doc string) js.Value {
		k := dom.Doc.Call("createElement", "div")
		k.Set("className", "rhythm-tab")
		k.Set("textContent", text)
		k.Call("setAttribute", "data-doc", doc)
		r.presets.Call("appendChild", k)
		return k
	}
	mem := key("mem", "radio-mem")
	mem.Get("classList").Call("add", "radio-mem")
	dom.On(mem, "click", func(js.Value, []js.Value) any {
		r.storing = !r.storing && r.stationURL() != ""
		mem.Get("classList").Call("toggle", "down", r.storing)
		return nil
	})
	for i := range radioPresetCount {
		k := key(strconv.Itoa(i+1), "radio-preset")
		k.Call("setAttribute", "data-rp", strconv.Itoa(i))
		dom.On(k, "click", func(js.Value, []js.Value) any {
			ps := radioPresetsLoad()
			if r.storing {
				r.storing = false
				mem.Get("classList").Call("remove", "down")
				ps[i] = r.onAir
				radioPresetsSave(ps)
				r.lightPresets()
				return nil
			}
			if ps[i].URL != "" {
				r.tuneStation(ps[i])
			}
			return nil
		})
	}
	r.lightPresets()
	r.lightBands()
}

// lightPresets holds down the key of the station on air, and names each
// key's station in its tooltip.
func (r *radioTuner) lightPresets() {
	if !r.presets.Truthy() {
		return
	}
	ps := radioPresetsLoad()
	keys := r.presets.Call("querySelectorAll", "[data-rp]")
	for i := range keys.Length() {
		k := keys.Index(i)
		s := ps[i]
		title := "empty: MEM, then this key, stores the station on air here"
		if s.URL != "" {
			title = radiobrowser.Label(s)
		}
		k.Set("title", title)
		k.Get("classList").Call("toggle", "down", s.URL != "" && s.URL == r.stationURL())
		k.Get("classList").Call("toggle", "radio-empty", s.URL == "")
	}
}

// radioPresetsLoad is the stations stored on the preset keys.
func radioPresetsLoad() []radiobrowser.Station {
	ps := make([]radiobrowser.Station, radioPresetCount)
	if v, ok := lsGet(radioPresetsKey); ok {
		var kept []radiobrowser.Station
		if json.Unmarshal([]byte(v), &kept) == nil {
			copy(ps, kept)
		}
	}
	return ps
}

// radioPresetsSave keeps the stations on the preset keys.
func radioPresetsSave(ps []radiobrowser.Station) {
	if b, err := json.Marshal(ps); err == nil {
		lsSet(radioPresetsKey, string(b))
	}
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
			if !radio.airing() && !radio.filing() {
				radio.say("directory busy", "the directory is busy, trying again", "tuning")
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
