package rackhost

import (
	"math"
	"testing"
)

// The native rack opens a link to the Coupled Pair in step, with the figure
// flat and still where it is one against the other, and plays one in each ear.
func TestCoupledPairOnTheRack(t *testing.T) {
	r := newRack(t)
	r.SetSpeaker(&fakeSpeaker{r: r})
	differ := func() (loud, apart float64) {
		left, right := make([]float32, sampleRate/10), make([]float32, sampleRate/10)
		for range 20 {
			r.Fill(left, right)
		}
		for i := range left {
			loud += float64(left[i]) * float64(left[i])
			apart += math.Pow(float64(left[i]-right[i]), 2)
		}
		return math.Sqrt(loud), math.Sqrt(apart)
	}
	const pins = "&mx=sl.mx,sr.my"
	if _, _, _, err := r.LinkLoad("#coupled&op=1"+pins, false); err != nil {
		t.Fatal(err)
	}
	if posed, flat := r.poseKey(coupledKey); flat {
		t.Errorf("%s is posed as a plane figure", posed)
	}
	if loud, apart := differ(); loud == 0 || apart < loud/3 {
		t.Errorf("at COUPLE 0 the left is at %.3f and the right differs by %.3f", loud, apart)
	}
	if _, _, _, err := r.LinkLoad("#coupled&op=1&p.couple=1.8&p.view=0"+pins, false); err != nil {
		t.Fatal(err)
	}
	if posed, flat := r.poseKey(coupledKey); !flat {
		t.Errorf("%s is not posed as a plane figure", posed)
	}
	if loud, apart := differ(); loud == 0 || apart > loud/50 {
		t.Errorf("at COUPLE 1.8 the left is at %.3f and the right differs by %.3f", loud, apart)
	}
	r.mu.Lock()
	fig, _ := r.soundFigure(coupledKey)
	r.mu.Unlock()
	if len(fig.Points) < 100 {
		t.Fatalf("the figure has %d points", len(fig.Points))
	}
	for _, p := range fig.Points {
		if math.Abs(p[0]-p[1]) > 0.03 {
			t.Fatalf("in step, x1 against x2 is off the diagonal: %v", p)
		}
	}
}
