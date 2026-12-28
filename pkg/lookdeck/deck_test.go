package lookdeck

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// played runs d for seconds at 60 frames a second on a running clock from beats on, and
// is the clock's beats at each landing, by pad.
func played(d *Deck, set Settings, clock keysynth.Clock, seconds, lead float64) (landed [][2]float64, prepared []float64) {
	const frame = 1. / 60
	for t := 0.0; t < seconds; t += frame {
		m := d.Step(clock, set, frame, lead)
		if m.Prepare != PadNone {
			prepared = append(prepared, clock.Beats)
		}
		if m.Land != PadNone {
			landed = append(landed, [2]float64{float64(m.Land), clock.Beats})
		}
		clock.Beats += frame * clock.BPM / 60
	}
	return landed, prepared
}

// frameBeats is a frame at 120 in beats: a look lands on the first frame at its moment.
const frameBeats = 2./60 + 1e-9

func clockAt(beats float64) keysynth.Clock {
	return keysynth.Clock{BPM: 120, PerBar: 4, Beats: beats, Running: true}
}

func TestAPadLandsWhereStartSays(t *testing.T) {
	for _, c := range []struct {
		start string
		from  float64
		want  float64
	}{
		{StartNow, 1.3, 1.3},
		{StartBeat, 1.3, 2},
		{StartBeat, 1.9, 3}, // too near to have it ready
		{StartBar, 1.3, 4},
		{StartBar, 3.7, 8},
		{StartBar, 101.3, 104},
	} {
		var d Deck
		set := Settings{Start: c.start, Chain: ChainOff, Every: 8}
		clock := clockAt(c.from)
		d.Step(clock, set, 1./60, 0.2)
		d.Press(5, set)
		landed, prepared := played(&d, set, clock, 4, 0.2)
		if len(landed) != 1 || landed[0][0] != 5 || landed[0][1] < c.want-1e-6 || c.start != StartNow && landed[0][1] > c.want+frameBeats {
			t.Errorf("%s from beat %v: landed %v, want pad 5 at %v", c.start, c.from, landed, c.want)
			continue
		}
		if c.start != StartNow && (len(prepared) != 1 || prepared[0] > c.want-0.4+frameBeats || prepared[0] < c.want-0.4-1e-6) {
			t.Errorf("%s from beat %v: made ready at %v, want 0.4 beats before %v", c.start, c.from, prepared, c.want)
		}
		if d.On() != 5 || d.Next() != PadNone {
			t.Errorf("%s: %d is on and %d next", c.start, d.On(), d.Next())
		}
	}
}

func TestAPadPressedAgainDoesNotCome(t *testing.T) {
	var d Deck
	set := Settings{Start: StartBar}
	d.Step(clockAt(0.5), set, 0, 0.1)
	d.Press(3, set)
	d.Step(clockAt(0.6), set, 0.05, 0.1)
	d.Press(3, set)
	if landed, _ := played(&d, set, clockAt(0.7), 5, 0.1); len(landed) != 0 {
		t.Errorf("landed %v", landed)
	}
}

func TestAnotherPadTakesTheOnesPlace(t *testing.T) {
	var d Deck
	set := Settings{Start: StartBar}
	d.Step(clockAt(0.5), set, 0, 0.1)
	d.Press(3, set)
	d.Step(clockAt(0.6), set, 0.05, 0.1)
	d.Press(4, set)
	landed, _ := played(&d, set, clockAt(0.7), 5, 0.1)
	if len(landed) != 1 || landed[0][0] != 4 {
		t.Errorf("landed %v, want 4 alone", landed)
	}
}

func TestTheChainLandsEverySoManyBars(t *testing.T) {
	filled := []int{0, 1, 4}
	d := Deck{Filled: func(pad int) bool { return slices.Contains(filled, pad) }}
	set := Settings{Start: StartBar, Chain: ChainNext, Every: 2}
	landed, _ := played(&d, set, clockAt(0), 21, 0.2)
	want := []float64{0, 1, 4, 0, 1}
	if len(landed) != len(want) {
		t.Fatalf("landed %v, want %v", landed, want)
	}
	for i, l := range landed {
		if at := float64(8 * (i + 1)); l[0] != want[i] || l[1] < at-1e-6 || l[1] > at+frameBeats {
			t.Errorf("landing %d is pad %v at beat %v, want %v at %v", i, l[0], l[1], want[i], at)
		}
	}
	if d.Next() != 4 {
		t.Errorf("%d comes next, want 4", d.Next())
	}
}

func TestTheChainAtRandomNeverRepeats(t *testing.T) {
	n := 0
	d := Deck{Filled: func(pad int) bool { return pad < 6 }, Dice: func(k int) int { n++; return n * 7 % k }}
	landed, _ := played(&d, Settings{Chain: ChainRandom, Every: 1}, clockAt(0), 60, 0.1)
	if len(landed) < 25 {
		t.Fatalf("only %d landings", len(landed))
	}
	for i, l := range landed[1:] {
		if l[0] == landed[i][0] {
			t.Errorf("pad %v twice running", l[0])
		}
	}
}

func TestAPressedPadComesBeforeTheChain(t *testing.T) {
	d := Deck{Filled: func(pad int) bool { return pad < 4 }}
	set := Settings{Start: StartBar, Chain: ChainNext, Every: 4}
	d.Step(clockAt(0), set, 0, 0.1)
	d.Press(3, set)
	landed, _ := played(&d, set, clockAt(0.1), 12, 0.1)
	if len(landed) < 2 || landed[0][0] != 3 || math.Abs(landed[0][1]-4) > frameBeats || landed[1][0] != 0 || math.Abs(landed[1][1]-20) > frameBeats {
		t.Errorf("landed %v, want 3 at 4, then 0 four bars later at 20", landed)
	}
}

// A Matrix that starts from the top puts the deck on its bars, and nothing goes back.
func TestADeckFollowsAClockThatJumps(t *testing.T) {
	var d Deck
	set := Settings{Start: StartBar}
	stopped := keysynth.Clock{BPM: 120, PerBar: 4}
	for range 37 {
		d.Step(stopped, set, 1./60, 0.1) // on its own, to beat 1.23
	}
	d.Press(2, set)
	landed, _ := played(&d, set, clockAt(0), 5, 0.1)
	if len(landed) != 1 || math.Abs(landed[0][1]-math.Round(landed[0][1]/4)*4) > frameBeats {
		t.Errorf("landed %v, want on a bar of the Matrix's", landed)
	}
	was := d.beats
	d.Step(clockAt(0.5), set, 1./60, 0.1)
	if d.beats < was {
		t.Errorf("the time went back from %v to %v", was, d.beats)
	}
}

func TestADeckRunsWithTheClockStopped(t *testing.T) {
	var d Deck
	set := Settings{Start: StartBeat}
	stopped := keysynth.Clock{BPM: 60, PerBar: 4}
	d.Step(stopped, set, 0.5, 0.1)
	d.Press(1, set)
	n := 0
	for ; d.On() != 1 && n < 600; n++ {
		d.Step(stopped, set, 1./60, 0.1)
	}
	if s := float64(n) / 60; s < 0.45 || s > 0.55 {
		t.Errorf("landed after %v s, want the half beat left of a second", s)
	}
}

func TestForgetHasNothingOn(t *testing.T) {
	var d Deck
	set := Settings{Start: StartNow}
	d.Press(1, set)
	d.Step(clockAt(0), set, 0, 0.1)
	d.Step(clockAt(1), set, 0.5, 0.1)
	if d.On() != 1 {
		t.Fatalf("%d is on", d.On())
	}
	d.Forget()
	if d.On() != PadNone || d.Next() != PadNone {
		t.Errorf("%d on, %d next", d.On(), d.Next())
	}
}
