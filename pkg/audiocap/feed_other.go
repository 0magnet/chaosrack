//go:build !js && (windows || darwin)

package audiocap

import "github.com/0magnet/chaosrack/pkg/audiosrc"

// feedStart is FeedStart where a stream cannot be recorded by itself.
func (o Options) feedStart(write func([]float32) error, say func(audiosrc.OwnWord)) (*Feed, error) {
	return o.feedOfAll(write, say)
}
