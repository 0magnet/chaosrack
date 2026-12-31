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

// A model that shows the TV's picture has the same cells on every page but for the knobs of
// the model inside, and the turn of that model in the last column.
func TestBankPagesTurnTheKnobsOfTheModelInsideAlone(t *testing.T) {
	kept := func(at int) BankSpot { return BankSpot{BankEveryPage, at} }
	ruttetra := BankPlan{Own: 7, Posed: 1, Sourced: true, Inside: 11, InsideLive: true}.Pages()
	if ruttetra.Own[6] != kept(6) || ruttetra.Source[0] != kept(8) || ruttetra.Inside[6] != (BankSpot{0, 21}) || ruttetra.Inside[7] != (BankSpot{1, 15}) || ruttetra.Count != 2 {
		t.Errorf("Rutt-Etra: %+v", ruttetra)
	}
	if want := []BankSpot{kept(22), kept(23), kept(24), kept(10), kept(11), kept(12), kept(13), kept(14), kept(7)}; !slices.Equal(ruttetra.Pose, want) {
		t.Errorf("Rutt-Etra has the pose at %v, want %v", ruttetra.Pose, want)
	}
	video := BankPlan{Sourced: true, Inside: 15, InsideLive: true}.Pages()
	if video.Source[0] != kept(0) || video.Inside[0] != (BankSpot{0, 7}) || video.Inside[14] != (BankSpot{0, 21}) || video.Count != 1 || len(video.Pose) != 8 {
		t.Errorf("Video: %+v", video)
	}
	for at, column := range map[int]int{22: 9, 24: 9} { // 1.11, the first being the MODEL cell's
		if _, c := BankSpotPlace(at); c != column {
			t.Errorf("position %d is in column %d, want %d", at, c, column)
		}
	}
}

// There is a second page only where the knobs do not fit on the first, and no two cells
// stand in one place.
func TestBankPagesAreNoMoreThanAreNeeded(t *testing.T) {
	for _, own := range []int{0, 7} {
		for inside := range 40 {
			p := BankPlan{Own: own, Posed: min(own, 1), Sourced: true, Inside: inside, InsideLive: true, Runs: []BankRun{{At: 18, Size: 7}}}.Pages()
			room := bankTurnColumn - own - min(own, 1) - len(BankSourceControls) + 1 - bankPoseKept // SIZE has TUNE's place
			if want := max((inside+room-1)/room, 1); p.Count != want {
				t.Errorf("%d and %d knobs are on %d pages, want %d", own, inside, p.Count, want)
			}
			seen := map[int]bool{}
			spots := slices.Concat(p.Own, p.Source[:2], p.Pose, p.Inside, p.Runs[0])
			for _, s := range spots {
				at := s.Page*100 + s.At
				if seen[at] || s.At < 0 || s.At >= BankPagePositions {
					t.Fatalf("%d and %d knobs: two cells or none at %v", own, inside, s)
				}
				seen[at] = true
			}
			for _, s := range spots {
				if s.Page != BankEveryPage && seen[BankEveryPage*100+s.At] {
					t.Fatalf("%d and %d knobs: %v is taken on every page", own, inside, s)
				}
			}
		}
	}
}

// Another source leaves every knob where it is, and a page with nothing to turn is none.
func TestBankPagesKeepTheirPlacesAsTheSourceChanges(t *testing.T) {
	for _, p := range []BankPlan{{Sourced: true, Inside: 18}, {Own: 7, Posed: 1, Sourced: true, Inside: 11}} {
		dark := p.Pages()
		p.InsideLive = true
		live := p.Pages()
		if dark.Count != 1 || !slices.Equal(dark.Pose, live.Pose) || !slices.Equal(dark.Inside, live.Inside) {
			t.Errorf("%+v: dark %+v, live %+v", p, dark, live)
		}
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
	p = BankPlan{Sourced: true, Inside: 2, InsideLive: true, Runs: runs}.Pages()
	if p.Runs[1][0] != (BankSpot{0, 9}) || p.Runs[0][0] != (BankSpot{0, 17}) || p.Count != 1 {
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
