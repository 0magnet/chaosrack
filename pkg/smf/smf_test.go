package smf

import (
	"bytes"
	"encoding/binary"
	"flag"
	"math"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "write the testdata files from TestSongs' builders")

// handMade is a format 0 file written byte by byte: 96 ticks a quarter,
// running status on the notes, a note-on at velocity zero for an off, a
// tempo change halfway, a track name and the sustain pedal.
var handMade = []byte{
	'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0, 96,
	'M', 'T', 'r', 'k', 0, 0, 0, 56,
	0x00, 0xFF, 0x03, 0x04, 'd', 'e', 'm', 'o', // track name
	0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20, // 500000 µs: 120 bpm
	0x00, 0x90, 60, 100, // C4 on
	0x00, 64, 90, // E4 on, running status
	0x60, 60, 0, // C4 off by velocity 0, a quarter later
	0x00, 0x80, 64, 0, // E4 off
	0x00, 0xFF, 0x51, 0x03, 0x0F, 0x42, 0x40, // 1000000 µs: 60 bpm
	0x00, 0xB0, 64, 127, // pedal down
	0x00, 0x90, 67, 80, // G4 on
	0x60, 0x80, 67, 0, // G4 off under the pedal, a quarter (one second) later
	0x60, 0xB0, 64, 0, // pedal up, a second after that
	0x00, 0xFF, 0x2F, 0x00,
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestParseHandMade(t *testing.T) {
	f, err := Parse(handMade)
	if err != nil {
		t.Fatal(err)
	}
	if f.Format != 0 || f.Division.TicksPerQuarter != 96 || len(f.Tracks) != 1 {
		t.Fatalf("header %+v", f)
	}
	if n := f.Tracks[0].Name(); n != "demo" {
		t.Fatalf("track name %q", n)
	}
	s := f.Song()
	want := []Note{
		{Start: 0, Dur: 0.5, Channel: 0, Key: 60, Velocity: 100},
		{Start: 0, Dur: 0.5, Channel: 0, Key: 64, Velocity: 90},
		{Start: 0.5, Dur: 2, Channel: 0, Key: 67, Velocity: 80}, // held by the pedal
	}
	if len(s.Notes) != len(want) {
		t.Fatalf("notes %+v", s.Notes)
	}
	for i, n := range want {
		g := s.Notes[i]
		if g.Channel != n.Channel || g.Key != n.Key || g.Velocity != n.Velocity || !near(g.Start, n.Start) || !near(g.Dur, n.Dur) {
			t.Errorf("note %d is %+v, want %+v", i, g, n)
		}
	}
	if !near(s.Length, 2.5) {
		t.Errorf("length %v, want 2.5", s.Length)
	}
	if len(s.Texts) != 1 || s.Texts[0].Text != "demo" || s.Texts[0].Type != MetaTrackName {
		t.Errorf("texts %+v", s.Texts)
	}
}

func TestParseSMPTE(t *testing.T) {
	f := &File{Format: 0, Division: Division{SMPTEFrames: 25, TicksPerFrame: 40}, Tracks: []Track{{Events: []Event{
		{Tick: 0, Kind: NoteOn, Channel: 9, Data1: 36, Data2: 100},
		{Tick: 1000, Kind: NoteOff, Channel: 9, Data1: 36},
		// A tempo has no say in SMPTE time.
		{Tick: 1000, Kind: Meta, MetaType: MetaTempo, Data: []byte{0x0F, 0x42, 0x40}},
		{Tick: 2000, Kind: NoteOn, Channel: 9, Data1: 38, Data2: 100},
		{Tick: 2500, Kind: NoteOff, Channel: 9, Data1: 38},
	}}}}
	g, err := Parse(f.Encode())
	if err != nil {
		t.Fatal(err)
	}
	if g.Division != f.Division {
		t.Fatalf("division %+v, want %+v", g.Division, f.Division)
	}
	s := g.Song()
	if len(s.Notes) != 2 || !near(s.Notes[0].Dur, 1) || !near(s.Notes[1].Start, 2) || !near(s.Notes[1].Dur, 0.5) {
		t.Fatalf("notes %+v", s.Notes)
	}
	f.Division = Division{SMPTEFrames: 29, TicksPerFrame: 100}
	if g, err = Parse(f.Encode()); err != nil {
		t.Fatal(err)
	}
	if got := g.Clock().Seconds(3000); !near(got, 1.001) {
		t.Fatalf("3000 ticks at 29.97 frames of 100 is %v s, want 1.001", got)
	}
}

func TestProgramAndUnfinished(t *testing.T) {
	f := &File{Format: 1, Division: Division{TicksPerQuarter: 480}, Tracks: []Track{
		{Events: []Event{{Tick: 0, Kind: Meta, MetaType: MetaTempo, Data: []byte{0x09, 0x27, 0xC0}}}}, // 600000 µs
		{Events: []Event{
			{Tick: 0, Kind: Program, Channel: 2, Data1: 19},
			{Tick: 480, Kind: NoteOn, Channel: 2, Data1: 50, Data2: 64},
			{Tick: 960, Kind: Meta, MetaType: MetaMarker, Data: []byte("end")},
		}},
	}}
	g, err := Parse(f.Encode())
	if err != nil {
		t.Fatal(err)
	}
	s := g.Song()
	if len(s.Programs) != 1 || s.Programs[0].Program != 19 || s.Programs[0].Channel != 2 {
		t.Fatalf("programs %+v", s.Programs)
	}
	if len(s.Notes) != 1 || !near(s.Notes[0].Start, 0.6) || !near(s.Notes[0].Dur, 0.6) {
		t.Fatalf("a note never let go: %+v", s.Notes)
	}
}

func TestRejects(t *testing.T) {
	for name, b := range map[string][]byte{
		"empty":     nil,
		"not midi":  []byte("RIFF....WAVEfmt "),
		"zero ppq":  {'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0, 0, 'M', 'T', 'r', 'k', 0, 0, 0, 0},
		"no tracks": {'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0, 96},
		"no status": {'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0, 96, 'M', 'T', 'r', 'k', 0, 0, 0, 3, 0, 60, 100},
		"long vlq":  {'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0, 96, 'M', 'T', 'r', 'k', 0, 0, 0, 5, 0xFF, 0xFF, 0xFF, 0xFF, 0x7F},
	} {
		if _, err := Parse(b); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	f, err := Parse(handMade)
	if err != nil {
		t.Fatal(err)
	}
	b := f.Encode()
	g, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(g.Encode(), b) {
		t.Fatal("encode, parse, encode changed the bytes")
	}
	if len(g.Tracks[0].Events) != len(f.Tracks[0].Events) {
		t.Fatalf("%d events back, %d out", len(g.Tracks[0].Events), len(f.Tracks[0].Events))
	}
	for i, e := range f.Tracks[0].Events {
		h := g.Tracks[0].Events[i]
		if e.Tick != h.Tick || e.Kind != h.Kind || e.Channel != h.Channel || e.Data1 != h.Data1 || e.Data2 != h.Data2 || !bytes.Equal(e.Data, h.Data) {
			t.Errorf("event %d: %+v came back %+v", i, e, h)
		}
	}
}

// TestSongs checks the testdata files against the builders they were
// written by (go test -run TestSongs -update writes them).
func TestSongs(t *testing.T) {
	for name, f := range map[string]*File{"chords-and-drums.mid": chordsAndDrums(), "kick-onsets.mid": kickOnsets()} {
		path := filepath.Join("testdata", name)
		b := f.Encode()
		if *update {
			if err := os.WriteFile(path, b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		got, err := os.ReadFile(path) //nolint:gosec // the test's own testdata
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, b) {
			t.Errorf("%s is not what its builder writes", path)
		}
	}
	s := kickOnsets().Song()
	want := kickOnsetTimes()
	if len(s.Notes) != len(want) {
		t.Fatalf("%d kicks, want %d", len(s.Notes), len(want))
	}
	for i, n := range s.Notes {
		if !near(n.Start, want[i]) {
			t.Errorf("kick %d at %v, want %v", i, n.Start, want[i])
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(handMade)
	f.Add(chordsAndDrums().Encode())
	f.Add(kickOnsets().Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		g, err := Parse(b)
		if err != nil {
			return
		}
		s := g.Song()
		for _, n := range s.Notes {
			if n.Dur < 0 || math.IsNaN(n.Start) || n.Start < 0 {
				t.Fatalf("note %+v", n)
			}
		}
		e := g.Encode()
		h, err := Parse(e)
		if err != nil {
			t.Fatalf("what Encode wrote does not parse: %v", err)
		}
		if !bytes.Equal(h.Encode(), e) {
			t.Fatal("parse and encode again changed the bytes")
		}
	})
}

// tempoMeta is a set-tempo event at tick of bpm beats a minute.
func tempoMeta(tick int64, bpm float64) Event {
	us := uint32(60e6/bpm + 0.5)
	return Event{Tick: tick, Kind: Meta, MetaType: MetaTempo, Data: binary.BigEndian.AppendUint32(nil, us)[1:]}
}

// note is a note-on at tick and its note-off len ticks later.
func note(ch uint8, key, vel uint8, tick, n int64) []Event {
	return []Event{
		{Tick: tick, Kind: NoteOn, Channel: ch, Data1: key, Data2: vel},
		{Tick: tick + n, Kind: NoteOff, Channel: ch, Data1: key, Data2: 64},
	}
}

// sorted is events in tick order, offs first at one tick.
func sorted(es []Event) []Event {
	out := append([]Event(nil), es...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && (out[j].Tick < out[j-1].Tick || out[j].Tick == out[j-1].Tick && out[j].Kind == NoteOff && out[j-1].Kind != NoteOff); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// chordsAndDrums is testdata/chords-and-drums.mid, written for these
// tests: format 1 at 480 ticks a quarter, two bars at 120 then 100 beats a
// minute, chords on channel 1 and a kit on channel 10 (General MIDI).
func chordsAndDrums() *File {
	const q = 480
	meta := []Event{
		{Kind: Meta, MetaType: MetaTrackName, Data: []byte("chaosrack test")},
		tempoMeta(0, 120), tempoMeta(4*q, 100),
	}
	var keys []Event
	keys = append(keys, Event{Kind: Meta, MetaType: MetaTrackName, Data: []byte("chords")})
	for i, chord := range [][]uint8{{60, 64, 67}, {65, 69, 72}, {67, 71, 74}, {60, 64, 67, 72}} {
		for _, k := range chord {
			keys = append(keys, note(0, k, 90, int64(i)*2*q, 2*q-20)...)
		}
	}
	var drums []Event
	drums = append(drums, Event{Kind: Meta, MetaType: MetaTrackName, Data: []byte("drums")})
	for b := range int64(8) {
		drums = append(drums, note(9, 36, 110, b*q, q/4)...)
		if b%2 == 1 {
			drums = append(drums, note(9, 38, 100, b*q, q/4)...)
		}
		drums = append(drums, note(9, 42, 70, b*q, q/8)...)
		drums = append(drums, note(9, 42, 50, b*q+q/2, q/8)...)
	}
	drums = append(drums, note(9, 49, 120, 8*q, q)...)
	return &File{Format: 1, Division: Division{TicksPerQuarter: q}, Tracks: []Track{
		{Events: meta}, {Events: sorted(keys)}, {Events: sorted(drums)},
	}}
}

// kickOnsets is testdata/kick-onsets.mid, written for these tests: one
// kick a beat on channel 10, four at 120 beats a minute and four at 100,
// for checking where a player puts each hit.
func kickOnsets() *File {
	const q = 96
	ev := []Event{tempoMeta(0, 120), tempoMeta(4*q, 100)}
	for b := range int64(8) {
		ev = append(ev, note(9, 36, 127, b*q, q/4)...)
	}
	return &File{Format: 0, Division: Division{TicksPerQuarter: q}, Tracks: []Track{{Events: sorted(ev)}}}
}

// kickOnsetTimes is when kickOnsets' kicks start, in seconds.
func kickOnsetTimes() []float64 {
	return []float64{0, 0.5, 1, 1.5, 2, 2.6, 3.2, 3.8}
}

// A note of no length ends where it starts, and the notes of its key after it
// keep their own ends; a note struck again where the last one ends still does.
func TestANoteOfNoLengthEndsAtOnce(t *testing.T) {
	on := func(tick int64) Event { return Event{Tick: tick, Kind: NoteOn, Data1: 60, Data2: 100} }
	off := func(tick int64) Event { return Event{Tick: tick, Kind: NoteOff, Data1: 60} }
	f := &File{Division: Division{TicksPerQuarter: 480}, Tracks: []Track{{Events: []Event{
		on(0), off(0), on(480), on(960), off(960), off(1440), on(9600), off(10080),
	}}}}
	want := [][2]float64{{0, 0}, {0.5, 0.5}, {1, 0.5}, {10, 0.5}}
	notes := f.Song().Notes
	if len(notes) != len(want) {
		t.Fatalf("%d notes, want %d", len(notes), len(want))
	}
	for i, n := range notes {
		if n.Start != want[i][0] || n.Dur != want[i][1] {
			t.Errorf("note %d is %g s at %g s, want %g at %g", i, n.Dur, n.Start, want[i][1], want[i][0])
		}
	}
}

// A file cut anywhere past its first track's header is read as far as it
// goes.
func TestACutFileIsReadAsFarAsItGoes(t *testing.T) {
	whole := chordsAndDrums()
	b := whole.Encode()
	last := len(whole.Tracks) - 1
	f, err := Parse(b[:len(b)-1])
	if err != nil {
		t.Fatalf("a file one byte short: %v", err)
	}
	got, want := len(f.Tracks[last].Events), len(whole.Tracks[last].Events)
	if len(f.Tracks) != last+1 || got < want-1 {
		t.Errorf("%d tracks, %d events in the last; want %d and at least %d", len(f.Tracks), got, last+1, want-1)
	}
	for n := 22; n < len(b); n++ {
		if _, err := Parse(b[:n]); err != nil {
			t.Fatalf("cut to %d of %d bytes: %v", n, len(b), err)
		}
	}
}
