//go:build !js && !(android && cgo)

package rackhost

import (
	"os"

	"github.com/0magnet/chaosrack/pkg/audiocap"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// hostCapture captures the machine's audio through PulseAudio, from source
// ("monitor" for what is playing, "default" for the input, or a source's ID),
// as the page's server does. The Mixer's MIC switch records the input
// (captureMic).
func hostCapture(source string, write func([]float32) error) (func(), error) {
	if source == captureMic {
		source = "default"
	}
	return audiocap.Options{SampleRate: sampleRate, Channels: 2, Latency: 0.02, Source: source}.Start(write)
}

// hostCaptureApart is hostCapture of what is playing without what this
// process plays, which the rack has already and sooner.
func hostCaptureApart(source string, write func([]float32) error, apart func(bool)) (func(), error) {
	o := audiocap.Options{SampleRate: sampleRate, Channels: 2, Source: source, OwnProcess: os.Getpid()}
	feed, err := o.FeedStart(write, func(w audiosrc.OwnWord) { apart(w == audiosrc.OwnOut) })
	if err != nil {
		return nil, err
	}
	return feed.Stop, nil
}

// roomFiles reports whether the rack can read a file by its path.
const roomFiles = true
