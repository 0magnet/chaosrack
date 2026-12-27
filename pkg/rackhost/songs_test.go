package rackhost

import (
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// songMade is a song of one steady level, seconds long, that is not a real one.
type songMade struct {
	level         float32
	length, start float64
	left          int
	err           error
	closed        bool
}

func (s *songMade) Take(l, r []float32) int {
	n := min(len(l), s.left)
	for i := range n {
		l[i], r[i] = s.level, -s.level
	}
	s.left -= n
	return n
}
func (s *songMade) Length() (length, start float64) { return s.length, s.start }
func (s *songMade) Ended() (bool, error)            { return s.left == 0, s.err }
func (s *songMade) Close()                          { s.closed = true }

// songsOn is a rack with four songs of a second, the third of which does not
// play, and what was opened of them.
func songsOn(t *testing.T) (r *Rack, opened *[]*songMade) {
	t.Helper()
	r, opened = newRack(t), &[]*songMade{}
	levels := map[string]float32{"a.wav": 0.1, "b.wav": 0.2, "c.mp3": 0, "d.wav": 0.4}
	r.SongsSet([]string{"a.wav", "b.wav", "c.mp3", "d.wav"}, func(name string, percent float64) SongPlaying {
		s := &songMade{level: levels[name], length: 1, start: percent / 100}
		if s.left = int(math.Round((1 - s.start) * sampleRate)); s.level == 0 {
			s.left, s.err = 0, errors.New("no way to read it")
		}
		*opened = append(*opened, s)
		return s
	})
	return r, opened
}

func radioTurn(t *testing.T, r *Rack, id, value string) {
	t.Helper()
	if _, ok := r.byID[id]; !ok {
		t.Skipf("the catalog has no %s yet", id)
	}
	if err := r.Set(id, value); err != nil {
		t.Fatal(err)
	}
}

func TestPowerPlaysTheSongAndGoesOnFromWhereItWas(t *testing.T) {
	r, opened := songsOn(t)
	if peakOf(fill(r, 0.1)) != 0 {
		t.Fatal("a song plays with the power off")
	}
	radioTurn(t, r, radioPower, "1")
	if p := peakOf(fill(r, 0.25)); math.Abs(p-0.1) > 1e-3 {
		t.Errorf("the first song peaks at %g, want 0.1 once", p)
	}
	radioTurn(t, r, radioPower, "0")
	if !(*opened)[0].closed || peakOf(fill(r, 0.1)) != 0 {
		t.Error("the song goes on with the power off")
	}
	radioTurn(t, r, radioPower, "1")
	if s := (*opened)[1]; math.Abs(s.start-0.25) > 0.001 {
		t.Errorf("it goes on from %g, not 0.25", s.start)
	}
}

func TestTheNextSongStartsPastOneThatDoesNotPlay(t *testing.T) {
	r, _ := songsOn(t)
	radioTurn(t, r, radioPower, "1")
	songsRun(r, 1.1)
	if at := r.sound.songs.at; at != 1 {
		t.Fatalf("song %d after the first, want 1", at)
	}
	songsRun(r, 1)
	r.mu.Lock()
	r.showSongs()
	r.mu.Unlock()
	if r.sound.songs.failed == nil || r.value(radioPower) != "1" {
		t.Error("the dial does not say why the third does not play")
	}
	songsRun(r, 2)
	if at := r.sound.songs.at; at != 3 {
		t.Fatalf("song %d after the bad one, want 3", at)
	}
	songsRun(r, 1.1)
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	if r.sound.songs.on || r.value(radioPower) != "0" {
		t.Error("the power is on after the last song")
	}
}

func TestLoopPlaysTheOneSong(t *testing.T) {
	r, opened := songsOn(t)
	radioTurn(t, r, radioLoop, "1")
	radioTurn(t, r, radioPower, "1")
	songsRun(r, 2.5)
	if at := r.sound.songs.at; at != 0 || len(*opened) != 3 {
		t.Errorf("song %d on air after %d starts", at, len(*opened))
	}
}

func TestThePositionKnobSeeksOnceItRests(t *testing.T) {
	r, opened := songsOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.01)
	radioTurn(t, r, radioPos, "40")
	radioTurn(t, r, radioPos, "50")
	fill(r, 0.01)
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	if len(*opened) != 1 || r.value(radioPos) != "50" {
		t.Fatalf("%d starts, the knob at %s, with the hand on it", len(*opened), r.value(radioPos))
	}
	now = now.Add(time.Second)
	fill(r, 0.01)
	if len(*opened) != 2 || (*opened)[1].start != 0.5 {
		t.Fatalf("%d starts after the knob rested", len(*opened))
	}
	fill(r, 0.1)
	if _, err := r.Picture(); err != nil || r.value(radioPos) != "61" && r.value(radioPos) != "60" {
		t.Errorf("the knob stands at %s, %v", r.value(radioPos), err)
	}
}

func TestPrevAndNextGoRoundTheDial(t *testing.T) {
	r, _ := songsOn(t)
	for _, c := range []struct {
		key string
		at  int
	}{{radioNext, 0}, {radioNext, 1}, {radioPrev, 0}, {radioPrev, 3}, {radioNext, 0}} {
		r.mu.Lock()
		r.press("btn " + c.key)
		r.mu.Unlock()
		if at := r.sound.songs.at; at != c.at || !r.sound.songs.on {
			t.Fatalf("%s puts song %d on, want %d", c.key, at, c.at)
		}
	}
}

// The song is what CAP is while it is on air, once, whatever the capture brings.
func TestASongIsTheCaptureInPlaceOfTheMachine(t *testing.T) {
	r, _ := songsOn(t)
	s := r.sound
	s.speakersHeard = true
	for side := range s.rack.cap {
		s.rack.cap[side] = [2]float64{}
		s.rack.cap[side][side] = 1
	}
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	if l, rt := s.window(100); math.Abs(float64(l[50])-0.1) > 1e-6 || math.Abs(float64(rt[50])+0.1) > 1e-6 {
		t.Errorf("the rack's signal has the song at %g and %g, want 0.1 and -0.1", l[50], rt[50])
	}
}

func TestTheEffectsWorkOnASong(t *testing.T) {
	r, _ := songsOn(t)
	b := &r.sound.songs
	e := r.sound.effects.Effects
	radioTurn(t, r, "fx-src", "radio")
	radioTurn(t, r, "fx-driv", "1")
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.3)
	if e.On(attractor.EffectsRadio) == 0 {
		t.Skip("the effects are not on the radio")
	}
	if math.Abs(float64(b.l[len(b.l)-1])-0.1) < 1e-3 {
		t.Error("drive leaves the song as it was")
	}
}

func TestWithNoSongsPowerGoesBackOff(t *testing.T) {
	r := newRack(t)
	radioTurn(t, r, radioPower, "1")
	if r.value(radioPower) != "0" {
		t.Error("the radio is on with nothing to play")
	}
}

// songsRun makes seconds of sound a speaker's buffer at a time.
func songsRun(r *Rack, seconds float64) {
	for range int(seconds * 100) {
		fill(r, 0.01)
	}
}

// The lamp says that a song is on air.
func TestTheLampFollowsTheSongs(t *testing.T) {
	r, _ := songsOn(t)
	lamp := func() int { return *r.pic.Items[r.radioItem("2.1 · Tuned")].Fill }
	off := lamp()
	radioTurn(t, r, radioPower, "1")
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	if lamp() == off {
		t.Error("TUNED is dark with a song on air")
	}
}

// A song's place moves the ring, not the small step knob below it.
func TestThePositionLeavesTheStepKnobAlone(t *testing.T) {
	r := newRack(t)
	box, ok := r.pic.Ctls[radioPos]
	if !ok {
		t.Skip("the catalog has no position knob")
	}
	pointers := func() (at []float64) {
		for _, it := range r.pic.Items {
			if it != nil && it.Pointer() && inside(it, box) {
				at = append(at, *it.Angle)
			}
		}
		return at
	}
	was := pointers()
	r.mu.Lock()
	err := r.set(radioPos, "70")
	r.mu.Unlock()
	if now := pointers(); err != nil || len(was) == 0 || !slices.Equal(was, now) {
		t.Errorf("the pointers went from %v to %v, %v", was, now, err)
	}
}

// An effect on the Radio is on the song: with none on air, what the machine
// plays is heard as it was.
func TestAnEffectOnTheRadioLeavesTheCaptureAlone(t *testing.T) {
	heard := func(sets ...string) float64 {
		f := &fakeCapture{}
		withCapture(t, f)
		r, c := idleRack(t, "xy")
		set(t, r, sets...)
		look(t, r)
		for range 20 {
			f.feed(sampleRate/20, 300)
			looks(t, r, c, 0.05)
		}
		l, _ := r.sound.rack.window(sampleRate / 10)
		return rmsOf(l)
	}
	want := heard()
	if got := heard("fx-src", "radio", "fx-on", "1"); want < 0.1 || math.Abs(got-want) > 0.01 {
		t.Errorf("the capture is at %.3f with an effect on the Radio, %.3f without", got, want)
	}
}

// songTone is a song of a steady tone without an end.
type songTone struct {
	songMade
	at int
}

func (s *songTone) Take(l, r []float32) int {
	for i := range l {
		l[i] = float32(0.3 * math.Sin(2*math.Pi*220*float64(s.at)/sampleRate))
		r[i] = l[i]
		s.at++
	}
	return len(l)
}
func (s *songTone) Ended() (bool, error) { return false, nil }

// The Model effect and the vocoder listen to more than the song they are on.
func TestASongsEffectsHearTheModelAndTheKeys(t *testing.T) {
	played := func(sets ...string) []float32 {
		r, c := idleRack(t, "lorenz")
		r.SongsSet([]string{"a.wav"}, func(string, float64) SongPlaying { return &songTone{} })
		set(t, r, "fx-src", "radio", "mix-sl-ky", "0", "mix-sr-ky", "0", radioPower, "1")
		set(t, r, sets...)
		if err := r.NotePlay(0, 57, 100, 9); err != nil {
			t.Fatal(err)
		}
		var out []float32
		for range 20 {
			out = append(out, fill(r, 0.05)...)
			c.t = c.t.Add(50 * time.Millisecond)
			look(t, r)
		}
		return out[len(out)/2:]
	}
	if d := effectsDiffer(played(), played("fx-mdl-on", "1")); d < 0.01 {
		t.Errorf("the Model effect changes the song by %g", d)
	}
	if d := effectsDiffer(played("fx-voc-on", "1", "syn-wave", "0"), played("fx-voc-on", "1", "syn-wave", "1")); d < 0.01 {
		t.Errorf("another wave on the Keys changes the vocoder by %g", d)
	}
}

// Off again before the file has said how long it is, a song goes on from where
// it was to start.
func TestPowerOffBeforeTheLengthIsKnownKeepsThePlace(t *testing.T) {
	r := newRack(t)
	var from []float64
	r.SongsSet([]string{"a.mp3"}, func(_ string, percent float64) SongPlaying {
		from = append(from, percent)
		return &songMade{left: sampleRate}
	})
	for _, turn := range [][2]string{{radioPos, "50"}, {radioPower, "1"}, {radioPower, "0"}, {radioPower, "1"}} {
		radioTurn(t, r, turn[0], turn[1])
		fill(r, 0.02)
	}
	if !slices.Equal(from, []float64{50, 50}) {
		t.Errorf("it started at %v percent, want 50 and 50", from)
	}
}

func TestAClosedRackClosesItsSong(t *testing.T) {
	r, opened := songsOn(t)
	radioTurn(t, r, radioPower, "1")
	r.Close()
	radioTurn(t, r, radioPower, "0")
	radioTurn(t, r, radioPower, "1")
	if !(*opened)[0].closed || len(*opened) != 1 || peakOf(fill(r, 0.1)) != 0 {
		t.Errorf("closed %v, %d songs opened", (*opened)[0].closed, len(*opened))
	}
}

// A song that never says how long it is plays on when POS is turned.
func TestPOSLeavesASongWithNoLengthAlone(t *testing.T) {
	r := newRack(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	opened := 0
	r.SongsSet([]string{"a.weba"}, func(string, float64) SongPlaying {
		opened++
		return &songMade{left: 60 * sampleRate, level: 0.1}
	})
	radioTurn(t, r, radioPower, "1")
	songsRun(r, 0.1)
	radioTurn(t, r, radioPos, "50")
	now = now.Add(time.Second)
	songsRun(r, 0.1)
	if _, err := r.Picture(); err != nil || opened != 1 || r.value(radioPos) != "0" {
		t.Errorf("%d starts, POS at %s, %v", opened, r.value(radioPos), err)
	}
}

// radioStatus is what the Radio's status line says.
func radioStatus(t *testing.T, r *Rack) string {
	t.Helper()
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range p.Items {
		if it != nil && it.DotChars == radioStatusChars && strings.HasPrefix(it.Title, r.radioBay()+"2.1 · ") {
			return it.Text
		}
	}
	t.Fatal("the Radio has no status line")
	return ""
}

// radioTurned is a turn of the wheel by delta, or a click with none, on part
// title of the Radio.
func radioTurned(t *testing.T, r *Rack, title string, delta float64) {
	t.Helper()
	i := r.itemTitled(title)
	if i < 0 {
		t.Fatalf("no %q", title)
	}
	kind := "wheel"
	if delta == 0 {
		kind = "click"
	}
	it := r.pic.Items[i]
	if err := r.Act(0, it.X+it.W/2, it.Y+it.H/2, kind, delta); err != nil {
		t.Fatal(err)
	}
}

func TestTUNEPicksTheSong(t *testing.T) {
	r, opened := songsOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	knob, reset := r.radioBay()+"11.2 · Radio / tune / selector knob", r.radioBay()+"11.2 · Radio / tune / reset"
	radioTurned(t, r, knob, 1)
	radioTurned(t, r, knob, 1)
	radioTurned(t, r, knob, 1)
	if p := peakOf(fill(r, 0.05)); p != 0 || len(*opened) != 0 {
		t.Fatalf("a song plays before the knob rests: %g, %d opened", p, len(*opened))
	}
	now = now.Add(time.Second)
	if p := peakOf(fill(r, 0.05)); math.Abs(p-0.4) > 1e-3 || len(*opened) != 1 {
		t.Fatalf("at the fourth song the rack plays %g, %d opened", p, len(*opened))
	}
	if _, err := r.Picture(); err != nil || r.value(radioTune) != "4" || r.value(radioPower) != "1" {
		t.Errorf("TUNE at %s, Power at %s, %v", r.value(radioTune), r.value(radioPower), err)
	}
	radioTurned(t, r, reset, 0)
	now = now.Add(time.Second)
	fill(r, 0.05)
	if r.sound.songs.at != 0 || !r.sound.songs.on {
		t.Errorf("TUNE's reset leaves the needle on song %d", r.sound.songs.at)
	}
	// Prev and Next turn the knob with them.
	r.radioPress(radioNext)
	if _, err := r.Picture(); err != nil || r.value(radioTune) != "2" {
		t.Errorf("after Next TUNE stands at %s, %v", r.value(radioTune), err)
	}
	radioTurned(t, r, knob, 1)
	radioTurn(t, r, radioPower, "0")
	now = now.Add(time.Second)
	fill(r, 0.05)
	if r.sound.songs.playing() {
		t.Error("a song starts after Power is off")
	}
}

func TestBANDSaysThatOnlyFILEPlays(t *testing.T) {
	r, _ := songsOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	radioTurned(t, r, r.radioBay()+"1.1 · Radio / Band / selector knob", 1)
	if said := radioStatus(t, r); !strings.Contains(said, "only FILE") || r.value(radioBand) != "FILE" {
		t.Errorf("BAND at %s, and the dial says %q", r.value(radioBand), said)
	}
	now = now.Add(radioTold + time.Second)
	if said := radioStatus(t, r); said != "off" {
		t.Errorf("later the dial says %q", said)
	}
}

// shuffleOn is songsOn with SHUFFLE on, and an order that is always the same.
func shuffleOn(t *testing.T) (r *Rack, opened *[]*songMade) {
	t.Helper()
	r, opened = songsOn(t)
	r.sound.songs.order.Pick = rand.New(rand.NewPCG(7, 7)).IntN //nolint:gosec // a test's order
	radioTurn(t, r, radioShuffle, "1")
	return r, opened
}

func radioPressed(r *Rack, key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.press("btn " + key)
	return r.sound.songs.at
}

func TestShufflePlaysOnWithoutEndPastTheOneThatDoesNot(t *testing.T) {
	r, opened := shuffleOn(t)
	radioTurn(t, r, radioPower, "1")
	var heard []float32
	for range 2400 {
		songsRun(r, 0.01)
		b := &r.sound.songs
		if !b.on {
			t.Fatal("it stops")
		}
		if l := b.song.(*songMade).level; l != 0 && (len(heard) == 0 || heard[len(heard)-1] != l) {
			heard = append(heard, l)
		}
	}
	if len(heard) < 9 {
		t.Fatalf("%d songs in 24 seconds of %d opened", len(heard), len(*opened))
	}
	for round := range slices.Chunk(heard[:9], 3) {
		slices.Sort(round)
		if !slices.Equal(round, []float32{0.1, 0.2, 0.4}) {
			t.Errorf("a round has %v", round)
		}
	}
}

func TestShuffleStartsWithAnySong(t *testing.T) {
	firsts := map[int]bool{}
	r, _ := songsOn(t)
	names, open := r.sound.songs.names, r.sound.songs.open
	radioTurn(t, r, radioShuffle, "1")
	for range 60 {
		radioTurn(t, r, radioPower, "0")
		r.SongsSet(names, open)
		radioTurn(t, r, radioPower, "1")
		if firsts[r.sound.songs.at] = true; len(firsts) == 4 {
			return
		}
	}
	t.Errorf("the power starts songs %v alone", firsts)
}

func TestPrevUnderShuffleGoesBackThroughWhatPlayed(t *testing.T) {
	r, _ := shuffleOn(t)
	a, b, c := radioPressed(r, radioNext), radioPressed(r, radioNext), radioPressed(r, radioNext)
	if x, y, z := radioPressed(r, radioPrev), radioPressed(r, radioPrev), radioPressed(r, radioNext); x != b || y != a || z != b || a == b || b == c || a == c {
		t.Errorf("played %d %d %d, then back %d %d and on %d", a, b, c, x, y, z)
	}
}

func TestShuffleTurnedWhileASongPlaysLeavesIt(t *testing.T) {
	r, opened := songsOn(t)
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.3)
	for _, on := range []string{"1", "0"} {
		radioTurn(t, r, radioShuffle, on)
		fill(r, 0.1)
		if len(*opened) != 1 || r.sound.songs.at != 0 {
			t.Fatalf("Shuffle at %s starts another song", on)
		}
	}
	songsRun(r, 0.8)
	if at := r.sound.songs.at; at != 1 {
		t.Errorf("with Shuffle off again song %d follows the first", at)
	}
}

func TestLoopWinsOverShuffle(t *testing.T) {
	r, opened := shuffleOn(t)
	radioTurn(t, r, radioLoop, "1")
	b := &r.sound.songs
	if radioPressed(r, radioNext) == 2 { // the one that does not play
		radioPressed(r, radioNext)
	}
	at, was := b.at, len(*opened)
	songsRun(r, 2.5)
	if b.at != at || len(*opened) != was+2 {
		t.Errorf("song %d after %d, %d starts", b.at, at, len(*opened)-was)
	}
}

// A dial where nothing plays, or nothing has a sound in it, comes to rest.
func TestShuffleStopsWhereNothingPlays(t *testing.T) {
	for _, wrong := range []error{errors.New("no way to read it"), nil} {
		r, opened := newRack(t), 0
		radioTurn(t, r, radioShuffle, "1")
		r.SongsSet([]string{"a", "b", "c"}, func(string, float64) SongPlaying { opened++; return &songMade{err: wrong} })
		radioTurn(t, r, radioPower, "1")
		songsRun(r, 8)
		if r.sound.songs.on || opened != 3 {
			t.Errorf("with %v: on %t after %d songs", wrong, r.sound.songs.on, opened)
		}
	}
}
