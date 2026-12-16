package rackmcp

import (
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// heard is the loudest sample of the next secs of the rack's sound.
func heard(r *rackhost.Rack, secs float64) float64 {
	n := int(secs * 48000)
	l, rt := make([]float32, n), make([]float32, n)
	r.Fill(l, rt)
	peak := 0.0
	for _, v := range l {
		peak = max(peak, math.Abs(float64(v)))
	}
	return peak
}

// toolErr is the error a tool answered, or "" when it did not fail.
func toolErr(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res := call(t, cs, name, args)
	if !res.IsError {
		return ""
	}
	return res.Content[0].(*mcp.TextContent).Text
}

func kickOnsets(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../smf/testdata/kick-onsets.mid")
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestMusicToolsPlayTheRack(t *testing.T) {
	cs, r := connect(t)
	heard(r, 0.1)

	ans := structured(t, call(t, cs, "notes_play", map[string]any{"tempo": 120, "notes": []any{
		map[string]any{"note": 60, "velocity": 100, "start_beats": 0, "duration": 1},
		map[string]any{"note": 64, "start_ms": 0, "duration_ms": 500},
		map[string]any{"note": 36, "velocity": 120, "start_beats": 1, "channel": 10},
	}}))
	if num(ans["notes"]) != 3 || num(ans["seconds"]) != 1 {
		t.Errorf("notes_play answered %v, want 3 notes over 1 second", ans)
	}
	if p := heard(r, 0.3); p == 0 {
		t.Error("the chord is silent")
	}
	structured(t, call(t, cs, "notes_stop", nil))

	heard(r, 3)
	if p := heard(r, 0.2); p > 1e-3 {
		t.Errorf("the rack still sounds at %.4f after the notes rang out", p)
	}
	structured(t, call(t, cs, "drum_hit", map[string]any{"note": 38, "velocity": 127}))
	if p := heard(r, 0.1); p == 0 {
		t.Error("drum_hit's snare is silent")
	}

	ans = structured(t, call(t, cs, "midi_play", map[string]any{"data": kickOnsets(t), "name": "kicks.mid"}))
	if s := num(ans["seconds"]); s < 3.8 || s > 4.5 {
		t.Errorf("midi_play says the file is %.2f s, want about 4", s)
	}
	if st := r.Player(); !st.Playing || st.Name != "kicks.mid" {
		t.Errorf("after midi_play the Player is %+v", st)
	}
	heard(r, 0.6)
	if p := r.Player().Position; p < 0.55 || p > 0.65 {
		t.Errorf("0.6 s in, the Player is at %.3f s", p)
	}
	structured(t, call(t, cs, "midi_stop", nil))
	if st := r.Player(); st.Playing || st.Position != 0 {
		t.Errorf("after midi_stop the Player is %+v", st)
	}

	for _, c := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"notes_play", map[string]any{"notes": []any{}}, "no notes"},
		{"notes_play", map[string]any{"notes": []any{map[string]any{"note": 200}}}, "not 0 to 127"},
		{"notes_play", map[string]any{"notes": []any{map[string]any{"note": 60, "channel": 17}}}, "channel 17"},
		{"notes_play", map[string]any{"notes": []any{map[string]any{"note": 60, "start_beats": 1, "start_ms": 5}}}, "not both"},
		{"notes_play", map[string]any{"notes": []any{map[string]any{"note": 60, "start_ms": 900000}}}, "within 600 seconds"},
		{"drum_hit", map[string]any{"note": 20}, "no drum on note 20"},
		{"drum_hit", map[string]any{"note": 38, "velocity": 300}, "velocity 300"},
		{"midi_play", map[string]any{"data": "not base64!"}, "not base64"},
		{"midi_play", map[string]any{"data": base64.StdEncoding.EncodeToString([]byte("MThd"))}, "smf"},
	} {
		if got := toolErr(t, cs, c.tool, c.args); !strings.Contains(got, c.want) {
			t.Errorf("%s %v failed with %q, want %q", c.tool, c.args, got, c.want)
		}
	}
}

// What a page was asked to play.
func (f *playPage) NotesPlay(notes []notesched.Note) error {
	f.mu.Lock()
	f.notes = notes
	f.mu.Unlock()
	return nil
}

func (f *playPage) NotesStop() error { f.played = append(f.played, "notesstop"); return nil }

func (f *playPage) MIDIPlay(name string, data []byte) (float64, error) {
	f.played = append(f.played, "midi "+name+" "+string(data[:4]))
	return 4, nil
}

func (f *playPage) MIDIStop() error { f.played = append(f.played, "midistop"); return nil }

func (f *playPage) DrumHit(note, vel int) error {
	f.drums = append(f.drums, [2]int{note, vel})
	return nil
}

func TestMusicToolsPlayAPage(t *testing.T) {
	page := &playPage{oldPage: oldPage{model: "lorenz", zoom: "8"}}
	cs := connectPage(t, page)

	structured(t, call(t, cs, "notes_play", map[string]any{"tempo": 60, "notes": []any{
		map[string]any{"note": 60, "start_beats": 0.5, "duration": 2},
		map[string]any{"note": 42, "velocity": 90, "start_ms": 250, "duration_ms": 100, "channel": 10},
	}}))
	want := []notesched.Note{
		{Start: 0.5, Dur: 2, Channel: 0, Key: 60, Velocity: 100},
		{Start: 0.25, Dur: 0.1, Channel: notesched.DrumChannel, Key: 42, Velocity: 90},
	}
	if len(page.notes) != 2 || page.notes[0] != want[0] || page.notes[1] != want[1] {
		t.Errorf("the page was sent %+v, want %+v", page.notes, want)
	}
	if s := num(structured(t, call(t, cs, "midi_play", map[string]any{"data": kickOnsets(t)}))["seconds"]); s != 4 {
		t.Errorf("midi_play said %v seconds", s)
	}
	structured(t, call(t, cs, "midi_stop", nil))
	structured(t, call(t, cs, "notes_stop", nil))
	structured(t, call(t, cs, "drum_hit", map[string]any{"note": 36}))
	if got := strings.Join(page.played, ", "); got != "midi agent.mid MThd, midistop, notesstop" {
		t.Errorf("the page was asked: %s", got)
	}
	if len(page.drums) != 1 || page.drums[0] != [2]int{36, 100} {
		t.Errorf("the page was struck %v", page.drums)
	}
}

func TestMusicToolsOnAnOldPageSayToReload(t *testing.T) {
	cs := connectPage(t, &oldPage{model: "lorenz", zoom: "8"})
	if got := toolErr(t, cs, "drum_hit", map[string]any{"note": 36}); !strings.Contains(got, "older chaosrack") {
		t.Errorf("drum_hit on an old page: %q", got)
	}
}

// num is a number in a tool's structured answer.
func num(v any) float64 {
	f, err := strconv.ParseFloat(fmt.Sprint(v), 64)
	if err != nil {
		return math.NaN()
	}
	return f
}
