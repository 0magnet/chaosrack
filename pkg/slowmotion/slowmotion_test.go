package slowmotion

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

const (
	testW = 64
	testH = 36
)

// disc is a frame with a disc of radius r, a share of the height, at x, y, as
// bright as light, at frame i of sixty a second.
func disc(i int, x, y, r, light float64) Frame {
	f := Frame{Px: make([]byte, 3*testW*testH), W: testW, H: testH, At: float64(i) / 60, LevelDB: -12, Camera: 1}
	for k := range testW * testH {
		px, py := float64(k%testW)+0.5, float64(k/testW)+0.5
		// A soft edge, as a drawn line's, so a small step shows.
		inside := min(max(r*testH-math.Hypot(px-x*testW, py-y*testH)+0.5, 0), 1)
		for c := range 3 {
			f.Px[3*k+c] = byte(255 * light * inside)
		}
	}
	return f
}

// moment is 60 frames of a disc that drifts, each changed by change.
func moment(change func(i int, f *Frame, at func(x, y, r, light float64))) []Measured {
	frames := make([]Frame, 60)
	for i := range frames {
		x := 0.4 + float64(i)/300
		frames[i] = disc(i, x, 0.5, 0.3, 0.8)
		if change != nil {
			camera, t := frames[i].Camera, frames[i].At
			change(i, &frames[i], func(x, y, r, light float64) {
				frames[i] = disc(i, x, y, r, light)
				frames[i].Camera, frames[i].At = camera, t
			})
		}
	}
	return Measure(frames, true)
}

func kinds(found []Finding) []string {
	out := []string{}
	for _, f := range found {
		out = append(out, f.Kind)
	}
	return out
}

func TestTheCriticNamesWhatIsWrong(t *testing.T) {
	noise := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // not a secret
	rough := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // not a secret
	quiet := Told{SoundFrom: -1}
	for _, c := range []struct {
		name   string
		told   Told
		change func(i int, f *Frame, at func(x, y, r, light float64))
		want   []string
	}{
		{"a disc that drifts", quiet, nil, nil},
		{"the figure's own size", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			at(0.5, 0.5, 0.1+0.3*float64(i)/60, 0.8)
		}, nil},
		{"the view closing in", quiet, func(i int, f *Frame, _ func(x, y, r, light float64)) {
			f.Camera = 1 + max(0, float64(i-20))/20
		}, []string{KindZoom}},
		{"the Zoom turned", Told{SoundFrom: -1, Sized: []float64{0.3}}, func(i int, f *Frame, _ func(x, y, r, light float64)) {
			f.Camera = 1 + max(0, float64(i-20))/40
		}, nil},
		{"one step back", quiet, func(i int, f *Frame, _ func(x, y, r, light float64)) {
			if i > 30 {
				f.Camera = 0.5
			}
		}, []string{KindStepBack}},
		{"a step back and in again", quiet, func(i int, f *Frame, _ func(x, y, r, light float64)) {
			if i > 30 && i < 45 {
				f.Camera = 0.5
			}
		}, []string{KindZoom, KindZoom}},
		{"a jump", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			if i > 30 {
				at(0.7+float64(i-30)/300, 0.5, 0.3, 0.8)
			}
		}, []string{KindJump}},
		{"a jump on a note", Told{SoundFrom: -1, Struck: []float64{0.5}}, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			if i > 30 {
				at(0.7+float64(i-30)/300, 0.5, 0.3, 0.8)
			}
		}, nil},
		{"three blank frames", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			if i >= 30 && i < 33 {
				at(0.5, 0.5, 0, 0)
			}
		}, []string{KindBlank}},
		{"a figure gone with its sound", quiet, func(i int, f *Frame, at func(x, y, r, light float64)) {
			if i >= 30 {
				at(0.5, 0.5, 0, 0)
				f.LevelDB = -70
			}
		}, nil},
		{"white frames", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			if i >= 30 && i < 34 {
				at(0.5, 0.5, 2, 1)
			}
		}, []string{KindWhite}},
		{"a flicker", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			at(0.5, 0.5, 0.3, 0.6+0.2*float64(i%2))
		}, []string{KindFlicker}},
		{"a rough flicker", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			// As Three-Scroll's trail: near the frame before last, not on it.
			at(0.5, 0.5, 0.3, 0.6+0.12*float64(i%2)+0.03*rough.Float64())
		}, []string{KindFlicker}},
		{"a brightness at random", quiet, func(_ int, _ *Frame, at func(x, y, r, light float64)) {
			at(0.5, 0.5, 0.3, 0.4+0.5*noise.Float64())
		}, nil},
		{"two frames missed", quiet, func(i int, f *Frame, _ func(x, y, r, light float64)) {
			if i >= 30 {
				f.At += 2.0 / 60
			}
		}, []string{KindMissed}},
		{"a frame drawn twice", quiet, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			x := 0.2 + float64(i)/100
			if i == 30 {
				x -= 0.01
			}
			at(x, 0.5, 0.3, 0.8)
		}, []string{KindRepeated}},
		{"a picture that a sound changes and holds", Told{SoundFrom: 0.2, Struck: []float64{0.2}}, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			at(0.4+0.2*float64(min(i/13, 1)), 0.5, 0.3, 0.8-0.02*max(0, float64(i-40)))
		}, nil},
		{"a picture late to its sound", Told{SoundFrom: 0.2}, func(i int, _ *Frame, at func(x, y, r, light float64)) {
			at(0.4+max(0, float64(i-24))/100, 0.5, 0.3, 0.8)
		}, []string{KindTrail}},
	} {
		got := Critic(moment(c.change), c.told)
		if c.want == nil {
			c.want = []string{}
		}
		if !slices.Equal(kinds(got), c.want) {
			t.Errorf("%s: found %v, want %v: %+v", c.name, kinds(got), c.want, got)
		}
	}
}

func TestChooseShowsTheChange(t *testing.T) {
	ms := moment(func(i int, _ *Frame, at func(x, y, r, light float64)) {
		if i > 41 {
			at(0.75, 0.5, 0.3, 0.8)
		}
	})
	got := Choose(ms, Critic(ms, Told{SoundFrom: -1}), 12)
	if len(got) != 12 || !slices.IsSorted(got) || got[0] != 0 || got[11] != 59 {
		t.Fatalf("chose %v", got)
	}
	if !slices.Contains(got, 41) || !slices.Contains(got, 42) {
		t.Errorf("the jump into frame 42 is not among %v", got)
	}
}
