// Package radiobrowser finds radio stations in the Radio Browser directory
// (https://www.radio-browser.info), a free community list of internet radio
// with an open API that any page may call (it sends CORS headers).
//
// It builds the requests and reads the answers. The fetching is left to the
// caller, so the browser's fetch and Go's http client can both use it.
package radiobrowser

import (
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// RelayPrefix is where chaosrack serve relays the directory for the page:
// RelayPrefix+"/json/..." for "https://<mirror>/json/...".
const RelayPrefix = "/radiobrowser"

// RelayHeader marks each answer from the relay, a 502 included, so the page
// can tell it from a host that answers every path.
const RelayHeader = "X-Chaosrack-Radio-Relay"

// Servers are the API's mirrors, tried in turn. all.api resolves to any of
// them, so it is last, where it is a fallback rather than a repeat.
var Servers = []string{
	"https://de1.api.radio-browser.info",
	"https://de2.api.radio-browser.info",
	"https://all.api.radio-browser.info",
}

// Station is one entry in the directory.
type Station struct {
	UUID        string `json:"stationuuid"`
	Name        string `json:"name"`
	URL         string `json:"url_resolved"`
	Homepage    string `json:"homepage"`
	Favicon     string `json:"favicon"`
	Tags        string `json:"tags"`
	Codec       string `json:"codec"`
	Bitrate     int    `json:"bitrate"`
	HLS         int    `json:"hls"`
	State       string `json:"state"`
	CountryCode string `json:"countrycode"`
	Votes       int    `json:"votes"`
	Clicks      int    `json:"clickcount"`
	// Track is that it is one of a page's (pkg/pagelink), numbered and not lettered.
	Track bool `json:"track,omitempty"`
}

// Place is a country or a state, with how many stations it has.
type Place struct {
	Name     string `json:"name"`
	Code     string `json:"iso_3166_1"`
	Stations int    `json:"stationcount"`
}

// Query is a search: every field that is set narrows it.
type Query struct {
	CountryCode string
	State       string
	Name        string
	Tag         string
	// Limit is how many stations at most, 100 when 0.
	Limit int
}

// SearchPath is the path and query for q, most listened to first, the
// stations the directory's own checks found broken left out.
func SearchPath(q Query) string {
	v := url.Values{"hidebroken": {"true"}, "order": {"clickcount"}, "reverse": {"true"}}
	if q.Limit <= 0 {
		q.Limit = 100
	}
	v.Set("limit", strconv.Itoa(q.Limit))
	set := func(k, s string) {
		if s = strings.TrimSpace(s); s != "" {
			v.Set(k, s)
		}
	}
	set("countrycode", q.CountryCode)
	set("state", q.State)
	set("name", q.Name)
	set("tag", q.Tag)
	return "/json/stations/search?" + v.Encode()
}

// CountriesPath is the path for every country, with its station count.
func CountriesPath() string { return "/json/countries?order=stationcount&reverse=true&hidebroken=true" }

// StatesPath is the path for the states the directory lists in country,
// named as Place.Name of a country gives it.
func StatesPath(country string) string {
	return "/json/states/" + url.PathEscape(country) + "/?hidebroken=true"
}

// ByUUIDPath is the path for the station with directory id uuid, as a list
// of one.
func ByUUIDPath(uuid string) string { return "/json/stations/byuuid/" + url.PathEscape(uuid) }

// ClickPath is the path that counts a play of the station, which the
// directory asks a player to send so its most-listened order stays true.
func ClickPath(uuid string) string { return "/json/url/" + url.PathEscape(uuid) }

// Stations reads a search's answer.
func Stations(b []byte) ([]Station, error) {
	var out []Station
	err := json.Unmarshal(b, &out)
	return out, err
}

// Places reads a countries or states answer, keeping those with at least
// least stations, by name. The states are free text, entered by whoever
// added a station, so a floor keeps out the misspellings.
func Places(b []byte, least int) ([]Place, error) {
	var all []Place
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	out := all[:0]
	for _, p := range all {
		if p.Stations >= least && strings.TrimSpace(p.Name) != "" {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Page is what the page playing a station can do.
type Page struct {
	// Secure is an https page, which cannot load an http stream.
	Secure bool
	// HLS is a browser that plays HLS streams itself: Safari, and Chromium
	// from late 2025. Firefox does not.
	HLS bool
}

// Unplayable says why p cannot play s, or "" when it can.
//
// What the page cannot tell from here is whether the station allows other
// sites to read its sound (CORS). That shows when it is played.
func Unplayable(s Station, p Page) string {
	u := strings.ToLower(s.URL)
	switch {
	case u == "":
		return "no stream address"
	case !p.HLS && (s.HLS == 1 || strings.Contains(u, ".m3u8")):
		return "an HLS stream, which this browser does not play"
	case p.Secure && strings.HasPrefix(u, "http://"):
		return "plain http, which an https page may not load"
	}
	return ""
}

// Playable is stations without those Unplayable rules out, in order, each
// stream once.
func Playable(stations []Station, p Page) []Station {
	seen := map[string]bool{}
	var out []Station
	for _, s := range stations {
		if Unplayable(s, p) == "" && !seen[s.URL] {
			seen[s.URL] = true
			out = append(out, s)
		}
	}
	return out
}

// Format is s's rate and codec, such as "128k mp3", or "" when neither is
// known.
func Format(s Station) string {
	var parts []string
	if s.Bitrate > 0 {
		parts = append(parts, strconv.Itoa(s.Bitrate)+"k")
	}
	if s.Codec != "" && !strings.EqualFold(s.Codec, "unknown") {
		parts = append(parts, strings.ToLower(s.Codec))
	}
	return strings.Join(parts, " ")
}

// Label is s as a line in a list: its name, and its format when known.
func Label(s Station) string {
	name := strings.Join(strings.Fields(s.Name), " ")
	if f := Format(s); f != "" {
		return name + " · " + f
	}
	return name
}
