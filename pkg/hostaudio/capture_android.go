//go:build android && cgo

package hostaudio

/*
#cgo LDFLAGS: -laaudio
#include <aaudio/AAudio.h>
#include <stdint.h>

extern void hostaudioTake(uintptr_t capture, float *buf, int32_t frames, int32_t channels);

static aaudio_data_callback_result_t hostaudioInputCallback(AAudioStream *s, void *user, void *data, int32_t frames) {
	hostaudioTake((uintptr_t)user, (float *)data, frames, AAudioStream_getChannelCount(s));
	return AAUDIO_CALLBACK_RESULT_CONTINUE;
}

// hostaudioInputOpen opens and starts a float input stream from the default
// microphone at rate, two channels if it has them.
static aaudio_result_t hostaudioInputOpen(uintptr_t capture, int32_t rate, AAudioStream **out) {
	AAudioStreamBuilder *b;
	aaudio_result_t r = AAudio_createStreamBuilder(&b);
	if (r != AAUDIO_OK) {
		return r;
	}
	AAudioStreamBuilder_setDirection(b, AAUDIO_DIRECTION_INPUT);
	AAudioStreamBuilder_setSampleRate(b, rate);
	AAudioStreamBuilder_setChannelCount(b, 2);
	AAudioStreamBuilder_setFormat(b, AAUDIO_FORMAT_PCM_FLOAT);
	AAudioStreamBuilder_setPerformanceMode(b, AAUDIO_PERFORMANCE_MODE_LOW_LATENCY);
	AAudioStreamBuilder_setDataCallback(b, hostaudioInputCallback, (void *)capture);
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

	// RECORD_AUDIO in the app's manifest. gogio finds it here, in a file
	// with no gio tag, since it reads the imports without the build's tags.
	_ "github.com/0magnet/gio/app/permission/microphone"
)

// capture is a microphone open through AAudio.
type capture struct {
	write func([]float32) error
	mu    sync.Mutex
	buf   []float32 // the callback's, on AAudio's thread
}

// CaptureStart records the default microphone at rate through AAudio and
// calls write with each chunk, stereo and interleaved: a mono microphone is
// on both sides. The app must hold the RECORD_AUDIO permission. The returned
// func stops it.
func CaptureStart(rate int, write func([]float32) error) (func(), error) {
	c := &capture{write: write}
	h := cgo.NewHandle(c)
	var s *C.AAudioStream
	if r := C.hostaudioInputOpen(C.uintptr_t(h), C.int32_t(rate), &s); r != C.AAUDIO_OK { //nolint:gocritic // a cgo constant, read as itself
		h.Delete()
		return nil, fmt.Errorf("no microphone stream: %s", C.GoString(C.AAudio_convertResultToText(r)))
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			// AAudioStream_close waits for a callback that is running to return.
			C.AAudioStream_requestStop(s)
			C.AAudioStream_close(s)
			h.Delete()
		})
	}, nil
}

// hostaudioTake hands frames of buf, channels interleaved, to the capture's
// writer as stereo. AAudio calls it on its own thread.
//
//export hostaudioTake
func hostaudioTake(handle C.uintptr_t, buf *C.float, frames, channels C.int32_t) {
	c, ok := cgo.Handle(handle).Value().(*capture)
	if !ok || channels < 1 {
		return
	}
	n, ch := int(frames), int(channels)
	in := unsafe.Slice((*float32)(unsafe.Pointer(buf)), n*ch)
	c.mu.Lock()
	defer c.mu.Unlock()
	if cap(c.buf) < 2*n {
		c.buf = make([]float32, 2*n)
	}
	out := c.buf[:2*n]
	for i := range n {
		l := in[i*ch]
		r := l
		if ch > 1 {
			r = in[i*ch+1]
		}
		out[2*i], out[2*i+1] = l, r
	}
	_ = c.write(out) //nolint:errcheck // the capture's reader never refuses a chunk
}
