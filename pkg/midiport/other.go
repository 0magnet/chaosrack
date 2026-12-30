//go:build !linux || android

package midiport

import "github.com/0magnet/chaosrack/pkg/midicontrol"

// Open has no driver here.
func Open(func(midicontrol.Message), func()) (stop func(), err error) {
	return nil, ErrUnsupported
}
