package rackmcp

import (
	"bytes"
	"encoding/json"
	"image/png"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// clockSpeaker plays the rack at real time into nothing, as a speaker
// would, so its clock runs.
type clockSpeaker struct {
	r    *rackhost.Rack
	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

func (s *clockSpeaker) Play() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop != nil {
		return nil
	}
	stop, done := make(chan struct{}), make(chan struct{})
	s.stop, s.done = stop, done
	go func() {
		defer close(done)
		const n = 240 // 5 ms
		l, r := make([]float32, n), make([]float32, n)
		start, made := time.Now(), 0
		for {
			select {
			case <-stop:
				return
			case <-time.After(2 * time.Millisecond):
			}
			for due := int(time.Since(start).Seconds() * 48000); made+n <= due; made += n {
				s.r.Fill(l, r)
			}
		}
	}()
	return nil
}

func (s *clockSpeaker) Pause() {
	s.mu.Lock()
	stop, done := s.stop, s.done
	s.stop, s.done = nil, nil
	s.mu.Unlock()
	if stop != nil {
		close(stop)
		<-done
	}
}

// report is a report's pictures and its JSON.
type report struct {
	pics [][2]int
	rep  map[string]any
}

func reportRead(t *testing.T, res *mcp.CallToolResult) report {
	t.Helper()
	if res.IsError {
		t.Fatalf("the tool failed: %v", res.Content[0].(*mcp.TextContent).Text)
	}
	var out report
	for _, c := range res.Content {
		switch c := c.(type) {
		case *mcp.ImageContent:
			img, err := png.Decode(bytes.NewReader(c.Data))
			if err != nil {
				t.Fatal(err)
			}
			out.pics = append(out.pics, [2]int{img.Bounds().Dx(), img.Bounds().Dy()})
		case *mcp.TextContent:
			if err := json.Unmarshal([]byte(c.Text), &out.rep); err != nil {
				t.Fatalf("the report is not JSON: %v", err)
			}
		}
	}
	return out
}

// drumPhrase is a bar of drum and bass at 174: kick, snare, kick, snare
// on its two-step, with hats between.
func drumPhrase() []any {
	var notes []any
	for _, n := range []struct {
		key  int
		beat float64
	}{{36, 0}, {42, 0.5}, {38, 1}, {42, 1.5}, {36, 2.5}, {38, 3}, {42, 3.5}} {
		notes = append(notes, map[string]any{"note": n.key, "start_beats": n.beat, "duration": 0.25, "channel": 10, "velocity": 120})
	}
	return notes
}

func TestPerformObserveNative(t *testing.T) {
	cs, r := connect(t)
	sp := &clockSpeaker{r: r}
	r.SetSpeaker(sp)
	t.Cleanup(sp.Pause)
	rep := reportRead(t, call(t, cs, "perform_observe", map[string]any{
		"tempo": 174, "notes": drumPhrase(), "frames": 8, "duration_ms": 1600,
		"controls": []any{map[string]any{"id": "camera-zoom", "value": 12, "at_beats": 2}},
	}))
	if len(rep.pics) != 2 || rep.pics[0][0] != 1600 || rep.pics[1] != [2]int{1600, 300} {
		t.Errorf("pictures %v", rep.pics)
	}
	if rep.rep["clock"] != "samples" || len(rep.rep["frames"].([]any)) != 8 {
		t.Fatalf("report %v", rep.rep)
	}
	for i, f := range rep.rep["frames"].([]any) {
		at := num(f.(map[string]any)["at"])
		if want := float64(i) * 0.2; at < want || at > want+0.05 {
			t.Errorf("frame %d at %.3f s, want %.3f", i+1, at, want)
		}
	}
	ctl := rep.rep["controls"].([]any)[0].(map[string]any)
	if ctl["id"] != "camera-zoom" || math.Abs(num(ctl["at"])-2*60.0/174) > 0.05 {
		t.Errorf("control %v", ctl)
	}
	cmp := rep.rep["heard"].(map[string]any)["compared"].(map[string]any)
	if len(cmp["missing"].([]any)) != 0 || len(cmp["matched"].([]any)) != 7 {
		t.Errorf("sent against heard: %v", cmp)
	}
	if late := num(cmp["late_max_ms"]); math.Abs(late) > 10 {
		t.Errorf("a note was heard %.1f ms off", late)
	}
}

// What a page observed answers: a clock from when it was made, and, for
// the sound, a burst at every note sent, as the page's speakers would play.
func (f *playPage) clockNow() float64 { return 100 + time.Since(f.born).Seconds() }

func (f *playPage) ObserveStart(notes []notesched.Note) (float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.anchor = f.clockNow() + 0.05
	f.observed = notes
	return f.anchor, nil
}

func (f *playPage) ObserveClock() (float64, error) { return f.clockNow(), nil }

func (f *playPage) ObserveFrameJSON(w, h int) (string, float64, map[string]float64, error) {
	return f.SceneJSON(w, h, 1), f.clockNow(), f.Measures(), nil
}

func (f *playPage) ObserveStop() (int, float64, []byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	const rate = 48000
	start := f.anchor - 0.06
	n := int((f.clockNow() - start) * rate)
	l := make([]float32, n)
	for _, note := range f.observed {
		at := int((f.anchor + note.Start - start) * rate)
		for i := 0; i < rate/20 && at+i < n; i++ {
			l[at+i] = float32(0.5 * math.Sin(float64(i)*0.3) * math.Exp(-float64(i)/400))
		}
	}
	return rate, start, racklink.PCMOfCapture(l, l), nil
}

func TestPerformObserveOnAPage(t *testing.T) {
	page := &playPage{born: time.Now()}
	cs := connectPage(t, page)
	rep := reportRead(t, call(t, cs, "perform_observe", map[string]any{"tempo": 174, "notes": drumPhrase(), "frames": 8}))
	if rep.rep["clock"] != "audio" || len(rep.rep["frames"].([]any)) != 8 || len(rep.pics) != 2 {
		t.Fatalf("report %v, pictures %v", rep.rep, rep.pics)
	}
	cmp := rep.rep["heard"].(map[string]any)["compared"].(map[string]any)
	if len(cmp["missing"].([]any)) != 0 || math.Abs(num(cmp["late_max_ms"])) > 3 {
		t.Errorf("sent against heard: %v", cmp)
	}
	// The page heard the notes it was sent, on its own clock.
	if len(page.observed) != 7 {
		t.Errorf("the page was sent %d notes", len(page.observed))
	}
	lr := reportRead(t, call(t, cs, "listen", map[string]any{"duration_ms": 300}))
	if len(lr.pics) != 1 || lr.rep["frames"] != nil {
		t.Errorf("listen answered %v pictures and %v", lr.pics, lr.rep)
	}
}

func TestObservingAnOldPageSaysToReload(t *testing.T) {
	cs := connectPage(t, &oldPage{model: "lorenz", zoom: "8"})
	for _, tool := range []string{"perform_observe", "listen"} {
		if got := toolErr(t, cs, tool, map[string]any{"duration_ms": 500}); !strings.Contains(got, "older chaosrack") {
			t.Errorf("%s on an old page: %q", tool, got)
		}
	}
}

func TestObserveRefusesWhatItCannotDo(t *testing.T) {
	cs, _ := connect(t)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"duration_ms": 20000}, "at most 16000"},
		{map[string]any{"frames": 4}, "8 to 16"},
		{map[string]any{"notes": []any{map[string]any{"note": 60}}, "midi": "AAAA"}, "not both"},
		{map[string]any{"controls": []any{map[string]any{"id": "x", "value": 1, "at_ms": 1, "at_beats": 1}}}, "not both"},
	} {
		if got := toolErr(t, cs, "perform_observe", c.args); !strings.Contains(got, c.want) {
			t.Errorf("%v failed with %q, want %q", c.args, got, c.want)
		}
	}
}

func TestPictureMeasuresOfTheScene(t *testing.T) {
	cs, _ := connect(t)
	rep := reportRead(t, call(t, cs, "picture_measures", map[string]any{"width": 160, "height": 90}))
	for _, k := range []string{"lit", "change", "hue_entropy", "clipped", "x", "y", "spread", "detail"} {
		v, ok := rep.rep[k].(float64)
		if !ok || v < 0 || v > 1 {
			t.Errorf("%s is %v", k, rep.rep[k])
		}
	}
}

func TestCompactJSONKeepsFourPlaces(t *testing.T) {
	b, err := compactJSON(map[string]any{"a": 1.23456789, "b": []float64{2, 1e-7}, "c": 12})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"a":1.2346,"b":[2,0],"c":12}` {
		t.Errorf("compact JSON %s", got)
	}
}

func (f *playPage) Reactions(since float64) (racklink.Reactions, error) {
	out := racklink.Reactions{Now: f.clockNow()}
	for _, r := range []racklink.Reaction{{At: -1, Kind: "up"}, {At: 101, Kind: "more", Note: "the hats"}} {
		if r.At >= since {
			out.Reactions = append(out.Reactions, r)
		}
	}
	return out, nil
}

func TestReactionsAreThePagesStrip(t *testing.T) {
	cs := connectPage(t, &playPage{born: time.Now()})
	all := structured(t, call(t, cs, "reactions_read", nil))
	if rs := all["reactions"].([]any); len(rs) != 2 || num(all["now"]) < 100 {
		t.Errorf("every reaction: %v", all)
	}
	since := structured(t, call(t, cs, "reactions_read", map[string]any{"since": 100}))
	rs := since["reactions"].([]any)
	if len(rs) != 1 || rs[0].(map[string]any)["note"] != "the hats" {
		t.Errorf("since 100: %v", since)
	}
	native, _ := connect(t)
	if got := toolErr(t, native, "reactions_read", nil); !strings.Contains(got, "page") {
		t.Errorf("a native rack's reactions: %q", got)
	}
}

func (f *playPage) SceneRun(name string, wasm []byte) error {
	f.played = append(f.played, "scene "+name+" "+string(wasm[:4]))
	return nil
}

func (f *playPage) SceneStop() error { f.played = append(f.played, "scenestop"); return nil }
