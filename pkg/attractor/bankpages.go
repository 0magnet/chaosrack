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

// The Page of a position whose cell is on every page, and of one whose cell is on none, as
// it is of the other layer.
const (
	BankEveryPage = -1
	BankNoPage    = -2
)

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

// BankHeadSpot is the position under the first: a knob of the model's own that no page
// turns, but the other layer does.
const BankHeadSpot = -1

// BankSpotPlace is the row and the column of the bank that position at has, from 1: the
// first is under the MODEL cell, with the head's under it, and the rest go down each
// further column.
func BankSpotPlace(at int) (row, column int) {
	switch at {
	case 0:
		return 2, 1
	case BankHeadSpot:
		return 3, 1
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
	// InsideLayer is that LAYER is on inner.
	InsideLayer bool
	Runs        []BankRun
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

// BankInside is the param of the second MODEL cell.
const BankInside = "bank-inside-cat"

// BankSourceControls stand in this order. While SOURCE is on MODEL, InsideModel is in
// KIND's place and nothing in TUNE's. BankPoseControls are the Inside module's, and
// the Rutt-Etra's COLOR, which no other model has.
var (
	BankSourceControls = []string{BankSource, BankKind, BankTune}
	BankPoseControls   = []string{InsideX, InsideY, InsideZ, InsideLayer, InsideSize, InsideFrame, InsidePosX, InsidePosY, RuttColor}
)

// bankPlaceKnobs is how many of those place the model inside, ZOOM to POS. The four
// before them are in the last positions.
const bankPlaceKnobs = 4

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

// bankLayerAt is the position of LAYER, the last before them.
const bankLayerAt = bankTurnColumn - 1

// Pages lays the plan out. A model that shows the TV's picture has SOURCE, KIND and TUNE,
// LAYER and the turn of the model inside in one place on every page. The positions between
// are the model's own knobs, or with LAYER on inner those of the model inside: how it
// stands on every page, and then its knobs, which alone change with the page. The knobs
// of any other model fill one page after another.
func (p BankPlan) Pages() (out BankPages) {
	if !p.Sourced {
		return p.pagesPlain()
	}
	inner := p.InsideLive && p.InsideLayer
	taken := make([]bool, bankLayerAt)
	keep := func(from, n int) (spots []BankSpot) {
		for at := from; at < from+n; at++ {
			spots = append(spots, BankSpot{BankEveryPage, at})
			if at >= 0 && at < bankLayerAt {
				taken[at] = true
			}
		}
		return spots
	}
	off := func(from, n int) (spots []BankSpot) {
		for i := range n {
			spots = append(spots, BankSpot{BankNoPage, from + i})
		}
		return spots
	}
	outer := keep
	if inner {
		outer = off
	}
	out.Count = 1
	out.Own = outer(0, p.Own)
	posed := outer(p.Own, p.Posed)
	sources := len(BankSourceControls)
	if p.InsideLive { // nothing stands in TUNE's place
		sources--
	}
	out.Source = keep(p.Own+p.Posed, sources)
	out.Source = append(out.Source, off(p.Own+p.Posed+sources, len(BankSourceControls)-sources)...)
	out.Pose = append(keep(bankTurnColumn, bankRows), keep(bankLayerAt, 1)...)
	if !inner {
		out.Pose = append(append(out.Pose, off(0, bankPlaceKnobs)...), posed...)
		out.Inside = off(0, p.Inside)
		for _, r := range p.Runs {
			out.Runs = append(out.Runs, off(0, r.Size))
		}
		return out
	}

	var free []int
	for at := range taken {
		if !taken[at] {
			free = append(free, at)
		}
		if at == 0 {
			free = append(free, BankHeadSpot)
		}
	}
	for _, at := range free[:bankPlaceKnobs] {
		out.Pose = append(out.Pose, keep(at, 1)...)
	}
	out.Pose = append(out.Pose, posed...)
	free = free[bankPlaceKnobs:]

	next := 0
	take := func(n int, inPlay bool) (spots []BankSpot) {
		for range n {
			spots = append(spots, BankSpot{next / len(free), free[next%len(free)]})
			next++
		}
		if inPlay && n > 0 {
			out.Count = max(out.Count, spots[n-1].Page+1)
		}
		return spots
	}
	out.Inside = take(p.Inside, true)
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
