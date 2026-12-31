package rackhost

import "testing"

// A link puts back every model's knobs that it does not name, on the model that is on too.
func TestALinkPutsBackTheKnobsItDoesNotName(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "lorenz-s", "14", "lorenz-intg", "1", "lorenz-hold", "0.4", r.selector, "globe", "globe-lat", "62")
	if _, _, _, err := r.LinkLoad("#globe", false); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"globe-lat", "lorenz-s", "lorenz-intg", "lorenz-hold"} {
		if v := r.value(id); !linkSame(v, r.calib[id]) {
			t.Errorf("%s is still at %s, and is at %s where the rack opens", id, v, r.calib[id])
		}
	}
	set(t, r, "globe-lat", "62")
	if _, _, _, err := r.LinkLoad("#globe&p.lon=30", true); err != nil {
		t.Fatal(err)
	}
	if v := r.value("globe-lat"); v != "62" {
		t.Errorf("a link merged in put LAT to %s", v)
	}
}

// A flow's INTG, HOLD and LOOP are in its link, by the keys that the page has for them.
func TestALinkHasTheKnobsEveryFlowHas(t *testing.T) {
	r, other := newRack(t), newRack(t)
	set(t, r, r.selector, "lorenz", "lorenz-intg", "1", "lorenz-hold", "0.4", "lorenz-loop", "3")
	link := r.LinkNow()
	if want := "lorenz&p.intg=1&p.hold=0.4&p.loop=3&op=1"; link != want {
		t.Errorf("the link is %s, and the page's %s", link, want)
	}
	if _, skipped, _, err := other.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	for _, id := range []string{"lorenz-intg", "lorenz-hold", "lorenz-loop"} {
		if got, want := other.value(id), r.value(id); got != want {
			t.Errorf("%s comes out at %s, was %s", id, got, want)
		}
	}
}
