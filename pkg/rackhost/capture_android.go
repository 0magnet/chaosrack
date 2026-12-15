//go:build android && cgo

package rackhost

import (
	"errors"

	"github.com/0magnet/chaosrack/pkg/hostaudio"
)

// hostCapture records the microphone through AAudio when the Mixer's MIC
// switch asks for it (captureMic). Android lets no app hear what others
// play, so any other source is refused, and the rack hears its own sound
// instead (needCapture).
func hostCapture(source string, write func([]float32) error) (func(), error) {
	if source != captureMic {
		return nil, errors.New("android has no capture of what is playing")
	}
	return hostaudio.CaptureStart(sampleRate, write)
}
