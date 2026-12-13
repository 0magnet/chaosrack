package shaderdraw

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/shader"
)

// sound is the rack's sound as textures, and the trail and history kept
// for the frames before this one.
type sound struct {
	made                         bool
	snd, spec, wave, trail, hist any
	sndPx, specPx, wavePx        []byte
	trailPx, histPx              []byte
	sndSize, specSize, waveSize  image.Point
	trailSize, histSize          image.Point
}

func (s *sound) make(gl GL) {
	s.sndSize = image.Pt(shader.SoundBins, 2)
	s.specSize = image.Pt(shader.SoundBins, 1)
	s.waveSize = image.Pt(shader.SoundBins, 1)
	s.trailSize = image.Pt(shader.TrailLength, 1)
	s.histSize = image.Pt(shader.TrailLength, shader.HistoryFrames)
	s.snd = gl.TextureNew(s.sndSize.X, s.sndSize.Y, false)
	s.spec = gl.TextureNew(s.specSize.X, s.specSize.Y, false)
	s.wave = gl.TextureNew(s.waveSize.X, s.waveSize.Y, false)
	s.trail = gl.TextureNew(s.trailSize.X, s.trailSize.Y, false)
	s.hist = gl.TextureNew(s.histSize.X, s.histSize.Y, false)
	s.sndPx = make([]byte, 4*s.sndSize.X*s.sndSize.Y)
	s.specPx = make([]byte, 4*s.specSize.X)
	s.wavePx = make([]byte, 4*s.waveSize.X)
	s.trailPx = make([]byte, 4*s.trailSize.X)
	s.histPx = make([]byte, 4*s.histSize.X*s.histSize.Y)
	s.made = true
}

func (s *sound) release(gl GL) {
	if !s.made {
		return
	}
	for _, t := range []any{s.snd, s.spec, s.wave, s.trail, s.hist} {
		gl.TextureDelete(t)
	}
	*s = sound{}
}

// byteOf is v, 0 to 1, as a byte.
func byteOf(v float64) byte {
	return byte(min(max(v, 0), 1)*255 + 0.5)
}

func at(xs []float32, i, n int) float64 {
	if len(xs) == 0 {
		return 0
	}
	return float64(xs[i*len(xs)/n])
}

// upload puts the frame's sound into the textures.
func (s *sound) upload(gl GL, snd *shader.Sound) {
	if !s.made {
		s.make(gl)
	}
	if snd == nil {
		snd = &shader.Sound{}
	}
	n := shader.SoundBins
	for i := range n {
		raw, wave := at(snd.Raw, i, n), at(snd.Wave, i, n)
		if len(snd.Wave) == 0 {
			wave = 0.5
		}
		s.sndPx[4*i] = byteOf(raw)
		s.sndPx[4*(n+i)] = byteOf(wave)
		s.sndPx[4*i+3], s.sndPx[4*(n+i)+3] = 255, 255
		s.specPx[4*i] = byteOf(raw)
		s.specPx[4*i+1] = byteOf(at(snd.Juiced, i, n))
		s.specPx[4*i+2] = byteOf(at(snd.Smooth, i, n))
		s.specPx[4*i+3] = byteOf(wave)
		s.wavePx[4*i] = byteOf(wave)
		s.wavePx[4*i+3] = 255
	}
	// The trail: one column more each frame, newest at x 0.
	copy(s.trailPx[4:], s.trailPx[:len(s.trailPx)-4])
	s.trailPx[0] = byteOf(snd.Level)
	s.trailPx[1] = byteOf(snd.Bands[0].Level)
	s.trailPx[2] = byteOf(snd.Bands[1].Level)
	s.trailPx[3] = byteOf(max(snd.Bands[2].Level, snd.Bands[3].Level))
	// The history: one row more each frame. GL's row 0 is the bottom, so
	// the newest goes at the end and the rest moves down.
	w := 4 * s.histSize.X
	copy(s.histPx, s.histPx[w:])
	row := s.histPx[len(s.histPx)-w:]
	for i := range s.histSize.X {
		v := byteOf(at(snd.Juiced, i, s.histSize.X))
		row[4*i], row[4*i+1], row[4*i+2], row[4*i+3] = v, v, v, 255
	}
	gl.TextureUpload(s.snd, s.sndSize.X, s.sndSize.Y, s.sndPx)
	gl.TextureUpload(s.spec, s.specSize.X, s.specSize.Y, s.specPx)
	gl.TextureUpload(s.wave, s.waveSize.X, s.waveSize.Y, s.wavePx)
	gl.TextureUpload(s.trail, s.trailSize.X, s.trailSize.Y, s.trailPx)
	gl.TextureUpload(s.hist, s.histSize.X, s.histSize.Y, s.histPx)
}

// texture is the sound texture t and its size.
func (s *sound) texture(t shader.Texture) (any, image.Point) {
	if !s.made {
		return nil, image.Point{}
	}
	switch t {
	case shader.TextureSound:
		return s.snd, s.sndSize
	case shader.TextureSpectrum:
		return s.spec, s.specSize
	case shader.TextureWave:
		return s.wave, s.waveSize
	case shader.TextureLevelTrail:
		return s.trail, s.trailSize
	case shader.TextureHistory:
		return s.hist, s.histSize
	}
	return nil, image.Point{}
}
