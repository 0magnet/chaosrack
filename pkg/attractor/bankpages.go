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

// BankEveryPage is the Page of a position that has the same cell on every page.
const BankEveryPage = -1

// BankSpot is a position on a page of the bank, both counted from 0.
type BankSpot struct{ Page, At int }

// On reports whether s is on page.
func (s BankSpot) On(page int) bool { return s.Page == BankEveryPage || s.Page == page }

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
	// Posed is how many more of them stand with those of the model inside (BankPosed).
	Posed int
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
	// Runs is where each run stands.
	Runs [][]BankSpot
	// Count is how many pages have something in play.
	Count int
}

// The TV's controls that the bank has.
const (
	BankSource = "video-band"
	BankKind   = "video-kind"
	BankTune   = "video-list"
)

// BankSourceControls stand in this order. While SOURCE is on MODEL, InsideModel is in
// KIND's place and InsideSize in TUNE's. BankPoseControls are the Inside module's, and
// the Rutt-Etra's COLOR, which no other model has.
var (
	BankSourceControls = []string{BankSource, BankKind, BankTune}
	BankPoseControls   = []string{InsideX, InsideY, InsideZ, InsideSize, InsideFrame, InsideMouse, InsidePosX, InsidePosY, RuttColor}
)

// bankPoseKept is how many of those stand from TUNE's place on, SIZE to POS. The three
// before them, which turn the model inside, are in the last column.
const bankPoseKept = 5

// BankPosed is how many of model's own knobs stand among those of the model inside.
func BankPosed(model string) int {
	if model == modelRuttEtra.Key {
		return 1
	}
	return 0
}

// BankSourced reports whether model shows the TV's picture, and so has its knobs.
func BankSourced(model string) bool {
	return model == modelVideo.Key || model == modelVideoCube.Key || model == modelRuttEtra.Key
}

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

// bankTurnColumn is the position from which the bank's last column of positions is, kept
// for the turn of the model inside.
const bankTurnColumn = BankPagePositions - bankRows

// Pages lays the plan out. A model that shows the TV's picture keeps its own knobs,
// SOURCE, KIND and TUNE, and how the model inside stands on every page, its turn in the
// last column. Between them are the knobs of the model inside, and only those change with
// the page. The knobs of any other model fill one page after another.
func (p BankPlan) Pages() (out BankPages) {
	if !p.Sourced {
		return p.pagesPlain()
	}
	next := 0
	keep := func(n int) (spots []BankSpot) {
		for range n {
			spots = append(spots, BankSpot{BankEveryPage, next})
			next++
		}
		return spots
	}
	out.Own = keep(p.Own)
	posed := keep(p.Posed)
	out.Source = keep(len(BankSourceControls))
	for i := range bankRows {
		out.Pose = append(out.Pose, BankSpot{BankEveryPage, bankTurnColumn + i})
	}
	next--
	out.Pose = append(append(out.Pose, keep(bankPoseKept)...), posed...)

	from, taken := next, 0
	take := func(n int, inPlay bool) (spots []BankSpot) {
		for range n {
			spots = append(spots, BankSpot{taken / (bankTurnColumn - from), from + taken%(bankTurnColumn-from)})
			taken++
		}
		if inPlay && n > 0 {
			out.Count = max(out.Count, spots[n-1].Page+1)
		}
		return spots
	}
	out.Count = 1
	out.Inside = take(p.Inside, p.InsideLive)
	out.Runs = make([][]BankSpot, len(p.Runs))
	for _, inPlay := range []bool{true, false} {
		for i, r := range p.Runs {
			if r.InPlay == inPlay {
				out.Runs[i] = take(r.Size, inPlay)
			}
		}
	}
	return out
}

// pagesPlain is Pages for a model that shows no picture: its knobs in order, and each run
// on the first page where its positions are free.
func (p BankPlan) pagesPlain() (out BankPages) {
	taken := map[BankSpot]bool{}
	for i := range p.Own {
		s := BankSpot{i / BankPagePositions, i % BankPagePositions}
		out.Own, taken[s] = append(out.Own, s), true
		out.Count = s.Page + 1
	}
	for _, r := range p.Runs {
		page := 0
		for slices.ContainsFunc(r.spots(page), func(s BankSpot) bool { return taken[s] }) {
			page++
		}
		out.Runs = append(out.Runs, r.spots(page))
		if r.InPlay {
			out.Count = max(out.Count, page+1)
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
