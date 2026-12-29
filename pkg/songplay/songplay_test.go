//go:build !js

package songplay

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
)

const songTestRate = 48000

// wavMade is a WAV of seconds of a 440 Hz sine at half scale, the right side
// upside down.
func wavMade(format, bits, rate, channels int, seconds float64) []byte {
	frames := int(seconds * float64(rate))
	size := frames * channels * bits / 8
	b := append([]byte("RIFF"), 0, 0, 0, 0)
	b = append(b, "WAVEJUNK\x03\x00\x00\x00abc\x00fmt "...) // an odd chunk first, padded
	b = binary.LittleEndian.AppendUint32(b, 16)
	for _, v := range []int{format, channels} {
		b = binary.LittleEndian.AppendUint16(b, uint16(v)) //nolint:gosec // small
	}
	b = binary.LittleEndian.AppendUint32(b, uint32(rate))                 //nolint:gosec // small
	b = binary.LittleEndian.AppendUint32(b, uint32(rate*channels*bits/8)) //nolint:gosec // small
	b = binary.LittleEndian.AppendUint16(b, uint16(channels*bits/8))      //nolint:gosec // small
	b = binary.LittleEndian.AppendUint16(b, uint16(bits))                 //nolint:gosec // small
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(size)) //nolint:gosec // small
	for i := range frames {
		v := 0.5 * math.Sin(2*math.Pi*440*float64(i)/float64(rate))
		for c := range channels {
			if c == 1 {
				v = -v
			}
			switch {
			case format == wavFloat && bits == 32:
				b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(v)))
			case format == wavFloat:
				b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v))
			case bits == 8:
				b = append(b, byte(128+127*v))
			case bits == 16:
				b = binary.LittleEndian.AppendUint16(b, uint16(int16(32767*v))) //nolint:gosec // two's complement
			case bits == 24:
				u := uint32(int32(v * (1<<23 - 1)))             //nolint:gosec // two's complement
				b = append(b, byte(u), byte(u>>8), byte(u>>16)) //nolint:gosec // its three bytes
			default:
				b = binary.LittleEndian.AppendUint32(b, uint32(int32(v*(1<<31-1)))) //nolint:gosec // two's complement
			}
		}
	}
	return b
}

// songRead is everything song s has, and why it stopped.
func songRead(t *testing.T, s *Song) (l, r []float32, err error) {
	t.Helper()
	defer s.Close()
	a, b := make([]float32, 512), make([]float32, 512)
	for until := time.Now().Add(20 * time.Second); time.Now().Before(until); {
		n := s.Take(a, b)
		l, r = append(l, a[:n]...), append(r, b[:n]...)
		if ended, err := s.Ended(); ended {
			return l, r, err
		}
		if n == 0 {
			time.Sleep(time.Millisecond)
		}
	}
	t.Fatal("the song never ends")
	return nil, nil, nil
}

func folderWith(t *testing.T, name string, b []byte) *Folder {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := FoldersOf([]string{dir}, songTestRate)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestEveryKindOfWAVIsTheSameSong(t *testing.T) {
	for _, c := range []struct{ format, bits, rate, channels int }{
		{wavPCM, 8, 48000, 2}, {wavPCM, 16, 48000, 2}, {wavPCM, 24, 48000, 2}, {wavPCM, 32, 48000, 2},
		{wavFloat, 32, 48000, 2}, {wavFloat, 64, 48000, 2}, {wavPCM, 16, 44100, 2}, {wavPCM, 16, 48000, 1}, {wavPCM, 16, 96000, 6},
	} {
		s := folderWith(t, "a.WAV", wavMade(c.format, c.bits, c.rate, c.channels, 2)).Open("a.WAV", 0)
		l, r, err := songRead(t, s)
		if err != nil || math.Abs(float64(len(l))-2*songTestRate) > 100 {
			t.Errorf("%+v: %d samples, %v", c, len(l), err)
			continue
		}
		if length, _ := s.Length(); math.Abs(length-2) > 0.001 {
			t.Errorf("%+v is %g s long", c, length)
		}
		sum, across := 0.0, 0.0
		for i := range l {
			sum += float64(l[i]) * float64(l[i])
			across += float64(l[i]) * float64(r[i])
		}
		if rms := math.Sqrt(sum / float64(len(l))); math.Abs(rms-0.5/math.Sqrt2) > 0.01 {
			t.Errorf("%+v: rms %g", c, rms)
		}
		if (across < 0) != (c.channels > 1) {
			t.Errorf("%+v: the sides are mixed up", c)
		}
	}
}

func TestASongStartsWhereItIsAsked(t *testing.T) {
	s := folderWith(t, "a.wav", wavMade(wavPCM, 16, songTestRate, 2, 4)).Open("a.wav", 75)
	l, _, err := songRead(t, s)
	if length, start := s.Length(); err != nil || len(l) != songTestRate || length != 4 || start != 3 {
		t.Errorf("%d samples from %g of %g, %v", len(l), start, length, err)
	}
}

func TestWithoutFFmpegOnlyWAVPlays(t *testing.T) {
	defer func(was string) { ffmpeg.Program = was }(ffmpeg.Program)
	ffmpeg.Program = "no-such-program-here"
	if _, _, err := songRead(t, folderWith(t, "a.mp3", []byte("x")).Open("a.mp3", 0)); !errors.Is(err, ErrNoDecoder) {
		t.Errorf("an mp3 without ffmpeg: %v", err)
	}
}

func TestFFmpegReadsTheOthers(t *testing.T) {
	if _, err := ffmpeg.Find(); err != nil {
		t.Skip("no ffmpeg here")
	}
	f := folderWith(t, "a: b.flac", nil)
	wav := filepath.Join(t.TempDir(), "a.wav")
	if err := os.WriteFile(wav, wavMade(wavPCM, 16, 44100, 2, 2), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(ffmpeg.Program, "-y", "-loglevel", "error", "-i", wav, "file:"+f.files.Place("a: b.flac")).CombinedOutput(); err != nil { //nolint:gosec // the test's own files
		t.Fatalf("ffmpeg writes no flac: %s", out)
	}
	s := f.Open("a: b.flac", 50)
	l, _, err := songRead(t, s)
	if length, _ := s.Length(); err != nil || math.Abs(length-2) > 0.05 || math.Abs(float64(len(l))-songTestRate) > 2000 {
		t.Errorf("%d samples of %g s, %v", len(l), length, err)
	}
	if _, _, err := songRead(t, folderWith(t, "b.mp3", make([]byte, 4000)).Open("b.mp3", 0)); err == nil {
		t.Error("a file of zeros is a song")
	}
}

func TestNothingOutsideTheFolderPlays(t *testing.T) {
	if _, _, err := songRead(t, folderWith(t, "a.wav", nil).Open("../a.wav", 0)); err == nil {
		t.Error("a song outside the folder was opened")
	}
}

// A video with no sound is as long in silence as its picture, and one that is
// none is refused.
func TestASilentVideoLastsAsLongAsItsPicture(t *testing.T) {
	if _, err := ffmpeg.Find(); err != nil {
		t.Skip("no ffmpeg here")
	}
	dir := t.TempDir()
	if out, err := exec.Command(ffmpeg.Program, "-y", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=s=64x36:r=10:d=2", filepath.Join(dir, "a.mkv")).CombinedOutput(); err != nil { //nolint:gosec // the test's own file
		t.Skipf("ffmpeg writes no video: %s", out)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.mp4"), make([]byte, 4000), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := VideosOpen(dir, songTestRate)
	if err != nil {
		t.Fatal(err)
	}
	if names, err := f.Songs(); err != nil || !slices.Equal(names, []string{"a.mkv", "b.mp4"}) {
		t.Fatalf("%q, %v", names, err)
	}
	l, _, err := songRead(t, f.Open("a.mkv", 25))
	if err != nil || math.Abs(float64(len(l))-1.5*songTestRate) > 2000 {
		t.Errorf("%d samples, %v, want a second and a half", len(l), err)
	}
	if _, _, err := songRead(t, f.Open("b.mp4", 0)); err == nil {
		t.Error("a file of zeros is a video")
	}
	if _, err := f.Path("../b.mp4"); err == nil {
		t.Error("the folder names a file outside it")
	}
}

// A float file can hold anything. What is no sound must not get to the filters,
// which would keep it.
func TestSamplesThatAreNoSoundAreLeftOut(t *testing.T) {
	for _, c := range []struct{ bits, rate int }{{32, songTestRate}, {64, songTestRate}, {32, 44100}} {
		b := wavMade(wavFloat, c.bits, c.rate, 1, 1)
		from := len(b) - c.rate*c.bits/8
		for i, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e30, -1e30} {
			if at := b[from+(1000+100*i)*c.bits/8:]; c.bits == 32 {
				binary.LittleEndian.PutUint32(at, math.Float32bits(float32(v)))
			} else {
				binary.LittleEndian.PutUint64(at, math.Float64bits(v))
			}
		}
		names := []string{"a.wav"}
		if _, err := ffmpeg.Find(); err == nil {
			names = append(names, "a.wma") // which ffmpeg reads, whatever its name
		}
		for _, name := range names {
			l, _, err := songRead(t, folderWith(t, name, b).Open(name, 0))
			if err != nil || len(l) < songTestRate*9/10 {
				t.Fatalf("%s %+v: %d samples, %v", name, c, len(l), err)
			}
			for i, v := range l {
				if !(math.Abs(float64(v)) <= sampleMost*1.5) {
					t.Fatalf("%s %+v: sample %d is %g", name, c, i, v)
				}
			}
		}
	}
}
