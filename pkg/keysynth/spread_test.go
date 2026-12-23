package keysynth

import (
	"slices"
	"testing"
)

func TestSpreadDeal(t *testing.T) {
	for _, c := range []struct{ notes, want []int }{
		{nil, []int{}},
		{[]int{60}, []int{0}},
		{[]int{60, 64, 67, 71}, []int{0, 1, 2, 3}},
		{[]int{67, 60, 64}, []int{2, 0, 1}}, // the order struck does not matter
		{[]int{60, 62, 64, 65, 67}, []int{0, 1, 2, 3, 0}},
		{[]int{60, 60, 64}, []int{0, 0, 1}}, // one key struck twice is one voice
	} {
		if got := SpreadDeal(c.notes); !slices.Equal(got, c.want) {
			t.Errorf("%v is dealt to %v, want %v", c.notes, got, c.want)
		}
	}
}
