package attractor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/racklayout"
	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// The order of the rack's bays, as somebody has rearranged it: the screws on
// a bay's ears move it, up or down a place (rackbayorder_js.go). Here is the
// arithmetic, so it can be tested without a page.
//
// A bay is named by its section and which of that section's bays it is,
// "gen#1" for the generators' second, because that is what stays the same
// from one packing to the next: the modules in a bay can change, and its
// number is the very thing being changed.

// bayKeys names the bays whose sections are sections, in order.
func bayKeys(sections []string) []string {
	seen := map[string]int{}
	out := make([]string, len(sections))
	for i, s := range sections {
		out[i] = s + "#" + strconv.Itoa(seen[s])
		seen[s]++
	}
	return out
}

// arrangeBays is the order to show the bays named factory in: the order saved,
// for the bays it names, and any bay it does not name — a bay that is new, or
// was never moved — after the bay before it of its section, as the Looks after the
// Display that it was made to follow, or for a section's first at
// its place in the factory order.
func arrangeBays(factory, saved []string) []string {
	var out []string
	for _, k := range saved {
		if slices.Contains(factory, k) && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	for i, k := range factory {
		if !slices.Contains(out, k) {
			at := i
			if before := factory[max(i-1, 0)]; baySection(k) == baySection(before) || k == secLooks+"#0" {
				at = slices.Index(out, before) + 1
			}
			out = slices.Insert(out, min(at, len(out)), k)
		}
	}
	return out
}

// baySection is the section of the bay key names.
func baySection(key string) string { return key[:max(strings.LastIndexByte(key, '#'), 0)] }

// BayKeyTitle is what the bay key is called.
func BayKeyTitle(key string) string { return sectionTitleOf(baySection(key)) }

// bayOrderMark opens every order saved since the Video's bays went up to follow
// the Console. It names no bay, so arrangeBays passes over it.
const bayOrderMark = "order2"

// bayOrderOwn is what a saved order asks for with the bays named factory: itself,
// or nothing if all it says is the factory order. An order without the mark was
// saved when the Video's bays stood under the Effects', so that one is meant too.
func bayOrderOwn(factory, saved []string) []string {
	if len(saved) == 0 {
		return nil
	}
	was := factory
	if saved[0] != bayOrderMark {
		was = bayOrderVideoLast(factory)
	}
	if slices.Equal(arrangeBays(was, saved), was) {
		return nil
	}
	return saved
}

// bayOrderVideoLast is order as the factory's was at first: the Video's bays
// after the Effects', above the Generators.
func bayOrderVideoLast(order []string) []string {
	var video, rest []string
	for _, k := range order {
		if strings.HasPrefix(k, secVideo+"#") {
			video = append(video, k)
		} else {
			rest = append(rest, k)
		}
	}
	at := slices.IndexFunc(rest, func(k string) bool { return strings.HasPrefix(k, secGen+"#") })
	if at < 0 {
		at = len(rest)
	}
	return slices.Insert(rest, at, video...)
}

// BayOrderKey is where a page or a rack keeps its bays' order, and RackBayKey whether
// the frame round them is drawn ("1").
const (
	BayOrderKey = "wasmstuff-bayorder"
	RackBayKey  = "wasmstuff-handles"
)

// bayOrderDecode is the order kept as record, or nothing.
func bayOrderDecode(record string) []string {
	if record == "" {
		return nil
	}
	return strings.Split(record, ",")
}

// bayUnitsArrange puts the packed bays of items, units, in the order saved, and says each
// one's name, where it was packed and whether it is put away.
func bayUnitsArrange(items []packItem, units [][]int, saved []string) (arranged [][]int, edit BayEdit, packed []int) {
	secs := make([]string, len(units))
	for i, idx := range units {
		secs[i] = racksurface.SectionOf(items, idx)
	}
	keys := bayKeys(secs)
	asked := bayEditOf(saved)
	edit = BayEdit{Keys: arrangeBays(keys, bayOrderOwn(keys, asked.Keys)), Away: asked.Away}
	for _, k := range edit.Keys {
		if bayAwayAtFirst(k) && !slices.Contains(asked.Keys, k) {
			edit.Away[k] = true
		}
		at := slices.Index(keys, k)
		arranged, packed = append(arranged, units[at]), append(packed, at)
	}
	return arranged, edit, packed
}

// RackBays is the rack's modules as they stand in its bays, the top one first, without
// the bays that are put away.
type RackBays struct {
	Bays [][]racksurface.Item
	Keys []string // each bay's, as a saved order names it
	Edit BayEdit  // all of them, those that are away too
	Gone [][]racksurface.Item
	Flat []string // the modules' keys as they were dragged, before the bays were moved
}

// RackArrange stands items in bays as the page does (relayoutUnits): in the order saved,
// section by section, and the bays in the order record bays says.
func RackArrange(items []racksurface.Item, order []string, bays string) RackBays {
	present, at := make([]string, len(items)), make(map[string]int, len(items))
	for i, it := range items {
		present[i], at[it.Key] = it.Key, i
	}
	taken := make([]racksurface.Item, 0, len(items))
	for _, k := range racklayout.MergeModuleOrder(order, present) {
		it := items[at[k]]
		it.Break = false // markBayLeads says it anew
		taken = append(taken, it)
	}
	sorted := make([]racksurface.Item, 0, len(taken))
	var out RackBays
	for _, i := range sectionOrderOf(taken) {
		sorted = append(sorted, taken[i])
		out.Flat = append(out.Flat, taken[i].Key)
	}
	units := packBySection(sorted, racksurface.UnitCapacity(), bayMonitorSlots)
	units, out.Edit, _ = bayUnitsArrange(sorted, units, bayOrderDecode(bays))
	for b, idx := range units {
		bay := make([]racksurface.Item, len(idx))
		for i, k := range idx {
			bay[i] = sorted[k]
			bay[i].Break, bay[i].Lead = i == 0, false // so packing again gives these bays
		}
		if key := out.Edit.Keys[b]; out.Edit.Away[key] {
			out.Gone = append(out.Gone, bay)
		} else {
			out.Bays, out.Keys = append(out.Bays, bay), append(out.Keys, key)
		}
	}
	return out
}

// moveBay moves the bay at i one place, up for dir < 0 and down for dir > 0.
// The top bay pushed up goes to the bottom, and the bottom one pushed down
// goes to the top, so every bay can reach every place by one screw.
func moveBay(order []string, i, dir int) []string {
	out := slices.Clone(order)
	if i < 0 || i >= len(out) || dir == 0 {
		return out
	}
	k := out[i]
	out = slices.Delete(out, i, i+1)
	switch {
	case dir < 0 && i == 0:
		return append(out, k)
	case dir > 0 && i == len(order)-1:
		return slices.Insert(out, 0, k)
	case dir < 0:
		return slices.Insert(out, i-1, k)
	default:
		return slices.Insert(out, i+1, k)
	}
}
