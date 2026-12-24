package rackhost

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keysChordHash is a C major struck, joined and let go on the Keys as r is
// set, as the speakers and the rack's signal have it, left and right.
func keysChordHash(t *testing.T, r *Rack) uint64 {
	t.Helper()
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	h := fnv.New64a()
	step := func(n int) {
		l, rt := make([]float32, n), make([]float32, n)
		s.render(l, rt)
		bl, br := s.rack.window(n)
		for _, x := range [][]float32{l, rt, bl, br} {
			if err := binary.Write(h, binary.LittleEndian, x); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, m := range []int{48, 52, 55} {
		s.keys.down(m, 0)
	}
	step(5000)
	s.keys.down(60, 11)
	step(3000)
	for _, m := range []int{48, 52, 55, 60} {
		s.keys.up(m)
	}
	step(7001)
	return h.Sum64()
}

// The hashes of keysChordHash before there was any stereo.
// The e-piano is as it was after its offset was taken off (keysynth.FMBlockHz).
var keysChordHashes = map[string]uint64{
	"piano":  0xe3921b31e0f07798,
	"epiano": 0xa8a8535721afdce6,
	"hpschd": 0x44672efeb735c026,
	"organ":  0x701823fc3a9ad343,
	"sine":   0x1da79733f1b48aa4,
	"tri":    0xcbd618bb20732edc,
	"sqr":    0x9afcaf4d42e0cfca,
	"saw":    0xe6282c71aca007cc,
	"noise":  0x8aa278f4a67af001,
}

// With the stereo at 0 every built-in preset is, sample for sample, what it
// was before there was one, with an echo and a reverb on as well. The
// hashes are amd64's: another processor rounds a sample's last bit its own way.
func TestStereoOffChangesNoSample(t *testing.T) {
	for _, p := range keysynth.Presets {
		if p.Name == keysynth.ShapeOutline || p.Name == keysynth.ShapeFrozen {
			continue // younger than the stereo
		}
		r := newRack(t)
		set(t, r, "mix-rl-ky", "1", "mix-rr-ky", "0.5", "syn-preset", p.Name)
		if p.Name == "organ" {
			set(t, r, "syn-echo", "0.5", "syn-etim", "0.05", "syn-verb", "0.5", "syn-lfod", "0.3")
		}
		got := keysChordHash(t, r)
		if want := keysChordHashes[p.Name]; got != want && runtime.GOARCH == "amd64" {
			t.Errorf("%q: %#x,", p.Name, got)
		}
	}
}

// stereoRack is a rack whose Keys, on preset at stereo p, are all the rack's
// signal and the sends to modulation hear.
func stereoRack(t *testing.T, preset string, p keysynth.Stereo) *Rack {
	t.Helper()
	r := newRack(t)
	for _, row := range []string{"rl", "rr", "ma", "mb"} {
		set(t, r, "mix-"+row+"-ky", "1")
	}
	set(t, r, "mix-rl-cl", "0", "mix-rr-cr", "0", "syn-preset", preset, "syn-tune", "1")
	r.sound.keys.p.Stereo = p
	return r
}

// stereoPlay holds a C major for n samples and answers them left and right,
// at the speakers, on the rack's signal and on the sends.
func stereoPlay(r *Rack, n int) [3][2][]float32 {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range []int{48, 52, 55} {
		s.keys.down(m, 0)
	}
	l, rt := make([]float32, n), make([]float32, n)
	for i := 0; i < n; i += 480 {
		s.render(l[i:i+480], rt[i:i+480])
	}
	var out [3][2][]float32
	out[0] = [2][]float32{l, rt}
	out[1][0], out[1][1] = s.rack.window(n)
	out[2][0], out[2][1] = s.mod.window(n)
	return out
}

// correlation is how alike l and r are: 1 for the same.
func correlation(l, r []float32) float64 {
	var ll, rr, lr float64
	for i := range l {
		a, b := float64(l[i]), float64(r[i])
		ll, rr, lr = ll+a*a, rr+b*b, lr+a*b
	}
	return lr / math.Sqrt(ll*rr)
}

var stereoAll = keysynth.Stereo{Chorus: 1, ChorusRate: 0.4, Pan: 1, PanRate: 0.5, Fan: 1}

// What is left and right in the Keys is so all the way to what the models
// draw, as it is at the speakers.
func TestStereoReachesTheModels(t *testing.T) {
	for _, c := range []struct {
		p    keysynth.Stereo
		most float64
	}{
		{keysynth.Stereo{}, 1}, {keysynth.Stereo{Chorus: 1, ChorusRate: 0.4}, 0.5}, {keysynth.Stereo{Fan: 1}, 0.85}, {stereoAll, 0.5},
	} {
		out := stereoPlay(stereoRack(t, "tri", c.p), 2*sampleRate)
		got := correlation(out[0][0], out[0][1])
		if c.most == 1 && math.Abs(got-1) > 1e-12 || c.most < 1 && got > c.most {
			t.Errorf("%+v: left and right correlate %.3f, want at most %g", c.p, got, c.most)
		}
		for _, bus := range out[1:] {
			for side := range bus {
				if !slices.Equal(bus[side], out[0][side]) {
					t.Fatalf("%+v: side %d of the rack is not the speakers'", c.p, side)
				}
			}
		}
	}
}

// With TUNE at 1 and the notes fanned out, left against right is a figure
// that is open and stands still.
func TestTheFannedFigureStandsStill(t *testing.T) {
	out := stereoPlay(stereoRack(t, "sine", keysynth.Stereo{Fan: 1}), 5*sampleRate)[0]
	period := 4 / keysynth.Hz(48) * sampleRate
	later := math.Round(2*sampleRate/period) * period
	for side, x := range out {
		var off, size float64
		for i := sampleRate; i < sampleRate+int(period); i++ {
			at := float64(i) + later
			j := int(at)
			f := at - float64(j)
			d := float64(x[j])*(1-f) + float64(x[j+1])*f - float64(x[i])
			off, size = off+d*d, size+float64(x[i])*float64(x[i])
		}
		if d := math.Sqrt(off / size); d > 0.002 {
			t.Errorf("side %d is %.4f off two seconds on", side, d)
		}
	}
}

// Notes joining a chord move the others without a click, and the level of
// left and right together and as one stays the chord's.
func TestTheFanMovesNotesWithoutAClick(t *testing.T) {
	play := func(p keysynth.Stereo) (l, r []float32) {
		k := tunedBank("sine", tuningAt(1))
		k.p.Stereo = p
		for i, m := range []int{60, 55, 64, 48, 67} {
			k.down(m, i*sampleRate/7)
			for range 14 {
				out := make([]float32, sampleRate/100)
				k.render(out, len(out))
				for j, x := range out {
					a, b := k.stereo.at(float64(x), j)
					l, r = append(l, float32(a)), append(r, float32(b))
				}
			}
		}
		return l, r
	}
	bend := func(x []float32) (most float64) {
		for i := 2; i < len(x); i++ {
			most = max(most, math.Abs(float64(x[i])-2*float64(x[i-1])+float64(x[i-2])))
		}
		return most
	}
	dry, _ := play(keysynth.Stereo{})
	l, r := play(keysynth.Stereo{Fan: 1})
	for _, x := range [][]float32{l, r} {
		if a, b := bend(x), bend(dry); a > 1.4*b {
			t.Errorf("a step of %g, %g without the fan", a, b)
		}
	}
	var both, one, was float64
	for i := range dry {
		a, b, d := float64(l[i]), float64(r[i]), float64(dry[i])
		both, one, was = both+(a*a+b*b)/2, one+(a+b)*(a+b)/4, was+d*d
	}
	if a, b := 10*math.Log10(both/was), 10*math.Log10(one/was); math.Abs(a) > 1 || math.Abs(b) > 1 {
		t.Errorf("the level is %.2f dB off, %.2f as one", a, b)
	}
}

// SPREAD deals the notes whole: what the rack's rows get is the same with
// the stereo on, and the speakers have it.
func TestSpreadDealsTheNotesWithoutTheStereo(t *testing.T) {
	play := func(p keysynth.Stereo) [3][2][]float32 {
		r := stereoRack(t, "sine", p)
		set(t, r, "mixer-spread", "1")
		return stereoPlay(r, sampleRate)
	}
	off, on := play(keysynth.Stereo{}), play(stereoAll)
	for bus := 1; bus < 3; bus++ {
		for side := range on[bus] {
			if !slices.Equal(on[bus][side], off[bus][side]) {
				t.Errorf("bus %d side %d is changed", bus, side)
			}
		}
	}
	if c := correlation(on[0][0], on[0][1]); c > 0.7 {
		t.Errorf("the speakers' left and right correlate %.3f", c)
	}
}

// The room is of each side: a fanned note's echo is where the note is, and
// the bank sounds until the last of it is out.
func TestTheStereoEchoes(t *testing.T) {
	k := tunedBank("sine", tuningAt(1))
	k.p.Stereo.Fan = 1
	k.p.Room = keysynth.Room{Echo: 1, Time: 0.5}
	k.play(48, 127, 0, sampleRate/10)
	k.play(72, 127, 0, sampleRate/10)
	var side []float32
	for k.sounding() && len(side) < 5*sampleRate {
		k.render(make([]float32, 480), 480)
		side = append(side, k.stereo.side[:480]...)
	}
	level := func(from int) (sum float64) {
		for _, x := range side[from : from+sampleRate/10] {
			sum += float64(x) * float64(x)
		}
		return sum
	}
	if a, b := level(0), level(sampleRate/2); a == 0 || math.Abs(b/a-1) > 0.05 {
		t.Errorf("the side has %g, and its echo %g", a, b)
	}
	if len(side) >= 5*sampleRate {
		t.Error("it never stops sounding")
	}
}

// A link carries the five controls, a preset leaves them, and a link without
// them puts them back to 0.
func TestStereoInLinksAndPresets(t *testing.T) {
	r := newRack(t)
	if _, skipped, _, err := r.LinkLoad("#stereo&ych=0.5&ycr=1.2&ypn=0.4&ypr=0.3&yfn=0.7", false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	set(t, r, "syn-preset", "organ")
	want := keysynth.Stereo{Chorus: 0.5, ChorusRate: 1.2, Pan: 0.4, PanRate: 0.3, Fan: 0.7}
	if got := r.sound.keys.p.Stereo; got != want {
		t.Errorf("the link gives %+v, want %+v", got, want)
	}
	if _, _, _, err := r.LinkLoad("#stereo&yz=sine", false); err != nil {
		t.Fatal(err)
	}
	if got := r.sound.keys.p.Stereo; got.Moving() || got.Fan != 0 {
		t.Errorf("a link without them gives %+v", got)
	}
}
