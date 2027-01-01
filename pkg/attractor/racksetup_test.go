package attractor

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racklayout"
)

// What the editor does to the bays comes back from its record, and a bay that is away
// keeps its place.
func TestBayEditComesBackFromItsRecord(t *testing.T) {
	e := BayEdit{Keys: []string{"a#0", "b#0", "b#1", "c#0"}}
	e.Put("c#0", "b#0")
	if want := []string{"a#0", "c#0", "b#0", "b#1"}; !slices.Equal(e.Keys, want) {
		t.Fatalf("the last put second gives %v, want %v", e.Keys, want)
	}
	e.Put("a#0", "")
	e.Put("gone#0", "a#0")
	e.Put("b#1", "b#1")
	if want := []string{"c#0", "b#0", "b#1", "a#0"}; !slices.Equal(e.Keys, want) {
		t.Fatalf("the first put last gives %v, want %v", e.Keys, want)
	}
	if !e.PutAway("b#0", true) || e.PutAway("b#0", true) || e.PutAway("gone#0", true) {
		t.Error("b#0 goes away once, and a bay that is none not at all")
	}
	back := bayEditOf(bayOrderDecode(e.Record())[1:])
	if !slices.Equal(back.Keys, e.Keys) || !back.Away["b#0"] || back.Shown() != 3 {
		t.Errorf("%s came back as %+v", e.Record(), back)
	}
	e.PutAway("c#0", true)
	e.PutAway("b#1", true)
	if e.PutAway("a#0", true) || e.Shown() != 1 {
		t.Error("the last bay was put away")
	}
	if !e.PutAway("b#0", false) || e.Away["b#0"] {
		t.Error("b#0 did not come back")
	}
}

// A screw moves a bay by one that is seen.
func TestAScrewPassesTheBaysThatAreAway(t *testing.T) {
	e := BayEdit{Keys: []string{"a", "b", "c", "d"}, Away: map[string]bool{"b": true}}
	for _, c := range []struct {
		key  string
		dir  int
		want string
	}{{"a", 1, "b c a d"}, {"c", -1, "c a b d"}, {"d", -1, "a b d c"}, {"a", -1, "b c d a"}, {"gone", 1, "a b c d"}} {
		if got := strings.Join(e.Turned(c.key, c.dir).Keys, " "); got != c.want {
			t.Errorf("the screw of %s turned %d gives %s, want %s", c.key, c.dir, got, c.want)
		}
	}
}

func TestRackSetupsAreKeptByName(t *testing.T) {
	var s RackSetups
	s = s.With(RackSetup{Name: " two  decks ", Bays: "order2,a#0"}).With(RackSetup{Name: "Live", Bays: "order2,b#0"}).With(RackSetup{Name: "  "})
	s = s.With(RackSetup{Name: "Live", Bays: "order2,-b#0,a#0", Modules: "x"})
	back := RackSetupsRead(s.Record())
	if len(back) != 2 || back[0].Name != "Live" || back[1].Name != "two decks" {
		t.Fatalf("they came back as %+v", back)
	}
	if one, ok := back.Named("Live"); !ok || one.Bays != "order2,-b#0,a#0" || one.Modules != "x" {
		t.Errorf("Live is %+v", one)
	}
	if left := back.Without("Live"); len(left) != 1 || len(back) != 2 {
		t.Errorf("without Live there are %+v", left)
	}
	for _, bad := range []string{"", "{", "null", `{"name":1}`} {
		if got := RackSetupsRead(bad); len(got) != 0 {
			t.Errorf("%q has %+v", bad, got)
		}
	}
}

// The rack stands as a setup has it: a bay that is away keeps its modules together and is
// said to be away, and one the setup does not name is there.
func TestRackArrangeHasTheBaysThatAreAway(t *testing.T) {
	items := []packItem{{Key: "keys", Section: secGen, Slots: 12}, {Key: "looper", Section: secGen, Slots: 12}, {Key: "drums", Section: secGen, Slots: 11}}
	all := RackArrange(items, nil, "")
	if len(all.Gone) > 0 || len(all.Keys) != 3 || !slices.Equal(all.Keys, all.Edit.Keys) {
		t.Fatalf("the standard rack has %v, of %v", all.Keys, all.Edit.Keys)
	}
	e := BayEdit{Keys: slices.Clone(all.Keys)}
	e.Put(all.Keys[0], "")
	e.PutAway(all.Keys[1], true)
	got := RackArrange(items, racklayout.Decode("").Order, e.Record())
	if !slices.Equal(got.Keys, e.Keys[1:]) || got.Edit.Record() != e.Record() {
		t.Errorf("it stands as %v of %s, want %s", got.Keys, got.Edit.Record(), e.Record())
	}
	if len(got.Gone) != 1 || got.Gone[0][0].Key != "looper" || got.Bays[1][0].Key != "keys" {
		t.Errorf("the bays are %v and away are %v", got.Bays, got.Gone)
	}
	short := RackArrange(items, nil, bayOrderMark+",-"+all.Keys[1])
	if len(short.Edit.Keys) != 3 || len(short.Bays) != 2 || !short.Edit.Away[all.Keys[1]] {
		t.Errorf("a record of one bay gives %+v", short.Edit)
	}
}
