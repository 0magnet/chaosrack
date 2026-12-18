//go:build !js

package audiocap

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// waveFormatBytes builds a WAVEFORMATEX, or a WAVEFORMATEXTENSIBLE when sub is
// non-zero, the way GetMixFormat lays one out.
func waveFormatBytes(tag, channels uint16, rate uint32, bits uint16, sub byte) []byte {
	b := make([]byte, 18)
	binary.LittleEndian.PutUint16(b[0:], tag)
	binary.LittleEndian.PutUint16(b[2:], channels)
	binary.LittleEndian.PutUint32(b[4:], rate)
	binary.LittleEndian.PutUint32(b[8:], rate*uint32(channels)*uint32(bits)/8)
	binary.LittleEndian.PutUint16(b[12:], channels*bits/8)
	binary.LittleEndian.PutUint16(b[14:], bits)
	if sub == 0 {
		return b
	}
	binary.LittleEndian.PutUint16(b[16:], 22)
	ext := make([]byte, 22)
	binary.LittleEndian.PutUint16(ext[0:], bits)
	binary.LittleEndian.PutUint32(ext[2:], 3)
	ext[6] = sub
	copy(ext[8:], waveSubFormatTail[:])
	return append(b, ext...)
}

func TestWaveFormatParse(t *testing.T) {
	cases := []struct {
		name string
		b    []byte
		want deviceFormat
	}{
		{"extensible float", waveFormatBytes(waveFormatExtensible, 2, 48000, 32, waveFormatIEEEFloat),
			deviceFormat{rate: 48000, channels: 2, bits: 32, float: true}},
		{"extensible pcm 24 in 32", waveFormatBytes(waveFormatExtensible, 6, 96000, 32, waveFormatPCM),
			deviceFormat{rate: 96000, channels: 6, bits: 32}},
		{"plain pcm16", waveFormatBytes(waveFormatPCM, 1, 44100, 16, 0),
			deviceFormat{rate: 44100, channels: 1, bits: 16}},
		{"plain float", waveFormatBytes(waveFormatIEEEFloat, 2, 48000, 32, 0),
			deviceFormat{rate: 48000, channels: 2, bits: 32, float: true}},
	}
	for _, c := range cases {
		got, err := waveFormatParse(c.b)
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}

	bad := map[string][]byte{
		"short":             make([]byte, 10),
		"mp3":               waveFormatBytes(0x55, 2, 44100, 16, 0),
		"extensible short":  waveFormatBytes(waveFormatExtensible, 2, 48000, 32, 0),
		"extensible alaw":   waveFormatBytes(waveFormatExtensible, 2, 48000, 32, 6),
		"float64":           waveFormatBytes(waveFormatIEEEFloat, 2, 48000, 64, 0),
		"pcm8":              waveFormatBytes(waveFormatPCM, 2, 48000, 8, 0),
		"no channels float": waveFormatBytes(waveFormatIEEEFloat, 0, 48000, 32, 0),
	}
	for name, b := range bad {
		if f, err := waveFormatParse(b); err == nil {
			t.Errorf("%s: parsed as %v, want an error", name, f)
		}
	}
}

func TestSamplesDecode(t *testing.T) {
	i16 := deviceFormat{rate: 1, channels: 2, bits: 16}
	got := samplesDecode(i16, []byte{0xff, 0x7f, 0x00, 0x80, 0x00, 0x00, 0x00, 0x40, 0xaa})
	want := []float32{32767.0 / 32768, -1, 0, 0.5}
	if !slices.Equal(got, want) {
		t.Errorf("int16: got %v want %v", got, want)
	}

	i24 := deviceFormat{rate: 1, channels: 1, bits: 24}
	got = samplesDecode(i24, []byte{0x00, 0x00, 0x80, 0x00, 0x00, 0x40})
	if want = []float32{-1, 0.5}; !slices.Equal(got, want) {
		t.Errorf("int24: got %v want %v", got, want)
	}

	i32 := deviceFormat{rate: 1, channels: 1, bits: 32}
	got = samplesDecode(i32, []byte{0x00, 0x00, 0x00, 0xc0})
	if want = []float32{-0.5}; !slices.Equal(got, want) {
		t.Errorf("int32: got %v want %v", got, want)
	}

	// Planar float: channel 0's frames, then channel 1's, come out interleaved.
	f32 := deviceFormat{rate: 1, channels: 2, bits: 32, float: true, planar: true}
	raw := binary.LittleEndian.AppendUint32(nil, math.Float32bits(0.1))
	raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(0.2))
	raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(-0.1))
	raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(-0.2))
	got = samplesDecode(f32, raw)
	if want = []float32{0.1, -0.1, 0.2, -0.2}; !slices.Equal(got, want) {
		t.Errorf("planar float: got %v want %v", got, want)
	}
}

func TestChannelsMix(t *testing.T) {
	stereo := []float32{1, 0, 0.5, -0.5}
	if got := channelsMix(stereo, 2, 1); !slices.Equal(got, []float32{0.5, 0}) {
		t.Errorf("stereo to mono: %v", got)
	}
	if got := channelsMix([]float32{0.25, -1}, 1, 2); !slices.Equal(got, []float32{0.25, 0.25, -1, -1}) {
		t.Errorf("mono to stereo: %v", got)
	}
	six := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	if got := channelsMix(six, 6, 2); !slices.Equal(got, []float32{1, 2, 7, 8}) {
		t.Errorf("5.1 to stereo: %v", got)
	}
	if got := channelsMix(stereo, 2, 2); !slices.Equal(got, stereo) {
		t.Errorf("stereo to stereo: %v", got)
	}
}

func sine(freq float64, rate, n int) []float32 {
	p := make([]float32, n)
	for i := range p {
		p[i] = float32(math.Sin(2 * math.Pi * freq * float64(i) / float64(rate)))
	}
	return p
}

func TestResamplerKeepsAPassbandTone(t *testing.T) {
	for _, rates := range [][2]int{{48000, 24000}, {44100, 24000}, {24000, 48000}, {96000, 24000}} {
		in, out := rates[0], rates[1]
		got := resamplerNew(in, out, 1).push(sine(1000, in, in/2))
		if want := in / 2 * out / in; abs(len(got)-want) > 2*resampleHalfTaps {
			t.Errorf("%d to %d: %d samples, want about %d", in, out, len(got), want)
		}
		// The first outputs mix in the silence ahead of the stream.
		worst := 0.0
		for k := 2 * resampleHalfTaps; k < len(got); k++ {
			ideal := math.Sin(2 * math.Pi * 1000 * float64(k) / float64(out))
			worst = math.Max(worst, math.Abs(float64(got[k])-ideal))
		}
		if worst > 2e-3 {
			t.Errorf("%d to %d: 1 kHz off by up to %g", in, out, worst)
		}
	}
}

func TestResamplerStopsATonePastNyquist(t *testing.T) {
	// 18 kHz is past 24 kHz's Nyquist rate. Let through, it would fold back to
	// 6 kHz and draw a tone that was never playing.
	got := resamplerNew(48000, 24000, 1).push(sine(18000, 48000, 24000))
	if r := rms(got[2*resampleHalfTaps:]); r > 0.005 {
		t.Errorf("18 kHz through a 48 to 24 kHz resample: rms %g, want under 0.005", r)
	}
}

func TestResamplerChunkingDoesNotChangeTheOutput(t *testing.T) {
	stereo := channelsMix(sine(440, 48000, 9000), 1, 2)
	for i := 1; i < len(stereo); i += 2 {
		stereo[i] *= -0.5
	}
	whole := resamplerNew(48000, 22050, 2).push(stereo)

	r := resamplerNew(48000, 22050, 2)
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // chunk sizes, not a secret
	var pieces []float32
	for rest := stereo; len(rest) > 0; {
		n := min(2*rng.IntN(300), len(rest))
		pieces = append(pieces, r.push(rest[:n])...)
		rest = rest[n:]
	}
	if !slices.Equal(whole, pieces) {
		t.Fatalf("chunked output differs: %d samples whole, %d in pieces", len(whole), len(pieces))
	}
}

func TestConverterInt16StereoToMono24k(t *testing.T) {
	from := deviceFormat{rate: 48000, channels: 2, bits: 16}
	c, err := converterNew(from, 24000, 1)
	if err != nil {
		t.Fatal(err)
	}
	var raw []byte
	for _, s := range sine(500, 48000, 4800) {
		v := uint16(int16(s * 16384)) //nolint:gosec // a sample's two's complement bits
		raw = binary.LittleEndian.AppendUint16(raw, v)
		raw = binary.LittleEndian.AppendUint16(raw, v)
	}
	got := c.convert(raw)
	if len(got) < 2300 || len(got) > 2400 {
		t.Fatalf("%d samples, want about 2400", len(got))
	}
	if r := rms(got[2*resampleHalfTaps:]); math.Abs(r-0.5/math.Sqrt2) > 0.01 {
		t.Errorf("rms %g, want %g", r, 0.5/math.Sqrt2)
	}
}

func TestConverterPassesTheTargetFormatThrough(t *testing.T) {
	from := deviceFormat{rate: 24000, channels: 2, bits: 32, float: true}
	c, err := converterNew(from, 24000, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []float32{0.25, -0.75, 1, 0}
	var raw []byte
	for _, v := range want {
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
	}
	if got := c.convert(raw); !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if _, err := converterNew(deviceFormat{rate: 48000, channels: 2, bits: 8}, 24000, 2); err == nil {
		t.Error("8-bit device format accepted")
	}
}

func rms(p []float32) float64 {
	sum := 0.0
	for _, v := range p {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(p)))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
