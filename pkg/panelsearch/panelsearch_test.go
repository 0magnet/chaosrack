package panelsearch

import (
	"slices"
	"testing"
)

var rack = []Entry{
	{ID: "syn-tempo", Address: "9.4.3", Label: "Tempo", Module: "Sequencer", Text: "Beats a minute."},
	{ID: "loop-len", Address: "9.4", Label: "Bars", Module: "Looper", Text: "How long a loop is, at the tempo."},
	{ID: "camera-zoom", Address: "2.9.4", Label: "Zoom", Module: "View", Text: "How near the camera is."},
	{ID: "dly-time", Address: "11.9.4", Label: "Time", Module: "Delay", Text: "The time between echoes."},
	{ID: "color-map", Address: "3.1.1", Label: "Palette", Module: "Color", Text: "Which colors the model is drawn in, dark or LIGHT."},
	{ID: "lorenz-sigma", Label: "σ", Module: "Model", Text: "The Prandtl number.", Owner: "lorenz", OwnerLabel: "Lorenz"},
	{Kind: Model, ID: "beat-tempo", Label: "Tempo", Module: "Rhythm"},
	{Kind: Model, ID: "lorenz", Label: "Lorenz", Module: "Classics", Text: "The butterfly."},
	{Kind: Passage, ID: "color-map=5", Label: "heat", Text: "Black through red to white."},
}

func TestFind(t *testing.T) {
	x := IndexNew(rack)
	for _, c := range []struct {
		name, query string
		want        []string // ids, the best first
	}{
		{"nothing typed", "  ", nil},
		{"nothing found", "xylophone", nil},
		{"an address whole", "9.4.3", []string{"syn-tempo"}},
		{"an address begun, the whole one first, none inside another", "9.4", []string{"loop-len", "syn-tempo"}},
		{"an address only from its start", "4.3", nil},
		{"an id", "dly-time", []string{"dly-time"}},
		{"the id over the label over the text, a control over a model", "tempo", []string{"syn-tempo", "beat-tempo", "loop-len"}},
		{"case does not matter", "PALETTE", []string{"color-map"}},
		{"nor does it in the manual", "light", []string{"color-map"}},
		{"a part of a word", "utterf", []string{"lorenz"}},
		{"every word must match", "color palette", []string{"color-map"}},
		{"in any field", "looper long", []string{"loop-len"}},
		{"one that is missing leaves it out", "zoom echoes", nil},
		{"a letter that is not ASCII", "Σ", []string{"lorenz-sigma"}},
		{"a model by its whole name before its knobs", "lorenz", []string{"lorenz", "lorenz-sigma"}},
		{"the manual's own entries last", "white", []string{"color-map=5"}},
	} {
		var got []string
		for _, e := range x.Find(c.query, 0) {
			got = append(got, e.ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q finds %v, want %v", c.name, c.query, got, c.want)
		}
	}
}

func TestFindAtMostAndInOrder(t *testing.T) {
	x := IndexNew([]Entry{{Kind: Model, ID: "m-a"}, {ID: "c-a"}, {ID: "c-b"}, {ID: "c-c"}})
	got := x.Find("c", 2)
	if len(got) != 2 || got[0].ID != "c-a" || got[1].ID != "c-b" {
		t.Errorf("the first two are %v", got)
	}
	if got := x.Find("a", 0); len(got) != 2 || got[0].ID != "c-a" {
		t.Errorf("a control comes before a model that fits as well: %v", got)
	}
	if got := (*Index)(nil).Find("a", 0); got != nil {
		t.Errorf("no index finds %v", got)
	}
}

func TestWordFit(t *testing.T) {
	for _, c := range []struct {
		text, word string
		want       int
	}{
		{"", "a", fitNone}, {"zoom", "zoom", fitAll}, {"zoom out", "zoo", fitStart}, {"syn-tempo", "tempo", fitWhole},
		{"bazoom zoom", "zoom", fitWhole}, {"bazoom", "zoom", fitInside}, {"éa", "a", fitInside},
	} {
		if got := wordFit(c.text, c.word); got != c.want {
			t.Errorf("%q in %q fits %d, want %d", c.word, c.text, got, c.want)
		}
	}
}

func TestBefore(t *testing.T) {
	x := IndexNew(rack)
	if got := x.Before(Passage).Find("white", 0); len(got) != 0 {
		t.Errorf("without the manual's own entries: %v", got)
	}
	if got := x.Before(Model).Find("lorenz", 0); len(got) != 1 || got[0].ID != "lorenz-sigma" {
		t.Errorf("without the models: %v", got)
	}
	if got := x.Before(Kind(9)).Find("white", 0); len(got) != 1 {
		t.Errorf("before a kind there is none of: %v", got)
	}
}
