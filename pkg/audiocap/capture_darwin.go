//go:build darwin && cgo

package audiocap

/*
#cgo CFLAGS: -xobjective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework AudioToolbox -framework CoreMedia -framework CoreGraphics
#include <stdlib.h>
#include <CoreAudio/CoreAudioTypes.h>
#include "capture_darwin.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"unsafe"
)

// darwinCaptures maps the IDs the Objective-C side holds to their captures.
// An ID rather than a cgo.Handle, because a buffer can arrive after its
// capture has gone and must then find nothing rather than panic.
var darwinCaptures = struct {
	sync.Mutex
	byID map[uintptr]*darwinCapture
	next uintptr
}{byID: map[uintptr]*darwinCapture{}}

type darwinCapture struct {
	write    func([]float32) error
	rate     int
	channels int
	conv     *converter
	from     deviceFormat
	failed   bool
}

// Core Audio's linear PCM flags (CoreAudioTypes.h, AudioFormatFlags).
const (
	audioFormatLinearPCM            = 0x6C70636D // 'lpcm'
	audioFormatFlagIsFloat          = 1 << 0
	audioFormatFlagIsBigEndian      = 1 << 1
	audioFormatFlagIsNonInterleaved = 1 << 5
)

//export audiocapDarwinBuffers
func audiocapDarwinBuffers(id C.uintptr_t, format, list unsafe.Pointer) C.int {
	darwinCaptures.Lock()
	c := darwinCaptures.byID[uintptr(id)]
	darwinCaptures.Unlock()
	if c == nil || c.failed {
		return 1
	}
	raw, f, err := audioBufferListRead((*C.AudioStreamBasicDescription)(format), (*C.AudioBufferList)(list))
	if err == nil && (c.conv == nil || f != c.from) {
		c.conv, err = converterNew(f, c.rate, c.channels)
		c.from = f
	}
	if err != nil {
		log.Printf("audiocap: %v", err)
		c.failed = true
		return 1
	}
	if p := c.conv.convert(raw); len(p) > 0 {
		if err := c.write(p); err != nil {
			c.failed = true
			return 1
		}
	}
	return 0
}

// audioBufferListRead copies the buffers out of Core Audio's memory, and says
// how they are laid out.
func audioBufferListRead(d *C.AudioStreamBasicDescription, list *C.AudioBufferList) ([]byte, deviceFormat, error) {
	flags := uint32(d.mFormatFlags)
	f := deviceFormat{
		rate:     int(d.mSampleRate),
		channels: int(d.mChannelsPerFrame),
		bits:     int(d.mBitsPerChannel),
		float:    flags&audioFormatFlagIsFloat != 0,
		planar:   flags&audioFormatFlagIsNonInterleaved != 0,
	}
	if uint32(d.mFormatID) != audioFormatLinearPCM || flags&audioFormatFlagIsBigEndian != 0 {
		return nil, f, fmt.Errorf("capture format %v: not little-endian linear PCM", f)
	}
	buffers := unsafe.Slice(&list.mBuffers[0], int(list.mNumberBuffers))
	if f.planar && len(buffers) != f.channels {
		return nil, f, fmt.Errorf("capture format %v: %d buffers for %d channels", f, len(buffers), f.channels)
	}
	var raw []byte
	for _, b := range buffers {
		if b.mData == nil {
			return nil, f, errors.New("capture buffer without data")
		}
		raw = append(raw, unsafe.Slice((*byte)(b.mData), int(b.mDataByteSize))...)
	}
	return raw, f, nil
}

// start is Start on macOS, on o with its defaults set.
//
// "monitor" is the system audio from ScreenCaptureKit (macOS 13+), which
// needs Screen Recording permission for the terminal that runs this. "" and
// "default" are the default input through an AudioQueue, which needs
// Microphone permission and records silence without it.
func (o Options) start(write func([]float32) error) (func(), error) {
	var screen bool
	switch o.Source {
	case "", "default":
	case "monitor":
		screen = true
	default:
		return nil, fmt.Errorf("audio source %q: on macOS the source is monitor (what is playing) or default (the input)", o.Source)
	}

	darwinCaptures.Lock()
	darwinCaptures.next++
	id := darwinCaptures.next
	darwinCaptures.byID[id] = &darwinCapture{write: write, rate: o.SampleRate, channels: o.Channels}
	darwinCaptures.Unlock()
	forget := func() {
		darwinCaptures.Lock()
		delete(darwinCaptures.byID, id)
		darwinCaptures.Unlock()
	}

	var cerr *C.char
	var session unsafe.Pointer
	if screen {
		session = C.audiocap_screen_start(C.uintptr_t(id), &cerr)
	} else {
		session = C.audiocap_queue_start(C.uintptr_t(id), C.int(o.SampleRate), C.int(o.Channels), C.double(o.Latency), &cerr)
	}
	if session == nil {
		forget()
		msg := "unknown error"
		if cerr != nil {
			msg = C.GoString(cerr)
			C.free(unsafe.Pointer(cerr))
		}
		return nil, errors.New(msg)
	}
	if screen {
		log.Printf("audiocap: capturing what is playing through ScreenCaptureKit")
	} else {
		log.Printf("audiocap: capturing the default input through an AudioQueue")
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if screen {
				C.audiocap_screen_stop(session)
			} else {
				C.audiocap_queue_stop(session)
			}
			forget()
		})
	}, nil
}
