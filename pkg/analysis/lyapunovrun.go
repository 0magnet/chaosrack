package analysis

import (
	"runtime"
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A LyapunovRun is a measurement of the largest exponent beside whoever shows it. One
// takes up to two seconds, and four times that in a browser, where all there is runs on
// one thread.
type LyapunovRun struct {
	stop   atomic.Bool
	done   chan struct{}
	result LyapunovResult
	ended  bool // and was not stopped
}

const (
	// lyapunovSlice is how long a run goes on between two rests, well under a frame.
	lyapunovSlice = 6 * time.Millisecond
	lyapunovRest  = time.Millisecond
)

// LyapunovBeside begins to measure mode at the constants of set, which has to be the
// run's own.
func LyapunovBeside(mode string, set *dynamics.ParamSet) *LyapunovRun {
	r := &LyapunovRun{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		set.Use(func() {
			since := time.Now()
			r.result = LyapunovPausing(mode, func() {
				if r.stop.Load() {
					runtime.Goexit()
				}
				if time.Since(since) < lyapunovSlice {
					set.Yield()
					return
				}
				set.Rest(func() { time.Sleep(lyapunovRest) })
				since = time.Now()
			})
			r.ended = true
		})
	}()
	return r
}

// Stop gives the run up.
func (r *LyapunovRun) Stop() { r.stop.Store(true) }

// Wait is the result once the run is over, and ok unless it was stopped.
func (r *LyapunovRun) Wait() (res LyapunovResult, ok bool) {
	<-r.done
	return r.result, r.ended
}

// Over reports whether the run is over.
func (r *LyapunovRun) Over() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}
