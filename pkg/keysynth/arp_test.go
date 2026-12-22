package keysynth

import (
	"slices"
	"testing"
)

func TestArpNotes(t *testing.T) {
	held := []int{67, 60, 64}
	for _, c := range []struct {
		mode    string
		octaves int
		want    []int
	}{
		{ArpUp, 1, []int{60, 64, 67}},
		{ArpDown, 1, []int{67, 64, 60}},
		{ArpUpDown, 1, []int{60, 64, 67, 64}},
		{ArpUp, 2, []int{60, 64, 67, 72, 76, 79}},
	} {
		if got := (Arp{Mode: c.mode, Octaves: c.octaves}).Notes(held); !slices.Equal(got, c.want) {
			t.Errorf("%s over %d plays %v, want %v", c.mode, c.octaves, got, c.want)
		}
	}
	if got := (Arp{Mode: ArpUpDown, Octaves: 1}).Notes([]int{60}); !slices.Equal(got, []int{60}) {
		t.Errorf("one key plays %v", got)
	}
	if got := (Arp{Mode: ArpUp, Octaves: 4}).Notes([]int{100}); !slices.Equal(got, []int{100}) {
		t.Errorf("past the top of the keys it plays %v", got)
	}
	if held[0] != 67 {
		t.Error("the keys held were put in order in place")
	}
}

func TestArpClock(t *testing.T) {
	if got := (Arp{Rate: "8t"}).StepSeconds(120); got != 0.5/3 {
		t.Errorf("an eighth triplet at 120 is %v s", got)
	}
	if at, k := ArpAlign(1.1, 0.5, 0.25); at != 1 || k != 2 {
		t.Errorf("1.1 aligns to %v, step %d", at, k)
	}
}
