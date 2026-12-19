package sceneplayer

import (
	"context"
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// produce steps the scenes up to a little past what the clock has reached:
// their frames into moments, and their sound, with the rack's, into what
// AudioOut hands out. A scene that fell far behind, as after a hidden tab,
// carries on from now.
func (p *Player) produce(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.started || p.cur == nil || p.err != nil {
		return p.err
	}
	now := time.Now()
	if behind := p.clock.heard(now, p.rate) - p.made; behind > int64(catchUp*float64(p.rate)) {
		p.shift(behind)
	}
	target := p.clock.ahead(now, p.rate)
	for p.made < target {
		n := int(min(target-p.made, int64(p.chunk)))
		if pl := p.list; pl != nil {
			if p.tail == nil && pl.next != nil && p.made >= pl.switchAt {
				if err := p.listSwitch(ctx); err != nil {
					return err
				}
			}
			if p.tail == nil && pl.switchAt > p.made {
				n = int(min(int64(n), pl.switchAt-p.made))
			}
		}
		if err := p.step(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

// shift moves the scenes' clock, and the playlist's with it, delta samples
// later.
func (p *Player) shift(delta int64) {
	p.made += delta
	d := float64(delta) / float64(p.rate)
	for _, v := range []*voice{p.cur, p.tail} {
		if v != nil {
			v.start += delta
			v.fadeIn += d
			v.fadeOut += d
		}
	}
	if p.list != nil {
		p.list.switchAt += delta
	}
	p.moments = nil
}

// step makes n samples: the scene's next moment, the scene a crossfade
// leaves stepped for its sound, the rack's capture fed with what the
// scenes play, and the rack's own sound.
func (p *Player) step(ctx context.Context, n int) error {
	at := p.made
	began := time.Now()
	m, err := p.cur.cond.Step(ctx, nil, nil, n)
	if err != nil {
		return err
	}
	if i := scene.ShownLayer(m.Out.Layers); i >= 0 {
		if l := m.Out.Layers[i].Listen; l != "" {
			p.cur.listen = l
		}
	}
	l, r := make([]float32, n), make([]float32, n)
	heardL, heardR := make([]float32, n), make([]float32, n)
	p.voiceMix(p.cur, m, at, l, r, heardL, heardR)
	if t := p.tail; t != nil {
		tm, err := t.cond.Step(ctx, nil, nil, n)
		if err != nil {
			return err
		}
		p.voiceMix(t, tm, at, l, r, heardL, heardR)
		if float64(at+int64(n))/float64(p.rate) >= t.fadeOut+p.list.fade {
			p.tail = nil
		}
	}
	p.capMu.Lock()
	writes := make([]func([]float32) error, 0, len(p.capWrites))
	for _, w := range p.capWrites {
		writes = append(writes, w)
	}
	p.capMu.Unlock()
	if len(writes) > 0 {
		frames := make([]float32, 2*n)
		for i := range n {
			frames[2*i], frames[2*i+1] = heardL[i], heardR[i]
		}
		for _, write := range writes {
			_ = write(frames) //nolint:errcheck // the capture's write never fails
		}
	}
	spkL, spkR := make([]float32, n), make([]float32, n)
	filled := time.Now()
	// Each layer's rack plays its models' own sound, mixed as render mixes
	// them.
	bufL, bufR := make([]float32, n), make([]float32, n)
	for _, lr := range p.racksAll() {
		clear(bufL)
		clear(bufR)
		lr.rack.Fill(bufL, bufR)
		for i := range n {
			spkL[i] += bufL[i]
			spkR[i] += bufR[i]
		}
	}
	p.spentAdd(&p.spent.scene, filled.Sub(began))
	p.spentAdd(&p.spent.fill, time.Since(filled))
	if p.clock.audio {
		for i := range n {
			p.out = append(p.out, clip(l[i]+spkL[i]), clip(r[i]+spkR[i]))
		}
	}
	if err := p.cur.images.Load(m.Out); err != nil {
		p.warn(err.Error())
	}
	mo := moment{at: at, in: m.In, out: m.Out, begin: p.cur.pending, images: p.cur.images}
	p.cur.pending = nil
	p.moments = append(p.moments, mo)
	p.made += int64(n)
	return nil
}

// voiceMix adds v's own sound in m, its track and its synth, to l and r at
// its gain in a playlist, and what its shown layer listens to to the
// rack's hearing.
func (p *Player) voiceMix(v *voice, m scene.Moment, at int64, l, r, heardL, heardR []float32) {
	t, okT := m.Heard[scenekit.SoundTrack]
	y, okY := m.Heard[scenekit.SoundSynth]
	listen, okL := m.Heard[v.listen]
	if v.listen == scenekit.SoundMix || !okL {
		listen, okL = m.Mix, true
	}
	fade := 0.0
	if p.list != nil {
		fade = p.list.fade
	}
	for i := range l {
		g := float32(1)
		if !math.IsInf(v.fadeIn, -1) || !math.IsInf(v.fadeOut, 1) {
			g = float32(scene.SetVoiceGain(float64(at+int64(i))/float64(p.rate), v.fadeIn, v.fadeOut, fade))
		}
		var a, b float32
		if okT && i < len(t[0]) {
			a, b = a+t[0][i], b+t[1][i]
		}
		if okY && i < len(y[0]) {
			a, b = a+y[0][i], b+y[1][i]
		}
		l[i] += g * a
		r[i] += g * b
		if okL && i < len(listen[0]) {
			heardL[i] += g * listen[0][i]
			heardR[i] += g * listen[1][i]
		}
	}
}

// clip holds a sample to -1 .. 1.
func clip(v float32) float32 { return max(-1, min(1, v)) }
