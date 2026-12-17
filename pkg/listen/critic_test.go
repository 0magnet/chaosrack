package listen

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

// hat adds, at clock time at, a quiet burst of high noise falling away in
// 15 ms, as a closed hat is.
func hat(c Capture, at, level float64) {
	from := int(math.Round((at - c.Start) * testRate))
	seed := uint32(777 + from) //nolint:gosec // a test's noise seed
	var prev float64
	for i := 0; i < testRate/10 && from+i < len(c.L); i++ {
		seed = seed*1664525 + 1013904223
		n := float64(seed>>8)/float64(1<<24)*2 - 1
		v := (n - prev) * level * math.Exp(-float64(i)/testRate/0.015)
		prev = n
		c.L[from+i] += float32(v)
		c.R[from+i] += float32(v)
	}
}

// Hats a tenth as loud as a chord held under them are each heard, in the
// top band.
func TestHatsUnderAHeldChordAreHeard(t *testing.T) {
	c := silent(2.2, 0)
	pluck(c, 0.1, 2, 0.6, 48, 60, 64, 67)
	want := []float64{0.1, 0.35, 0.6, 0.85, 1.1, 1.35, 1.6, 1.85}
	for _, at := range want[1:] {
		hat(c, at, 0.06)
	}
	rep := Hear(c, nil)
	if len(rep.Onsets) != len(want) {
		t.Fatalf("heard %d onsets %v, want %d", len(rep.Onsets), rep.Onsets, len(want))
	}
	for i, o := range rep.Onsets {
		if math.Abs(o.At-want[i]) > 0.003 {
			t.Errorf("onset %d at %.4f s, want %.4f", i, o.At, want[i])
		}
		if i > 0 && !bandIn(o.Bands, "high") {
			t.Errorf("hat %d heard in %v", i, o.Bands)
		}
	}
}

// A held chord heard whole is clean; cut for 50 ms, the critic says where.
func TestTheCriticHearsADropout(t *testing.T) {
	c := silent(2, 0)
	pluck(c, 0.1, 1.9, 0.5, 57, 60, 64)
	cr := Critic(CriticArgs{Capture: c, Heard: Hear(c, nil), Tempo: 120})
	if len(cr.Glitches) != 0 || !strings.HasPrefix(cr.Said[0], "Clean") {
		t.Fatalf("a clean chord: %v %v", cr.Glitches, cr.Said)
	}
	if len(cr.Bars) == 0 || cr.Bars[0] != "Am" {
		t.Errorf("bars %v", cr.Bars)
	}
	from, to := 48062, 50462 // 1.0013 s to 1.0513 s, not on a frame
	for i := from; i < to; i++ {
		c.L[i], c.R[i] = 0, 0
	}
	cr = Critic(CriticArgs{Capture: c, Heard: Hear(c, nil), Tempo: 120})
	gaps := 0
	for _, g := range cr.Glitches {
		if g.Kind == "gap" {
			gaps++
			if math.Abs(g.At-1.0013) > 0.005 || math.Abs(g.MS-50) > 5 {
				t.Errorf("gap %+v", g)
			}
		}
	}
	if gaps != 1 || len(cr.Glitches) != 1 || !strings.Contains(cr.Said[0], "cut out") {
		t.Errorf("glitches %v, said %q", cr.Glitches, cr.Said[0])
	}
}

// A slow wave crossing zero, and one dipping thirtyfold for a few
// milliseconds as a chaotic flow passing its origin does, are not cuts;
// ten milliseconds of silence in it is.
func TestTheCriticHearsNoDropoutInASlowWave(t *testing.T) {
	c := silent(2, 0)
	for i := range c.L {
		s := float64(i) / testRate
		q := (s - 1.53) / 0.004
		dip := 1 - 0.97*math.Exp(-q*q)
		v := float32(0.5 * dip * (math.Sin(2*math.Pi*8*s) + 0.3*math.Sin(2*math.Pi*21*s)))
		c.L[i], c.R[i] = v, v
	}
	gapsIn := func() int {
		n := 0
		for _, g := range gaps(c.mono(), c.Rate, c.Start) {
			if g.Kind == "gap" {
				n++
			}
		}
		return n
	}
	if n := gapsIn(); n != 0 {
		t.Fatalf("%d gaps in a slow wave", n)
	}
	for i := 49440; i < 49920; i++ { // at 1.03 s, on a crest
		c.L[i], c.R[i] = 0, 0
	}
	if n := gapsIn(); n != 1 {
		t.Errorf("%d gaps for one 10 ms cut", n)
	}
}

// Voices due apart that the rack started together are a lump; on time,
// nothing.
func TestTheCriticHearsALump(t *testing.T) {
	c := silent(1, 0)
	played := []Played{
		{Source: "drums", Key: 36, Due: 0.1, At: 0.1, Started: true},
		{Source: "keys", Key: 33, Due: 0.4, At: 0.62, LateMS: 220, Started: true},
		{Source: "drums", Key: 36, Due: 0.6, At: 0.62, LateMS: 20, Started: true},
		{Source: "keys", Key: 200, Due: 0.7, At: 0.7, Started: false, Why: "out of the keys' range"},
	}
	cr := Critic(CriticArgs{Capture: c, Heard: Hear(c, nil), Played: played, Sent: []Sent{{At: 0.1}, {At: 0.4}, {At: 0.6}, {At: 0.7}}})
	if len(cr.Glitches) != 1 || cr.Glitches[0].Kind != "lump" || cr.Glitches[0].Notes != 2 {
		t.Errorf("glitches %+v", cr.Glitches)
	}
	if ag := cr.Agreement; ag == nil || ag.Played != 3 || len(ag.NeverStarted) != 1 || ag.PlayedLateMaxMS != 220 {
		t.Errorf("agreement %+v", cr.Agreement)
	}
}

// A 1 kHz sine at full scale in both channels is 0 LUFS, a tenth of it -20
// (BS.1770-4, table 4: a 0 dBFS 997 Hz sine in one channel is -3.01).
func TestLoudnessOfASine(t *testing.T) {
	for _, c := range []struct{ amp, want float64 }{{1, 0}, {0.1, -20}} {
		s := silent(2, 0)
		for i := range s.L {
			v := float32(c.amp * math.Sin(2*math.Pi*997*float64(i)/testRate))
			s.L[i], s.R[i] = v, v
		}
		if got, _ := Loudness(s); math.Abs(got-c.want) > 0.1 {
			t.Errorf("a sine at %g is %.2f LUFS, want %g", c.amp, got, c.want)
		}
	}
}

func TestWAVIsSixteenBitPCM(t *testing.T) {
	c := silent(0.01, 0)
	c.L[0], c.R[0] = 1, -1
	w := WAV(c, false)
	if !bytes.HasPrefix(w, []byte("RIFF")) || string(w[8:16]) != "WAVEfmt " || len(w) != 44+4*len(c.L) {
		t.Fatalf("header %q, %d bytes", w[:16], len(w))
	}
	if ch, rate := binary.LittleEndian.Uint16(w[22:]), binary.LittleEndian.Uint32(w[24:]); ch != 2 || rate != testRate {
		t.Errorf("%d channels at %d", ch, rate)
	}
	if l, r := int16(binary.LittleEndian.Uint16(w[44:])), int16(binary.LittleEndian.Uint16(w[46:])); l != 32767 || r != -32768 { //nolint:gosec // 16-bit PCM
		t.Errorf("first frame %d %d", l, r)
	}
	if m := WAV(c, true); len(m) != 44+2*len(c.L) || binary.LittleEndian.Uint16(m[22:]) != 1 {
		t.Errorf("mono: %d bytes", len(m))
	}
}

// A loud bass note under a triad does not change the bar's chord heard with
// its overtones, and the chord the voices played is named beside it.
func TestABarsChordIsNamedOverItsBass(t *testing.T) {
	c := silent(4.2, 0)
	pluck(c, 0, 2, 0.8, 36)
	pluck(c, 0, 2, 0.5, 60, 64, 67)
	pluck(c, 2, 2, 0.8, 33)
	pluck(c, 2, 2, 0.5, 57, 60, 64)
	var played []Played
	for _, k := range []int{36, 60, 64, 67} {
		played = append(played, Played{Source: "keys", Key: k, Velocity: 80, Started: true})
	}
	for _, k := range []int{33, 57, 60, 64} {
		played = append(played, Played{Source: "keys", Key: k, Velocity: 80, At: 2, Due: 2, Started: true})
	}
	cr := Critic(CriticArgs{Capture: c, Heard: Hear(c, nil), Tempo: 120, Played: played})
	if len(cr.Bars) < 2 || cr.Bars[0] != "C" {
		t.Errorf("bars heard %v", cr.Bars)
	}
	if len(cr.BarsPlayed) < 2 || cr.BarsPlayed[0] != "C" || cr.BarsPlayed[1] != "Am" {
		t.Errorf("bars played %v", cr.BarsPlayed)
	}
}
