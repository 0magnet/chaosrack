package rackhost

import (
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The reaction strip natively (attractor's reactions_js.go): what the person at the
// window thinks of what an agent plays over MCP (pkg/rackmcp). The window draws it.

// reactions is what they pressed, and when an agent last called.
type reactions struct {
	log    racklink.ReactionLog
	called atomic.Int64 // by the wall clock in ms, 0 for never
	always atomic.Bool
}

// AgentCalled notes that an agent plays the rack, which brings the strip up.
func (r *Rack) AgentCalled() { r.reactions.called.Store(time.Now().UnixMilli()) }

// ReactionsAlways has the strip stay up with no agent, as the page's ?reactions does.
func (r *Rack) ReactionsAlways(on bool) { r.reactions.always.Store(on) }

// ReactionsShown reports whether the strip is up now.
func (r *Rack) ReactionsShown() bool {
	called := r.reactions.called.Load()
	return r.reactions.always.Load() || called > 0 && time.Since(time.UnixMilli(called)) < racklink.ReactionsShownFor
}

// ReactionAdd keeps a press of the strip's button kind, or a note alone.
func (r *Rack) ReactionAdd(kind, note string) {
	at, err := r.ObserveClock()
	if err != nil {
		at = -1
	}
	r.reactions.log.Add(kind, note, at)
}

// ReactionsRead is the reactions at or after audio clock time since.
func (r *Rack) ReactionsRead(since float64) (racklink.Reactions, error) {
	now, err := r.ObserveClock()
	return r.reactions.log.Since(since, now), err
}
