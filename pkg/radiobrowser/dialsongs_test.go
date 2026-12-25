package radiobrowser

import "testing"

func TestSongsStandEvenlyAndNumbered(t *testing.T) {
	for _, c := range []struct{ count, ticks, figures int }{{0, 0, 0}, {1, 1, 1}, {12, 12, 12}, {100, 100, 20}, {10000, 250, 20}} {
		d := DialSongs(c.count, DialLabelGap)
		if len(d.At) != c.count || len(d.Figures) != c.figures {
			t.Errorf("%d songs: %d places and %d figures, want %d", c.count, len(d.At), len(d.Figures), c.figures)
		}
		if len(d.Ticks) > c.ticks || c.ticks > 0 && len(d.Ticks) < c.ticks-60 {
			t.Errorf("%d songs: %d ticks, want about %d", c.count, len(d.Ticks), c.ticks)
		}
		for i := 1; i < len(d.Figures); i++ {
			if d.Figures[i].At-d.Figures[i-1].At < DialLabelGap {
				t.Errorf("%d songs: figures %s and %s touch", c.count, d.Figures[i-1].Text, d.Figures[i].Text)
			}
		}
	}
	d := DialSongs(3, DialLabelGap)
	if d.At[1] != 0.5 || d.Figures[0].Text != "1" || DialNearest(d.At, 0.9) != 2 {
		t.Errorf("three songs stand at %v, numbered %v", d.At, d.Figures)
	}
}

// Stations have a tick each, as before there were songs.
func TestEveryStationHasATick(t *testing.T) {
	d := DialLayout([]Station{{Name: "A"}, {Name: "B"}, {Name: "WRR 101.1 FM"}}, DialLabelGap)
	if len(d.Ticks) != len(d.At) || len(d.At) != 3 {
		t.Errorf("%d ticks for %d stations", len(d.Ticks), len(d.At))
	}
	if BandFile.String() != "FILE" {
		t.Errorf("the songs' band is %s", BandFile)
	}
}
