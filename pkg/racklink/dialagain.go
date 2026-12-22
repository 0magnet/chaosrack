package racklink

import (
	"context"
	"time"
)

// The waits between DialAgain's tries: the first, and the most it doubles to.
const (
	dialWaitFirst = time.Second
	dialWaitMost  = 30 * time.Second
)

// DialAgain dials until it gets through, waiting longer after each failure,
// or until ctx ends.
func DialAgain[T any](ctx context.Context, dial func(context.Context) (T, error)) (T, error) {
	for wait := dialWaitFirst; ; wait = min(2*wait, dialWaitMost) {
		select {
		case <-ctx.Done():
			var none T
			return none, ctx.Err()
		case <-time.After(wait):
		}
		if c, err := dial(ctx); err == nil {
			return c, nil
		}
	}
}
