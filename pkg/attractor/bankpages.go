package attractor

import (
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The pages of the model bank. A model has the positions that a page holds, and with
// more knobs than those it has further pages, which the 0 button of the MODEL cell turns.
// The Video and Rutt-Etra models show the TV's picture, and have its SOURCE, KIND and
// TUNE there too. With SOURCE on MODEL a second MODEL cell stands where KIND does, and
// the knobs of the model that is the picture follow it.

// BankPagePositions is how many positions of the bank a page has: all but the last
// column's, which stay as they are on every page.
const BankPagePositions = 25

// BankSpot is a position on a page of the bank, both counted from 0.
type BankSpot struct{ Page, At int }

// bankHeadCells are the positions of the first column kept for the MODEL cell and the
// step, and bankRows how many cells a column has.
const (
	bankHeadCells = 2
	bankRows      = 3
)

// BankSpotPlace is the row and the column of the bank that position at has, from 1: the
// first is under the MODEL cell, and the rest go down each further column.
func BankSpotPlace(at int) (row, column int) {
	if at == 0 {
		return 2, 1
	}
	at += bankHeadCells
	return 1 + at%bankRows, 1 + at/bankRows
}

// BankRun is a run of positions that is no model's, as the water lens has: where it
// stands, and whether it is in play.
type BankRun struct {
	At, Size int
	InPlay   bool
}

// BankPlan says what a model has on its pages.
type BankPlan struct {
	// Own is how many positions the model's knobs take.
	Own int
	// Sourced has the knobs of the TV's picture there too, and Inside how many of them
	// the model inside has.
	Sourced bool
	Inside  int
	// InsideLive is that SOURCE is on MODEL, so that those are in play.
	InsideLive bool
	Runs       []BankRun
}

// BankPages is where they stand.
type BankPages struct {
	Own, Source, Pose, Inside []BankSpot
	// Runs is the page of each run.
	Runs []int
	// Count is how many pages have something in play.
	Count int
}

// The TV's controls that the bank has.
const (
	BankSource = "video-band"
	BankKind   = "video-kind"
	BankTune   = "video-list"
)

// BankSourceControls stand in this order, and InsideModel in KIND's place while SOURCE is
// on MODEL. BankPoseControls are the Inside module's that follow, and the Rutt-Etra's
// COLOR, whose place is dark for any other model.
var (
	BankSourceControls = []string{BankSource, BankKind, BankTune}
	BankPoseControls   = []string{InsideX, InsideY, InsideZ, InsideSize, InsideFrame, RuttColor}
)

// BankPosed is how many of model's own knobs stand among those of the model inside.
func BankPosed(model string) int {
	if model == modelRuttEtra.Key {
		return 1
	}
	return 0
}

// BankSourced reports whether model shows the TV's picture, and so has its knobs.
func BankSourced(model string) bool { return model == modelVideo.Key || model == modelRuttEtra.Key }

// BankSourceUses reports whether control id does something in the bank with SOURCE on
// source. What does not is dark in its place.
func BankSourceUses(source, id string) bool {
	switch id {
	case BankSource:
		return true
	case BankKind:
		return source == videodeck.BandTV
	case BankTune:
		return slices.Contains([]string{videodeck.BandTV, videodeck.BandFile, videodeck.BandHost, videodeck.BandTest}, source)
	}
	return source == videodeck.BandModel
}

// Pages lays the plan out: the model's own first, then SOURCE, KIND and TUNE, then the
// model inside, on a page of its own where the model has any. A run stands on the first
// page where its positions are free.
func (p BankPlan) Pages() (out BankPages) {
	next := 0
	take := func(n int) (spots []BankSpot) {
		for range n {
			spots = append(spots, BankSpot{next / BankPagePositions, next % BankPagePositions})
			next++
		}
		return spots
	}
	live := func(spots []BankSpot) {
		if len(spots) > 0 {
			out.Count = max(out.Count, spots[len(spots)-1].Page+1)
		}
	}
	out.Own = take(p.Own)
	live(out.Own)
	if p.Sourced {
		if n := len(BankSourceControls); next%BankPagePositions+n > BankPagePositions {
			next = (next/BankPagePositions + 1) * BankPagePositions
		}
		out.Source = take(len(BankSourceControls))
		live(out.Source)
		if p.Own > 0 {
			next = (out.Source[0].Page + 1) * BankPagePositions
		}
		out.Pose, out.Inside = take(len(BankPoseControls)), take(p.Inside)
		if p.InsideLive {
			live(out.Pose)
			live(out.Inside)
		}
	}
	taken := map[BankSpot]bool{}
	for _, spots := range [][]BankSpot{out.Own, out.Source, out.Pose, out.Inside} {
		for _, s := range spots {
			taken[s] = true
		}
	}
	for _, r := range p.Runs {
		page := 0
		for slices.ContainsFunc(r.spots(page), func(s BankSpot) bool { return taken[s] }) {
			page++
		}
		out.Runs = append(out.Runs, page)
		if r.InPlay {
			live(r.spots(page))
		}
	}
	out.Count = max(out.Count, 1)
	return out
}

func (r BankRun) spots(page int) (spots []BankSpot) {
	for i := range r.Size {
		spots = append(spots, BankSpot{page, r.At + i})
	}
	return spots
}

// BankPageName is what the MODEL cell's name display says with page of count pages up.
func BankPageName(page, count int) string {
	if count < 2 {
		return "model"
	}
	return "pg " + strconv.Itoa(page+1) + "/" + strconv.Itoa(count)
}
