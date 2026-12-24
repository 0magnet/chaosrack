package rackmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/slowmotion"
)

// loudSoftLoud is a chord struck hard, softly and hard again.
func loudSoftLoud() []NoteSent {
	var out []NoteSent
	for i, vel := range []int{120, 20, 120} {
		for _, key := range []int{48, 55, 64} {
			at, held := 200+1100*float64(i), 900.0
			out = append(out, NoteSent{Note: key, Velocity: vel, StartMS: &at, DurationMS: &held})
		}
	}
	return out
}

// The view stands still whatever the sound does, with no knob turned: it may
// stand back in one step for a figure that stays outside it, and once
// (attractor.SoundFrame). Commit 31582668 had it follow the loudness.
func TestTheViewIsNotMovedByTheSound(t *testing.T) {
	offlineForTest(t)
	for _, model := range []string{"xy", "takens", "stereo", "polar", "spectrogram", "recurrence", "quad", "lorenz", "rossler", "clifford", "lissajou", "torus", "graphicartist", "hopalong"} {
		t.Run(model, func(t *testing.T) {
			t.Parallel()
			rep, sheet, err := SlowMotion(t.Context(), SlowMotionArgs{Model: model, Notes: loudSoftLoud(), DurationMS: 3500, FPS: 20, Width: 160, Height: 90})
			if err != nil {
				t.Fatal(err)
			}
			if rep.CameraFrom <= 0 || rep.Drawn != 70 || len(sheet) == 0 {
				t.Fatalf("camera %v, %d frames, a sheet of %d bytes", rep.CameraFrom, rep.Drawn, len(sheet))
			}
			back := 0
			for _, f := range rep.Findings {
				switch f.Kind {
				case slowmotion.KindZoom:
					t.Errorf("%s", f.Said)
				case slowmotion.KindStepBack:
					back++
				}
			}
			if back > 1 {
				t.Errorf("the view stood back %d times: %q", back, rep.Critic)
			}
		})
	}
}

// A Zoom turned by hand is no fault, and is in the numbers.
func TestSlowMotionOfAZoomTurned(t *testing.T) {
	offlineForTest(t)
	cs, _ := connect(t)
	rep := reportRead(t, call(t, cs, "slow_motion", map[string]any{"model": "torus", "duration_ms": 600, "fps": 30, "width": 160, "height": 90,
		"controls": []any{map[string]any{"id": "camera-zoom", "value": 40, "at_ms": 300}}}))
	if len(rep.rep["findings"].([]any)) != 0 || num(rep.rep["camera_to"]) < 1.2*num(rep.rep["camera_from"]) {
		t.Errorf("found %v, camera %v to %v", rep.rep["findings"], rep.rep["camera_from"], rep.rep["camera_to"])
	}
	if len(rep.rep["rows"].([]any)) != 18 || len(rep.pics) != 1 {
		t.Errorf("%d rows, %d pictures", len(rep.rep["rows"].([]any)), len(rep.pics))
	}
}

// slowPage is a page whose slow motion is a disc of light on a sheet, its
// frames 60 a second but for three missed.
type slowPage struct {
	*playPage
	started time.Time
}

func (p *slowPage) SlowMotionStart(float64, int, int) error {
	p.started = time.Now()
	return nil
}

func (p *slowPage) SlowMotionStop() (racklink.SlowMotion, error) {
	s := racklink.SlowMotion{Columns: 8, W: 30, H: 18, PitchW: 32, PitchH: 32}
	img := image.NewRGBA(image.Rect(0, 0, 256, 32*20))
	from := p.started.Sub(p.born).Seconds()
	for i := range 90 {
		at := float64(i) / 60
		if i >= 60 {
			at += 3.0 / 60
		}
		s.MS, s.Audio, s.Camera = append(s.MS, 5000+1000*at), append(s.Audio, 100+from+at), append(s.Camera, 1)
		for k := range 8 {
			img.Set(i%8*32+10+k+i/20, i/8*32+9, color.White)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return s, err
	}
	s.Sheet = "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	return s, nil
}

func TestSlowMotionOfAPage(t *testing.T) {
	cs := connectPage(t, &slowPage{playPage: &playPage{born: time.Now()}})
	rep := reportRead(t, call(t, cs, "slow_motion", map[string]any{"duration_ms": 1200}))
	found := rep.rep["findings"].([]any)
	if rep.rep["clock"] != "audio" || len(found) != 1 || found[0].(map[string]any)["kind"] != "missed" || num(found[0].(map[string]any)["by"]) != 3 {
		t.Errorf("clock %v, found %v", rep.rep["clock"], found)
	}
	res := call(t, cs, "slow_motion", map[string]any{"model": "lorenz"})
	if !res.IsError {
		t.Error("a page took a model")
	}
}

func TestCallOnceWritesTheAnswer(t *testing.T) {
	offlineForTest(t)
	dir := filepath.Join(t.TempDir(), "look")
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	serve := func(ctx context.Context, tr mcp.Transport) error { return ServerNew(r).Run(ctx, tr) }
	var out strings.Builder
	err = CallOnce(t.Context(), serve, "slow_motion", "-", dir, strings.NewReader(`{"model":"torus","duration_ms":200,"fps":20}`), &out)
	if err != nil {
		t.Fatal(err)
	}
	file, said, _ := strings.Cut(out.String(), "\n")
	if b, err := os.ReadFile(file); err != nil || !bytes.HasPrefix(b, []byte("\x89PNG")) || !strings.Contains(said, `"critic"`) { //nolint:gosec // the test's own file
		t.Errorf("wrote %q (%v), said %q", file, err, said)
	}
	if err := CallOnce(t.Context(), serve, "slow_motion", `{"model":"none"}`, dir, nil, &out); err == nil {
		t.Error("a model there is none of is no error")
	}
}
