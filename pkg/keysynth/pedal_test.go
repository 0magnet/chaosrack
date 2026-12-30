package keysynth

import (
	"slices"
	"testing"
)

func TestThePedalKeepsWhatIsLetGo(t *testing.T) {
	var p Pedal
	if p.Keeps(60) {
		t.Error("a pedal that is up keeps a note")
	}
	if got := p.Set(true); got != nil {
		t.Errorf("the pedal going down lets %v go", got)
	}
	if !p.Keeps(64) || !p.Keeps(60) {
		t.Error("the pedal lets a note go")
	}
	if !p.Struck(64) || p.Struck(64) {
		t.Error("a kept note is let go once, as its key is struck again")
	}
	if got := p.Set(false); !slices.Equal(got, []int{60}) || p.Down() {
		t.Errorf("the pedal coming up lets %v go", got)
	}
	p.Set(true)
	p.Keeps(62)
	p.Forget()
	if got := p.Set(false); len(got) != 0 {
		t.Errorf("it still had %v", got)
	}
}
