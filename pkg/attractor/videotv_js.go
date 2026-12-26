//go:build js && wasm && !canvasonly

package attractor

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The Video bay's TV band. The list is asked for once, the first time the band
// is chosen, and videodeck.TVListOf leaves the adult channels out of it there.

// videoTV is the band's stations.
type videoTV struct {
	list   []videodeck.TVStation // every station the rack may show
	shown  []videoClip           // those COUNTRY, KIND, FIND and ALL let on
	names  map[string]string     // the countries', by code
	asked  bool
	failed string // why there are none
	dead   videodeck.DeadList
	// placed is what COUNTRY and KIND were last filled for.
	placed string
	home   string // the country COUNTRY is to stand on
}

// videoCountryFirst is where COUNTRY starts, as the Radio's does.
const videoCountryFirst = "US"

// videoCountryKey keeps the country chosen from one visit to the next.
const videoCountryKey = "wasmstuff-video-country"

// videoJS is a function of the page's own, made when it is first called.
func videoJS(args, body string) func(...any) js.Value {
	made := sync.OnceValue(func() js.Value { return js.Global().Get("Function").New(args, body) })
	return func(a ...any) js.Value { return made().Invoke(a...) }
}

// videoPlaysHLS reports whether this browser plays a station's stream by itself.
func videoPlaysHLS() bool {
	v := dom.Doc.Call("createElement", "video")
	return v.Call("canPlayType", "application/vnd.apple.mpegurl").String() != ""
}

// videoListRead answers one of the lists as text for videodeck to read, each
// entry made by one of videoRows. It lets the page draw as it goes.
var videoListRead = videoJS("url, row", `
return fetch(url, {credentials: "omit", referrerPolicy: "no-referrer"}).then(function (r) {
  if (!r.ok) throw new Error("answered " + r.status);
  return r.json();
}).then(async function (list) {
  var out = [], plain = function (v) { return String(v == null ? "" : v).replace(/[\t\n\r|]+/g, " "); };
  for (var i = 0; i < list.length; i++) {
    out.push(row(list[i], plain).join("\t"));
    if (i % 4000 === 3999) await new Promise(function (go) { setTimeout(go); });
  }
  return out.join("\n");
});`)

// videoRows make the line of a channel, a stream and a country. A channel whose
// marks are not as they should be is taken for an adult one.
var videoRows = map[string]func(...any) js.Value{
	"channels": videoJS("", `return function (c, plain) {
  var many = function (a) { return Array.isArray(a) ? a.map(plain).join("|") : ""; };
  return [plain(c.id), plain(c.name), many(c.alt_names), plain(c.country), many(c.categories), c.is_nsfw === false && Array.isArray(c.categories) ? 0 : 1];
}`),
	"streams": videoJS("", `return function (s, plain) {
  return [plain(s.channel), plain(s.title), plain(s.url), plain(s.quality), s.user_agent || s.referrer ? 1 : 0];
}`),
	"countries": videoJS("", `return function (c, plain) { return [plain(c.code), plain(c.name)]; }`),
}

// ask reads the list, once.
func (t *videoTV) ask(b *videoBay) {
	if t.asked {
		return
	}
	if !videoPlaysHLS() {
		t.failed = "this browser plays no TV streams (HLS)"
		return
	}
	t.asked, t.failed = true, ""
	if v, ok := lsGet(videoCountryKey); ok {
		t.home = v
	}
	go func() {
		if err := t.read(); err != nil {
			t.asked, t.failed = false, "no list: "+err.Error()
		}
		if b.band == videodeck.BandTV {
			b.show()
		}
	}()
}

// read asks for the three lists.
func (t *videoTV) read() error {
	got := map[string]string{}
	for _, kind := range []string{"channels", "streams", "countries"} {
		text, err := scene.Await(videoListRead(videodeck.TVSource+kind+".json", videoRows[kind]()))
		if err != nil {
			return err
		}
		got[kind] = text.String()
	}
	t.names = map[string]string{}
	for line := range strings.SplitSeq(got["countries"], "\n") {
		if code, name, ok := strings.Cut(line, "\t"); ok {
			t.names[code] = name
		}
	}
	t.list = videodeck.TVListOf(videodeck.TVChannelsRead(got["channels"]), videodeck.TVStreamsRead(got["streams"]),
		videodeck.TVPage{Secure: js.Global().Get("location").Get("protocol").String() == "https:"})
	return nil
}

// idle is what the status line says of the band with no station on.
func (t *videoTV) idle() string {
	switch {
	case t.failed != "":
		return t.failed
	case len(t.list) == 0:
		return "reading the list"
	case len(t.shown) == 0:
		return "no station like that here"
	}
	return "off"
}

// pick puts the stations the controls let on in shown, and the countries and
// kinds there are on their knobs.
func (t *videoTV) pick(b *videoBay) {
	if len(t.list) == 0 {
		return
	}
	all := checkedOn(videoAll)
	country := cmp.Or(t.home, b.country.Get("value").String())
	t.home = ""
	if key := country + strconv.FormatBool(all); t.placed != key {
		t.placed = key
		b.placesFill(country, all)
	}
	country = b.country.Get("value").String()
	stations := videodeck.TVStations(t.list, videodeck.TVPick{
		Country: country, Kind: b.kind.Get("value").String(), Find: b.find.Get("value").String(), All: all,
	})
	t.shown = make([]videoClip, len(stations))
	for i, s := range stations {
		t.shown[i] = videoClip{name: s.Name, url: s.URL, about: cmp.Or(strings.Join(s.Kinds, " "), "TV")}
	}
}

// placesFill fills COUNTRY, standing it on country, and KIND, left as it is where
// it can be.
func (b *videoBay) placesFill(country string, all bool) {
	places, total := videodeck.TVCountries(b.tv.list, all), 0
	slices.SortStableFunc(places, func(x, y videodeck.TVPlace) int {
		if x.Name == videodeck.TVUnlisted || y.Name == videodeck.TVUnlisted {
			return 0
		}
		return strings.Compare(b.tv.names[x.Name], b.tv.names[y.Name])
	})
	var opts strings.Builder
	for _, p := range places {
		short, long := radiobrowser.ShortName(b.tv.names[p.Name], p.Name, radioReadoutChars), cmp.Or(b.tv.names[p.Name], p.Name)
		if p.Name == videodeck.TVUnlisted {
			short, long = "none", "no entry in the list of channels"
		}
		opts.WriteString(radioOption(p.Name, short, long+" ("+strconv.Itoa(p.Stations)+")"))
		total += p.Stations
	}
	b.country.Set("innerHTML", radioOption("", "all", "every country ("+strconv.Itoa(total)+")")+opts.String())
	b.selectOr(b.country, country, videoCountryFirst)

	kind := b.kind.Get("value").String()
	opts.Reset()
	opts.WriteString(radioOption("", "all", "every kind"))
	for _, p := range videodeck.TVKinds(b.tv.list, b.country.Get("value").String(), all) {
		opts.WriteString(radioOption(p.Name, p.Name, p.Name+" ("+strconv.Itoa(p.Stations)+")"))
	}
	b.kind.Set("innerHTML", opts.String())
	b.selectOr(b.kind, kind, "")
}

// selectOr sets sel to value, or to other where it has no such position.
func (b *videoBay) selectOr(sel js.Value, value, other string) {
	b.setQuietly(sel, value)
	if sel.Get("selectedIndex").Int() < 0 {
		b.setQuietly(sel, other)
	}
}

// countryKeep has the next visit start on the country chosen. The unlisted
// streams, which want ALL, are not kept.
func (t *videoTV) countryKeep(b *videoBay) {
	if c := b.country.Get("value").String(); c != videodeck.TVUnlisted {
		lsSet(videoCountryKey, c)
	}
}

// allSet is ALL turned: off, a station that wants it goes off too.
func (b *videoBay) allSet(on bool) {
	if !on && b.playing.band == videodeck.BandTV && slices.ContainsFunc(b.tv.list, func(s videodeck.TVStation) bool {
		return s.Asked && s.URL == b.playing.clip.url
	}) {
		b.stop()
	}
	if b.band == videodeck.BandTV {
		b.show()
	}
}
