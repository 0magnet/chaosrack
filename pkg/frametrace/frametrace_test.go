package frametrace

import (
	"math"
	"testing"
)

// A run at 60 a second with one model switch that holds a frame for 80 ms:
// the switch's window has the late frame, the quiet frames have none, the
// worst frame names the switch, and a hidden stretch is left out.
func TestASwitchsStutterIsItsOwn(t *testing.T) {
	var r Recorder
	r.Start(1000)
	now := 1000.0
	for i := range 120 {
		if i == 60 {
			r.Event(now+2, KindModel, "clifford")
			r.Event(now+3, KindControl, "clifford-a")
			now += 80
		} else {
			now += 1000.0 / 60
		}
		r.Frame(now, false)
	}
	r.Hidden()
	now += 3000
	r.Frame(now, false)
	tl := r.Stop(now, 1000.0/60)
	if r.On() {
		t.Fatal("the recorder records after its stop")
	}
	rep := tl.Report()
	if rep.HiddenFrames != 1 || rep.Hidden == "" || math.Abs(rep.HiddenMS-3000) > 1e-6 {
		t.Errorf("hidden: %d frames, %v ms, %q", rep.HiddenFrames, rep.HiddenMS, rep.Hidden)
	}
	if rep.Over2 != 1 || rep.Over4 != 1 || rep.Quiet.Over2 != 0 {
		t.Errorf("late frames %d and %d, quiet %d", rep.Over2, rep.Over4, rep.Quiet.Over2)
	}
	if k := rep.Kinds[KindModel]; k.Events != 1 || k.Over4 != 1 || k.Frames < 20 {
		t.Errorf("the switch's frames: %+v", k)
	}
	if len(rep.Events) != 1 || rep.Events[0].What != "clifford" || rep.Events[0].Over4 != 1 {
		t.Errorf("events %+v", rep.Events)
	}
	if c := rep.Controls["clifford-a"]; c.Events != 1 {
		t.Errorf("controls %+v", rep.Controls)
	}
	w := rep.Worst[0]
	if math.Abs(w.MS-80) > 1e-6 || w.BeforeMain == nil || w.BeforeMain.What != "clifford" || w.Before.Kind != KindControl {
		t.Errorf("the worst frame %+v, before %+v, %+v", w, w.Before, w.BeforeMain)
	}
}

// Without a vsync given, the display's is read from the frames.
func TestTheVsyncIsReadFromTheFrames(t *testing.T) {
	var r Recorder
	r.Start(0)
	for i := range 100 {
		r.Frame(float64(i)*10, false)
	}
	if v := r.Stop(1000, 0).Report().VsyncMS; v != 10 {
		t.Errorf("vsync %v, want 10", v)
	}
}
