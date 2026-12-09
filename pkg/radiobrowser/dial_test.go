package radiobrowser

import (
	"math"
	"reflect"
	"testing"
)

func names(ss []Station) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Name
	}
	return out
}

func TestDialOrderPutsDigitsFirstThenNamesAToZ(t *testing.T) {
	in := []Station{{Name: "KEXP"}, {Name: ".977 80s"}, {Name: "The Wave"}, {Name: "abc jazz"}, {Name: "Wave FM"}, {Name: "101 Smooth Jazz"}}
	got := names(DialOrder(in))
	want := []string{"101 Smooth Jazz", ".977 80s", "abc jazz", "KEXP", "The Wave", "Wave FM"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if in[0].Name != "KEXP" {
		t.Fatal("DialOrder reordered its argument")
	}
}

func TestDialOrderKeepsTheDirectoryOrderForTheSameName(t *testing.T) {
	in := []Station{{Name: "WALM", URL: "a"}, {Name: "walm", URL: "b"}}
	got := DialOrder(in)
	if got[0].URL != "a" || got[1].URL != "b" {
		t.Fatalf("got %v", got)
	}
}

func TestShortName(t *testing.T) {
	for _, c := range []struct{ name, code, want string }{
		{"Germany", "DE", "Germany"},
		{"The United States Of America", "US", "US"},
		{"Texas", "", "Texas"},
		{"North Carolina", "", "N Caroli"},
		{"Massachusetts", "", "Massachu"},
		{"  New   York ", "", "New York"},
	} {
		if got := ShortName(c.name, c.code, 8); got != c.want {
			t.Errorf("ShortName(%q, %q) = %q, want %q", c.name, c.code, got, c.want)
		}
	}
}

func TestFrequencyReadsTheBandFromTheName(t *testing.T) {
	for _, c := range []struct {
		name string
		band Band
		freq float64
	}{
		{"WRR 101.1 FM", BandFM, 101.1},
		{"KUSC 91.5 Los Angeles, CA (96kbps AAC)", BandFM, 91.5},
		{"Bloomberg 99.1/105.7 HD2", BandFM, 99.1},
		{"Z100 WHTZ FM 100.3 New York", BandFM, 100.3},
		{"Sangeet Radio FM 95.1 AM 1460 Houston, TX, US", BandFM, 95.1},
		{`WBBR 1130 "Bloomberg Radio" New York, NY`, BandAM, 1130},
		{"KFI AM 640", BandAM, 640},
		{"KACV 90 FM - Amarillo, TX", BandFM, 90},
		{"Amarillo College FM90", BandFM, 90},
		{"KURV news talk 710", BandAM, 710},
		{"1440 KEYS", BandAM, 1440},
		{"KGNB AM 1420 New Braunfels", BandAM, 1420},
		{"Rejoice 1110", BandNet, 0},
		{"181.FM - Super 70s", BandNet, 0},
		{"2000 FM - Country", BandNet, 0},
		{"Infowars - The War Room With Owen Shroyer", BandNet, 0},
		{"News Talk 1200 AM", BandAM, 1200},
		{".977 80s", BandNet, 0},
		{"011.FM - Golden Oldies", BandNet, 0},
		{"Classic Rock 109", BandNet, 0},
		{"104 Christmas Hits", BandNet, 0},
		{"SomaFM Groove Salad (128k MP3)", BandNet, 0},
	} {
		if b, f := Frequency(c.name); b != c.band || f != c.freq {
			t.Errorf("Frequency(%q) = %v %v, want %v %v", c.name, b, f, c.band, c.freq)
		}
	}
}

func TestDialOrderPutsFMThenAMThenNet(t *testing.T) {
	in := []Station{{Name: "KEXP"}, {Name: "WBBR 1130"}, {Name: "WRR 101.1 FM"}, {Name: "KUSC 91.5"}, {Name: "KFI AM 640"}}
	got := names(DialOrder(in))
	want := []string{"KUSC 91.5", "WRR 101.1 FM", "KFI AM 640", "WBBR 1130", "KEXP"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDialLayoutPutsAStationAtItsFrequency(t *testing.T) {
	ss := DialOrder([]Station{{Name: "WRR 101.1 FM"}, {Name: "KEXP"}, {Name: "Jazz24"}})
	d := DialLayout(ss, 0)
	if len(d.Spans) != 2 || d.Spans[0].Band != BandFM || d.Spans[1].Band != BandNet {
		t.Fatalf("spans %v", d.Spans)
	}
	fm := d.Spans[0]
	want := fm.From + (fm.To-fm.From)*(101.1-dialFMLow)/(dialFMHigh-dialFMLow)
	if math.Abs(d.At[0]-want) > 1e-9 {
		t.Fatalf("WRR at %v, want %v", d.At[0], want)
	}
	var on100 float64
	for _, f := range d.Figures {
		if f.Text == "100" {
			on100 = f.At
		}
	}
	if !(on100 < d.At[0]) || d.At[0]-on100 > 0.1*(fm.To-fm.From) {
		t.Fatalf("101.1 at %v should sit just right of the printed 100 at %v", d.At[0], on100)
	}
	if !(d.At[1] > fm.To && d.At[2] > d.At[1]) {
		t.Fatalf("NET stations at %v should follow the FM band in order", d.At)
	}
	if got := DialNearest(d.At, d.At[2]+0.001); got != 2 {
		t.Fatalf("DialNearest = %d, want 2", got)
	}
}

func TestDialLayoutSkipsAFigureThatWouldTouchTheOneBefore(t *testing.T) {
	ss := DialOrder([]Station{{Name: "Ab"}, {Name: "Ac"}, {Name: "B"}, {Name: "C"}})
	d := DialLayout(ss, 0.3)
	var got []string
	for _, f := range d.Figures {
		got = append(got, f.Text)
	}
	if !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("figures %q, want A and B", got)
	}
}

func TestDialBandKeepsOneBandInOrder(t *testing.T) {
	ss := DialOrder([]Station{{Name: "KEXP"}, {Name: "WRR 101.1 FM"}, {Name: "KUSC 91.5"}, {Name: "WBBR 1130"}})
	if got := names(DialBand(ss, BandFM)); !reflect.DeepEqual(got, []string{"KUSC 91.5", "WRR 101.1 FM"}) {
		t.Fatalf("FM %q", got)
	}
	if got := names(DialBand(ss, BandNet)); !reflect.DeepEqual(got, []string{"KEXP"}) {
		t.Fatalf("NET %q", got)
	}
}
