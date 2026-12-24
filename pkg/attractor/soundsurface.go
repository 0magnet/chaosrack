package attractor

import (
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/soundtube"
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
type harmonyTorus struct {
	*harmony.Torus
	*beamLook
	hand *torusHand
}

func newHarmonyTorus() harmonyTorus {
	return harmonyTorus{harmony.NewTorus(), &beamLook{}, &torusHand{}}
}

func (t harmonyTorus) Set(id string, v float32) bool {
	switch id {
	case "harmony-path":
		t.Path = float64(v)
	case "harmony-follow":
		t.Follow = float64(v)
	case "harmony-fat":
		t.Fat = float64(v)
	case "harmony-look":
		t.solid = v > 0.5
		t.Beamed = !t.solid
	case "harmony-names":
		t.Names = v > 0.5
	case "harmony-chord":
		t.Helper.Notes = [3]int{0, 3, 4}[min(max(int(v+0.5), 0), 2)]
	case "harmony-key":
		t.Helper.Scale.Tonic = min(max(int(v+0.5), 0), harmony.Classes-1)
	case "harmony-scale":
		t.Helper.Scale.Minor = v > 0.5
	case "harmony-play":
		t.Helper.Walk = v > 0.5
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
	return t.figureNext(t, dt)
}

// songSphere is the Song Sphere (pkg/harmony) at a panel's knobs.
type songSphere struct {
	*harmony.Sphere
	*beamLook
}

func newSongSphere() songSphere { return songSphere{harmony.NewSphere(), &beamLook{}} }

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
	case "songsphere-look":
		s.solid = v > 0.5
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
	return s.figureNext(s, dt)
}

// soundTube is the Sound Tube (pkg/soundtube) at a panel's knobs.
type soundTube struct {
	*soundtube.Tube
	*beamLook
}

func newSoundTube() soundTube { return soundTube{soundtube.New(), &beamLook{}} }

func (t soundTube) Set(id string, v float32) bool {
	x := float64(v)
	switch id {
	case "soundtube-win":
		t.Path.Turns = x
	case "soundtube-round":
		t.Path.Round = x
	case "soundtube-thick":
		t.Thick = x
	case "soundtube-loud":
		t.Loud = x
	case "soundtube-turn":
		t.Path.Spin = x
	case "soundtube-look":
		t.solid = v > 0.5
		t.Beamed = !t.solid
	default:
		return false
	}
	return true
}

func (t soundTube) SurfaceNext(dt float64) *rasterview.Surface { return t.Next(dt) }

func (t soundTube) FigureNext(dt float64) Figure { return t.figureNext(t, dt) }

// Press does nothing: the tube is the sound, and has no notes of its own.
func (soundTube) Press([]int, []int) {}

// SoundsFour reports whether a model draws the MOD rows as well as the RACK
// ones.
func SoundsFour(key string) bool { return key == "quad" || key == "soundtube" }

// SeenFrom is the side the torus is seen from, for its names.
func (t harmonyTorus) SeenFrom(v beampath.View) { t.View = v }

// SeenFrom is the side the sphere is seen from, for its outline.
func (s songSphere) SeenFrom(v beampath.View) { s.View = v }
