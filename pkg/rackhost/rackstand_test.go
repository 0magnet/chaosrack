package rackhost

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racklayout"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// standOf is where module key stands, in a test.
func standOf(t *testing.T, r *Rack, key string) *moduleStand {
	t.Helper()
	m := r.stand.module(key)
	if m == nil {
		t.Fatalf("no module %q is in the catalog's picture", key)
	}
	return m
}

// A bay that is put away is off the rack with its controls' places and addresses, the ones
// below it move up, and it goes on working. Back again, all is as it was.
func TestABayPutAwayGoesOnWorking(t *testing.T) {
	r := newRack(t)
	const id = "fx-cru-bits"
	was, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	crush := standOf(t, r, "crush")
	bay := crush.bay
	below := r.stand.now.Bays[bay+1][0].Key
	r.mu.Lock()
	e := r.stand.now.Edit
	e.PutAway(r.stand.now.Keys[bay], true)
	r.standSet(r.stand.now.Flat, e.Record())
	r.mu.Unlock()
	now, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	if _, there := now.Ctls[id]; there || now.H >= was.H || len(r.stand.now.Bays) != len(r.stand.bayTops)-1 {
		t.Errorf("the bay is still there, the panel is %g high and was %g", now.H, was.H)
	}
	if at := standOf(t, r, below).bayNow; at != bay {
		t.Errorf("%s stands in bay %d, want %d", below, at, bay)
	}
	set(t, r, id, "5")
	all, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		if c.ID == id && (c.Value != "5" || c.Loc != "") {
			t.Errorf("%s says %s at %q", id, c.Value, c.Loc)
		}
	}
	if items, _, _ := r.Modules(); slices.ContainsFunc(items, func(i racksurface.Item) bool { return i.Key == "crush" }) { //nolint:errcheck // it has none
		t.Error("the modules have crush")
	}
	r.mu.Lock()
	r.standSet(r.stand.now.Flat, "")
	r.mu.Unlock()
	back, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	if back.Ctls[id] != was.Ctls[id] || r.stand.moved || len(back.Ctls) != len(was.Ctls) {
		t.Error("the bay did not come back as it was")
	}
}

// carry drags module key by its header to a share across module over.
func carry(t *testing.T, r *Rack, key, over string, across float64) {
	t.Helper()
	a := standOf(t, r, key).plateNow()
	x, y := a[0]+a[2]-6, a[1]+6
	if !r.RackHeld(x, y) {
		t.Fatalf("the header of %q takes no hold", key)
	}
	b := standOf(t, r, over).plateNow()
	for _, step := range []struct {
		kind string
		x, y float64
	}{{"click", x, y}, {"drag", b[0] + b[2]*across, b[1] + b[3]/2}, {"release", 0, 0}} {
		if err := r.Act(0, step.x, step.y, step.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// Every module of the catalog is found, and the rack stands as the catalog has it until
// a hand moves something.
func TestTheRackStandsAsTheCatalogHasIt(t *testing.T) {
	r := newRack(t)
	if len(r.stand.modules) != len(r.cat.Modules) {
		t.Fatalf("%d of the catalog's %d modules found", len(r.stand.modules), len(r.cat.Modules))
	}
	r.mu.Lock()
	r.standSet(r.stand.now.Flat, "")
	r.mu.Unlock()
	if r.stand.moved {
		t.Error("the catalog's own order moves the modules")
	}
	for _, m := range r.stand.modules {
		if m.dx != 0 || m.dy != 0 {
			t.Errorf("%s is %g, %g from its place", m.key, m.dx, m.dy)
		}
	}
}

// A module carried by its header is packed where the page packs it, with its controls,
// their addresses and their boxes, and a hand on it still finds them.
func TestAModuleIsCarriedByItsHeader(t *testing.T) {
	r := newRack(t)
	kept := mapStore{}
	r.StoreSet(kept)
	before, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	const id = "fx-cru-bits"
	was, ok := before.Ctls[id]
	if !ok {
		t.Fatalf("%s is not in the picture", id)
	}
	carry(t, r, "crush", "sweep", 0.2)
	// As the page stands after the same drag (seen in a browser, 2026-12-29).
	var bays []string
	for _, b := range r.stand.now.Bays[7:10] {
		var keys []string
		for _, it := range b {
			keys = append(keys, it.Key)
		}
		bays = append(bays, strings.Join(keys, "|"))
	}
	if want := []string{"effects|wobbulator|crush", "sweep|blend|freeze", "drawn sound"}; !slices.Equal(bays, want) {
		t.Errorf("the effects' bays hold %q, want %q", bays, want)
	}
	after, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	now := after.Ctls[id]
	m := standOf(t, r, "crush")
	if now[0] != was[0]+m.dx || now[1] != was[1]+m.dy || now == was {
		t.Errorf("%s went from %v to %v, its module by %g, %g", id, was, now, m.dx, m.dy)
	}
	if after.H <= before.H {
		t.Errorf("a bay more is as high as before: %g and %g", after.H, before.H)
	}
	ctls, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(ctls, func(c racktui.Control) bool { return c.ID == id })
	if loc := ctls[i].Loc; !strings.HasPrefix(loc, "8.8.") && !strings.HasPrefix(loc, "8.9.") {
		t.Errorf("%s is at address %s, want bay 8, column 8 or 9", id, loc)
	}
	titled := slices.ContainsFunc(after.Items, func(it *rackpic.Item) bool {
		return it != nil && strings.HasPrefix(it.Title, ctls[i].Loc+" · ")
	})
	if !titled {
		t.Errorf("no tooltip has the address %s", ctls[i].Loc)
	}
	r.mu.Lock()
	under := r.controlAt(r.stand.catalogPoint(now[0]+now[2]/2, now[1]+now[3]/2))
	r.mu.Unlock()
	if under != id {
		t.Errorf("a hand on %s where it stands now is on %q", id, under)
	}
	if got := racklayout.Decode(kept[racklayout.LayoutKey]).Order; !slices.Equal(got, r.stand.now.Flat) {
		t.Errorf("kept %q", got)
	}
	pg, err := r.Manual(8)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(pg.Mods); n != 3 || !strings.EqualFold(pg.Mods[n-1].Name, "crush") {
		t.Errorf("bay 8's page of the manual has %d modules", n)
	}
	// The next rack of the same store stands so.
	again := newRack(t)
	again.StoreSet(kept)
	if !slices.Equal(again.stand.now.Flat, r.stand.now.Flat) || !again.stand.moved {
		t.Error("the next rack does not stand as this one was left")
	}
}

// One the rack's own order places stays, as on the page.
func TestAModuleWithAPlaceOfItsOwnGoesBack(t *testing.T) {
	r := newRack(t)
	carry(t, r, "grid", "view", 0.2)
	if r.stand.moved {
		t.Error("the Grid left its place")
	}
}

// With Rack bay on the screws move a bay, and without it there are none.
func TestAScrewMovesItsBay(t *testing.T) {
	r := newRack(t)
	kept := mapStore{}
	r.StoreSet(kept)
	looper := standOf(t, r, "looper")
	bay := looper.bay
	x, y := r.bayFrame(bay).screw(false, false)
	if r.RackHeld(x, y) {
		t.Error("a screw takes hold with the frame not drawn")
	}
	plain, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	set(t, r, rackBaySwitch, "1")
	framed, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	if len(framed.Items) < len(plain.Items)+30*len(r.stand.now.Bays) {
		t.Errorf("the frame adds %d items", len(framed.Items)-len(plain.Items))
	}
	if kept[attractor.RackBayKey] != "1" {
		t.Error("the switch is not kept")
	}
	if err := r.Act(0, x, y, "click", 0); err != nil {
		t.Fatal(err)
	}
	if looper.bayNow != bay-1 {
		t.Errorf("the Looper is in bay %d, want %d", looper.bayNow, bay-1)
	}
	// What the page kept for the same screw.
	const record = "order2,cat:visual#0,display#0,looks#0,console#0,video#0,video#1,video#2,effects#0,effects#1,gen#0,gen#1,gen#2,gen#3,gen#5,gen#4,gen#6,mod#0,room#0,inside#0"
	if kept[attractor.BayOrderKey] != record {
		t.Errorf("kept %q", kept[attractor.BayOrderKey])
	}
	// A module carried after it does not move the bay back.
	carry(t, r, "crush", "sweep", 0.2)
	if keys := r.stand.now.Bays[looper.bayNow]; looper.bayNow >= standOf(t, r, "player").bayNow {
		t.Errorf("the Looper is back below the Player: bay %d has %v", looper.bayNow, keys)
	}
	again := newRack(t)
	again.StoreSet(kept)
	if a := standOf(t, again, "looper"); a.bayNow != looper.bayNow || again.value(rackBaySwitch) != "1" {
		t.Errorf("the next rack has the Looper in bay %d, want %d", a.bayNow, looper.bayNow)
	}
}
