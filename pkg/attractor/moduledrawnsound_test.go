package attractor

import (
	"image/color"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/drawnsound"
	"github.com/0magnet/chaosrack/pkg/keysynth"

	sg "github.com/0magnet/audioprism-go/pkg/spectrogram"
)

// drawnSoundTurned is the player with the module at its rests but for turned, by id.
func drawnSoundTurned(numbers map[string]float64, choices map[string]string, c keysynth.Clock) drawnsound.Settings {
	return DrawnSoundSettings(func(id string) float64 {
		if v, ok := numbers[id]; ok {
			return v
		}
		return moduleDrawnSound.control(id).Def
	}, func(id string) string {
		if v, ok := choices[id]; ok {
			return v
		}
		return moduleDrawnSound.control(id).SelectDef
	}, c)
}

func TestDrawnSoundRests(t *testing.T) {
	s := drawnSoundTurned(nil, nil, keysynth.Clock{BPM: 120, PerBar: 4})
	if s.Motion != drawnsound.MotionOff || DrawnSoundPlays(moduleDrawnSound.control(DrawnSoundPlay).SelectDef) {
		t.Error("it plays as the rack opens")
	}
	if s.Seconds != 10 || math.Abs(s.Low-55) > 0.01 || math.Abs(s.High-7040) > 0.5 || s.Hertz {
		t.Errorf("at rest it is %+v", s)
	}
}

func TestDrawnSoundKeepsTheClocksTime(t *testing.T) {
	c := keysynth.Clock{BPM: 120, PerBar: 4, Beats: 7, Running: true}
	at := map[string]string{DrawnSoundPlay: drawnSoundBeat}
	for _, step := range []struct{ time, seconds float64 }{{1, 8}, {0.3, 2}, {0.7, 4}, {-1, 0.5}, {2, 128}} {
		if s := drawnSoundTurned(map[string]float64{drawnSoundTime: step.time}, at, c); math.Abs(s.Seconds-step.seconds) > 1e-9 {
			t.Errorf("TIME at %v is a pass of %v s, not %v", step.time, s.Seconds, step.seconds)
		}
	}
	// Seven beats are three and a half seconds: seven eighths of a pass of four.
	if to, move := DrawnSoundOnBeat(drawnSoundBeat, 4, 0.2, c); !move || math.Abs(to-0.875) > 1e-9 {
		t.Errorf("it goes to %v, %v", to, move)
	}
	if _, move := DrawnSoundOnBeat(drawnSoundBeat, 4, 0.876, c); move {
		t.Error("it is moved where it keeps time")
	}
	if _, move := DrawnSoundOnBeat("scan", 4, 0.2, c); move {
		t.Error("a scan is moved to the beat")
	}
}

// drawnSoundPicture is a picture to know again: a disc, a slope and three bars.
func drawnSoundPicture(wide, high int) *drawnsound.Score {
	s := &drawnsound.Score{Wide: wide, High: high, Levels: make([]byte, wide*high)}
	for x := range wide {
		for y := range high {
			u, v := float64(x)/float64(wide), float64(y)/float64(high)
			level := 0.
			switch {
			case math.Hypot((u-0.25)*1.3, v-0.6) < 0.2:
				level = 1
			case math.Abs(v-0.1-0.8*(u-0.5)/0.3) < 0.03 && u > 0.5 && u < 0.8:
				level = 0.8
			case u > 0.85 && u < 0.97 && int(v*8)%2 == 1:
				level = 0.7
			}
			s.Levels[x*high+y] = byte(255 * level)
		}
	}
	return s
}

// The rack's own Spectrogram of the sound is the picture again, the better the louder it
// is played: the Spectrogram has a floor, and tones close by beat, which it draws as grain.
func TestTheSpectrogramOfADrawnSoundIsThePicture(t *testing.T) {
	picture := drawnSoundPicture(300, 200)
	for _, at := range []struct {
		level float64
		size  float32 // the Spectrogram's DFT, 1024 or 2048
		least float64
	}{{30, 4, 0.7}, {60, 4, 0.8}, {100, 4, 0.88}, {100, 5, 0.9}} {
		like, mirrored := drawnSoundSeen(picture, at.level, at.size)
		t.Logf("LEVEL %v, DFT %v: a correlation of %.3f, and of %.3f with the mirrored picture", at.level, 1<<(6+int(at.size)), like, mirrored)
		if like < at.least || math.Abs(mirrored) > 0.1 {
			t.Errorf("the spectrogram is not the picture")
		}
	}
}

// drawnSoundSeen is how like picture the Spectrogram of its sound is, and how like the
// picture mirrored.
func drawnSoundSeen(picture *drawnsound.Score, level float64, size float32) (like, mirrored float64) {
	const seconds, rate = 6, 48000
	set := drawnSoundTurned(map[string]float64{drawnSoundTime: math.Log10(seconds), drawnSoundLevel: level},
		map[string]string{DrawnSoundPlay: "scan", drawnSoundRows: drawnSoundHertz}, keysynth.Clock{})
	set.Low, set.High = 500, 10000
	p := drawnsound.NewPlayer(rate)
	p.Hear(picture.Heard(drawnsound.Ink{Floor: 0.15}))
	p.Set(&set)
	sound := make([]float32, seconds*rate)
	p.Next(sound)

	ctl := NewSpectroControls()
	ctl.Set("spect-dft", size)
	ctl.Apply()
	defer NewSpectroControls().Apply() // the settings are the library's own
	feed := SpectroFeed{Rate: rate}
	feed.Reset(SpectroSize())
	gray := func(mag float64) color.Color {
		return color.Gray{Y: uint8(255 * sg.Normalize(spectMagnitude(mag), spectMagMin(), spectMagMax()))} //nolint:gosec // 0 to 255
	}
	var columns [][]byte
	for at := 0; at < len(sound); at += 4096 {
		feed.Add(sound[at:min(at+4096, len(sound))], rate)
		feed.Step(ctl, gray)
		columns = append(columns, feed.queue...)
		feed.queue = nil
	}
	hertz := float64(rate) / float64(SpectroSize())
	var drawn, back, seen []float64
	for i, col := range columns {
		x := int((float64(i) + 0.5) / float64(len(columns)) * float64(picture.Wide))
		for y := range ctl.Rows() {
			up := (float64(y)*hertz - set.Low) / (set.High - set.Low)
			if up <= 0.01 || up >= 0.99 {
				continue
			}
			row := int(up * float64(picture.High))
			drawn = append(drawn, float64(picture.Levels[x*picture.High+row]))
			back = append(back, float64(picture.Levels[(picture.Wide-1-x)*picture.High+row]))
			seen = append(seen, float64(col[4*y]))
		}
	}
	return correlated(drawn, seen), correlated(back, seen)
}

// correlated is Pearson's correlation of a and b.
func correlated(a, b []float64) float64 {
	var ma, mb float64
	for i := range a {
		ma, mb = ma+a[i]/float64(len(a)), mb+b[i]/float64(len(b))
	}
	var ab, aa, bb float64
	for i := range a {
		ab, aa, bb = ab+(a[i]-ma)*(b[i]-mb), aa+(a[i]-ma)*(a[i]-ma), bb+(b[i]-mb)*(b[i]-mb)
	}
	return ab / math.Sqrt(aa*bb)
}
