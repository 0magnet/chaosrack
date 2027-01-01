package attractor

import (
	"slices"
	"testing"
)

// A section with several bays names each one apart, in order.
func TestBayKeysNameASectionsBaysApart(t *testing.T) {
	got := bayKeys([]string{"cat-visual", "display", "gen", "gen", "gen", "mod"})
	want := []string{"cat-visual#0", "display#0", "gen#0", "gen#1", "gen#2", "mod#0"}
	if !slices.Equal(got, want) {
		t.Errorf("bayKeys = %v, want %v", got, want)
	}
}

// A saved order puts the bays it names where it says, and a bay it does not
// name stays at its factory place.
func TestArrangeBaysKeepsTheSavedOrderAndPlacesTheRest(t *testing.T) {
	factory := []string{"a#0", "b#0", "c#0", "d#0"}
	for _, c := range []struct {
		saved, want []string
		why         string
	}{
		{nil, factory, "nothing saved: the factory order"},
		{[]string{"d#0", "c#0", "b#0", "a#0"}, []string{"d#0", "c#0", "b#0", "a#0"}, "every bay named"},
		{[]string{"c#0", "a#0"}, []string{"c#0", "b#0", "a#0", "d#0"}, "two named, the other two at their places"},
		{[]string{"gone#0", "b#0", "b#0"}, []string{"a#0", "b#0", "c#0", "d#0"}, "a bay no longer there, and a duplicate, are dropped"},
	} {
		if got := arrangeBays(factory, c.saved); !slices.Equal(got, c.want) {
			t.Errorf("%s: arrangeBays(%v) = %v, want %v", c.why, c.saved, got, c.want)
		}
	}
}

// One screw moves a bay one place, and past either end it comes round.
func TestMoveBayStepsAndComesRound(t *testing.T) {
	o := []string{"a", "b", "c", "d"}
	for _, c := range []struct {
		i, dir int
		want   []string
	}{
		{2, -1, []string{"a", "c", "b", "d"}},
		{1, 1, []string{"a", "c", "b", "d"}},
		{0, -1, []string{"b", "c", "d", "a"}}, // the top pushed up goes to the bottom
		{3, 1, []string{"d", "a", "b", "c"}},  // the bottom pushed down goes to the top
		{9, 1, o},
	} {
		if got := moveBay(o, c.i, c.dir); !slices.Equal(got, c.want) {
			t.Errorf("moveBay(%d, %d) = %v, want %v", c.i, c.dir, got, c.want)
		}
	}
	if !slices.Equal(o, []string{"a", "b", "c", "d"}) {
		t.Errorf("moveBay changed the order it was given: %v", o)
	}
}

// Moving the Video's bays up in the factory order leaves an order somebody made
// as it is, and one that was only the old factory order is the new one.
func TestASavedBayOrderOutlivesTheVideosMove(t *testing.T) {
	factory := []string{"display#0", "console#0", "video#0", "video#1", "radio#0", "effects#0", "gen#0", "mod#0"}
	before := []string{"display#0", "console#0", "radio#0", "effects#0", "video#0", "video#1", "gen#0", "mod#0"}
	if got := bayOrderVideoLast(factory); !slices.Equal(got, before) {
		t.Fatalf("the order before is %v, want %v", got, before)
	}
	own := []string{"display#0", "console#0", "gen#0", "radio#0", "effects#0", "video#0", "video#1", "mod#0"}
	marked := func(o []string) []string { return append([]string{bayOrderMark}, o...) }
	for _, c := range []struct {
		saved, want []string
		why         string
	}{
		{nil, factory, "nothing saved"},
		{before, factory, "a bay moved and moved back, before"},
		{own, own, "an order of one's own, from before"},
		{marked(own), own, "an order of one's own, since"},
		{marked(before), before, "the Video's bays moved down again by hand"},
		{marked(factory), factory, "a bay moved and moved back, since"},
	} {
		if got := arrangeBays(factory, bayOrderOwn(factory, c.saved)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.why, got, c.want)
		}
	}
}

// The Radio had a bay of its own, under the Video's, and stands in theirs now: an order
// from then keeps every other bay where it was put.
func TestASavedBayOrderOutlivesTheRadiosBay(t *testing.T) {
	factory := []string{"display#0", "console#0", "video#0", "video#1", "effects#0", "gen#0", "mod#0"}
	marked := func(o ...string) []string { return append([]string{bayOrderMark}, o...) }
	for _, c := range []struct {
		saved, want []string
		why         string
	}{
		{marked("display#0", "console#0", "video#0", "video#1", "radio#0", "effects#0", "gen#0", "mod#0"), factory, "the factory's order"},
		{[]string{"display#0", "console#0", "radio#0", "effects#0", "video#0", "video#1", "gen#0", "mod#0"}, factory, "the factory's order at first"},
		{
			marked("radio#0", "gen#0", "display#0", "console#0", "video#0", "video#1", "effects#0", "mod#0"),
			[]string{"gen#0", "display#0", "console#0", "video#0", "video#1", "effects#0", "mod#0"}, "the Radio and the Generators at the top",
		},
	} {
		if got := arrangeBays(factory, bayOrderOwn(factory, c.saved)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.why, got, c.want)
		}
	}
}

// The Video scopes' bay is new: an order from before has it after the Picture's, wherever
// that is, and needs no mark for it.
func TestASavedBayOrderTakesTheVideoScopesIn(t *testing.T) {
	factory := []string{"display#0", "console#0", "video#0", "video#1", "video#2", "radio#0", "effects#0", "gen#0", "mod#0"}
	last := []string{"display#0", "console#0", "radio#0", "effects#0", "video#0", "video#1", "gen#0", "mod#0"}
	marked := func(o ...string) []string { return append([]string{bayOrderMark}, o...) }
	for _, c := range []struct {
		saved, want []string
		why         string
	}{
		{marked("display#0", "console#0", "video#0", "video#1", "radio#0", "effects#0", "gen#0", "mod#0"), factory, "the factory's order"},
		{last, factory, "the factory's order at first"},
		{
			marked("gen#0", "display#0", "console#0", "video#0", "video#1", "radio#0", "effects#0", "mod#0"),
			[]string{"gen#0", "display#0", "console#0", "video#0", "video#1", "video#2", "radio#0", "effects#0", "mod#0"}, "the Generators at the top",
		},
	} {
		if got := arrangeBays(factory, bayOrderOwn(factory, c.saved)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.why, got, c.want)
		}
	}
}

// The Looks bay is new: an order from before has it under the Display's.
func TestASavedBayOrderTakesTheLooksIn(t *testing.T) {
	factory := []string{"cat-visual#0", "display#0", "looks#0", "console#0", "video#0", "gen#0"}
	saved := []string{bayOrderMark, "gen#0", "cat-visual#0", "display#0", "console#0", "video#0"}
	want := []string{"gen#0", "cat-visual#0", "display#0", "looks#0", "console#0", "video#0"}
	if got := arrangeBays(factory, bayOrderOwn(factory, saved)); !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// Packing the bays as they stand gives them again: a page that lays itself out twice
// leaves a moved bay where it is.
func TestAMovedBayIsPackedWhereItStands(t *testing.T) {
	items := []packItem{{Key: "keys", Section: secGen, Slots: 12}, {Key: "looper", Section: secGen, Slots: 12}, {Key: "drums", Section: secGen, Slots: 11}}
	units := [][]int{{0}, {1}, {2}}
	saved := []string{bayOrderMark, "gen#2", "gen#0", "gen#1"}
	arranged, edit, packed := bayUnitsArrange(items, units, saved)
	if !slices.Equal(edit.Keys, saved[1:]) || !slices.Equal(packed, []int{2, 0, 1}) {
		t.Fatalf("names %v, packed %v", edit.Keys, packed)
	}
	for i, at := range packed {
		if !slices.Equal(arranged[i], units[at]) {
			t.Errorf("bay %d holds %v, packed at %d as %v", i, arranged[i], at, units[at])
		}
	}
}
