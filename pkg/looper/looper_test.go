package looper

import (
	"math"
	"reflect"
	"testing"
)

// block is the native rack's buffer, the step the tests run the clock by.
const block = 512.0 / 48000

// run hands out the notes from time a to b, a block at a time.
func run(l *Loop, a, b float64) (out []Due) {
	for t := a; t < b-1e-9; t += block {
		out = l.Due(t, min(t+block, b), out)
	}
	return out
}

// tap is a note held for dur.
func tap(l *Loop, key int, at, dur float64) {
	l.Strike(key, 100, at)
	l.Release(key, at+dur)
}

// near reports whether two times are within a place of a loop of length s.
func near(a, b, s float64) bool { return math.Abs(a-b) <= s/Ticks }

func times(ds []Due, key int) (out []float64) {
	for _, d := range ds {
		if int(d.Note.Key) == key {
			out = append(out, d.At)
		}
	}
	return out
}

func timesWant(t *testing.T, what string, got []float64, length float64, want ...float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s at %v, want %v", what, got, want)
	}
	for i := range want {
		if !near(got[i], want[i], length) {
			t.Errorf("%s at %v, want %v", what, got, want)
			return
		}
	}
}

// twoSeconds is a loop of two seconds from time 10 with a note at its start
// and one in its middle, closed at 12.
func twoSeconds() *Loop {
	l := &Loop{}
	l.Press(10)
	tap(l, 60, 10, 0.5)
	tap(l, 64, 11, 0.5)
	l.Press(12)
	return l
}

func TestFirstLayerRepeats(t *testing.T) {
	l := twoSeconds()
	if s, bars := l.Length(); s != 2 || bars != 0 {
		t.Fatalf("the loop is %v s and %d bars", s, bars)
	}
	ds := run(l, 12, 16)
	timesWant(t, "the first note", times(ds, 60), 2, 12, 14)
	timesWant(t, "the second note", times(ds, 64), 2, 13, 15)
	if d := ds[0].Dur; !near(d, 0.5, 2) {
		t.Errorf("a note of half a second lasts %v", d)
	}
}

func TestLayerOverLayer(t *testing.T) {
	l := twoSeconds()
	run(l, 12, 12.5)
	l.Press(12.5)
	tap(l, 67, 12.75, 0.1) // not again until the next time round
	ds := run(l, 12.5, 15)
	timesWant(t, "the note over", times(ds, 67), 2, 14.75)
	tap(l, 69, 15.25, 0.1) // the second time round goes in the same layer
	run(l, 15, 15.5)
	l.Press(15.5)
	tap(l, 71, 15.6, 0.1) // played and not kept
	ds = run(l, 15.5, 17.5)
	timesWant(t, "the note over", times(ds, 67), 2, 16.75)
	timesWant(t, "the later one", times(ds, 69), 2, 17.25)
	if got := times(ds, 71); got != nil {
		t.Errorf("a note after the press is repeated at %v", got)
	}
	if l.Layers() != 2 || ds[0].Layer == ds[1].Layer && ds[0].Note.Key == 67 {
		t.Errorf("%d layers, %v", l.Layers(), ds)
	}
}

func TestNoteAcrossTheSeam(t *testing.T) {
	l := twoSeconds()
	l.Press(12.1)
	l.Strike(72, 90, 13.8)
	ds := run(l, 12.1, 14.4)
	if got := times(ds, 72); got != nil {
		t.Fatalf("a note still held is repeated at %v", got)
	}
	l.Release(72, 14.4)
	ds = run(l, 14.4, 16.5)
	timesWant(t, "the note held across", times(ds, 72), 2, 15.8)
	for _, d := range ds {
		if d.Note.Key == 72 && !near(d.Dur, 0.6, 2) {
			t.Errorf("it lasts %v, want 0.6", d.Dur)
		}
	}
}

func TestHeldAsTheFirstLayerCloses(t *testing.T) {
	l := &Loop{}
	l.Press(10)
	tap(l, 60, 10, 0.2)
	l.Strike(67, 100, 11.5)
	l.Press(12)
	l.Release(67, 12.25)
	ds := run(l, 12, 14)
	timesWant(t, "the note held", times(ds, 67), 2, 13.5)
	if d := ds[len(ds)-1].Dur; !near(d, 0.75, 2) {
		t.Errorf("it lasts %v, want 0.75", d)
	}
}

func TestNoteLongerThanTheLoop(t *testing.T) {
	l := twoSeconds()
	l.Press(12)
	l.Strike(40, 100, 12.5)
	run(l, 12, 17)
	l.Release(40, 17)
	for _, d := range run(l, 17, 19) {
		if d.Note.Key == 40 && d.Dur > 2 {
			t.Errorf("it lasts %v, longer than the loop", d.Dur)
		}
	}
}

// A note struck a moment before the press that starts the loop is its first.
func TestNoteJustBeforeTheFirstPress(t *testing.T) {
	l := &Loop{}
	l.Strike(48, 100, 5) // held long before, no part of it
	l.Strike(60, 100, 9.95)
	l.Press(10)
	l.Release(60, 10.4)
	l.Release(48, 11)
	l.Press(12)
	ds := run(l, 12, 14)
	timesWant(t, "the early note", times(ds, 60), 2, 12)
	if times(ds, 48) != nil {
		t.Error("a note held from before is in the loop")
	}
}

// The downbeat played again with the closing press is not heard twice.
func TestDownbeatAgainAtTheClose(t *testing.T) {
	l := &Loop{}
	l.Press(10)
	tap(l, 60, 10.01, 0.3)
	tap(l, 64, 11.97, 0.01) // a pickup, which stays
	l.Strike(60, 100, 11.96)
	l.Press(12)
	l.Release(60, 12.3)
	ds := run(l, 12, 14)
	timesWant(t, "the downbeat", times(ds, 60), 2, 12.01)
	timesWant(t, "the pickup", times(ds, 64), 2, 13.97)
}

// withDrums runs the drums at 120, bars of four beats from time 0.3, and hands
// out the notes with them.
func withDrums(l *Loop, a, b, barSeconds float64) (out []Due) {
	for t := a; t < b-1e-9; t += block {
		beat := barSeconds / 4
		n := math.Floor((t - 0.3) / beat)
		l.Drums(Beat{At: 0.3 + n*beat, Count: int64(n), Seconds: beat, PerBar: 4})
		out = l.Due(t, min(t+block, b), out)
	}
	return out
}

func TestDrumsSetTheLength(t *testing.T) {
	for _, press := range []float64{8.1, 8.29, 8.45} { // about the line at 8.3
		l := &Loop{}
		withDrums(l, 0, 4.2, 2)
		l.Press(4.2) // the line is at 4.3
		tap(l, 55, 4.25, 0.1)
		tap(l, 60, 4.31, 0.1)
		withDrums(l, 4.2, press, 2)
		l.Press(press)
		if press < 8.2 {
			tap(l, 62, 8.2, 0.05) // before the line, so still in it
		}
		if s, bars := l.Length(); s != 4 || bars != 2 {
			t.Fatalf("pressed at %v: %v s, %d bars", press, s, bars)
		}
		ds := withDrums(l, press, 16.3, 2)
		// The note before the line is the pickup to it.
		if press < 8.31 {
			timesWant(t, "the pickup", times(ds, 55), 4, 8.25, 12.25, 16.25)
		}
		if press < 8.31 {
			timesWant(t, "the downbeat", times(ds, 60), 4, 8.31, 12.31)
		}
		if press < 8.2 {
			timesWant(t, "the late pickup", times(ds, 62), 4, 12.2, 16.2)
		}
	}
}

// The drums change tempo and the loop goes with them, on the same beat.
func TestDrumsChangeTempo(t *testing.T) {
	l := &Loop{}
	withDrums(l, 0, 0.3, 2)
	l.Press(0.3)
	tap(l, 60, 1.3, 0.5) // beat three
	withDrums(l, 0.3, 2.3, 2)
	l.Press(2.3)
	withDrums(l, 2.3, 4.2, 2)
	// Bar 2 begins at 4.3 and the bars last one second from there.
	var out []Due
	for at := 4.3; at < 7.29; at += block {
		n := math.Floor((at - 4.3) / 0.25)
		l.Drums(Beat{At: 4.3 + n/4, Count: 8 + int64(n), Seconds: 0.25, PerBar: 4})
		out = l.Due(at, at+block, out)
	}
	timesWant(t, "beat three", times(out, 60), 2, 4.8, 5.8, 6.8)
	if !near(out[0].Dur, 0.25, 2) {
		t.Errorf("at twice the tempo the note lasts %v", out[0].Dur)
	}
}

// An hour of a loop of an awkward length, and of one on the drums' bars.
func TestAnHourWithoutDrift(t *testing.T) {
	const length = 1.234567
	l := &Loop{}
	l.Press(100)
	tap(l, 60, 100.5, 0.1)
	l.Press(100 + length)
	var got []Due
	for at := 100 + length; at < 3700; at += block {
		got = l.Due(at, at+block, got)
	}
	if n := int(math.Floor((3700 - 100.5) / length)); len(got) != n {
		t.Errorf("%d times in an hour, want %d", len(got), n)
	}
	first, last := got[0].At, got[len(got)-1].At
	if want := first + float64(len(got)-1)*length; math.Abs(last-want) > 1e-6 {
		t.Errorf("after an hour it is %v s off", last-want)
	}

	l = &Loop{}
	const bar = 60.0 / 117 * 4
	withDrums(l, 0, 0.3, bar)
	l.Press(0.3)
	tap(l, 60, 0.3, 0.1)
	withDrums(l, 0.3, 0.3+bar, bar)
	l.Press(0.3 + bar)
	got = withDrums(l, 0.3+bar, 3600, bar)
	last = got[len(got)-1].At
	if off := math.Remainder(last-0.3, bar); math.Abs(off) > 1e-6 {
		t.Errorf("after an hour it is %v s off the drums", off)
	}
}

// The drums stop and start again elsewhere, and the loop joins them at a bar.
func TestDrumsStartAgain(t *testing.T) {
	l := &Loop{}
	withDrums(l, 0, 0.3, 2)
	l.Press(0.3)
	tap(l, 60, 0.3, 0.1)
	withDrums(l, 0.3, 2.3, 2)
	l.Press(2.3)
	l.DrumsStopped()
	timesWant(t, "with them stopped", times(run(l, 2.3, 5), 60), 2, 2.3, 4.3)
	var out []Due
	for at := 5.0; at < 9.9; at += block { // from a top of their own at 5
		n := math.Floor((at - 5) / 0.5)
		l.Drums(Beat{At: 5 + n/2, Count: int64(n), Seconds: 0.5, PerBar: 4})
		out = l.Due(at, at+block, out)
	}
	timesWant(t, "with them back", times(out, 60), 2, 5, 7, 9)
}

// A hand plays to what it hears, which is late by the speakers' lag.
func TestLag(t *testing.T) {
	l := &Loop{Lag: 0.1}
	l.Press(10)
	tap(l, 60, 10, 0.2)
	l.Press(12) // no lag here, where it is played to nothing
	timesWant(t, "the first layer", times(run(l, 12, 12.4), 60), 2, 12)
	l.Press(12.4)
	tap(l, 62, 13.1, 0.3) // to the sound of 13
	l.Hit(36, 90, 13.6, true)
	l.Hit(38, 90, 13.6, false) // a song's, which is on the clock
	ds := run(l, 12.4, 16)
	timesWant(t, "the note", times(ds, 62), 2, 15)
	timesWant(t, "the pad", times(ds, 36), 2, 15.5)
	timesWant(t, "the song's drum", times(ds, 38), 2, 15.6)
	for _, d := range ds {
		if d.Note.Key == 62 && !near(d.Dur, 0.3, 2) {
			t.Errorf("the note lasts %v", d.Dur)
		}
	}
}

func TestSnap(t *testing.T) {

	l := &Loop{}
	l.Press(10)
	tap(l, 60, 10.03, 0.1)
	tap(l, 62, 10.55, 0.1)
	tap(l, 64, 11.96, 0.03)
	l.Press(12) // four beats of half a second
	l.Snap = 1
	ds := run(l, 12, 16)
	timesWant(t, "the first", times(ds, 60), 2, 12, 14)
	timesWant(t, "the second", times(ds, 62), 2, 12.5, 14.5)
	// Heard at 11.96 already, so not again at 12.
	timesWant(t, "the pickup", times(ds, 64), 2, 14)
	l.Snap = 0
	timesWant(t, "the first, let go", times(run(l, 16, 18), 60), 2, 16.03)
}

func TestUndo(t *testing.T) {
	l := twoSeconds()
	l.Press(12)
	tap(l, 67, 12.5, 0.1)
	l.Undo() // the one being recorded
	if l.State() != Playing || l.Layers() != 1 {
		t.Fatalf("state %v, %d layers", l.State(), l.Layers())
	}
	if got := times(run(l, 12.6, 15), 67); got != nil {
		t.Errorf("a layer taken away plays at %v", got)
	}
	l.Press(15)
	l.Strike(67, 100, 15.1)
	l.Undo()
	l.Press(15.4)
	l.Release(67, 15.5) // struck in the one taken away
	l.Press(15.6)
	if l.Layers() != 1 {
		t.Errorf("%d layers after an undo and a silent layer", l.Layers())
	}
	l.Undo()
	if l.State() != Empty || l.Layers() != 0 {
		t.Errorf("state %v, %d layers after the last undo", l.State(), l.Layers())
	}
	l.Press(20)
	if l.State() != Recording {
		t.Error("the next press does not record")
	}
}

func TestStopAndClear(t *testing.T) {
	l := twoSeconds()
	l.Press(12)
	l.Strike(67, 100, 12.5)
	l.Stop(13) // held, so its end is here
	if l.State() != Stopped || l.Layers() != 2 {
		t.Fatalf("state %v, %d layers", l.State(), l.Layers())
	}
	l.Release(67, 13.5)
	if ds := run(l, 13, 20); ds != nil {
		t.Errorf("stopped, it plays %v", ds)
	}
	l.Press(20) // from the top
	ds := run(l, 20, 22)
	timesWant(t, "the first note", times(ds, 60), 2, 20)
	timesWant(t, "the note held at the stop", times(ds, 67), 2, 20.5)
	l.Clear()
	if ds := run(l, 22, 30); ds != nil || l.State() != Empty {
		t.Errorf("cleared, it plays %v", ds)
	}
}

func TestPressesByMistake(t *testing.T) {
	l := &Loop{}
	l.Press(10)
	l.Press(12)
	if l.State() != Empty {
		t.Error("a first layer of nothing is kept")
	}
	l.Press(20)
	tap(l, 60, 20.01, 0.01)
	l.Press(20.1)
	if l.State() != Empty {
		t.Error("a loop of a tenth of a second is kept")
	}
}

func TestLayersAndNotesAreBounded(t *testing.T) {
	l := twoSeconds()
	at := 12.0
	for range 6 {
		l.Press(at)
		for range 3000 {
			tap(l, 60, at, 1e-4)
			at += 2e-4
		}
		if l.State() == Layering {
			l.Press(at)
		}
	}
	if l.Layers() != LayersMost || l.Status() != "full" {
		t.Errorf("%d layers, %q", l.Layers(), l.Status())
	}
	for i := range LayersMost {
		if n := len(l.Layer(i).Notes); n > NotesMost {
			t.Errorf("layer %d holds %d notes", i, n)
		}
	}
	l = &Loop{}
	l.Press(0)
	tap(l, 60, 1, 0.1)
	run(l, 0, LengthMost+1)
	if s, _ := l.Length(); l.State() != Playing || s != LengthMost {
		t.Errorf("a first layer left alone is %v s, state %v", s, l.State())
	}
}

func TestAwayForAWhile(t *testing.T) {
	l := twoSeconds()
	run(l, 12, 13)
	ds := l.Due(99.5, 101.5, nil)
	timesWant(t, "the first note", times(ds, 60), 2, 100)
	timesWant(t, "the second note", times(ds, 64), 2, 101)
}

func TestLinkRoundTrip(t *testing.T) {
	l := twoSeconds()
	l.layers[0].Voice = "syn-shape=organ"
	l.Press(12)
	l.Pass(50, 80, 12.2, 1.9)
	l.Hit(36, 127, 12.7, true)
	l.Press(13)
	b := l.Encode()
	var m Loop
	if err := m.Decode(b); err != nil {
		t.Fatal(err)
	}
	if m.State() != Stopped || m.Due(0, 100, nil) != nil {
		t.Fatal("a link starts the loop by itself")
	}
	if !reflect.DeepEqual(m.Encode(), b) {
		t.Error("the loop read back makes another link")
	}
	if m.Layer(0).Voice != "syn-shape=organ" {
		t.Errorf("the sound reads back as %q", m.Layer(0).Voice)
	}
	l.Stop(13)
	l.Press(20)
	m.Press(20)
	a, c := run(l, 20, 24), run(&m, 20, 24)
	if len(a) != 8 || len(a) != len(c) {
		t.Fatalf("%d notes and %d read back", len(a), len(c))
	}
	for i := range a {
		if a[i].At != c[i].At || a[i].Dur != c[i].Dur || a[i].Layer != c[i].Layer || a[i].Note.Key != c[i].Note.Key {
			t.Errorf("note %d is %v, read back %v", i, a[i], c[i])
		}
	}
	for n := range b {
		if err := m.Decode(b[:n]); err == nil {
			t.Errorf("%d bytes of %d are a loop", n, len(b))
		}
	}
	if m.Layers() != 2 {
		t.Error("a broken link took the loop away")
	}
}

func FuzzDecode(f *testing.F) {
	f.Add(twoSeconds().Encode())
	f.Fuzz(func(_ *testing.T, b []byte) {
		var l Loop
		if l.Decode(b) == nil {
			l.Press(0)
			l.Due(0, 1, nil)
			l.Encode()
		}
	})
}

func TestCells(t *testing.T) {
	l := twoSeconds()
	var row [8]Cell
	l.Cells(0, row[:])
	want := [8]Cell{CellStruck, CellHeld, CellHeld, 0, CellStruck, CellHeld, CellHeld, 0}
	if row != want {
		// A note a quarter of the loop long ends as its last cell begins.
		want[2], want[6] = 0, 0
		if row != want {
			t.Errorf("the picture is %v", row)
		}
	}
	if p := l.Position(12.5); math.Abs(p-0.25) > 1e-9 {
		t.Errorf("the loop is at %v, want a quarter", p)
	}
}

func BenchmarkDue(b *testing.B) {
	l := twoSeconds()
	at := 12.0
	for range 3 {
		l.Press(at)
		for range 200 {
			tap(l, 60, at, 0.001)
			at += 0.002
		}
		l.Press(at)
	}
	var out []Due
	b.ReportAllocs()
	for b.Loop() {
		out = l.Due(at, at+block, out[:0])
		at += block
	}
}
