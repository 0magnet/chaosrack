// Package framestats records when a front end drew its frames and reports
// the intervals between them, the same way for every front end, so the
// native panel previews can be compared with each other and with
// audioprism-go's knob grid, whose pkg/framestats this measures like.
package framestats

import (
	"encoding/json"
	"slices"
	"time"
)

// Warmup is how long after the first frame a benchmark waits before it
// records: the first frames include start-up work no later frame repeats.
const Warmup = time.Second

// Recorder holds the frame times. The zero value is ready.
type Recorder struct {
	first     time.Time
	last      time.Time
	intervals []float64
}

// Frame records a frame drawn at now.
func (r *Recorder) Frame(now time.Time) {
	if r.first.IsZero() {
		r.first = now
	}
	if now.Sub(r.first) < Warmup {
		return
	}
	if !r.last.IsZero() {
		r.intervals = append(r.intervals, float64(now.Sub(r.last))/float64(time.Millisecond))
	}
	r.last = now
}

// Done reports whether seconds of frames past the warmup are recorded.
func (r *Recorder) Done(now time.Time, seconds float64) bool {
	return !r.first.IsZero() && now.Sub(r.first) >= Warmup+time.Duration(seconds*float64(time.Second))
}

// Report is what a benchmark run prints, as one JSON line.
type Report struct {
	Frontend string  `json:"frontend"`
	Frames   int     `json:"frames"`
	FPS      float64 `json:"fps"`
	MedianMs float64 `json:"median_ms"`
	P99Ms    float64 `json:"p99_ms"`
	MaxMs    float64 `json:"max_ms"`
	// Late counts the intervals over 1.5 times the median: frames missed.
	Late int `json:"late"`
}

// Report summarizes the frames recorded so far.
func (r *Recorder) Report(frontend string) Report {
	rep := Report{Frontend: frontend, Frames: len(r.intervals)}
	if len(r.intervals) == 0 {
		return rep
	}
	sorted := slices.Clone(r.intervals)
	slices.Sort(sorted)
	total := 0.0
	for _, v := range sorted {
		total += v
	}
	rep.FPS = float64(len(sorted)) / total * 1000
	rep.MedianMs = sorted[len(sorted)/2]
	rep.P99Ms = sorted[len(sorted)*99/100]
	rep.MaxMs = sorted[len(sorted)-1]
	for _, v := range sorted {
		if v > 1.5*rep.MedianMs {
			rep.Late++
		}
	}
	return rep
}

// JSON is the report as one line of JSON.
func (rep Report) JSON() string {
	b, err := json.Marshal(rep)
	if err != nil {
		return "{}"
	}
	return string(b)
}
