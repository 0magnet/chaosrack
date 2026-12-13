//go:build android && cgo

// Package hostaudio plays a stereo source on the speakers: through AAudio
// on Android.
package hostaudio

/*
#cgo LDFLAGS: -laaudio
#include <aaudio/AAudio.h>
#include <stdint.h>

extern void hostaudioFill(uintptr_t player, float *buf, int32_t frames);

static aaudio_data_callback_result_t hostaudioCallback(AAudioStream *s, void *user, void *data, int32_t frames) {
	hostaudioFill((uintptr_t)user, (float *)data, frames);
	return AAUDIO_CALLBACK_RESULT_CONTINUE;
}

// hostaudioOpen opens and starts a stereo float stream at rate whose samples
// come from the player.
static aaudio_result_t hostaudioOpen(uintptr_t player, int32_t rate, AAudioStream **out) {
	AAudioStreamBuilder *b;
	aaudio_result_t r = AAudio_createStreamBuilder(&b);
	if (r != AAUDIO_OK) {
		return r;
	}
	AAudioStreamBuilder_setDirection(b, AAUDIO_DIRECTION_OUTPUT);
	AAudioStreamBuilder_setSampleRate(b, rate);
	AAudioStreamBuilder_setChannelCount(b, 2);
	AAudioStreamBuilder_setFormat(b, AAUDIO_FORMAT_PCM_FLOAT);
	AAudioStreamBuilder_setPerformanceMode(b, AAUDIO_PERFORMANCE_MODE_LOW_LATENCY);
	AAudioStreamBuilder_setDataCallback(b, hostaudioCallback, (void *)player);
	r = AAudioStreamBuilder_openStream(b, out);
	AAudioStreamBuilder_delete(b);
	if (r != AAUDIO_OK) {
		return r;
	}
	if (AAudioStream_getSampleRate(*out) != rate) {
		AAudioStream_close(*out);
		return AAUDIO_ERROR_INVALID_RATE;
	}
	r = AAudioStream_requestStart(*out);
	if (r != AAUDIO_OK) {
		AAudioStream_close(*out);
	}
	return r;
}
*/
import "C" //nolint:gocritic // cgo's generated code imports unsafe too

import (
	"fmt"
	"runtime/cgo"
	"sync"
	"unsafe" //nolint:gocritic // cgo's generated code imports unsafe too
)

// Player plays what fill makes through AAudio, Android's sound API, from
// the first Play to Close. Pause closes the stream and Play opens another.
type Player struct {
	fill func(l, r []float32)
	rate int

	mu     sync.Mutex
	handle cgo.Handle
	stream *C.AAudioStream
	l, r   []float32 // the callback's, on AAudio's thread
}

// New is a player of fill, which makes len(l) samples a side at rate.
func New(fill func(l, r []float32), rate int) *Player {
	return &Player{fill: fill, rate: rate}
}

// Play starts the sound, or carries on with it.
func (p *Player) Play() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stream != nil {
		return nil
	}
	if p.handle == 0 {
		p.handle = cgo.NewHandle(p)
	}
	var s *C.AAudioStream
	if r := C.hostaudioOpen(C.uintptr_t(p.handle), C.int32_t(p.rate), &s); r != C.AAUDIO_OK { //nolint:gocritic // a cgo constant, read as itself
		return fmt.Errorf("no sound stream: %s", C.GoString(C.AAudio_convertResultToText(r)))
	}
	p.stream = s
	return nil
}

// Pause silences the sound at once.
func (p *Player) Pause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drop()
}

// drop stops and closes the stream, if there is one. Called with p.mu held.
// AAudioStream_close waits for a callback that is running to return.
func (p *Player) drop() {
	if p.stream != nil {
		C.AAudioStream_requestStop(p.stream)
		C.AAudioStream_close(p.stream)
		p.stream = nil
	}
}

// Close stops the sound.
func (p *Player) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drop()
	if p.handle != 0 {
		p.handle.Delete()
		p.handle = 0
	}
}

// hostaudioFill fills frames stereo frames of buf, interleaved, from the
// player's fill. AAudio calls it on its own thread.
//
//export hostaudioFill
func hostaudioFill(player C.uintptr_t, buf *C.float, frames C.int32_t) {
	p, ok := cgo.Handle(player).Value().(*Player)
	if !ok {
		return
	}
	n := int(frames)
	out := unsafe.Slice((*float32)(unsafe.Pointer(buf)), 2*n)
	if cap(p.l) < n {
		p.l, p.r = make([]float32, n), make([]float32, n)
	}
	l, r := p.l[:n], p.r[:n]
	p.fill(l, r)
	for i := range n {
		out[2*i], out[2*i+1] = clip(l[i]), clip(r[i])
	}
}

// clip holds a sample to the speakers' range.
func clip(v float32) float32 {
	return max(-1, min(1, v))
}
