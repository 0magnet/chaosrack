package attractor

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

func TestBankPagesOfAModelThatFitsAreOneInItsOwnOrder(t *testing.T) {
	for own := range BankPagePositions + 1 {
		p := BankPlan{Own: own}.Pages()
		if p.Count != 1 {
			t.Errorf("%d knobs are on %d pages", own, p.Count)
		}
		for i, s := range p.Own {
			if s != (BankSpot{0, i}) {
				t.Errorf("of %d knobs number %d is at %v", own, i, s)
			}
		}
	}
	p := BankPlan{Own: BankPagePositions + 2}.Pages()
	if p.Count != 2 || p.Own[BankPagePositions+1] != (BankSpot{1, 1}) {
		t.Errorf("two knobs too many: %d pages, the last at %v", p.Count, p.Own[BankPagePositions+1])
	}
}

// A model that shows the TV's picture has SOURCE, the MODEL inside, LAYER and the turn in
// one place on both layers, and between them the knobs of the layer that is chosen.
func TestBankPagesHaveTheKnobsOfTheLayer(t *testing.T) {
	kept := func(at int) BankSpot { return BankSpot{BankEveryPage, at} }
	plan := BankPlan{Own: 7, Posed: 1, Sourced: true, Inside: 18, InsideLive: true}
	outer := plan.Pages()
	plan.InsideLayer = true
	inner := plan.Pages()
	for name, p := range map[string]BankPages{"outer": outer, "inner": inner} {
		if p.Source[0] != kept(8) || p.Source[1] != kept(9) || p.Source[2].Page != BankNoPage {
			t.Errorf("%s: SOURCE, MODEL and TUNE at %v", name, p.Source)
		}
		if want := []BankSpot{kept(22), kept(23), kept(24), kept(21)}; !slices.Equal(p.Pose[:4], want) {
			t.Errorf("%s: the turn and LAYER at %v, want %v", name, p.Pose[:4], want)
		}
	}
	for _, at := range []int{22, 24} { // 1.11, the first being the MODEL cell's
		if _, c := BankSpotPlace(at); c != 9 {
			t.Errorf("position %d is in column %d, want 9", at, c)
		}
	}
	if outer.Own[6] != kept(6) || outer.Pose[8] != kept(7) || outer.Pose[4].Page != BankNoPage || outer.Inside[0].Page != BankNoPage || outer.Count != 1 {
		t.Errorf("outer: %+v", outer)
	}
	if want := []BankSpot{kept(0), kept(BankHeadSpot), kept(1), kept(2)}; !slices.Equal(inner.Pose[4:8], want) {
		t.Errorf("inner: ZOOM to POS at %v, want %v", inner.Pose[4:8], want)
	}
	if inner.Own[0].Page != BankNoPage || inner.Pose[8].Page != BankNoPage || inner.Inside[0] != (BankSpot{0, 3}) ||
		inner.Inside[5] != (BankSpot{0, 10}) || inner.Inside[15] != (BankSpot{0, 20}) || inner.Inside[16] != (BankSpot{1, 3}) || inner.Count != 2 {
		t.Errorf("inner: %+v", inner)
	}
}

// There is a second page only where the knobs do not fit on the first, and no two cells
// stand in one place.
func TestBankPagesAreNoMoreThanAreNeeded(t *testing.T) {
	for _, own := range []int{0, 7} {
		for inside := range 40 {
			for _, layer := range []bool{false, true} {
				p := BankPlan{Own: own, Posed: min(own, 1), Sourced: true, Inside: inside, InsideLive: true, InsideLayer: layer, Runs: []BankRun{{At: 18, Size: 7}}}.Pages()
				room, want := bankLayerAt+1-2-bankPlaceKnobs, 1
				if layer {
					want = max((inside+room-1)/room, 1)
				}
				if p.Count != want {
					t.Errorf("%d and %d knobs are on %d pages, want %d", own, inside, p.Count, want)
				}
				bankSpotsApart(t, slices.Concat(p.Own, p.Source, p.Pose, p.Inside, p.Runs[0]))
			}
		}
	}
}

// bankSpotsApart fails where two of spots that are on a page are one.
func bankSpotsApart(t *testing.T, spots []BankSpot) {
	t.Helper()
	seen := map[BankSpot]bool{}
	for _, s := range spots {
		if s.Page == BankNoPage {
			continue
		}
		if seen[s] || s.At < BankHeadSpot || s.At >= BankPagePositions {
			t.Fatalf("two cells or none at %v of %v", s, spots)
		}
		seen[s] = true
	}
	for s := range seen {
		if s.Page != BankEveryPage && seen[BankSpot{BankEveryPage, s.At}] {
			t.Fatalf("%v is taken on every page of %v", s, spots)
		}
	}
}

// With another source there is one layer, whatever LAYER says, and the knobs stay where
// they are on the outer one.
func TestBankPagesKeepTheirPlacesAsTheSourceChanges(t *testing.T) {
	for _, p := range []BankPlan{{Sourced: true, Inside: 18}, {Own: 7, Posed: 1, Sourced: true, Inside: 11}} {
		dark := p.Pages()
		p.InsideLayer = true
		if set := p.Pages(); !slices.Equal(set.Own, dark.Own) || !slices.Equal(set.Inside, dark.Inside) {
			t.Errorf("%+v: LAYER turned the knobs over with nothing inside", p)
		}
		p.InsideLayer, p.InsideLive = false, true
		live := p.Pages()
		if dark.Count != 1 || !slices.Equal(dark.Own, live.Own) || !slices.Equal(dark.Pose, live.Pose) || !slices.Equal(dark.Source[:2], live.Source[:2]) {
			t.Errorf("%+v: dark %+v, live %+v", p, dark, live)
		}
		bankSpotsApart(t, slices.Concat(dark.Own, dark.Source, dark.Pose, dark.Inside))
	}
}

// A run keeps its positions on a model's own page where they are free, and follows the
// knobs of a model inside.
func TestBankPagesPutARunWhereItIsFree(t *testing.T) {
	runs := []BankRun{{At: 18, Size: 7}, {At: 10, Size: 8, InPlay: true}}
	p := BankPlan{Own: 12, Runs: runs}.Pages()
	if p.Runs[0][0] != (BankSpot{0, 18}) || p.Runs[1][0] != (BankSpot{1, 10}) || p.Count != 2 {
		t.Errorf("beside 12 knobs: %+v", p)
	}
	p = BankPlan{Sourced: true, Inside: 2, InsideLive: true, InsideLayer: true, Runs: runs}.Pages()
	if p.Runs[1][0] != (BankSpot{0, 7}) || p.Runs[0][0] != (BankSpot{0, 15}) || p.Count != 1 {
		t.Errorf("after a model inside with 2 knobs: %+v", p)
	}
}

func TestBankSourceUsesKINDAndTUNEWhereTheyDoSomething(t *testing.T) {
	want := map[string]string{
		videodeck.BandTV: "video-kind video-list", videodeck.BandFile: "video-list", videodeck.BandHost: "video-list",
		videodeck.BandTest: "video-list", videodeck.BandScreen: "", videodeck.BandCamera: "", videodeck.BandModel: InsideX,
	}
	for source, uses := range want {
		var got []string
		for _, id := range []string{BankKind, BankTune, InsideX} {
			if BankSourceUses(source, id) {
				got = append(got, id)
			}
		}
		if strings.Join(got, " ") != uses {
			t.Errorf("%s uses %v, not %s", source, got, uses)
		}
	}
}

func TestBankPageNameFitsTheNameDisplay(t *testing.T) {
	if got := BankPageName(0, 1); got != "model" {
		t.Errorf("one page is called %q", got)
	}
	if got := BankPageName(1, 3); got != "pg 2/3" || len(got) > 6 || displayText(got) != got {
		t.Errorf("the second of three is called %q", got)
	}
}
