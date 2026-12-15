package shader

import (
	"math"
	"strings"
)

// The sizes of the sound textures.
const (
	SoundBins     = 512 // soundTexture's and soundSpectrum's width
	TrailLength   = 256 // soundLevelTrail's width, and soundHistory's
	HistoryFrames = 128 // soundHistory's height
)

// SoundBand is one band's measures, or the whole sound's.
type SoundBand struct {
	Level, Hits, Presence, Time float64
}

// Sound is what the rack hears, as the sound uniforms read it.
type Sound struct {
	SoundBand
	// Bands are bass, mid, mid-high and high (soundBands).
	Bands      [4]SoundBand
	CurvedTime float64
	Fade       float64
	Intensity  float64

	BeatTime       float64
	BeatTwitch     float64
	BeatToggle     float64
	BeatRandom     float64
	BPM            float64
	BeatConfidence float64
	BeatOn         float64

	// Raw, Juiced and Smooth are the spectrum, 0 to 1, and Wave the
	// waveform, 0 to 1 with 0.5 silence, each SoundBins long.
	Raw, Juiced, Smooth, Wave []float32
}

// Frame is everything a frame's uniforms are set from.
type Frame struct {
	Time, TimeDelta float64
	Index           int
	Date            [4]float64
	Mouse           [4]float64
	SampleRate      float64
	Sound           *Sound
	// Values are the controls' values, by the program's Controls.
	Values []Value
	// CameraOn is whether the camera is there to read (rackCamera).
	CameraOn bool
	// Extras are the extras' values, by the program's Extras; one past
	// its end keeps its default.
	Extras [][4]float32
}

// BeatWaves are beatSin and beatTri: 0 to 1 sines and triangles over 1,
// 2, 4 and 8 beats, 1 on the beat.
func (f *Frame) BeatWaves() (sn, tr [4]float32) {
	bt := 0.0
	if f.Sound != nil {
		bt = f.Sound.BeatTime
	}
	for i, n := range []float64{1, 2, 4, 8} {
		ph := bt/n - math.Floor(bt/n)
		sn[i] = float32(0.5 + 0.5*math.Cos(2*math.Pi*ph))
		tr[i] = float32(math.Abs(2*ph - 1))
	}
	return sn, tr
}

// SSFGlobals are the frame's numbers by the names SSF's script.js reads
// them by (https://app.synesthesia.live/docs/ssf/script.html): TIME,
// FRAMECOUNT and the audio uniforms.
func (f *Frame) SSFGlobals(each func(name string, v float64)) {
	each("TIME", f.Time)
	each("FRAMECOUNT", float64(f.Index))
	syn := map[string]string{}
	for _, u := range Uniforms {
		if u.Type == "float" && strings.HasPrefix(u.Synesthesia, "syn_") && !strings.ContainsAny(u.Synesthesia, ", ") {
			syn[u.Name] = u.Synesthesia
		}
	}
	f.FloatUniforms(func(name string, v float64) {
		if s, ok := syn[name]; ok {
			each(s, v)
		}
	})
	sn, tr := f.BeatWaves()
	for i, s := range []string{"", "2", "4", "8"} {
		each("syn_BPMSin"+s, float64(sn[i]))
		each("syn_BPMTri"+s, float64(tr[i]))
	}
	each("syn_MediaType", 0)
}

// FloatUniforms are the frame's float uniforms by name.
func (f *Frame) FloatUniforms(each func(name string, v float64)) {
	each("rackTime", f.Time)
	each("rackTimeDelta", f.TimeDelta)
	each("rackSampleRate", f.SampleRate)
	s := f.Sound
	if s == nil {
		s = &Sound{}
	}
	each("soundLevel", s.Level)
	each("soundHits", s.Hits)
	each("soundPresence", s.Presence)
	each("soundTime", s.Time)
	for i, b := range soundBands {
		each("sound"+b+"Level", s.Bands[i].Level)
		each("sound"+b+"Hits", s.Bands[i].Hits)
		each("sound"+b+"Presence", s.Bands[i].Presence)
		each("sound"+b+"Time", s.Bands[i].Time)
	}
	each("soundCurvedTime", s.CurvedTime)
	each("soundFade", s.Fade)
	each("soundIntensity", s.Intensity)
	each("beatTime", s.BeatTime)
	each("beatPhase", s.BeatTime-floor(s.BeatTime))
	each("beatBar", s.BeatTime/4-floor(s.BeatTime/4))
	each("beatTwitch", s.BeatTwitch)
	each("beatBPM", s.BPM)
	each("beatConfidence", s.BeatConfidence)
	each("beatOn", s.BeatOn)
	each("beatToggle", s.BeatToggle)
	each("beatRandom", s.BeatRandom)
	if f.CameraOn {
		each("rackCameraOn", 1)
	} else {
		each("rackCameraOn", 0)
	}
}

func floor(x float64) float64 {
	i := float64(int64(x))
	if i > x {
		i--
	}
	return i
}
