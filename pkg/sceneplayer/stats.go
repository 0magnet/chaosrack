package sceneplayer

import (
	"maps"
	"time"
)

// Stats are how the player is doing, for a page or a test to read.
type Stats struct {
	// Frames, FPS, MedianMs and P99Ms are the frames drawn so far
	// (framestats).
	Frames   int     `json:"frames"`
	FPS      float64 `json:"fps"`
	MedianMs float64 `json:"median_ms"`
	P99Ms    float64 `json:"p99_ms"`
	// SceneTime is the time of the scene's moment shown last, In.T.
	SceneTime float64 `json:"scene_time"`
	// Title is the scene playing, and Index where it is in a playlist.
	Title string `json:"title"`
	Index int    `json:"index"`
	// AudioFrames are the frames of sound pulled, and AudioPeak the
	// loudest sample among them.
	AudioFrames int64   `json:"audio_frames"`
	AudioPeak   float32 `json:"audio_peak"`
	// Clock is "audio" while the sound pulled keeps time, "wall" when
	// nothing pulls it.
	Clock string `json:"clock"`
	// Transitions counts the transitions that started, by kind, the
	// playlist's crossfades among them.
	Transitions map[string]int `json:"transitions"`
	// SceneMs, FillMs, ModelMs and DrawMs are the milliseconds a second of
	// play has taken so far stepping the scenes, making the rack's sound,
	// recording the model's frames and drawing them.
	SceneMs float64 `json:"scene_ms_per_s"`
	FillMs  float64 `json:"fill_ms_per_s"`
	ModelMs float64 `json:"model_ms_per_s"`
	DrawMs  float64 `json:"draw_ms_per_s"`
	// Error is what stopped the player, if anything did.
	Error string `json:"error,omitempty"`
}

// Stats is how the player is doing now.
func (p *Player) Stats() Stats {
	p.mu.Lock()
	s := Stats{AudioFrames: p.clock.pulls, AudioPeak: p.clock.peak, Clock: "wall"}
	if p.clock.audio {
		s.Clock = "audio"
	}
	if p.err != nil {
		s.Error = p.err.Error()
	}
	played := float64(p.clock.last) / float64(p.rate)
	p.mu.Unlock()
	p.statsMu.Lock()
	defer p.statsMu.Unlock()
	rep := p.frames.Report("sceneplayer")
	s.Frames, s.FPS, s.MedianMs, s.P99Ms = rep.Frames, rep.FPS, rep.MedianMs, rep.P99Ms
	s.SceneTime, s.Title, s.Index, s.Transitions = p.sceneTime, p.title, p.index, maps.Clone(p.begun)
	if played > 0 {
		per := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 / played }
		s.SceneMs, s.FillMs, s.ModelMs, s.DrawMs = per(p.spent.scene), per(p.spent.fill), per(p.spent.model), per(p.spent.draw)
	}
	return s
}

// spent is the time the player's work has taken so far, under statsMu.
type spent struct {
	scene time.Duration // stepping the scenes: their frames, sound and hearing
	fill  time.Duration // the rack's own sound
	model time.Duration // the rack's model frames (SceneFrame)
	draw  time.Duration // the GL passes
}

// spentAdd adds d to *at.
func (p *Player) spentAdd(at *time.Duration, d time.Duration) {
	p.statsMu.Lock()
	*at += d
	p.statsMu.Unlock()
}
