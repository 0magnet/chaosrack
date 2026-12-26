package videodeck

import (
	"slices"
	"strings"
	"unicode"
)

// The public TV stations of iptv-org (https://github.com/iptv-org/api), and what
// of them the rack may show. TVListOf is the one way in: the channels the list
// marks as adult are left out there, whatever ALL is at, so nothing after it, a
// search, a link or a scene, can name one.

// TVSource is where the lists are read from. The streams are only ever played
// from where they are, never copied or kept.
const TVSource = "https://iptv-org.github.io/api/"

// TVChannel is a channel as the list has it.
type TVChannel struct {
	ID, Name string
	Also     []string // its other names
	Country  string   // its code
	Kinds    []string // its categories
	Adult    bool     // marked is_nsfw
}

// TVStream is a stream as the list has it. Channel is "" for one the list says
// nothing of.
type TVStream struct {
	Channel, Title, URL, Quality string
	Bound                        bool // wants headers that no page can send
}

// TVStation is a stream the rack may show.
type TVStation struct {
	Name, URL, Country string
	Kinds              []string
	// Asked is that it is there only with ALL on: a grown-up channel, or a
	// stream with no channel to say what it shows.
	Asked bool
}

// TVUnlisted is the country of the streams with no channel entry.
const TVUnlisted = "?"

// tvKindAdult is the category of the adult channels.
const tvKindAdult = "xxx"

// tvAdult reports whether the list marks c as adult.
func tvAdult(c *TVChannel) bool {
	return c.Adult || slices.ContainsFunc(c.Kinds, func(k string) bool { return strings.EqualFold(k, tvKindAdult) })
}

// tvGrownUp reports whether c, which the list does not mark, is for grown-ups all
// the same: Adult Swim, Music Box Sexy, and those whose names say so. Music for
// adults is a style of radio.
func tvGrownUp(c *TVChannel) bool {
	for _, name := range append([]string{c.Name, c.ID}, c.Also...) {
		if n := tvPlain(name); strings.Contains(n, "adultswim") || strings.Contains(n, "musicboxsexy") {
			return true
		}
		for _, word := range tvWords(name) {
			if word == "18+" || word == "sexy" || word == "adult" && !slices.Contains(c.Kinds, "music") {
				return true
			}
		}
	}
	return false
}

// tvWords are the words of a name, in lower case. A plus stays, for 18+.
func tvWords(name string) []string {
	return strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r != '+' && !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// tvPlain is name's letters and digits, in lower case.
func tvPlain(name string) string {
	return strings.ReplaceAll(strings.Join(tvWords(name), ""), "+", "")
}

// tvNameTelling is how long an adult channel's name is before a longer title that
// has it in it is taken for that channel's.
const tvNameTelling = 6

// tvTitleAdult reports whether the title of a stream with no channel is an adult
// channel's name, has one in it, or says as much itself.
func tvTitleAdult(title string, adult map[string]bool) bool {
	words := tvWords(title)
	for i, w := range words {
		if strings.Contains(w, tvKindAdult) || strings.Contains(w, "porn") || strings.HasPrefix(w, "eroti") || w == "18+" || w == "+18" {
			return true
		}
		run := ""
		for j, next := range words[i:] {
			run += strings.ReplaceAll(next, "+", "")
			whole := i == 0 && i+j == len(words)-1
			if adult[run] && (whole || len(run) >= tvNameTelling) {
				return true
			}
		}
	}
	return false
}

// TVPage is what a page can play.
type TVPage struct{ Secure bool } // served over https, where http streams are refused

// TVListOf are the stations of streams that a page can play and the rack may
// show, by name. A list with no channels gives none: nothing would say which
// streams are adult.
func TVListOf(channels []TVChannel, streams []TVStream, page TVPage) []TVStation {
	if len(channels) == 0 {
		return nil
	}
	known := make(map[string]*TVChannel, len(channels))
	names := map[string]bool{} // the adult channels'
	for i := range channels {
		c := &channels[i]
		id := strings.ToLower(c.ID)
		if tvAdult(c) {
			for _, n := range append([]string{c.Name}, c.Also...) {
				names[tvPlain(n)] = true
			}
		} else if was := known[id]; was != nil && tvAdult(was) {
			continue // named twice, once as adult
		}
		known[id] = c
	}
	delete(names, "")
	urls := map[string]bool{} // the adult streams', which may be there twice
	for _, s := range streams {
		if c := known[strings.ToLower(s.Channel)]; c != nil && tvAdult(c) {
			urls[s.URL] = true
		}
	}
	var out []TVStation
	for _, s := range streams {
		if s.Bound || urls[s.URL] || !tvPlayable(s.URL, page) {
			continue
		}
		station := TVStation{Name: strings.Join(strings.Fields(s.Title), " "), URL: s.URL, Country: TVUnlisted, Asked: true}
		if c := known[strings.ToLower(s.Channel)]; c != nil {
			station.Name, station.Country, station.Kinds, station.Asked = c.Name, c.Country, c.Kinds, tvGrownUp(c)
		} else if tvTitleAdult(s.Title+" "+s.Channel, names) || tvTitleAdult(s.Title, names) || names[tvPlain(s.Channel)] {
			continue
		}
		if s.Quality != "" {
			station.Name += " " + s.Quality
		}
		out = append(out, station)
	}
	order := make(map[string]string, len(out))
	for _, s := range out {
		order[s.Name] = strings.ToLower(s.Name)
	}
	slices.SortStableFunc(out, func(a, b TVStation) int { return strings.Compare(order[a.Name], order[b.Name]) })
	return out
}

// tvPlayable reports whether url is a stream a browser may play by itself: HLS,
// and over https from a page that is.
func tvPlayable(url string, page TVPage) bool {
	at, _, _ := strings.Cut(url, "?")
	return strings.HasSuffix(strings.ToLower(at), ".m3u8") &&
		(strings.HasPrefix(url, "https://") || !page.Secure && strings.HasPrefix(url, "http://"))
}

// TVPick is what the TV band is set to: a country's code or "" for all of them, a
// category or "", words of the name, and ALL.
type TVPick struct {
	Country, Kind, Find string
	All                 bool
}

// TVStations are those of list that pick lets on, in its order.
func TVStations(list []TVStation, pick TVPick) []TVStation {
	words := tvWords(pick.Find)
	var out []TVStation
	for _, s := range list {
		if s.Asked && !pick.All || pick.Country != "" && s.Country != pick.Country || pick.Kind != "" && !slices.Contains(s.Kinds, pick.Kind) {
			continue
		}
		name := strings.ToLower(s.Name)
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(name, w) }) {
			out = append(out, s)
		}
	}
	return out
}

// TVPlace is a country or a category, and how many stations it has.
type TVPlace struct {
	Name     string
	Stations int
}

// TVCountries are the countries with stations, by code, the unlisted streams
// last.
func TVCountries(list []TVStation, all bool) []TVPlace {
	return tvPlaces(list, TVPick{All: all}, func(s TVStation) []string { return []string{s.Country} })
}

// TVKinds are the categories of country's stations.
func TVKinds(list []TVStation, country string, all bool) []TVPlace {
	return tvPlaces(list, TVPick{Country: country, All: all}, func(s TVStation) []string { return s.Kinds })
}

func tvPlaces(list []TVStation, pick TVPick, of func(TVStation) []string) []TVPlace {
	count := map[string]int{}
	for _, s := range TVStations(list, pick) {
		for _, p := range of(s) {
			count[p]++
		}
	}
	out := make([]TVPlace, 0, len(count))
	for name, n := range count {
		out = append(out, TVPlace{name, n})
	}
	slices.SortFunc(out, func(a, b TVPlace) int {
		if (a.Name == TVUnlisted) != (b.Name == TVUnlisted) {
			if a.Name == TVUnlisted {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// The lists as text, a line for each entry with tabs between its fields and bars
// between the parts of one, which is what the page makes of the JSON.

// TVChannelsRead are the channels in text: id, name, other names, country,
// categories, and 0 for one that is not marked adult. A line cut short is taken
// for an adult channel's.
func TVChannelsRead(text string) []TVChannel {
	var out []TVChannel
	for line := range strings.SplitSeq(text, "\n") {
		if line == "" {
			continue
		}
		f := append(strings.Split(line, "\t"), "", "", "", "", "")
		out = append(out, TVChannel{ID: f[0], Name: f[1], Also: tvParts(f[2]), Country: f[3], Kinds: tvParts(f[4]), Adult: f[5] != "0"})
	}
	return out
}

// TVStreamsRead are the streams in text: channel, title, address, quality, and 1
// for one that wants headers.
func TVStreamsRead(text string) []TVStream {
	var out []TVStream
	for line := range strings.SplitSeq(text, "\n") {
		if f := strings.Split(line, "\t"); len(f) == 5 {
			out = append(out, TVStream{Channel: f[0], Title: f[1], URL: f[2], Quality: f[3], Bound: f[4] != "0"})
		}
	}
	return out
}

func tvParts(field string) []string {
	if field == "" {
		return nil
	}
	return strings.Split(field, "|")
}
