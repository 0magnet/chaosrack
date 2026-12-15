//go:build linux && !android && cgo && pipewire

package videoout

// A PipeWire video source, through libpipewire's pw_stream. The library is
// opened with dlopen when a stream is first asked for, so a binary built
// with the tag still starts on a machine without PipeWire, and only the
// build needs its headers (libpipewire-0.3-dev).
//
// The stream drives its own graph (PW_STREAM_FLAG_DRIVER), as PipeWire's
// video-src example does (src/examples/video-src.c): each frame is kept,
// then pw_stream_trigger_process asks for a cycle, and the process callback
// copies the newest frame into the buffer it is given.

/*
#cgo CFLAGS: -I/usr/include/pipewire-0.3 -I/usr/include/spa-0.2 -D_REENTRANT
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <pipewire/pipewire.h>
#include <spa/param/video/format-utils.h>
#include <spa/param/buffers.h>
#include <spa/buffer/meta.h>
#include <spa/pod/builder.h>

static struct {
	int loaded;
	__typeof__(pw_init) *init;
	__typeof__(pw_thread_loop_new) *loop_new;
	__typeof__(pw_thread_loop_get_loop) *loop_get;
	__typeof__(pw_thread_loop_start) *loop_start;
	__typeof__(pw_thread_loop_stop) *loop_stop;
	__typeof__(pw_thread_loop_destroy) *loop_destroy;
	__typeof__(pw_thread_loop_lock) *loop_lock;
	__typeof__(pw_thread_loop_unlock) *loop_unlock;
	__typeof__(pw_properties_new) *props_new;
	__typeof__(pw_stream_new_simple) *stream_new;
	__typeof__(pw_stream_connect) *stream_connect;
	__typeof__(pw_stream_destroy) *stream_destroy;
	__typeof__(pw_stream_dequeue_buffer) *dequeue;
	__typeof__(pw_stream_queue_buffer) *queue;
	__typeof__(pw_stream_update_params) *update_params;
	__typeof__(pw_stream_trigger_process) *trigger;
} crpw;

static const char *crpw_load(void) {
	if (crpw.loaded) return NULL;
	void *h = dlopen("libpipewire-0.3.so.0", RTLD_NOW | RTLD_LOCAL);
	if (!h) return dlerror();
#define CRPW_SYM(field, name) if (!(*(void **)&crpw.field = dlsym(h, name))) return name;
	CRPW_SYM(init, "pw_init")
	CRPW_SYM(loop_new, "pw_thread_loop_new")
	CRPW_SYM(loop_get, "pw_thread_loop_get_loop")
	CRPW_SYM(loop_start, "pw_thread_loop_start")
	CRPW_SYM(loop_stop, "pw_thread_loop_stop")
	CRPW_SYM(loop_destroy, "pw_thread_loop_destroy")
	CRPW_SYM(loop_lock, "pw_thread_loop_lock")
	CRPW_SYM(loop_unlock, "pw_thread_loop_unlock")
	CRPW_SYM(props_new, "pw_properties_new")
	CRPW_SYM(stream_new, "pw_stream_new_simple")
	CRPW_SYM(stream_connect, "pw_stream_connect")
	CRPW_SYM(stream_destroy, "pw_stream_destroy")
	CRPW_SYM(dequeue, "pw_stream_dequeue_buffer")
	CRPW_SYM(queue, "pw_stream_queue_buffer")
	CRPW_SYM(update_params, "pw_stream_update_params")
	CRPW_SYM(trigger, "pw_stream_trigger_process")
#undef CRPW_SYM
	crpw.init(NULL, NULL);
	crpw.loaded = 1;
	return NULL;
}

// The layouts, as videoout's pipewireLayout numbers them.
enum { CRPW_NONE, CRPW_BGRX, CRPW_RGBX, CRPW_RGB, CRPW_YUY2 };

struct crpw_out {
	struct pw_thread_loop *loop;
	struct pw_stream *stream;
	struct spa_hook listener;
	int w, h, fps;
	int layout, stride;
	enum pw_stream_state state;
	char err[256];
	uint8_t *frame;
	size_t frame_len;
	int fresh;
	uint64_t seq;
};

static int crpw_layout_of(uint32_t f) {
	switch (f) {
	case SPA_VIDEO_FORMAT_BGRx: return CRPW_BGRX;
	case SPA_VIDEO_FORMAT_RGBx: return CRPW_RGBX;
	case SPA_VIDEO_FORMAT_RGB: return CRPW_RGB;
	case SPA_VIDEO_FORMAT_YUY2: return CRPW_YUY2;
	}
	return CRPW_NONE;
}

static int crpw_bpp(int layout) {
	return layout == CRPW_RGB ? 3 : layout == CRPW_YUY2 ? 2 : 4;
}

static void crpw_on_state(void *data, enum pw_stream_state old, enum pw_stream_state state, const char *error) {
	struct crpw_out *o = data;
	o->state = state;
	if (state == PW_STREAM_STATE_ERROR && error) {
		snprintf(o->err, sizeof o->err, "%s", error);
	}
}

static void crpw_on_param(void *data, uint32_t id, const struct spa_pod *param) {
	struct crpw_out *o = data;
	if (param == NULL || id != SPA_PARAM_Format) return;
	struct spa_video_info_raw info;
	if (spa_format_video_raw_parse(param, &info) < 0) return;
	o->layout = crpw_layout_of(info.format);
	if (o->layout == CRPW_NONE) return;
	o->stride = SPA_ROUND_UP_N(o->w * crpw_bpp(o->layout), 4);
	uint8_t buf[1024];
	struct spa_pod_builder b = SPA_POD_BUILDER_INIT(buf, sizeof buf);
	const struct spa_pod *params[2];
	params[0] = spa_pod_builder_add_object(&b,
		SPA_TYPE_OBJECT_ParamBuffers, SPA_PARAM_Buffers,
		SPA_PARAM_BUFFERS_buffers, SPA_POD_CHOICE_RANGE_Int(4, 2, 16),
		SPA_PARAM_BUFFERS_blocks, SPA_POD_Int(1),
		SPA_PARAM_BUFFERS_size, SPA_POD_Int(o->stride * o->h),
		SPA_PARAM_BUFFERS_stride, SPA_POD_Int(o->stride),
		SPA_PARAM_BUFFERS_dataType, SPA_POD_CHOICE_FLAGS_Int((1 << SPA_DATA_MemPtr) | (1 << SPA_DATA_MemFd)));
	params[1] = spa_pod_builder_add_object(&b,
		SPA_TYPE_OBJECT_ParamMeta, SPA_PARAM_Meta,
		SPA_PARAM_META_type, SPA_POD_Id(SPA_META_Header),
		SPA_PARAM_META_size, SPA_POD_Int(sizeof(struct spa_meta_header)));
	crpw.update_params(o->stream, params, 2);
}

static void crpw_on_process(void *data) {
	struct crpw_out *o = data;
	struct pw_buffer *pb = crpw.dequeue(o->stream);
	if (pb == NULL) return;
	struct spa_buffer *buf = pb->buffer;
	struct spa_data *d = &buf->datas[0];
	if (d->data == NULL || o->frame == NULL || o->layout == CRPW_NONE) {
		crpw.queue(o->stream, pb);
		return;
	}
	int row = o->w * crpw_bpp(o->layout);
	int stride = d->chunk->stride > 0 ? d->chunk->stride : o->stride;
	if (stride < row) stride = row;
	int rows = o->h;
	if ((size_t)stride * rows > d->maxsize) rows = d->maxsize / stride;
	for (int y = 0; y < rows; y++) {
		memcpy((uint8_t *)d->data + (size_t)y * stride, o->frame + (size_t)y * o->stride, row);
	}
	d->chunk->offset = 0;
	d->chunk->stride = stride;
	d->chunk->size = stride * rows;
	struct spa_meta_header *h = spa_buffer_find_meta_data(buf, SPA_META_Header, sizeof *h);
	if (h) {
		struct timespec ts;
		clock_gettime(CLOCK_MONOTONIC, &ts);
		h->pts = SPA_TIMESPEC_TO_NSEC(&ts);
		h->flags = 0;
		h->seq = o->seq++;
		h->dts_offset = 0;
	}
	o->fresh = 0;
	crpw.queue(o->stream, pb);
}

static const struct pw_stream_events crpw_events = {
	PW_VERSION_STREAM_EVENTS,
	.state_changed = crpw_on_state,
	.param_changed = crpw_on_param,
	.process = crpw_on_process,
};

static const char *crpw_open(struct crpw_out *o, const char *name) {
	const char *err = crpw_load();
	if (err) return err;
	o->loop = crpw.loop_new("chaosrack-video", NULL);
	if (!o->loop) return "pw_thread_loop_new failed";
	struct pw_properties *props = crpw.props_new(
		PW_KEY_MEDIA_TYPE, "Video",
		PW_KEY_MEDIA_CATEGORY, "Source",
		PW_KEY_MEDIA_CLASS, "Video/Source",
		PW_KEY_MEDIA_ROLE, "Camera",
		PW_KEY_NODE_NAME, name,
		PW_KEY_NODE_DESCRIPTION, name,
		NULL);
	crpw.loop_lock(o->loop);
	o->stream = crpw.stream_new(crpw.loop_get(o->loop), name, props, &crpw_events, o);
	if (!o->stream) {
		crpw.loop_unlock(o->loop);
		return "pw_stream_new_simple failed (is PipeWire running?)";
	}
	uint8_t buf[1024];
	struct spa_pod_builder b = SPA_POD_BUILDER_INIT(buf, sizeof buf);
	const struct spa_pod *params[1];
	params[0] = spa_pod_builder_add_object(&b,
		SPA_TYPE_OBJECT_Format, SPA_PARAM_EnumFormat,
		SPA_FORMAT_mediaType, SPA_POD_Id(SPA_MEDIA_TYPE_video),
		SPA_FORMAT_mediaSubtype, SPA_POD_Id(SPA_MEDIA_SUBTYPE_raw),
		SPA_FORMAT_VIDEO_format, SPA_POD_CHOICE_ENUM_Id(5,
			SPA_VIDEO_FORMAT_BGRx, SPA_VIDEO_FORMAT_BGRx, SPA_VIDEO_FORMAT_RGBx,
			SPA_VIDEO_FORMAT_RGB, SPA_VIDEO_FORMAT_YUY2),
		SPA_FORMAT_VIDEO_size, SPA_POD_Rectangle(&SPA_RECTANGLE(o->w, o->h)),
		SPA_FORMAT_VIDEO_framerate, SPA_POD_Fraction(&SPA_FRACTION(o->fps, 1)));
	int res = crpw.stream_connect(o->stream, PW_DIRECTION_OUTPUT, PW_ID_ANY,
		PW_STREAM_FLAG_DRIVER | PW_STREAM_FLAG_MAP_BUFFERS, params, 1);
	crpw.loop_unlock(o->loop);
	if (res < 0) return "pw_stream_connect failed";
	if (crpw.loop_start(o->loop) < 0) return "pw_thread_loop_start failed";
	return NULL;
}

// crpw_frame keeps frame, stride bytes a row in layout, as the next to send,
// and asks for a cycle. It reports the stream's state.
static int crpw_frame(struct crpw_out *o, const uint8_t *frame, size_t n, int layout) {
	crpw.loop_lock(o->loop);
	if (layout == o->layout) {
		if (o->frame_len < n) {
			free(o->frame);
			o->frame = malloc(n);
			o->frame_len = o->frame ? n : 0;
		}
		if (o->frame) {
			memcpy(o->frame, frame, n);
			o->fresh = 1;
		}
	}
	int state = o->state;
	if (state == PW_STREAM_STATE_STREAMING) crpw.trigger(o->stream);
	crpw.loop_unlock(o->loop);
	return state;
}

static void crpw_close(struct crpw_out *o) {
	if (o->loop) crpw.loop_stop(o->loop);
	if (o->stream) crpw.stream_destroy(o->stream);
	if (o->loop) crpw.loop_destroy(o->loop);
	free(o->frame);
	o->frame = NULL;
}

static int crpw_layout(struct crpw_out *o, int *stride) {
	crpw.loop_lock(o->loop);
	int l = o->layout;
	*stride = o->stride;
	crpw.loop_unlock(o->loop);
	return l;
}
*/
import "C" //nolint:gocritic // cgo's pseudo-package, not a second unsafe

import (
	"errors"
	"fmt"
	"sync"
	"unsafe" //nolint:gocritic // cgo's import "C" reads as a second unsafe
)

// pipewireStream is a PipeWire video source node that the frames go to.
type pipewireStream struct {
	mu     sync.Mutex
	o      *C.struct_crpw_out
	packed []byte
}

// pipewireOpen makes a video source node called name, offering w by h at fps.
func pipewireOpen(name string, w, h, fps int) (frameSink, error) {
	o := (*C.struct_crpw_out)(C.calloc(1, C.sizeof_struct_crpw_out))
	if o == nil {
		return nil, errors.New("pipewire: out of memory")
	}
	o.w, o.h, o.fps = C.int(w), C.int(h), C.int(fps)
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	if msg := C.crpw_open(o, cname); msg != nil {
		err := fmt.Errorf("pipewire: %s", C.GoString(msg))
		C.crpw_close(o)
		C.free(unsafe.Pointer(o))
		return nil, err
	}
	return &pipewireStream{o: o}, nil
}

// frame sends rgb, w by h, to whoever is taking the stream; with nobody
// taking it, the frame is dropped.
func (s *pipewireStream) frame(rgb []byte, w, h int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.o == nil {
		return errors.New("pipewire: the stream is closed")
	}
	var stride C.int
	layout := pipewireLayout(C.crpw_layout(s.o, &stride))
	s.packed = pipewirePack(s.packed, rgb, w, h, int(stride), layout)
	var p *C.uint8_t
	if len(s.packed) > 0 {
		p = (*C.uint8_t)(unsafe.Pointer(&s.packed[0]))
	}
	if C.crpw_frame(s.o, p, C.size_t(len(s.packed)), C.int(layout)) == C.PW_STREAM_STATE_ERROR {
		return fmt.Errorf("pipewire: %s", C.GoString(&s.o.err[0]))
	}
	return nil
}

// Close takes the node away.
func (s *pipewireStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.o != nil {
		C.crpw_close(s.o)
		C.free(unsafe.Pointer(s.o))
		s.o = nil
	}
	return nil
}
