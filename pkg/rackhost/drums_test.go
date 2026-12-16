package rackhost

import (
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/smf"
)

// A hit sounds on the Mixer's DR column at once, louder the harder it is
// struck, and rings out.
func TestADrumHitSoundsAndRingsOut(t *testing.T) {
	r := newRack(t)
	if err := r.DrumHit(38, 127); err != nil {
		t.Fatal("the kit has no snare")
	}
	hard := fill(r, 0.25)
	if peakOf(hard[:48]) == 0 {
		t.Fatal("the snare's first millisecond is silent")
	}
	if p := peakOf(fill(r, 0.5)); p != 0 {
		t.Fatalf("the snare still sounds at %.4f after it rang out", p)
	}
	if err := r.DrumHit(38, 40); err != nil {
		t.Fatal(err)
	}
	soft := fill(r, 0.25)
	got, want := peakOf(soft)/peakOf(hard), drumkit.VelocityGain(40)
	if math.Abs(got-want) > 0.01 {
		t.Fatalf("velocity 40 against 127 is %.3f of the peak, want %.3f", got, want)
	}
	if r.DrumHit(20, 100) == nil {
		t.Fatal("a note the kit lacks played")
	}
}

// A closed hat closes the open one.
func TestTheClosedHatChokesTheOpenOne(t *testing.T) {
	r := newRack(t)
	if err := r.DrumHit(46, 127); err != nil {
		t.Fatal(err)
	}
	fill(r, 0.05)
	if err := r.DrumHit(42, 127); err != nil {
		t.Fatal(err)
	}
	fill(r, 0.1) // the closed hat's 50 ms and the choke's fade
	if p := peakOf(fill(r, 0.1)); p != 0 {
		t.Fatalf("the open hat rings on at %.4f after the closed one", p)
	}
}

func TestTheKeypadPlaysTheDrums(t *testing.T) {
	r := newRack(t)
	if !r.KeypadPlay("Numpad0") {
		t.Fatal("Numpad0 played nothing")
	}
	if peakOf(fill(r, 0.1)) == 0 {
		t.Fatal("Numpad0's kick is silent")
	}
	if r.KeypadPlay("KeyZ") {
		t.Fatal("KeyZ played a drum: the letters are the piano's")
	}
}

// Past keysynth.MaxVoices the oldest note gives way, and no more than that
// sound at once.
func TestTheKeysStealPastTheirVoices(t *testing.T) {
	r := newRack(t)
	k := &r.sound.keys
	for m := range keysynth.MaxVoices + 10 {
		k.play(30+m, 100, 0, sampleRate)
	}
	if len(k.voices) != keysynth.MaxVoices {
		t.Fatalf("%d voices sound, want %d", len(k.voices), keysynth.MaxVoices)
	}
	if k.voices[0].midi != 30+10 {
		t.Fatalf("the oldest left is %d, want 40: the ten oldest give way", k.voices[0].midi)
	}
	// A chord's notes all sound together, held down.
	r2 := newRack(t)
	for _, m := range []int{60, 64, 67} {
		r2.sound.keys.down(m, 0)
	}
	if n := len(r2.sound.keys.lit()); n != 3 {
		t.Fatalf("a chord of three lights %d keys", n)
	}
}

// hitOnsets is where x starts to sound after at least gap samples of silence.
func hitOnsets(x []float32, gap int) []int {
	var out []int
	quiet := gap
	for i, v := range x {
		if math.Abs(float64(v)) > 1e-3 {
			if quiet >= gap {
				out = append(out, i)
			}
			quiet = 0
			continue
		}
		quiet++
	}
	return out
}

// writeWAV writes 16-bit mono PCM at the rack's rate.
func writeWAV(path string, x []float32) error {
	b := []byte("RIFF\x00\x00\x00\x00WAVEfmt ")
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint32(b, sampleRate)
	b = binary.LittleEndian.AppendUint32(b, sampleRate*2)
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(x)*2)) //nolint:gosec // seconds of sound
	for _, v := range x {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(max(-1, min(1, v))*32767))) //nolint:gosec // a sample as WAV's two's complement
	}
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8)) //nolint:gosec // seconds of sound

	return os.WriteFile(path, b, 0o600) //nolint:gosec // CHAOSRACK_MIDI_WAV, named by whoever runs the test
}

// A MIDI file's kicks land on their samples, through a tempo change, filled
// a buffer at a time as a speaker asks. CHAOSRACK_MIDI_WAV names a file to
// write what the rack played to.
func TestAMIDIFilePlaysOnItsSamples(t *testing.T) {
	data, err := os.ReadFile("../smf/testdata/kick-onsets.mid")
	if err != nil {
		t.Fatal(err)
	}
	f, err := smf.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	r := newRack(t)
	fill(r, 0.1) // the player's clock is not at zero when the song starts
	if _, err := r.MIDIPlay("kick-onsets.mid", data); err != nil {
		t.Fatal(err)
	}
	var out []float32
	for range 9 * sampleRate / 2 / 512 {
		l, rt := make([]float32, 512), make([]float32, 512)
		r.Fill(l, rt)
		out = append(out, l...)
	}
	if path := os.Getenv("CHAOSRACK_MIDI_WAV"); path != "" {
		if err := writeWAV(path, out); err != nil {
			t.Fatal(err)
		}
	}
	got := hitOnsets(out, sampleRate/10)
	song := f.Song()
	if len(got) != len(song.Notes) {
		t.Fatalf("%d onsets at %v, want %d", len(got), got, len(song.Notes))
	}
	worst := 0.0
	for i, n := range song.Notes {
		want := n.Start * sampleRate // the song started at the clock's 0.1 s, where out starts
		d := math.Abs(float64(got[i]) - want)
		worst = max(worst, d)
		if d > 1 {
			t.Errorf("kick %d at sample %d, want %.0f", i, got[i], want)
		}
	}
	t.Logf("8 kicks, worst onset %.0f samples off (%.3f ms)", worst, worst/sampleRate*1000)
	if st := r.Player(); st.Playing {
		t.Fatalf("still playing after the song: %+v", st)
	}
}

// Notes sent play on the Keys and channel 10 on the Drums, over the song.
func TestNotesPlayOnKeysAndDrums(t *testing.T) {
	r := newRack(t)
	if err := r.NotesPlay([]notesched.Note{
		{Start: 0, Dur: 0.2, Channel: 0, Key: 60, Velocity: 100},
		{Start: 0, Dur: 0.2, Channel: 0, Key: 64, Velocity: 100},
		{Start: 0.1, Dur: 0.1, Channel: notesched.DrumChannel, Key: 36, Velocity: 120},
	}); err != nil {
		t.Fatal(err)
	}
	fill(r, 0.05)
	if n := len(r.sound.keys.lit()); n != 2 {
		t.Fatalf("%d keys lit, want the chord's 2", n)
	}
	fill(r, 0.1)
	if !r.sound.drums.lit()[36] {
		t.Fatal("the kick did not sound at 0.1 s")
	}
	if err := r.NotesStop(); err != nil {
		t.Fatal(err)
	}
	if err := r.MIDIStop(); err != nil {
		t.Fatal(err)
	}
}

// The Drums' and the Player's controls, as the catalog has them, act as the
// page's do: the level scales a hit, RATE plays faster, PLAY and LOOP run
// the song, STOP puts it back.
func TestTheDrumsAndPlayerControlsAct(t *testing.T) {
	r := newRack(t)
	fill(r, 0.1)
	if err := r.DrumHit(38, 127); err != nil {
		t.Fatal(err)
	}
	full := peakOf(fill(r, 0.25))
	fill(r, 1)
	if err := r.Set(drumkit.LevelID, "40"); err != nil {
		t.Fatal(err)
	}
	if err := r.DrumHit(38, 127); err != nil {
		t.Fatal(err)
	}
	if got := peakOf(fill(r, 0.25)) / full; math.Abs(got-0.5) > 0.01 {
		t.Errorf("LVL 40 plays %.3f of LVL 80's peak, want 0.5", got)
	}
	if err := r.Set(drumkit.DecayID(drumkit.GroupSnare), "4"); err != nil {
		t.Fatal(err)
	}
	if v := r.value(drumkit.DecayID(drumkit.GroupSnare)); v != "4" {
		t.Errorf("SDEC reads %q", v)
	}

	data, err := os.ReadFile("../smf/testdata/kick-onsets.mid")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.MIDILoad("kick-onsets.mid", data); err != nil {
		t.Fatal(err)
	}
	for _, set := range [][2]string{{playerRate, "200"}, {playerLoop, "1"}, {playerPlay, "1"}} {
		if err := r.Set(set[0], set[1]); err != nil {
			t.Fatal(err)
		}
	}
	fill(r, 1)
	if st := r.Player(); !st.Playing || !st.Loop || math.Abs(st.Position-2) > 0.02 {
		t.Errorf("a second at RATE 200: %+v, want playing, looping, at 2 s", st)
	}
	fill(r, 1.5) // past the end at 4 s: the loop goes round
	if st := r.Player(); !st.Playing || st.Position > 1.1 {
		t.Errorf("past the end with LOOP on: %+v", st)
	}
	r.press("btn " + playerStop)
	if st := r.Player(); st.Playing || st.Position != 0 {
		t.Errorf("after STOP: %+v", st)
	}
}
