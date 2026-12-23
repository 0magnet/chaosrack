package keysynth

import "slices"

// SPREAD, a chord dealt across the Mixer's four rack and mod rows one voice
// to each in turn, for the Quad Embedding to draw. The page and the native
// rack both deal by SpreadDeal.

// SpreadChannels is how many ways a chord is dealt: RACK L and R, MOD A and B.
const SpreadChannels = 4

// SpreadGlide is the time constant, in seconds, a voice moves to another
// channel with: quick, and slow enough not to click.
const SpreadGlide = 0.008

// SpreadDeal is the channel of each of the notes sounding together, by pitch
// from the lowest, so that a chord is dealt alike whatever order it is
// struck in. A fifth voice goes to the first channel again.
func SpreadDeal(midis []int) []int {
	order := make([]int, len(midis))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return midis[a] - midis[b] })
	out := make([]int, len(midis))
	channel := -1
	for k, i := range order {
		// The same key twice is one voice of the chord.
		if k == 0 || midis[i] != midis[order[k-1]] {
			channel++
		}
		out[i] = channel % SpreadChannels
	}
	return out
}
