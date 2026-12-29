package attractor

import (
	"math"
	"sync/atomic"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// The Waterfall's surface of the Measure module's measurement, worked out beside the
// picture as LINE, STEP and FFT turn.

// roomSurfaceOf is what a surface was made of.
type roomSurfaceOf struct {
	response *acoustics.SweepResponse
	changed  int
	lines    int
	stepMS   float64
	fft      int
}

type roomSurfaceWork struct {
	of     roomSurfaceOf
	stop   atomic.Bool
	done   chan struct{}
	slices []acoustics.CSDSlice
}

// RoomFollow has the surface be the last measurement's. It is called every frame.
func (w *Waterfall) RoomFollow() {
	if k := w.roomWork; k != nil {
		select {
		case <-k.done:
			w.surface, w.roomOf, w.roomWork = k.slices, k.of, nil
		default:
		}
	}
	of := roomSurfaceOf{w.Room.Response(), w.Room.changed, w.lines(), w.stepMS(), w.fftLen()}
	if of.response == nil {
		w.surface = nil
		return
	}
	if of == w.roomOf || w.roomWork != nil && of == w.roomWork.of {
		return
	}
	if w.roomWork != nil {
		w.roomWork.stop.Store(true)
	}
	k := &roomSurfaceWork{of: of, done: make(chan struct{})}
	mic := *w.Room.Calibration()
	w.roomWork = k
	go func() {
		defer close(k.done)
		k.slices = acoustics.CSDResting(of.response.Impulse, of.response.Rate, of.lines, of.stepMS, of.fft, wfallFreqs, restingBeside(&k.stop))
		if mic.Empty() {
			return
		}
		loudest := math.Inf(-1)
		for _, s := range k.slices {
			for i, f := range wfallFreqs {
				db, _ := mic.At(f)
				s.DB[i] -= db
				loudest = max(loudest, s.DB[i])
			}
		}
		for _, s := range k.slices {
			for i := range s.DB {
				s.DB[i] -= loudest
			}
		}
	}()
}
