package videodeck

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func tvMade() ([]TVChannel, []TVStream) {
	channels := []TVChannel{
		{ID: "News.us", Name: "City News", Country: "US", Kinds: []string{"news"}},
		{ID: "Kids.us", Name: "Kids", Country: "US", Kinds: []string{"kids", "education"}},
		{ID: "Meteo.fr", Name: "Météo", Country: "FR", Kinds: []string{"weather"}},
		{ID: "Marked.us", Name: "Marked Channel", Also: []string{"The Other Name"}, Country: "US", Kinds: []string{"movies"}, Adult: true},
		{ID: "Cat.us", Name: "Silk", Country: "US", Kinds: []string{"movies", "XXX"}},
		{ID: "AdultSwim.us", Name: "Adult Swim", Country: "US", Kinds: []string{"entertainment"}},
		{ID: "MusicBoxSexy.cz", Name: "Music Box Sexy", Country: "CZ", Kinds: []string{"music"}},
		{ID: "Late.ru", Name: "Cartoons 18+", Country: "RU", Kinds: []string{"animation"}},
		{ID: "Songs.ca", Name: "Pop Adult", Country: "CA", Kinds: []string{"music"}},
	}
	var streams []TVStream
	add := func(channel, title, url string) {
		streams = append(streams, TVStream{Channel: channel, Title: title, URL: "https://" + url + ".m3u8"})
	}
	for _, c := range channels {
		add(c.ID, c.Name, c.ID)
	}
	add("", "Town Hall", "hall")
	add("", "Marked Channel HD", "m1")
	add("", "the other-name (720p)", "m2")
	add("", "SILK", "m3")
	add("", "Silk Road Travels", "road")
	add("", "Hot XXX Movies", "m4")
	add("", "Twice", "Marked.us")
	add("Gone.us", "An Entry Gone", "gone")
	add("marked.US", "Its id in other letters", "m5")
	return channels, streams
}

func tvNames(list []TVStation) (names []string) {
	for _, s := range list {
		names = append(names, s.Name)
	}
	return names
}

func TestTheFamilyListHasOnlyKnownChannels(t *testing.T) {
	list := tvListMade(t)
	got := tvNames(TVStations(list, TVPick{}))
	if want := []string{"City News", "Kids", "Météo", "Pop Adult"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

func tvListMade(t *testing.T) []TVStation {
	t.Helper()
	channels, streams := tvMade()
	return TVListOf(channels, streams, TVPage{Secure: true})
}

func TestALLAddsTheUnlistedAndTheGrownUpAlone(t *testing.T) {
	got := tvNames(TVStations(tvListMade(t), TVPick{All: true}))
	want := []string{"Adult Swim", "An Entry Gone", "Cartoons 18+", "City News", "Kids", "Music Box Sexy", "Météo", "Pop Adult", "Silk Road Travels", "Town Hall"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// Whatever is asked of the list, the channels it marks adult are not there: not
// by their mark, their category, their names, or their addresses.
func TestNothingBringsInTheAdultChannels(t *testing.T) {
	list := tvListMade(t)
	adult := []string{"marked", "silk", "other", "xxx", "twice", "m1", "m2", "m3", "m4", "m5"}
	for _, find := range append(adult, "") {
		for _, country := range []string{"", "US", TVUnlisted} {
			for _, kind := range []string{"", "movies", "xxx", "XXX"} {
				for _, s := range TVStations(list, TVPick{Country: country, Kind: kind, Find: find, All: true}) {
					if s.Name != "Silk Road Travels" && slices.ContainsFunc(adult, func(a string) bool {
						return strings.Contains(strings.ToLower(s.Name+strings.TrimSuffix(s.URL, ".m3u8")), a)
					}) {
						t.Errorf("%q in %q %q finds %s at %s", find, country, kind, s.Name, s.URL)
					}
				}
			}
		}
	}
	for _, place := range append(TVKinds(list, "", true), TVKinds(list, "US", true)...) {
		if strings.EqualFold(place.Name, "xxx") {
			t.Error("KIND has a position for them")
		}
	}
}

func TestAListThatSaysNothingGivesNothing(t *testing.T) {
	channels, streams := tvMade()
	if got := TVListOf(nil, streams, TVPage{}); len(got) != 0 {
		t.Errorf("%d stations with no channels to tell them by", len(got))
	}
	for _, line := range []string{"Marked.us", "Marked.us\tMarked\t\tUS\tmovies", "Marked.us\tMarked\t\tUS\tmovies\t", "Marked.us\tMarked\t\tUS\tmovies\t1"} {
		if c := TVChannelsRead(line + "\n"); len(c) != 1 || !c[0].Adult {
			t.Errorf("%q is read as %+v", line, c)
		}
	}
	// Twice in the list, once unmarked, in either order.
	twice := TVChannel{ID: "Marked.us", Name: "Marked Channel", Country: "US"}
	for _, cs := range [][]TVChannel{append([]TVChannel{twice}, channels...), append(slices.Clone(channels), twice)} {
		if got := TVStations(TVListOf(cs, streams, TVPage{}), TVPick{All: true, Find: "marked"}); len(got) != 0 {
			t.Errorf("found %+v", got)
		}
	}
}

func TestStreamsAPageCannotPlayAreLeftOut(t *testing.T) {
	channels, _ := tvMade()
	streams := TVStreamsRead("News.us\tCity News\thttps://a/x.m3u8?k=1\t720p\t0\nNews.us\tn\thttp://b/x.m3u8\t\t0\nNews.us\tn\thttps://c/x.mpd\t\t0\nNews.us\tn\thttps://d/x.m3u8\t\t1\nshort\n")
	if got := TVListOf(channels, streams, TVPage{Secure: true}); len(got) != 1 || got[0].Name != "City News 720p" {
		t.Errorf("a secure page has %+v", got)
	}
	if got := TVListOf(channels, streams, TVPage{}); len(got) != 2 {
		t.Errorf("a plain page has %+v", got)
	}
}

func TestPlacesAreThoseWithStations(t *testing.T) {
	list := tvListMade(t)
	if got, want := TVCountries(list, false), []TVPlace{{"CA", 1}, {"FR", 1}, {"US", 2}}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
	if got := TVCountries(list, true); got[len(got)-1] != (TVPlace{TVUnlisted, 3}) {
		t.Errorf("the unlisted are not last: %v", got)
	}
	if got, want := TVKinds(list, "US", false), []TVPlace{{"education", 1}, {"kids", 1}, {"news", 1}}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

func TestDeadStationsArePassedOver(t *testing.T) {
	urls := []string{"a", "b", "c"}
	at := func(i int) string { return urls[i] }
	var d DeadList
	now := time.Unix(1000, 0)
	d.Refused("b", now)
	for _, c := range [][3]int{{1, 1, 2}, {1, -1, 0}, {3, 1, 0}, {-1, -1, 2}, {0, 1, 0}} {
		if got, ok := d.Next(c[0], c[1], 3, now, at); !ok || got != c[2] {
			t.Errorf("from %d by %d: %d %t, want %d", c[0], c[1], got, ok, c[2])
		}
	}
	d.Refused("a", now)
	d.Refused("c", now)
	if _, ok := d.Next(0, 1, 3, now, at); ok {
		t.Error("a dead station is on")
	}
	if _, ok := d.Next(0, 1, 0, now, at); ok {
		t.Error("there is a station in an empty list")
	}
	d.Fresh()
	for i := 1; d.Refused("x", now); i++ {
		if i > DeadMost {
			t.Fatal("it never stops looking")
		}
	}
}

func TestVideosAreToldFromSongs(t *testing.T) {
	for _, c := range []struct {
		name, media string
		want        bool
	}{{"a.MP4", "", true}, {"a.webm", "video/webm", true}, {"a.ogg", "video/ogg", false}, {"a.ogv", "", true}, {"clip", "video/mp4", true}, {"a.mp3", "audio/mpeg", false}, {"a.txt", "", false}} {
		if got := Video(c.name, c.media); got != c.want {
			t.Errorf("%s %s: %t", c.name, c.media, got)
		}
	}
}

// A station that was only slow comes back soon, and one that refused much later:
// a busy computer must not empty the dial.
func TestASlowStationComesBack(t *testing.T) {
	var d DeadList
	now := time.Unix(1000, 0)
	d.Late("http://a/slow", now)
	d.Refused("http://b/gone", now)
	for _, c := range []struct {
		after      time.Duration
		slow, gone bool
	}{{0, true, true}, {deadLate, false, true}, {deadRefused, false, false}} {
		at := now.Add(c.after)
		if slow, gone := d.Has("http://a/slow", at), d.Has("http://b/gone", at); slow != c.slow || gone != c.gone {
			t.Errorf("after %v: slow %t, gone %t", c.after, slow, gone)
		}
	}
	d.Played("http://b/gone")
	if d.Has("http://b/gone", now) {
		t.Error("one that played is passed over")
	}
}

// A site none of whose stations plays is passed over whole, and one with some
// that do is not.
func TestASiteThatRefusesIsPassedOver(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, plays := range []bool{false, true} {
		var d DeadList
		if plays {
			d.Played("https://site/one")
		}
		for i := range deadSiteMost {
			if d.Has("https://site/next", now) {
				t.Fatalf("passed over after %d", i)
			}
			address := "https://site/" + strconv.Itoa(i)
			d.Refused(address, now)
			d.Refused(address, now) // a second time says nothing new
		}
		if got := d.Has("https://site/next", now); got == plays {
			t.Errorf("one played %t: passed over %t", plays, got)
		}
		if d.Has("https://other/next", now) {
			t.Error("another site's is passed over")
		}
	}
}
