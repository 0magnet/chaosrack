package attractor

import (
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// SoundSurface is a SoundFigure that is a surface, for the page to draw with
// no Figure made of it.
type SoundSurface interface {
	SoundFigure
	// SurfaceNext is the surface dt seconds after the last. It is the
	// model's own, and good until the next.
	SurfaceNext(dt float64) *rasterview.Surface
}

// surfaceFigure is s as a Figure, framed to reach.
func surfaceFigure(s *rasterview.Surface, reach float64) Figure {
	return Figure{Kind: FigureLines, Surface: s, Points: [][3]float64{
		{reach, 0, 0}, {-reach, 0, 0}, {0, reach, 0}, {0, -reach, 0}, {0, 0, reach}, {0, 0, -reach},
	}}
}

// harmonyTorus is the Harmony Torus (pkg/harmony) at a panel's knobs.
type harmonyTorus struct{ *harmony.Torus }

func newHarmonyTorus() harmonyTorus { return harmonyTorus{harmony.NewTorus()} }

func (t harmonyTorus) Set(id string, v float32) bool {
	switch id {
	case "harmony-path":
		t.Path = float64(v)
	case "harmony-follow":
		t.Follow = float64(v)
	case "harmony-fat":
		t.Fat = float64(v)
	case "harmony-names":
		t.Names = v > 0.5
	default:
		return false
	}
	return true
}

func (t harmonyTorus) Hear(signals [4][]float32, rate int) {
	t.Listener.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (t harmonyTorus) SurfaceNext(dt float64) *rasterview.Surface {
	t.Advance(dt)
	return t.Surface()
}

func (t harmonyTorus) FigureNext(dt float64) Figure {
	return surfaceFigure(t.SurfaceNext(dt), t.Reach())
}

// songSphere is the Song Sphere (pkg/harmony) at a panel's knobs.
type songSphere struct{ *harmony.Sphere }

func newSongSphere() songSphere { return songSphere{harmony.NewSphere()} }

func (s songSphere) Set(id string, v float32) bool {
	switch id {
	case "songsphere-lag":
		s.Lag = float64(v)
	case "songsphere-wide":
		s.Wide = float64(v)
	case "songsphere-fade":
		s.Fade = float64(v)
	case "songsphere-keep":
		s.Keep = int(v + 0.5)
	case "songsphere-apart":
		s.Apart = float64(v)
	case "songsphere-follow":
		s.Follow = float64(v)
	default:
		return false
	}
	return true
}

func (s songSphere) Hear(signals [4][]float32, rate int) {
	s.Sphere.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (s songSphere) SurfaceNext(dt float64) *rasterview.Surface {
	s.Advance(dt)
	return s.Surface()
}

func (s songSphere) FigureNext(dt float64) Figure {
	return surfaceFigure(s.SurfaceNext(dt), s.Reach())
}
