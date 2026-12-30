//go:build !js

package videotake

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
)

func ffmpegNeeded(t *testing.T) {
	t.Helper()
	if _, err := ffmpeg.Find(); err != nil {
		t.Skip("no ffmpeg here")
	}
}

const testRate = 48000

// takeRun plays seconds of a scene into take in real time: a black picture that is white
// for a tenth of a second at each whole one, and a click then. The speakers are asked for
// 10 ms at a time. pause, if there is one, is called at each frame.
func takeRun(take Take, start time.Time, seconds float64, frame func(i int)) time.Time {
	made := 0
	var now time.Time
	for i := 0; ; i++ {
		now = time.Now()
		at := now.Sub(start).Seconds()
		if at >= seconds {
			return now
		}
		for float64(made)/testRate < at {
			l := make([]float32, testRate/100)
			for j := range l {
				if (made+j)%testRate < testRate/100 && made+j >= testRate {
					l[j] = 0.8 * float32(math.Sin(2*math.Pi*1000*float64(j)/testRate))
				}
			}
			take.SoundTake(l, l, now)
			made += len(l)
		}
		if take.FrameDue(now) {
			if m := take.FrameBuffer(); m != nil {
				_, part := math.Modf(at)
				white := at >= 1 && part < 0.1
				for p := range m.Pix {
					m.Pix[p] = 0
					if white || p%4 == 3 {
						m.Pix[p] = 255
					}
				}
				take.FrameTake(m, now)
			}
		}
		if frame != nil {
			frame(i)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// events are the times of the flashes and the clicks in file, in seconds.
func events(t *testing.T, file string) (flashes, clicks []float64) {
	t.Helper()
	bin, err := ffmpeg.Find()
	if err != nil {
		t.Fatal(err)
	}
	var said bytes.Buffer
	cmd := exec.Command(bin, "-hide_banner", "-i", file, "-an", "-vf", "showinfo", "-f", "null", "-") //nolint:gosec // the test's own file
	cmd.Stderr = &said
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v: %s", err, said.String())
	}
	lit := false
	for line := range strings.Lines(said.String()) {
		_, rest, ok := strings.Cut(line, "pts_time:")
		_, mean, bright := strings.Cut(line, "mean:[")
		if !ok || !bright {
			continue
		}
		at, _ := strconv.ParseFloat(strings.Fields(rest)[0], 64)                   //nolint:errcheck // 0 fails the test
		y, _ := strconv.ParseFloat(strings.Trim(strings.Fields(mean)[0], "]"), 64) //nolint:errcheck // as above
		if now := y > 120; now != lit {
			if lit = now; lit {
				flashes = append(flashes, at)
			}
		}
	}
	pcm, err := exec.Command(bin, "-loglevel", "error", "-i", file, "-vn", "-ac", "1", "-ar", strconv.Itoa(testRate), "-f", "f32le", "-").Output() //nolint:gosec // as above
	if err != nil {
		t.Fatal(err)
	}
	last := -testRate
	for i := range len(pcm) / 4 {
		if v := math.Float32frombits(binary.LittleEndian.Uint32(pcm[4*i:])); v > 0.2 && i-last > testRate/2 {
			clicks, last = append(clicks, float64(i)/testRate), i
		}
	}
	return flashes, clicks
}

func webMStart(t *testing.T, size image.Point) (Take, time.Time) {
	t.Helper()
	ffmpegNeeded(t)
	start := time.Now()
	take, err := WebMStart(t.TempDir(), size, testRate, 60, 2_000_000, start)
	if err != nil {
		t.Fatal(err)
	}
	return take, start
}

// The flash and the click of each second are together in the file, with the encoder
// held up on the way: frames are dropped, and neither moves.
// A busy machine drops pictures, a flash with them, and never moves those it keeps.
func TestAWebMHasItsSoundInStep(t *testing.T) {
	take, start := webMStart(t, image.Pt(320, 180))
	w := take.End(takeRun(take, start, 6.5, nil))
	if w.Err != nil {
		t.Fatal(w.Err)
	}
	flashes, clicks := events(t, w.File)
	if len(flashes) < 2 || len(clicks) != 6 {
		t.Fatalf("flashes at %v, clicks at %v", flashes, clicks)
	}
	for _, flash := range flashes {
		off := math.Inf(1)
		for _, click := range clicks {
			if d := flash - click; math.Abs(d) < math.Abs(off) {
				off = d
			}
		}
		if off < -0.03 || off > 0.05 {
			t.Errorf("the flash at %.2f s is %.0f ms after its click", flash, off*1000)
		}
	}
	t.Logf("flashes %v\nclicks %v, %d frames, %d bytes", flashes, clicks, take.Frames(), w.Bytes)
}

// ffmpeg gone midway ends the take by itself, and what it had stays and plays.
func TestAWebMOutlivesItsEncoder(t *testing.T) {
	take, start := webMStart(t, image.Pt(160, 90))
	run := take.(*webM).run //nolint:errcheck,forcetypeassert // it is one
	at := takeRun(take, start, 4, func(i int) {
		if i == 400 {
			run.Stop()
		}
	})
	select {
	case <-take.Ended():
	case <-time.After(5 * time.Second):
		t.Fatal("the take goes on without its encoder")
	}
	w := take.End(at)
	if w.Err == nil || w.File == "" {
		t.Fatalf("it came out as %+v", w)
	}
	flashes, clicks := events(t, w.File)
	if len(flashes)+len(clicks) == 0 {
		t.Error("nothing of it plays")
	}
	t.Logf("%v; %d bytes, %v", w.Err, w.Bytes, w.Length)
}

// An encoder that cannot write its file says why, and leaves none.
func TestAWebMThatCannotBeWrittenSaysWhy(t *testing.T) {
	ffmpegNeeded(t)
	if _, err := WebMStart(filepath.Join(t.TempDir(), "none"), image.Pt(64, 64), testRate, 60, 1_000_000, time.Now()); err == nil {
		t.Error("a take in a directory that is not there")
	}
	was := ffmpeg.Program
	defer func() { ffmpeg.Program = was }()
	ffmpeg.Program = "no-such-program"
	dir := t.TempDir()
	if _, err := WebMStart(dir, image.Pt(64, 64), testRate, 60, 1_000_000, time.Now()); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("with no ffmpeg: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 0 { //nolint:errcheck // a pattern of the test's own
		t.Errorf("it left %v", left)
	}
}
