// Package midiport hears the MIDI keyboards and controllers plugged into this
// machine, for the native rack. On Linux it is a client of ALSA's sequencer
// (seq_linux.go). No other system has a driver yet.
package midiport

import "errors"

// ErrUnsupported is Open's answer where there is no driver.
var ErrUnsupported = errors.New("MIDI keyboards are read on Linux only so far")
