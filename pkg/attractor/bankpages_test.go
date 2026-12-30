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

// The Rutt-Etra's own stand where they did with SOURCE after them, and the model inside
// is on the next page; the plane has none, and all that fits on the first.
func TestBankPagesHaveTheTVsKnobsAfterTheModelsOwn(t *testing.T) {
	ruttetra := BankPlan{Own: 7, Sourced: true, Inside: 11, InsideLive: true}.Pages()
	if ruttetra.Source[0] != (BankSpot{0, 7}) || ruttetra.Pose[0] != (BankSpot{1, 0}) || ruttetra.Inside[0] != (BankSpot{1, 6}) || ruttetra.Count != 2 {
		t.Errorf("Rutt-Etra: %+v", ruttetra)
	}
	video := BankPlan{Sourced: true, Inside: 18, InsideLive: true}.Pages()
	if video.Source[0] != (BankSpot{0, 0}) || video.Pose[0] != (BankSpot{0, 3}) || video.Inside[15] != (BankSpot{0, 24}) || video.Inside[16] != (BankSpot{1, 0}) || video.Count != 2 {
		t.Errorf("Video: %+v", video)
	}
}

// Another source leaves every knob where it is, and a page with nothing to turn is none.
func TestBankPagesKeepTheirPlacesAsTheSourceChanges(t *testing.T) {
	for _, p := range []BankPlan{{Sourced: true, Inside: 18}, {Own: 7, Sourced: true, Inside: 11}} {
		dark := p.Pages()
		p.InsideLive = true
		live := p.Pages()
		if dark.Count != 1 || !slices.Equal(dark.Pose, live.Pose) || !slices.Equal(dark.Inside, live.Inside) {
			t.Errorf("%+v: dark %+v, live %+v", p, dark, live)
		}
	}
}

func TestBankPagesPutARunWhereItIsFree(t *testing.T) {
	runs := []BankRun{{At: 18, Size: 7}, {At: 10, Size: 8, InPlay: true}}
	p := BankPlan{Sourced: true, Inside: 11, InsideLive: true, Runs: runs}.Pages()
	if !slices.Equal(p.Runs, []int{1, 1}) || p.Count != 2 {
		t.Errorf("beside a model inside with 11 knobs: %+v", p)
	}
	if p = (BankPlan{Own: 7, Sourced: true, Inside: 2, Runs: runs}).Pages(); !slices.Equal(p.Runs, []int{0, 0}) || p.Count != 1 {
		t.Errorf("after the Rutt-Etra's own: %+v", p)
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
