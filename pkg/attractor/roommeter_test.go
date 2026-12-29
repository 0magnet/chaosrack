package attractor

import (
	"errors"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

const roomTestRate = 24000

// roomTestLine hears what system makes of the sweep, on the right channel.
type roomTestLine struct {
	system      func(s acoustics.LogSweep, t float64) float64
	err         error
	left, right []float32
	played      []acoustics.LogSweep
	closed      int
}

func (l *roomTestLine) Rates() (play, record int, err error) { return 48000, roomTestRate, l.err }

func (l *roomTestLine) Play(s acoustics.LogSweep, seconds float64) error {
	l.played = append(l.played, s)
	l.left, l.right = make([]float32, int(seconds*roomTestRate)), make([]float32, int(seconds*roomTestRate))
	for i := range l.right {
		l.right[i] = float32(l.system(s, float64(i)/roomTestRate))
	}
	return nil
}
func (l *roomTestLine) Heard() (int, error)           { return len(l.right), l.err }
func (l *roomTestLine) Take() (left, right []float32) { return l.left, l.right }
func (l *roomTestLine) Close()                        { l.closed++ }

type roomTestStore map[string]string

func (s roomTestStore) Load(k string) (string, bool) { v, ok := s[k]; return v, ok }
func (s roomTestStore) Save(k, v string)             { s[k] = v }

// roomTestMeasure presses MEASURE and steps m until it is over.
func roomTestMeasure(t *testing.T, m *RoomMeter, line *roomTestLine, level float64) (measured bool) {
	t.Helper()
	m.Press(func() (RoomLine, error) { return line, nil }, level, 0)
	now := 0.0
	for deadline := time.Now().Add(30 * time.Second); m.Busy(); now += 100 {
		if time.Now().After(deadline) {
			t.Fatal("it never ends")
		}
		measured = m.Step(1 + min(now, 2*roomSettle))
		time.Sleep(time.Millisecond)
	}
	return measured
}

func roomTestWire(gain float64) func(s acoustics.LogSweep, t float64) float64 {
	return func(s acoustics.LogSweep, t float64) float64 { return gain * s.At(t-0.25) }
}

func TestRoomMeasured(t *testing.T) {
	var m RoomMeter
	store := roomTestStore{}
	m.Load(store)
	if f := m.Face(1, 0); f.State != "ready" {
		t.Errorf("it opens with %q", f.State)
	}
	m.Keep(1, store)
	if len(store) != 0 {
		t.Error("nothing was kept as a curve")
	}
	line := &roomTestLine{system: roomTestWire(0.5)}
	if !roomTestMeasure(t, &m, line, -20) {
		t.Fatalf("no measurement: %s", m.Face(1, 0).State)
	}
	if len(line.played) != 1 || line.closed == 0 {
		t.Errorf("%d sweeps, closed %d times", len(line.played), line.closed)
	}
	if got := 20 * math.Log10(line.played[0].Level); math.Abs(got+20) > 1e-9 {
		t.Errorf("the sweep is at %g dB", got)
	}
	if got := m.Curve().MiddleDB(); math.Abs(got+6.02) > 0.1 {
		t.Errorf("half as loud comes back at %g dB", got)
	}
	if got := m.DelayText(); got != "+250.00ms" {
		t.Errorf("a quarter of a second is %q", got)
	}

	// Kept, there the next time, and cleared.
	m.Keep(3, store)
	var next RoomMeter
	next.Load(store)
	kept := 0
	for slot, c := range next.Kept {
		kept++
		if slot != 2 || math.Abs(c.MiddleDB()-m.Curve().MiddleDB()) > 0.01 {
			t.Errorf("slot %d has %g dB", slot, c.MiddleDB())
		}
	}
	if kept != 1 {
		t.Errorf("%d curves are there the next time", kept)
	}
	next.Clear(3, store)
	for range next.Kept {
		t.Error("a curve is left")
	}

	// A calibration is taken off as CAL says, and there the next time too.
	if err := m.CalibrationLoad("mic.txt", "20 2\n20000 2\n", store); err != nil {
		t.Fatal(err)
	}
	if got := m.Curve().MiddleDB(); math.Abs(got+8.02) > 0.1 {
		t.Errorf("less 2 dB it is %g", got)
	}
	m.CalibrationOn(false)
	if got := m.Curve().MiddleDB(); math.Abs(got+6.02) > 0.1 {
		t.Errorf("with CAL off it is %g", got)
	}
	if err := m.CalibrationLoad("x.txt", "words", store); err == nil {
		t.Error("words are a calibration")
	}
	next = RoomMeter{}
	next.Load(store)
	if f := next.Face(1, 0); f.Mic != "mic.txt" || next.Calibration().Empty() {
		t.Errorf("the calibration the next time is %q", f.Mic)
	}

	// The two models draw it.
	xfer, fall := NewTransfer(), NewWaterfall()
	xfer.Room, fall.Room = &m, &m
	m.Keep(1, store)
	set := func(model string, to interface{ Set(string, float32) bool }) {
		id, position, ok := RoomShown(model)
		if !ok || !to.Set(id, float32(position[0]-'0')) {
			t.Fatalf("%s shows no measurement", model)
		}
	}
	set("xfer", xfer)
	set("waterfall", fall)
	if lines := xfer.Lines(AnalyzerColors{Flat: ScopeGreen}); len(lines) < 100 || lines[0].C[0] != roomSlotShare*roomSlotColors[0][0] || lines[len(lines)-1].C != ScopeGreen {
		t.Errorf("the transfer function draws %d points", len(lines))
	}
	fall.Switched(func(string, *float32, float32) {})
	for range 2000 {
		fall.RoomFollow()
		if fall.Slices() > 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if fall.Slices() != 16 {
		t.Errorf("the waterfall has %d slices", fall.Slices())
	}
	if xfer.DelayText() != "+250.00ms" || fall.RT60Text() != "--- s" {
		t.Errorf("read out as %q and %q", xfer.DelayText(), fall.RT60Text())
	}
}

func TestRoomQuietNeeds(t *testing.T) {
	var m RoomMeter
	at := "0"
	needs := func(model string) string { return m.QuietNeeds(model, "x", func(string) string { return at }) }
	if needs("xfer") != "x" || needs("rta") != "x" {
		t.Error("it speaks for a knob that stands elsewhere")
	}
	if at = "2"; needs("waterfall") == "x" || needs("waterfall") == "" {
		t.Errorf("with nothing measured: %q", needs("waterfall"))
	}
	if m.last = new(acoustics.SweepResponse); needs("waterfall") != "" {
		t.Error("it goes on asking")
	}
}

func TestRoomRefused(t *testing.T) {
	var m RoomMeter
	m.Press(func() (RoomLine, error) { return nil, errors.New("no input here") }, -20, 0)
	if f := m.Face(1, 0); m.Busy() || f.State != "no input here" {
		t.Errorf("without an input: %q", f.State)
	}
	for want, line := range map[string]*roomTestLine{
		"nothing heard":          {system: roomTestWire(0)},
		"clipped: input down":    {system: func(s acoustics.LogSweep, t float64) float64 { return min(max(40*s.At(t-0.1), -1), 1) }},
		"microphone not allowed": {err: errors.New("microphone not allowed")},
	} {
		if roomTestMeasure(t, &m, line, -20) || m.Face(1, 0).State != want || line.closed == 0 {
			t.Errorf("%q, not %q, closed %d times", m.Face(1, 0).State, want, line.closed)
		}
		if line.err != nil && len(line.played) > 0 {
			t.Error("a sweep is played with no input")
		}
	}
	// A second press stops it.
	line := &roomTestLine{system: roomTestWire(1)}
	open := func() (RoomLine, error) { return line, nil }
	m.Press(open, -20, 0)
	m.Step(1)
	m.Step(1 + roomSettle)
	m.Press(open, -20, 2+roomSettle)
	if m.Busy() || line.closed != 1 || m.Response() != nil {
		t.Error("the second press does not stop it")
	}
	// An input that never comes is given up.
	line = &roomTestLine{}
	m.Press(func() (RoomLine, error) { return roomTestDeaf{line}, nil }, -20, 0)
	m.Step(roomOpenMost + 1)
	if m.Busy() || len(line.played) != 0 {
		t.Error("it waits for ever")
	}
}

// roomTestDeaf is an input that brings nothing.
type roomTestDeaf struct{ *roomTestLine }

func (roomTestDeaf) Rates() (play, record int, err error) { return 48000, 0, nil }

func TestRoomDraw(t *testing.T) {
	m := image.NewRGBA(image.Rect(0, 0, 440, 230))
	f := RoomFace{State: strings.Repeat("W", 60), Reverb: "0.42 s", Delay: "12.5 ms", Level: "+3 dB  noise -50", Mic: "umik_1 (90°).txt", Slot: 5}
	lit, dark := LooksLEDColors(0)
	RoomDraw(m, f, lit, dark)
	for x := range m.Rect.Dx() {
		for _, y := range []int{0, m.Rect.Dy() - 1} {
			if m.RGBAAt(x, y) != dark {
				t.Fatalf("the display runs over its edge at %d, %d", x, y)
			}
		}
	}
	for _, text := range []string{roomTrouble(acoustics.ErrSweepQuiet), roomTrouble(acoustics.ErrSweepClipped), roomTrouble(acoustics.ErrSweepShort), "waiting for the input", "playing  5 s", "too quiet: LEVEL up"} {
		if len(text) > roomColumns {
			t.Errorf("%q does not fit", text)
		}
		for _, r := range text {
			if r != ' ' && !dotmatrix.Has(r) {
				t.Errorf("the display has no %q", r)
			}
		}
	}
}

func TestRoomNotLinked(t *testing.T) {
	for d := range moduleMeasure.Controls {
		if !d.Unlinked || d.PermaKey != "" {
			t.Errorf("a link carries %s", d.ID)
		}
	}
}
