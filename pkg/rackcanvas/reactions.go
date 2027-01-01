//go:build unix || js

package rackcanvas

import "github.com/0magnet/chaosrack/pkg/controlsurface"

// Reactor is a rack whose person can tell the agent playing it what they think
// (pkg/rackhost reactions.go).
type Reactor interface {
	// ReactionsShown reports whether the reaction strip is up now.
	ReactionsShown() bool
	// ReactionAdd keeps a press of the strip, with the note written.
	ReactionAdd(kind, note string)
}

// ReactionStrip is a Chrome with a reaction strip.
type ReactionStrip interface {
	ReactionsShow(on bool)
}

// reactionsSync brings the chrome's reaction strip up or takes it away.
func (s *chromeState) reactionsSync(c *Canvas, rack controlsurface.Rack) {
	strip, ok := c.chrome.(ReactionStrip)
	r, can := rack.(Reactor)
	if !ok || !can || r.ReactionsShown() == s.reactions {
		return
	}
	s.reactions = !s.reactions
	strip.ReactionsShow(s.reactions)
}

// chromeEventTake carries out what the chrome's windows did.
func (c *Canvas) chromeEventTake(e ChromeEvent, rack controlsurface.Rack) {
	if e.Reaction != nil {
		if r, ok := rack.(Reactor); ok {
			r.ReactionAdd(e.Reaction.Kind, e.Reaction.Note)
		}
		return
	}
	if e.Pointer != nil {
		c.Pointer(*e.Pointer)
		return
	}
	if e.Dropped != "" {
		c.dropTake(e.Dropped, rack)
		return
	}
	if e.SearchRead || e.SearchPicked != nil {
		c.searchEventTake(e, rack)
		return
	}
	c.setOf(e.ID, e.Value)
}
