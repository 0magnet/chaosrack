package sceneplayer

import (
	"context"
	"errors"
	"image"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestConfigRead(t *testing.T) {
	c, err := ConfigRead(`{"title":"Loop","scenes":["a.wasm","b.wasm"],"each":"20","controls":["drive=0.2"]}`, "?crossfade=4&transition=wipe:90&drive=0.8&mood=storm")
	if err != nil {
		t.Fatal(err)
	}
	if c.Each != "20" || c.Crossfade != "4" || c.Transition != "wipe:90" {
		t.Errorf("timing %q %q %q", c.Each, c.Crossfade, c.Transition)
	}
	// The link's controls come after the page's, so they win, in a
	// fixed order.
	if got := strings.Join(c.Controls, " "); got != "drive=0.2 drive=0.8 mood=storm" {
		t.Errorf("controls %q", got)
	}
	pl, err := c.Playlist()
	if err != nil {
		t.Fatal(err)
	}
	if len(pl.URLs) != 2 || pl.Each != 20 || pl.Crossfade != 4 || pl.Transition.Kind != scenekit.TransitionWipe {
		t.Errorf("playlist %+v", pl)
	}
	for _, bad := range [][2]string{{`{`, ""}, {`{"scenes":[]}`, ""}, {`{"scenes":["a.wasm"]}`, "?%zz"}} {
		if _, err := ConfigRead(bad[0], bad[1]); err == nil {
			t.Errorf("%s %s: no error", bad[0], bad[1])
		}
	}
	c, err = ConfigRead(`{"scenes":["a.wasm"]}`, "?crossfade=soon")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Playlist(); err == nil {
		t.Error("crossfade=soon read as a time")
	}
}

func TestClockFollowsTheSoundPulled(t *testing.T) {
	const rate = 48000
	var c clock
	t0 := time.Unix(100, 0)
	c.start(t0, true)
	if h := c.heard(t0, rate); h != 0 {
		t.Errorf("heard %d before anything was pulled", h)
	}
	c.pulled(rate, t0.Add(time.Second))
	lat := int64(math.Round(outputLatency * rate))
	if h := c.heard(t0.Add(time.Second), rate); h != rate-lat {
		t.Errorf("a second pulled: heard %d, want %d", h, rate-lat)
	}
	// Between pulls it moves on by the wall clock, but no further than the
	// sound allows.
	if h := c.heard(t0.Add(time.Second+10*time.Millisecond), rate); h != rate-lat+rate/100 {
		t.Errorf("10 ms on: heard %d", h)
	}
	if h := c.heard(t0.Add(5*time.Second), rate); h > rate-lat+int64(0.03*rate) {
		t.Errorf("4 s with nothing pulled: heard %d, past what was pulled", h)
	}
	// It never goes back.
	before := c.last
	if h := c.heard(t0.Add(time.Second), rate); h < before {
		t.Errorf("went back from %d to %d", before, h)
	}
}

func TestClockKeepsWallTimeWhenNothingPulls(t *testing.T) {
	var c clock
	t0 := time.Unix(100, 0)
	c.start(t0, true)
	at := t0.Add(audioWait + time.Second)
	if h := c.heard(at, 1000); c.audio || h != int64((audioWait+time.Second).Seconds()*1000) {
		t.Errorf("heard %d, audio %v", h, c.audio)
	}
}

func TestClockGoesBackToTheSoundWhenItStartsLate(t *testing.T) {
	const rate = 1000
	var c clock
	t0 := time.Unix(100, 0)
	c.start(t0, true)
	late := audioWait + 2*time.Second
	wall := c.heard(t0.Add(late), rate)
	if c.audio {
		t.Fatal("still on the sound's clock with nothing pulled")
	}
	c.pulled(10, t0.Add(late+5*time.Millisecond))
	h := c.heard(t0.Add(late+5*time.Millisecond), rate)
	if !c.audio {
		t.Fatal("a pull came and the clock stayed on the wall")
	}
	// It carries on from the wall's time, neither back nor ahead.
	if h < wall || h > wall+int64(0.03*rate) {
		t.Errorf("heard %d after the wall's %d", h, wall)
	}
	// Then it follows the sound pulled.
	c.pulled(rate, t0.Add(late+time.Second))
	if h2 := c.heard(t0.Add(late+time.Second), rate); h2-h < rate-20 || h2-h > rate+20 {
		t.Errorf("a second pulled moved it %d", h2-h)
	}
	if a := c.ahead(t0.Add(late+time.Second), rate); a < c.last {
		t.Errorf("made up to %d, behind what is heard, %d", a, c.last)
	}
}

// fakeScene is a scene for the player: a loop with its own sound that
// changes model halfway through, as a transition asks.
type fakeScene struct {
	name  string
	loop  float64
	model [2]string
	mu    sync.Mutex
	seen  map[string]float64 // the controls it was last given
}

func (f *fakeScene) Init(context.Context, scenekit.Setup) (scenekit.Plan, error) {
	return scenekit.Plan{Title: f.name, LoopSeconds: f.loop, Synth: true, Controls: []scenekit.Control{
		{Name: "drive", Type: scenekit.ControlSlider, Min: 0, Max: 1, Default: 0.5},
	}}, nil
}

func (f *fakeScene) Frame(_ context.Context, in scenekit.In) (scenekit.Out, error) {
	f.mu.Lock()
	f.seen = in.Controls
	f.mu.Unlock()
	m := f.model[0]
	if in.Phase >= 0.5 {
		m = f.model[1]
	}
	return scenekit.Out{
		Layers:     []scenekit.Layer{{Model: m}},
		Transition: &scenekit.Transition{Kind: scenekit.TransitionWipe, Seconds: 0.1},
	}, nil
}

func (f *fakeScene) Audio(_ context.Context, _ int64, n int) (l, r []float32, err error) {
	l, r = make([]float32, n), make([]float32, n)
	for i := range n {
		l[i], r[i] = 0.25, -0.25
	}
	return l, r, nil
}

func (f *fakeScene) Asset(context.Context, string) ([]byte, error) {
	return nil, errors.New("no assets")
}

func (f *fakeScene) Source() string { return f.name + ".wasm" }

// playerPlay plays p as a page would for d: pulling its sound every 10 ms
// and drawing every 16.
func playerPlay(t *testing.T, p *Player, d time.Duration) (peak float32) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()
	for p.Stats().Title == "" && p.Stats().Error == "" {
		p.Frame(image.Pt(64, 36))
		time.Sleep(5 * time.Millisecond)
		p.Start(true)
	}
	buf := make([]float32, 2*480)
	// Played by the sound pulled, not the wall clock, so a slow machine
	// plays as far.
	giveUp := time.Now().Add(30 * time.Second)
	for pulled := 0; pulled < int(d.Seconds()*float64(p.SampleRate())) && time.Now().Before(giveUp); pulled += len(buf) / 2 {
		p.AudioOut(buf)
		for _, v := range buf {
			peak = max(peak, float32(math.Abs(float64(v))))
		}
		p.Frame(image.Pt(64, 36))
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	return peak
}

func playerNew(t *testing.T, opt Options, scenes ...*fakeScene) *Player {
	t.Helper()
	if testing.Short() {
		t.Skip("plays in real time")
	}
	opt.Load = func(_ context.Context, url string) (scene.Program, error) {
		for _, s := range scenes {
			if s.Source() == url {
				return s, nil
			}
		}
		return nil, errors.New("no scene " + url)
	}
	p, err := New(nil, opt)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlayerPlaysASceneAndItsSound(t *testing.T) {
	s := &fakeScene{name: "one", loop: 0.6, model: [2]string{"lorenz", "thomas"}}
	p := playerNew(t, Options{Playlist: scene.Playlist{URLs: []string{"one.wasm"}}, Controls: []string{"drive=0.8", "other=1"}}, s)
	peak := playerPlay(t, p, 1500*time.Millisecond)
	st := p.Stats()
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	// The scene's 0.25 and -0.25, with whatever the rack plays.
	if peak < 0.2 {
		t.Errorf("the sound peaked at %g", peak)
	}
	if st.Title != "one" || st.SceneTime <= 0.5 || st.Clock != "audio" {
		t.Errorf("stats %+v", st)
	}
	if st.Transitions[scenekit.TransitionWipe] < 1 {
		t.Errorf("no wipe began: %v", st.Transitions)
	}
	if p.racks[0].shown.model != "thomas" && p.racks[0].shown.model != "lorenz" {
		t.Errorf("the rack shows %q", p.racks[0].shown.model)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen["drive"] != 0.8 {
		t.Errorf("drive %g, want the 0.8 it was set to", s.seen["drive"])
	}
}

func TestPlayerPlaysAPlaylist(t *testing.T) {
	a := &fakeScene{name: "a", loop: 0.8, model: [2]string{"lorenz", "lorenz"}}
	b := &fakeScene{name: "b", loop: 0.8, model: [2]string{"thomas", "thomas"}}
	p := playerNew(t, Options{Playlist: scene.Playlist{URLs: []string{"a.wasm", "b.wasm"}, Crossfade: 0.2, Transition: scenekit.Transition{Kind: scenekit.TransitionFade}}}, a, b)
	playerPlay(t, p, 1200*time.Millisecond)
	st := p.Stats()
	if st.Error != "" {
		t.Fatal(st.Error)
	}
	if st.Title != "b" || st.Index != 1 {
		t.Errorf("after 1.2 s of two 0.8 s scenes: %q, index %d", st.Title, st.Index)
	}
	if st.Transitions[scenekit.TransitionFade] != 1 {
		t.Errorf("the crossfade's fade: %v", st.Transitions)
	}
	if p.racks[0].shown.model != "thomas" {
		t.Errorf("the rack shows %q, want b's thomas", p.racks[0].shown.model)
	}
}
