package rackhost

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/notesched"
)

// tunedBank is a keyboard with a held plain wave of shape and tuning n.
func tunedBank(shape string, n keysynth.Tuning) *keyBank {
	k := newKeyBank()
	k.p = keysynth.Params{Shape: shape, Wave: 1, Brgt: 48, Dark: 48, Fdec: 0.5, Reso: 0.7,
		Atk: 0.008, Dec: 3.2, Sus: 1, Rel: 0.12, Tuning: n}
	k.lvl = 1
	return &k
}

func bankRender(k *keyBank, n int) []float32 {
	out := make([]float32, n)
	const block = 500 // not a whole number of cutEvery
	for i := 0; i < n; i += block {
		k.render(out[i:min(i+block, n)], min(block, n-i))
	}
	return out
}

func tuningAt(amount float64) keysynth.Tuning {
	return keysynth.Tuning{Amount: amount, Scale: keysynth.TuningJust5, Root: keysynth.TuningChord}
}

// With TUNE at 0 a chord, a strike again and a change of root are the
// samples they are without a tuning.
func TestTuningAtZeroChangesNoSample(t *testing.T) {
	play := func(n keysynth.Tuning) []float32 {
		k := tunedBank("sawtooth", n)
		k.p.Str, k.p.Part, k.p.Uni, k.p.FM, k.p.Rato, k.p.Indx, k.p.Idec = 1, 12, 0.6, 0.5, 1, 2, 0.3
		k.down(52, 0)
		k.down(55, 100)
		a := bankRender(k, 4000)
		k.down(48, 7)
		k.up(55)
		k.play(55, 90, 300, 2000)
		return append(a, bankRender(k, 8000)...)
	}
	want := play(keysynth.Tuning{})
	for _, s := range keysynth.TuningScales {
		if !slices.Equal(play(keysynth.Tuning{Scale: s, Root: keysynth.TuningChord}), want) {
			t.Errorf("%s at 0 changes the sound", s)
		}
	}
}

// chordDrift is how far a held C major is from repeating itself every four
// swings of its root, three seconds on, over its own size: 0 repeats.
func chordDrift(shape string, n keysynth.Tuning) float64 {
	k := tunedBank(shape, n)
	for _, m := range []int{55, 52, 48} { // the root last
		k.down(m, 0)
	}
	x := bankRender(k, 5*sampleRate)
	period := 4 / keysynth.Hz(48) * sampleRate
	later := math.Round(3*sampleRate/period) * period
	var off, size float64
	for i := sampleRate; i < sampleRate+int(period); i++ {
		at := float64(i) + later
		j := int(at)
		f := at - float64(j)
		y := float64(x[j])*(1-f) + float64(x[j+1])*f
		off += (y - float64(x[i])) * (y - float64(x[i]))
		size += float64(x[i]) * float64(x[i])
	}
	return math.Sqrt(off / size)
}

func TestAChordRepeatsInExactRatios(t *testing.T) {
	for _, shape := range []string{"sine", "triangle"} {
		if d := chordDrift(shape, tuningAt(1)); d > 0.002 {
			t.Errorf("%s: at TUNE 1 the chord is %.4f off three seconds on", shape, d)
		}
		if d := chordDrift(shape, tuningAt(0)); d < 0.2 {
			t.Errorf("%s: at TUNE 0 the chord is only %.4f off three seconds on", shape, d)
		}
	}
}

// A lower note struck moves the held ones to its own ratios in a glide with
// no click, a note let go before it keeps its pitch, and lifting the root
// moves nothing.
func TestTheTuningFollowsTheLowestNoteHeld(t *testing.T) {
	n := tuningAt(1)
	k := tunedBank("sine", n)
	k.p.Rel = 2
	k.down(64, 0)
	k.down(60, 0)
	k.down(67, 0)
	cents := map[int]float64{}
	see := func() {
		for _, v := range k.voices {
			cents[v.midi] = v.cents
		}
	}
	want := func(what string, m, chord int) {
		t.Helper()
		if math.Abs(cents[m]-n.Cents(m, chord)) > 1e-9 {
			t.Errorf("%s: note %d is at %.3f cents, want %.3f", what, m, cents[m], n.Cents(m, chord))
		}
	}
	bankRender(k, sampleRate/4)
	see()
	want("C major", 64, 60)
	want("C major", 67, 60)
	k.up(67)
	k.down(57, 0)
	x := bankRender(k, sampleRate/2)
	see()
	want("over A", 60, 57)
	want("over A", 64, 57)
	want("let go", 67, 60)
	k.up(57)
	bankRender(k, sampleRate/4)
	see()
	want("the root lifted", 64, 57)
	// Each sine turns at most its own step a sample.
	most := 0.0
	for _, m := range []int{57, 60, 64, 67} {
		most += 1.05 * 0.8 * keysHeadroom * 2 * math.Pi * keysynth.Hz(m) / sampleRate
	}
	for i := 1; i < len(x); i++ {
		if d := math.Abs(float64(x[i] - x[i-1])); d > most {
			t.Fatalf("a click of %g at sample %d", d, i)
		}
	}
}

// The knobs reach every player of notes: a held chord follows TUNE as it is
// turned, and the Player's notes, the arpeggiator's and the Matrix's pads
// are measured from the same root.
func TestTuningReachesEveryNote(t *testing.T) {
	r := newRack(t)
	s := r.sound
	set(t, r, "syn-preset", "sine")
	s.mu.Lock()
	s.keys.down(48, 0)
	s.keys.down(52, 0)
	s.keys.render(make([]float32, 480), 480)
	s.mu.Unlock()
	set(t, r, "syn-tune", "1", "syn-scal", "7lim")
	n := keysynth.Tuning{Amount: 1, Scale: "7lim", Root: "chord"}
	if err := r.NotesPlay([]notesched.Note{{Dur: 1, Key: 58, Velocity: 100}}); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.render(make([]float32, 9600), make([]float32, 9600))
	for _, v := range s.keys.voices {
		if math.Abs(v.cents-n.Cents(v.midi, 48)) > 1e-9 {
			t.Errorf("note %d is at %g cents, want %g", v.midi, v.cents, n.Cents(v.midi, 48))
		}
	}
	if len(s.keys.voices) != 3 {
		t.Errorf("%d notes sounding", len(s.keys.voices))
	}
	s.mat.synth.p, s.mat.playsSynth = s.keys.p, true
	s.mat.pat[0][0] = true
	for _, chord := range []int{-1, 45} {
		s.mat.chord = chord
		s.mat.fire(0, 0, 6000)
		v := s.mat.synth.voices[len(s.mat.synth.voices)-1]
		root := s.mat.root
		if chord >= 0 {
			root = chord
		}
		if got, want := v.tuning.Cents(1), n.Cents(v.midi, root); math.Abs(got-want) > 1e-9 {
			t.Errorf("pad over %d is at %g cents, want %g", chord, got, want)
		}
	}
	s.mu.Unlock()
	set(t, r, "syn-arp", "up")
	s.mu.Lock()
	s.keys.voices = nil
	s.keys.down(48, 0)
	s.keys.down(52, 0)
	seen := map[int]bool{}
	for range 40 {
		s.keys.render(make([]float32, 480), 480)
		for _, v := range s.keys.voices {
			seen[v.midi] = true
			if math.Abs(v.cents-n.Cents(v.midi, 48)) > 1e-9 {
				t.Fatalf("arpeggiated note %d is at %g cents, want %g", v.midi, v.cents, n.Cents(v.midi, 48))
			}
		}
	}
	s.mu.Unlock()
	if !seen[48] || !seen[52] {
		t.Errorf("the arpeggiator played %v", seen)
	}
}

// A link carries the three controls, a preset leaves them, and a saved
// preset without them, as an old one is, puts them back to 0.
func TestTuningInLinksAndPresets(t *testing.T) {
	r := newRack(t)
	if _, skipped, _, err := r.LinkLoad("#takens&ytn=0.5&ysc=pyth&yrt=ds", false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	set(t, r, "syn-preset", "organ")
	if got, want := r.sound.keys.p.Tuning, (keysynth.Tuning{Amount: 0.5, Scale: "pyth", Root: "ds"}); got != want {
		t.Errorf("the link gives %+v, want %+v", got, want)
	}
	if _, _, _, err := r.LinkLoad("#takens&yz=sine", false); err != nil {
		t.Fatal(err)
	}
	if got := r.sound.keys.p.Tuning; got.Amount != 0 {
		t.Errorf("a link without it gives %+v", got)
	}
}
