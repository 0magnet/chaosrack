// SPDX-License-Identifier: Unlicense OR MIT

//go:build ((linux && !android) || freebsd || openbsd) && !nox11

package app

/*
#include <X11/Xlib.h>
#include <X11/Xatom.h>

static Display *x11_trap_display;
static int x11_trap_error;
static XErrorHandler x11_trap_outer;

static int x11_trap_handler(Display *dpy, XErrorEvent *e) {
	if (dpy != x11_trap_display) {
		return x11_trap_outer != NULL ? x11_trap_outer(dpy, e) : 0;
	}
	x11_trap_error = e->error_code;
	return 0;
}

// x11_trap_begin keeps the errors of the requests on dpy up to x11_trap_end,
// which the default handler would end the program for.
static void x11_trap_begin(Display *dpy) {
	XSync(dpy, False);
	x11_trap_display = dpy;
	x11_trap_error = 0;
	x11_trap_outer = XSetErrorHandler(x11_trap_handler);
}

static int x11_trap_end(Display *dpy) {
	XSync(dpy, False);
	XSetErrorHandler(x11_trap_outer);
	x11_trap_display = NULL;
	return x11_trap_error;
}
*/
import "C"

import (
	"bytes"
	"io"
	"slices"
	"sync"
	"unsafe"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/input"
	"github.com/0magnet/gio/io/transfer"
)

// The target side of XDND, by which other programs drop data on the window
// (https://www.freedesktop.org/wiki/Specifications/XDND/).

const (
	// x11DropVersion is the version of XDND spoken, and x11DropVersionLeast
	// the oldest one a source may speak.
	x11DropVersion      = 5
	x11DropVersionLeast = 3
	// x11DropBytesMost is the most data taken from a drop.
	x11DropBytesMost = 16 << 20
	// x11DropTypesMost is the most types of a source that are looked at.
	x11DropTypesMost = 1024
)

type x11Drop struct {
	atoms struct {
		// "XdndAware" and the messages of a drag.
		aware, enter, position, status, leave, drop, finished C.Atom
		// "XdndSelection", "XdndTypeList" and "XdndActionCopy".
		selection, typeList, actionCopy C.Atom
		// "INCR", a transfer in parts (ICCCM 2.7.2).
		incr C.Atom
		// "GIO_DROP_CONTENT", the property the data comes in.
		content C.Atom
	}
	// types are the atoms of the MIME types the program's targets take.
	types map[string]C.Atom

	x11Drag
}

// x11Drag is a drag over the window.
type x11Drag struct {
	// source is the window the drag comes from, None without one.
	source C.Window
	// offered are the types the source has.
	offered []C.Atom
	// position is where the pointer is, and mime the type the target there
	// takes, "" for none.
	position f32.Point
	mime     string
	// requested is whether the data was asked for, and partial whether it
	// comes in parts, of which data has those so far.
	requested, partial bool
	data               []byte
}

// x11Trap guards the error handler, which all displays share.
var x11Trap sync.Mutex

// trapErrors runs f, whose requests name another program's window that may be
// gone, and reports whether they all succeeded.
func (w *x11Window) trapErrors(f func()) bool {
	x11Trap.Lock()
	defer x11Trap.Unlock()
	C.x11_trap_begin(w.x)
	f()
	return C.x11_trap_end(w.x) == C.Success
}

// dropInit tells other programs that the window takes drops.
func (w *x11Window) dropInit() {
	a := &w.drop.atoms
	a.aware = w.atom("XdndAware", false)
	a.enter = w.atom("XdndEnter", false)
	a.position = w.atom("XdndPosition", false)
	a.status = w.atom("XdndStatus", false)
	a.leave = w.atom("XdndLeave", false)
	a.drop = w.atom("XdndDrop", false)
	a.finished = w.atom("XdndFinished", false)
	a.selection = w.atom("XdndSelection", false)
	a.typeList = w.atom("XdndTypeList", false)
	a.actionCopy = w.atom("XdndActionCopy", false)
	a.incr = w.atom("INCR", false)
	a.content = w.atom("GIO_DROP_CONTENT", false)
	w.drop.types = make(map[string]C.Atom)
	version := C.long(x11DropVersion)
	C.XChangeProperty(w.x, w.xw, a.aware, C.XA_ATOM, 32, C.PropModeReplace,
		(*C.uchar)(unsafe.Pointer(&version)), 1)
}

// dropMessage handles a message of a drag, and reports whether ev is one.
func (w *x11Window) dropMessage(ev *C.XClientMessageEvent) bool {
	d := &w.drop
	a := &d.atoms
	switch ev.message_type {
	case a.enter, a.position, a.leave, a.drop:
	default:
		return false
	}
	if ev.format != 32 {
		return true
	}
	data := *(*[5]C.long)(unsafe.Pointer(&ev.data))
	source := C.Window(uint32(data[0]))
	if ev.message_type == a.enter {
		w.dropEnter(source, data)
		return true
	}
	if source == C.None || source != d.source || d.requested {
		return true
	}
	switch ev.message_type {
	case a.position:
		w.dropPosition(int(int16(uint32(data[2])>>16)), int(int16(uint32(data[2]))))
	case a.leave:
		d.x11Drag = x11Drag{}
	case a.drop:
		if d.mime == "" {
			w.dropFinish(false)
			break
		}
		d.requested = true
		C.XDeleteProperty(w.x, w.xw, a.content)
		C.XConvertSelection(w.x, a.selection, w.dropType(d.mime), a.content, w.xw, C.Time(uint32(data[2])))
	}
	return true
}

func (w *x11Window) dropEnter(source C.Window, data [5]C.long) {
	d := &w.drop
	d.x11Drag = x11Drag{}
	if uint32(data[1])>>24 < x11DropVersionLeast {
		return
	}
	d.source = source
	if data[1]&1 != 0 {
		d.offered = w.dropTypeList()
		return
	}
	for _, t := range data[2:] {
		if t := C.Atom(uint32(t)); t != C.None {
			d.offered = append(d.offered, t)
		}
	}
}

// dropPosition answers a drag that is at x, y on the screen.
func (w *x11Window) dropPosition(x, y int) {
	d := &w.drop
	var winX, winY C.int
	var child C.Window
	C.XTranslateCoordinates(w.x, C.XDefaultRootWindow(w.x), w.xw, C.int(x), C.int(y), &winX, &winY, &child)
	d.position = f32.Pt(float32(winX), float32(winY))
	d.mime, _ = w.w.DropType(d.position, func(mime string) bool {
		return slices.Contains(d.offered, w.dropType(mime))
	})
	// The second bit asks for every move, as the target may change.
	accept, action := C.long(2), C.long(C.None)
	if d.mime != "" {
		accept, action = 3, C.long(d.atoms.actionCopy)
	}
	w.dropSend(d.atoms.status, accept, 0, 0, action)
}

// dropFinish tells the source that its data was taken, or was not, and ends
// the drag.
func (w *x11Window) dropFinish(taken bool) {
	d := &w.drop
	var accepted, action C.long
	if taken {
		accepted, action = 1, C.long(d.atoms.actionCopy)
	}
	w.dropSend(d.atoms.finished, accepted, action, 0, 0)
	C.XDeleteProperty(w.x, w.xw, d.atoms.content)
	d.x11Drag = x11Drag{}
}

// dropSend sends the source a message. A source that is gone is no error.
func (w *x11Window) dropSend(message C.Atom, data ...C.long) {
	var xev C.XEvent
	ev := (*C.XClientMessageEvent)(unsafe.Pointer(&xev))
	*ev = C.XClientMessageEvent{
		_type:        C.ClientMessage,
		display:      w.x,
		window:       w.drop.source,
		message_type: message,
		format:       32,
	}
	arr := (*[5]C.long)(unsafe.Pointer(&ev.data))
	arr[0] = C.long(w.xw)
	copy(arr[1:], data)
	w.trapErrors(func() {
		C.XSendEvent(w.x, w.drop.source, C.False, C.NoEventMask, &xev)
	})
}

// dropSelection takes the answer to the request for the data, and reports
// whether ev is that.
func (w *x11Window) dropSelection(ev *C.XSelectionEvent) bool {
	d := &w.drop
	if ev.selection != d.atoms.selection {
		return false
	}
	if !d.requested || d.partial {
		return true
	}
	if ev.property != d.atoms.content || ev.target != w.dropType(d.mime) {
		w.dropFinish(false)
		return true
	}
	data, typ, ok := w.dropContent()
	switch {
	case ok && typ == d.atoms.incr:
		// Deleting the property asks for the first part.
		d.partial = true
		C.XDeleteProperty(w.x, w.xw, d.atoms.content)
	case ok && typ == w.dropType(d.mime):
		w.dropDeliver(data)
	default:
		w.dropFinish(false)
	}
	return true
}

// dropPart takes a part of data that comes in parts. An empty one is the end.
func (w *x11Window) dropPart(ev *C.XPropertyEvent) {
	d := &w.drop
	if !d.partial || ev.atom != d.atoms.content || ev.state != C.PropertyNewValue {
		return
	}
	part, _, ok := w.dropContent()
	switch {
	case !ok || len(d.data)+len(part) > x11DropBytesMost:
		w.dropFinish(false)
	case len(part) == 0:
		w.dropDeliver(d.data)
	default:
		d.data = append(d.data, part...)
		C.XDeleteProperty(w.x, w.xw, d.atoms.content)
	}
}

func (w *x11Window) dropDeliver(data []byte) {
	d := &w.drop
	e := input.DropEvent{
		Position: d.position,
		Data: transfer.DataEvent{
			Type: d.mime,
			Open: func() io.ReadCloser {
				return io.NopCloser(bytes.NewReader(data))
			},
		},
	}
	w.dropFinish(true)
	w.ProcessEvent(e)
}

// dropType is the atom of a MIME type.
func (w *x11Window) dropType(mime string) C.Atom {
	t, ok := w.drop.types[mime]
	if !ok {
		t = w.atom(mime, false)
		w.drop.types[mime] = t
	}
	return t
}

// dropTypeList reads the types of a source that has more than three.
func (w *x11Window) dropTypeList() []C.Atom {
	var types []C.Atom
	w.trapErrors(func() {
		var typ C.Atom
		var format C.int
		var n, after C.ulong
		var prop *C.uchar
		if C.XGetWindowProperty(w.x, w.drop.source, w.drop.atoms.typeList, 0, x11DropTypesMost, C.False, C.XA_ATOM,
			&typ, &format, &n, &after, &prop) != C.Success || prop == nil {
			return
		}
		defer C.XFree(unsafe.Pointer(prop))
		if typ != C.XA_ATOM || format != 32 || n > x11DropTypesMost {
			return
		}
		// Xlib gives 32 bit property items as longs.
		for _, t := range unsafe.Slice((*C.long)(unsafe.Pointer(prop)), int(n)) {
			types = append(types, C.Atom(uint32(t)))
		}
	})
	return types
}

// dropContent reads the property the data comes in. It is not ok when it is
// too long or not bytes; the bytes of an INCR are left out.
func (w *x11Window) dropContent() (data []byte, typ C.Atom, ok bool) {
	const words = 1 << 16 // read at once, of 4 bytes
	for {
		var format C.int
		var n, after C.ulong
		var prop *C.uchar
		if C.XGetWindowProperty(w.x, w.xw, w.drop.atoms.content, C.long(len(data)/4), words, C.False, C.AnyPropertyType,
			&typ, &format, &n, &after, &prop) != C.Success {
			return nil, C.None, false
		}
		if prop != nil && format == 8 {
			data = append(data, C.GoBytes(unsafe.Pointer(prop), C.int(n))...)
		}
		if prop != nil {
			C.XFree(unsafe.Pointer(prop))
		}
		switch {
		case typ == w.drop.atoms.incr:
			return nil, typ, true
		case typ == C.None || format != 8 || len(data)+int(after) > x11DropBytesMost:
			return nil, typ, false
		case after == 0:
			return data, typ, true
		case n == 0:
			return nil, typ, false
		}
	}
}
