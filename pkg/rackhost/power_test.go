package rackhost

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// itemLight is what of item it gives light, "" for nothing: judged by how it
// is drawn, so that no module can be left out.
func itemLight(r *Rack, i int, it *rackpic.Item) string {
	lit := func(c *int) bool { return c != nil && vivid(*c) }
	switch {
	case it == nil:
		return ""
	case it.Glow != nil && *it.Glow != 0 && !r.printed(i), it.TextGlow != nil:
		return "a glow"
	case (it.FontFace == "dseg" || it.FontFace == "dmd" || strings.HasPrefix(it.Mark, "led ")) && it.Text != "", listChoice(it) && it.Text != "":
		return "a readout"
	case len(it.Conic) > 1 && vivid(int(it.Conic[1])):
		return "a color ring"
	case lit(it.Fill) && !r.printed(i):
		return "a bright fill"
	case lit(it.Border):
		return "a bright edge"
	case lit(it.Ink) && it.Text != "" && it.Mark != "":
		return "bright words"
	}
	for _, c := range it.Gradient {
		if vivid(c) {
			return "a bright shade"
		}
	}
	return ""
}

func panelLight(t *testing.T, r *Rack) (lights int, first string) {
	t.Helper()
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, it := range p.Items {
		if why := itemLight(r, i, it); why != "" {
			lights++
			if first == "" {
				first = fmt.Sprintf("%s at %q %s %q, %.0f by %.0f at %.0f, %.0f of %.0f", why, it.Mark, it.Title, it.Text, it.W, it.H, it.X, it.Y, float64(i))
			}
		}
	}
	return lights, first
}

func TestNothingOnThePanelIsLitWithoutPower(t *testing.T) {
	r := newRack(t)
	set(t, r, "tm-run", "1", "mix-sl-g1", "1")
	for _, model := range r.Models() {
		if err := r.ModelSelect(model); err != nil {
			t.Fatal(err)
		}
		set(t, r, controlspec.PowerID, "1")
		if n, _ := panelLight(t, r); n < 100 {
			t.Fatalf("%s: with the power on only %d parts are lit", model, n)
		}
		gen := r.pic.Gen
		set(t, r, controlspec.PowerID, "0")
		if n, first := panelLight(t, r); n > 0 {
			t.Fatalf("%s: %d parts are lit without power: %s", model, n, first)
		}
		// A panel that has drawn it lit is given every part that goes dark.
		d, err := r.PictureChanges(gen)
		if err != nil {
			t.Fatal(err)
		}
		dark, err := r.Picture()
		if err != nil {
			t.Fatal(err)
		}
		set(t, r, controlspec.PowerID, "1")
		lit, err := r.Picture()
		if err != nil {
			t.Fatal(err)
		}
		if d.Full != nil {
			continue
		}
		for i := range dark.Items {
			if _, given := d.Items[i]; !given && dark.Items[i] != nil && !sameLook(dark.Items[i], lit.Items[i]) {
				t.Fatalf("%s: the panel is not told that %q went dark", model, dark.Items[i].Mark)
			}
		}
	}
}

func TestEveryScreenIsDarkGlassWithoutPower(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	var want []rackpic.CanvasWant
	for i := range r.canvasesOf() {
		want = append(want, rackpic.CanvasWant{Index: i, W: 60, H: 40})
	}
	r.mu.Unlock()
	if len(want) < 5 {
		t.Fatalf("the panel has %d screens", len(want))
	}
	set(t, r, controlspec.PowerID, "0")
	got, err := r.Canvases(0, want)
	if err != nil || len(got) != len(want) {
		t.Fatalf("%d screens of %d: %v", len(got), len(want), err)
	}
	for i, m := range got {
		for at, v := range m.Px {
			if v != m.Px[at%3] || v > 24 {
				t.Fatalf("screen %d is not dark all over", i)
			}
		}
	}
	m, err := r.Scene(80, 60, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range m.Px {
		if v != 0 {
			t.Fatal("the scene is not dark")
		}
	}
}

// ampMost is the loudest sample of either side, and stepMost the largest jump.
func ampMost(l, r []float32, was float32) (amp, step float64, last float32) {
	for i := range l {
		amp = max(amp, math.Abs(float64(l[i])), math.Abs(float64(r[i])))
		step = max(step, math.Abs(float64(l[i]-was)))
		was = l[i]
	}
	return amp, step, was
}

func TestTheSoundGoesAndComesWithThePowerWithoutAClick(t *testing.T) {
	r := newRack(t)
	set(t, r, "gen-x-wave", "0", "gen-x-freq", "0", "gen-x-lvl", "50", "mix-sl-g1", "1", "mix-sr-g1", "1", "mix-sl-ky", "1", "syn-verb", "1")
	r.KeyPlay("q", true)
	l, rt := make([]float32, sampleRate/2), make([]float32, sampleRate/2)
	r.Fill(l, rt)
	amp, step, last := ampMost(l[sampleRate/4:], rt[sampleRate/4:], l[sampleRate/4-1])
	if amp < 0.01 {
		t.Fatalf("the rack plays at %g with the power on", amp)
	}
	set(t, r, controlspec.PowerID, "0")
	r.Fill(l[:powerFade], rt[:powerFade])
	if _, s, _ := ampMost(l[:powerFade], rt[:powerFade], last); s > 1.5*step {
		t.Errorf("a jump of %g as the power goes, %g while it was on", s, step)
	}
	r.Fill(l, rt)
	if a, _, _ := ampMost(l, rt, 0); a != 0 {
		t.Errorf("the rack plays at %g without power", a)
	}
	if err := r.DrumHit(36, 100); err == nil {
		t.Error("a drum struck without power is no error")
	}
	if r.KeyPlay("w", true) {
		t.Error("a key plays without power")
	}
	set(t, r, controlspec.PowerID, "1")
	r.Fill(l, rt)
	if a, s, _ := ampMost(l, rt, 0); a < 0.01 || s > 1.5*step {
		t.Errorf("back at %g with a jump of %g, %g before", a, s, step)
	}
	if r.sound.keys.sounding() {
		t.Error("a note held as the power went goes on")
	}
}

func TestTheRackComesBackAsItWas(t *testing.T) {
	r := newRack(t)
	set(t, r, "tm-run", "1")
	values := func() map[string]string {
		m := map[string]string{}
		for _, c := range r.ctls {
			m[c.ID] = c.Value
		}
		return m
	}
	before := values()
	set(t, r, controlspec.PowerID, "0")
	for range 3 {
		if _, err := r.PictureChanges(0); err != nil {
			t.Fatal(err)
		}
	}
	mechanical, refused := 0, 0
	for _, c := range r.ctls {
		if r.HandTakes(c.ID) {
			mechanical++
		} else {
			refused++
		}
	}
	if mechanical < 50 || refused < 50 {
		t.Errorf("a hand turns %d controls without power and not %d", mechanical, refused)
	}
	if !r.HandTakes(controlspec.PowerID) || !r.HandTakes("view-mon-on") {
		t.Error("a switch does not move without power")
	}
	set(t, r, controlspec.PowerID, "1")
	after := values()
	for id, v := range before {
		if after[id] != v {
			t.Errorf("%s was %s and is %s", id, v, after[id])
		}
	}
}

func TestARadioLeftOnPlaysAsThePowerComes(t *testing.T) {
	r, opened := songsOn(t)
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.25)
	set(t, r, controlspec.PowerID, "0")
	fill(r, 0.1)
	r.mu.Lock()
	on := r.value(radioPower)
	r.mu.Unlock()
	if on != "1" || !(*opened)[0].closed {
		t.Errorf("without power the Radio's switch is %s, the song closed %t", on, (*opened)[0].closed)
	}
	set(t, r, controlspec.PowerID, "1")
	if p := peakOf(fill(r, 0.2)); len(*opened) != 2 || p < 0.05 {
		t.Fatalf("%d songs opened, at %g, once the power is back", len(*opened), p)
	}
	if s := (*opened)[1]; math.Abs(s.start-0.25) > 0.05 {
		t.Errorf("it goes on from %g", s.start)
	}
	// Its switch moved without power counts after.
	set(t, r, controlspec.PowerID, "0")
	fill(r, 0.1)
	set(t, r, radioPower, "0", controlspec.PowerID, "1")
	if p := peakOf(fill(r, 0.2)); p != 0 {
		t.Errorf("a Radio switched off without power plays at %g after", p)
	}
	set(t, r, controlspec.PowerID, "0")
	fill(r, 0.1)
	set(t, r, radioPower, "1")
	if p := peakOf(fill(r, 0.1)); p != 0 {
		t.Errorf("a Radio switched on without power plays at %g", p)
	}
	set(t, r, controlspec.PowerID, "1")
	if p := peakOf(fill(r, 0.2)); p < 0.05 {
		t.Errorf("a Radio switched on without power is at %g after", p)
	}
}

func TestATakeUnderWayIsKeptAsThePowerGoes(t *testing.T) {
	dir := t.TempDir()
	r := newRack(t)
	r.SaveDirSet(dir)
	set(t, r, recordGIFSwitch, "1")
	set(t, r, "gen-x-wave", "0", "mix-sl-g1", "1")
	r.mu.Lock()
	r.wavPress()
	r.mu.Unlock()
	fill(r, 0.2)
	if err := r.RecordStart(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Scene(80, 60, 1); err != nil {
		t.Fatal(err)
	}
	set(t, r, controlspec.PowerID, "0")
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		gifs, _ := filepath.Glob(filepath.Join(dir, "*.gif")) //nolint:errcheck // a pattern of the test's own
		wavs, _ := filepath.Glob(filepath.Join(dir, "*.wav")) //nolint:errcheck // as above
		if len(gifs) == 1 && len(wavs) == 1 {
			if st, err := os.Stat(wavs[0]); err == nil && st.Size() > 1000 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("saved %v and %v", gifs, wavs)
		}
	}
	if r.RecordStart() == nil {
		t.Error("a take starts without power")
	}
}

func TestMODELsOFFLeavesTheRackOn(t *testing.T) {
	r := newRack(t)
	set(t, r, r.ModelControl(), "lorenz", controlspec.ModelOnID, "0")
	if r.value(r.ModelControl()) != "" || !r.powered() {
		t.Fatalf("MODEL is at %q, the power on %t", r.value(r.ModelControl()), r.powered())
	}
	if n, _ := panelLight(t, r); n < 100 {
		t.Errorf("only %d parts are lit at MODEL's OFF", n)
	}
	set(t, r, controlspec.ModelOnID, "1")
	if m := r.value(r.ModelControl()); m != "lorenz" {
		t.Errorf("MODEL comes back at %q", m)
	}
}
