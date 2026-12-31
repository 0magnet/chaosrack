package rackhost

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The angles of the model inside go round, turn on by their speeds as the View's do, and
// stop under a hand.
func TestTheModelInsideTurnsByItsSpeeds(t *testing.T) {
	r := sourcedRack(t, "video", "globe")
	at := attractor.InsideX
	set(t, r, at, "270")
	if got := r.value(at); got != "-90" {
		t.Fatalf("270 is kept as %s", got)
	}
	ro := r.reads[at]
	if got := strings.TrimSpace(r.pic.Items[ro.item].Text); got != "270" {
		t.Errorf("the display says %q, want 270", got)
	}
	if got := r.rings[at].spec.String(); got != "w 0 360" {
		t.Errorf("the ring is %q", got)
	}
	for _, id := range []string{at, at + bankFaceMark} {
		if got := r.AngleRate(id); got != attractor.InsideRateX {
			t.Fatalf("the cap of %s turns %q", id, got)
		}
		set(t, r, attractor.InsideRateX, "0.5", at, "0")
		r.mu.Lock()
		r.insideAnglesTurn(1)
		r.mu.Unlock()
		if got, want := r.knob(at), attractor.AngleTurned(0, 0.5, 1); math.Abs(got-want) > 0.001 {
			t.Errorf("a second at 0.5 went to %v, want %v", got, want)
		}
		if err := r.AngleGrab(id); err != nil {
			t.Fatal(err)
		}
		if got := r.value(attractor.InsideRateX); got != "0" {
			t.Errorf("a hand on %s leaves the speed at %s", id, got)
		}
	}
}

// The small knob and its ↺, in the cell of the Inside module and in its copy in the bank,
// are the speed's.
func TestTheSmallKnobOfAnAngleIsItsSpeed(t *testing.T) {
	r := sourcedRack(t, "video", "globe")
	for _, id := range []string{attractor.InsideY, attractor.InsideY + bankFaceMark} {
		set(t, r, attractor.InsideRateY, "0")
		x, y, _ := handPoint(t, r, id, "stepknob")
		pic, err := r.Picture()
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := r.Act(pic.Gen, x, y, "wheel", -1); err != nil {
				t.Fatal(err)
			}
		}
		if got := r.value(attractor.InsideRateY); got != "0.2" {
			t.Errorf("two notches up on %s's small knob set %s", id, got)
		}
		if got := strings.TrimSpace(r.pic.Items[r.reads[attractor.InsideRateY].item].Text); strings.TrimLeft(got, "+!0") != ".2" && strings.TrimLeft(got, "+!0") != ".20" {
			t.Errorf("the lower display says %q", got)
		}
		x, y, _ = handPoint(t, r, id, "steprst")
		if err := r.Act(pic.Gen, x, y, "click", 0); err != nil {
			t.Fatal(err)
		}
		if got := r.value(attractor.InsideRateY); got != "0" {
			t.Errorf("its reset leaves %s", got)
		}
	}
}

// However seldom the model inside is drawn, it turns as fast as its speed says.
func TestTheModelInsideTurnsByTheClock(t *testing.T) {
	r := newRack(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	if _, _, _, err := r.LinkLoad("#ruttetra&ivm=globe&ivx=0&ivrx=0.1", false); err != nil {
		t.Fatal(err)
	}
	frame := func() {
		if _, err := r.SceneFrame(64, 48); err != nil {
			t.Fatal(err)
		}
		r.mu.Lock()
		r.videoIn.inside.cost = 5 // so that the next picture is due in 20 seconds
		r.mu.Unlock()
	}
	frame()
	from := r.number("inside-x")
	for range 60 {
		now = now.Add(time.Second / 30)
		frame()
	}
	if got, want := r.number("inside-x")-from, 2*0.1*attractor.SpinPerUnit*180/math.Pi; math.Abs(got-want) > 0.2 {
		t.Errorf("in two seconds it turned %.2f degrees, want %.2f", got, want)
	}
}

// Where the rack leaves a strip of the view, the model inside keeps its lines' width.
func TestTheModelInsideKeepsItsLinesInAStrip(t *testing.T) {
	r := newRack(t)
	if _, _, _, err := r.LinkLoad("#ruttetra&ivm=turtle&lw=2", false); err != nil {
		t.Fatal(err)
	}
	thick := map[int]int{}
	for _, high := range []int{443, 20} {
		r.videoIn.inside.last = 0
		if _, err := r.SceneFrame(787, high); err != nil {
			t.Fatal(err)
		}
		thick[high] = r.videoIn.inside.thick
	}
	if thick[20] > thick[443]+1 {
		t.Errorf("lines are %d pixels wide in a strip, %d in the whole view", thick[20], thick[443])
	}
}
