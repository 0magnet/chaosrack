package rackmcp

import (
	"context"
	"errors"
	"time"

	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// PageLink is a page's rack as a terminal reaches it over the rack link:
// *racklink.Client is one.
type PageLink interface {
	Controls() ([]racktui.Control, error)
	Set(id, value string) error
	ModelControl() (string, error)
	Measures() (map[string]float64, error)
	SceneFresh(w, h int, shape float64) (*rackpic.Image, error)
	LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error)
	RecordStart() error
	RecordStop(ctx context.Context) (string, error)
	NotesPlay(notes []notesched.Note) error
	NotesStop() error
	MIDIPlay(name string, data []byte) (float64, error)
	MIDIStop() error
	DrumHit(note, vel int) error
	ObserveStart(notes []notesched.Note) (float64, error)
	ObserveClock() (float64, error)
	ObserveFrame(w, h int) (*rackpic.Image, float64, map[string]float64, error)
	ObserveStop() (listen.Capture, error)
	ObserveSnap(w, h int) (float64, map[string]float64, error)
	ObserveSnapsRead() ([]*rackpic.Image, error)
	ObserveTap(tap string) error
	FrameProbeStart() error
	FrameProbeStop() (frametrace.Timeline, error)
	SlowMotionStart(seconds float64, w, h int) error
	SlowMotionStop() (racklink.SlowMotion, error)
	Reactions(since float64) (racklink.Reactions, error)
	SceneRun(name string, wasm []byte) error
	SceneSetRun(set racklink.SceneSet) error
	SceneStop() error
}

// pageSceneMax is the largest side a page reads its scene back at
// (pkg/rackpic's collect.js).
const pageSceneMax = 2048

// PageRack is a Rack played in a page: a tab of chaosrack's site or of
// chaosrack serve's, through the server it is linked to (pkg/racklink).
type PageRack struct{ Link PageLink }

// Controls is the page's controls.
func (p PageRack) Controls() ([]racktui.Control, error) { return p.Link.Controls() }

// Set moves one of the page's controls.
func (p PageRack) Set(id, value string) error { return p.Link.Set(id, value) }

// ModelControl is the page's model selector, or nothing when the page
// cannot say; ModelControlRead says why.
func (p PageRack) ModelControl() string {
	id, _ := p.ModelControlRead() //nolint:errcheck // the tools ask ModelControlRead
	return id
}

// ModelControlRead is the page's model selector.
func (p PageRack) ModelControlRead() (string, error) { return p.Link.ModelControl() }

// Measures is what the page hears and sees, or nothing when it cannot say;
// MeasuresRead says why.
func (p PageRack) Measures() map[string]float64 {
	m, _ := p.MeasuresRead() //nolint:errcheck // the tools ask MeasuresRead
	return m
}

// MeasuresRead is what the page hears and sees.
func (p PageRack) MeasuresRead() (map[string]float64, error) { return p.Link.Measures() }

// Scene is the page's own picture of the scene, read back from its canvas
// now. A side over what the page reads back is brought down to it, and the
// other with it, so the picture keeps the shape asked for.
func (p PageRack) Scene(w, h int, shape float64) (*rackpic.Image, error) {
	if m := max(w, h); m > pageSceneMax {
		w, h = max(1, w*pageSceneMax/m), max(1, h*pageSceneMax/m)
	}
	return p.Link.SceneFresh(w, h, shape)
}

// LinkLoad sets the page as a permalink says.
func (p PageRack) LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error) {
	return p.Link.LinkLoad(link, merge)
}

// RecordStart presses the page's RECORD.
func (p PageRack) RecordStart() error { return p.Link.RecordStart() }

// RecordStop presses the page's STOP. The tab downloads the take.
func (p PageRack) RecordStop(ctx context.Context) (string, error) { return p.Link.RecordStop(ctx) }

// What a rack whose reading can fail offers, which the tools prefer to the
// Rack's own, so a page that cannot answer says why rather than nothing.
type (
	modelControlReader interface{ ModelControlRead() (string, error) }
	measuresReader     interface {
		MeasuresRead() (map[string]float64, error)
	}
)

// ObserveStart starts keeping what the page's speakers play and plays
// notes, on its audio clock.
func (p PageRack) ObserveStart(notes []notesched.Note) (float64, error) {
	return p.Link.ObserveStart(notes)
}

// ObserveTap has the page's next observation hear tap (listen.Taps).
func (p PageRack) ObserveTap(tap string) error { return p.Link.ObserveTap(tap) }

// ObserveClock is the page's audio clock.
func (p PageRack) ObserveClock() (float64, error) { return p.Link.ObserveClock() }

// ObserveFrame is the page's scene now, the audio clock time it was read
// at, and the measures then.
func (p PageRack) ObserveFrame(w, h int) (*rackpic.Image, float64, map[string]float64, error) {
	return p.Link.ObserveFrame(w, h)
}

// ObserveStop stops keeping the page's sound and answers it.
func (p PageRack) ObserveStop() (listen.Capture, error) { return p.Link.ObserveStop() }

// ObserveSnap snaps the page's scene now, read back after the window.
func (p PageRack) ObserveSnap(w, h int) (float64, map[string]float64, error) {
	return p.Link.ObserveSnap(w, h)
}

// ObserveSnapsRead reads back the page's snaps.
func (p PageRack) ObserveSnapsRead() ([]*rackpic.Image, error) { return p.Link.ObserveSnapsRead() }

// latencyLink is a page link that can probe the page's latency: a
// *racklink.Client is one.
type latencyLink interface {
	LatencyStart(seconds float64) error
	LatencyRead() (racklink.LatencyFrames, error)
}

// latencyPoll is how often a probe running in the page is asked whether it
// is done.
const latencyPoll = 100 * time.Millisecond

// LatencyProbe runs a latency probe of seconds in the page and answers its
// record.
func (p PageRack) LatencyProbe(ctx context.Context, seconds float64) (racklink.LatencyFrames, error) {
	l, ok := p.Link.(latencyLink)
	if !ok {
		return racklink.LatencyFrames{}, errors.New("this link cannot probe the page")
	}
	if err := l.LatencyStart(seconds); err != nil {
		return racklink.LatencyFrames{}, err
	}
	stall := time.Now().Add(time.Duration(seconds*float64(time.Second)) + 10*time.Second)
	for {
		select {
		case <-ctx.Done():
			return racklink.LatencyFrames{}, ctx.Err()
		case <-time.After(latencyPoll):
		}
		rec, err := l.LatencyRead()
		if err == nil && rec.Done {
			return rec, nil
		}
		if time.Now().After(stall) {
			return rec, errors.New("the page's probe did not finish: is the tab hidden, so it draws no frames?")
		}
	}
}

// FrameProbeStart starts the page recording its frames.
func (p PageRack) FrameProbeStart() error { return p.Link.FrameProbeStart() }

// FrameProbeStop ends the page's recording and answers it.
func (p PageRack) FrameProbeStop() (frametrace.Timeline, error) { return p.Link.FrameProbeStop() }

// SlowMotionStart has the page keep every frame it draws for seconds.
func (p PageRack) SlowMotionStart(seconds float64, w, h int) error {
	return p.Link.SlowMotionStart(seconds, w, h)
}

// SlowMotionStop ends the page's recording and answers its frames.
func (p PageRack) SlowMotionStop() (racklink.SlowMotion, error) { return p.Link.SlowMotionStop() }
