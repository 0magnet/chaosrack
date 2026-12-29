// Package piecework does long work a slice of a frame at a time, for as many
// pictures as are on show at once, each of its own settings.
package piecework

import "time"

// Piece is work that can be broken off and gone on with.
type Piece[K comparable] interface {
	// Begin starts it anew for the settings of.
	Begin(of K)
	// Work goes on for about so long, and reports whether it is done.
	Work(budget time.Duration) bool
}

// Bench has the pieces of the settings on show, all of which share one budget.
type Bench[K comparable, P Piece[K]] struct {
	// Budget is how long a frame may be at work.
	Budget time.Duration
	// Make is a new piece.
	Make func() P

	held []*held[K, P]
	open int // how many were not done in the last frame
}

type held[K comparable, P Piece[K]] struct {
	of     K
	piece  P
	done   bool
	served bool // it has had its share of this frame
	idle   int  // how many frames ago it was asked for
}

const (
	// idleReused is after how many frames a piece nobody asks for is used for
	// other settings, and idleDropped after how many it is given up.
	idleReused  = 2
	idleDropped = 120
)

// Frame begins a frame, in which every piece has a share again.
func (b *Bench[K, P]) Frame() {
	kept := b.held[:0]
	b.open = 0
	for _, h := range b.held {
		if !h.done && h.idle == 0 {
			b.open++
		}
		h.served = false
		h.idle++
		if h.idle < idleDropped {
			kept = append(kept, h)
		}
	}
	clear(b.held[len(kept):])
	b.held = kept
}

// Shown is the piece of settings of, worked on for its share of the frame. Asked
// for again, it is the next frame, though no time has gone by.
func (b *Bench[K, P]) Shown(of K) P {
	h := b.find(of)
	if h.served {
		b.Frame()
	}
	h.served, h.idle = true, 0
	if !h.done {
		h.done = h.piece.Work(b.Budget / time.Duration(max(b.open, 1)))
	}
	return h.piece
}

// Kept is the piece of settings of as far as it is, with no work done on it.
func (b *Bench[K, P]) Kept(of K) P { return b.find(of).piece }

func (b *Bench[K, P]) find(of K) *held[K, P] {
	var free *held[K, P]
	for _, h := range b.held {
		if h.of == of {
			return h
		}
		if h.idle >= idleReused && !h.served {
			free = h
		}
	}
	if free == nil {
		free = &held[K, P]{piece: b.Make()}
		b.held = append(b.held, free)
	}
	free.of, free.done, free.idle = of, false, 0
	free.piece.Begin(of)
	return free
}
