//go:build windows && (amd64 || arm64)

//nolint:gosec,errcheck // raw COM calls; see the comment after the imports
package audiocap

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// WASAPI through hand-written COM vtable calls, so the Windows build needs no
// cgo. The method indexes are the order of each interface in the SDK headers
// mmdeviceapi.h and audioclient.h, after IUnknown's QueryInterface, AddRef and
// Release. Only 64-bit targets, where an int64 argument is one register.
//
// The file is exempt from gosec and errcheck. Unsafe is the whole point here,
// and a call's status is the HRESULT in r1, which hresultCheck reads.

var (
	clsidMMDeviceEnumerator = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C,
		Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35,
		Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32,
		Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0,
		Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}

	procCoCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
)

const (
	clsctxAll = 0x17

	eRender  = 0 // EDataFlow
	eCapture = 1
	eConsole = 0 // ERole

	audclntShareModeShared    = 0
	audclntStreamFlagLoopback = 0x00020000
	audclntBufferFlagSilent   = 0x2

	// IMMDeviceEnumerator, IMMDevice, IAudioClient and IAudioCaptureClient.
	comRelease                   = 2
	enumeratorDefaultEndpointGet = 4
	deviceActivate               = 3
	clientInitialize             = 3
	clientMixFormatGet           = 8
	clientStart                  = 10
	clientStop                   = 11
	clientServiceGet             = 14
	captureBufferGet             = 3
	captureBufferRelease         = 4
	captureNextPacketSizeGet     = 5

	// The shared-mode buffer asked for, in 100 ns units. Polled every few
	// milliseconds, so this only has to outlast a slow poll.
	wasapiBufferDuration = 200 * time.Millisecond / 100

	// How long loopback may go without a packet before it is taken as silence.
	// WASAPI loopback sends nothing at all while nothing plays, where a pulse
	// monitor sends zeros, and a reader waiting on samples would stall.
	loopbackSilenceAfter = 100 * time.Millisecond
)

func comMethod(obj unsafe.Pointer, index uintptr) uintptr {
	vtable := *(*unsafe.Pointer)(obj)
	return *(*uintptr)(unsafe.Add(vtable, index*unsafe.Sizeof(uintptr(0))))
}

func comObjectRelease(obj unsafe.Pointer) {
	if obj != nil {
		_, _, _ = syscall.SyscallN(comMethod(obj, comRelease), uintptr(obj))
	}
}

// hresultCheck turns a failed HRESULT into an error naming the call.
func hresultCheck(call string, r uintptr) error {
	hr := uint32(r)
	if int32(hr) >= 0 {
		return nil
	}
	known := map[uint32]string{
		0x80070005: "access denied (Settings > Privacy > Microphone, and let desktop apps use it)",
		0x80070490: "no such device (is an output or input device enabled?)",
		0x88890004: "the device was removed or changed",
		0x88890008: "the device format is not supported",
		0x8889000A: "the device is in use in exclusive mode by another program",
	}
	if why, ok := known[hr]; ok {
		return fmt.Errorf("%s: %s (HRESULT 0x%08X)", call, why, hr)
	}
	return fmt.Errorf("%s: HRESULT 0x%08X", call, hr)
}

// wasapiStream is a started shared-mode capture on one endpoint.
type wasapiStream struct {
	client   unsafe.Pointer // IAudioClient
	capture  unsafe.Pointer // IAudioCaptureClient
	format   deviceFormat
	frameLen int // bytes a frame takes, nBlockAlign
	loopback bool
}

// wasapiOpen starts capturing the default output (loopback) or input. It must
// run on a thread that has initialized COM, and the stream stays on it.
func wasapiOpen(loopback bool) (*wasapiStream, error) {
	var enumerator unsafe.Pointer
	r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if err := hresultCheck("CoCreateInstance(MMDeviceEnumerator)", r); err != nil {
		return nil, err
	}
	defer comObjectRelease(enumerator)

	flow := uintptr(eCapture)
	if loopback {
		flow = eRender
	}
	var device unsafe.Pointer
	r, _, _ = syscall.SyscallN(comMethod(enumerator, enumeratorDefaultEndpointGet), uintptr(enumerator),
		flow, eConsole, uintptr(unsafe.Pointer(&device)))
	if err := hresultCheck("GetDefaultAudioEndpoint", r); err != nil {
		return nil, err
	}
	defer comObjectRelease(device)

	s := &wasapiStream{loopback: loopback}
	r, _, _ = syscall.SyscallN(comMethod(device, deviceActivate), uintptr(device),
		uintptr(unsafe.Pointer(&iidIAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&s.client)))
	if err := hresultCheck("IMMDevice.Activate(IAudioClient)", r); err != nil {
		return nil, err
	}
	if err := s.initialize(); err != nil {
		s.release()
		return nil, err
	}
	return s, nil
}

func (s *wasapiStream) initialize() error {
	var wfx unsafe.Pointer
	r, _, _ := syscall.SyscallN(comMethod(s.client, clientMixFormatGet), uintptr(s.client), uintptr(unsafe.Pointer(&wfx)))
	if err := hresultCheck("IAudioClient.GetMixFormat", r); err != nil {
		return err
	}
	defer windows.CoTaskMemFree(wfx)
	// cbSize, at byte 16, counts the bytes after the 18 of WAVEFORMATEX.
	size := 18 + int(*(*uint16)(unsafe.Add(wfx, 16)))
	raw := append([]byte(nil), unsafe.Slice((*byte)(wfx), size)...)
	f, err := waveFormatParse(raw)
	if err != nil {
		return err
	}
	s.format, s.frameLen = f, int(*(*uint16)(unsafe.Add(wfx, 12)))
	if s.frameLen != f.bytesPerFrame() {
		return fmt.Errorf("mix format %v: block align %d, want %d", f, s.frameLen, f.bytesPerFrame())
	}

	var flags uintptr
	if s.loopback {
		flags = audclntStreamFlagLoopback
	}
	r, _, _ = syscall.SyscallN(comMethod(s.client, clientInitialize), uintptr(s.client),
		audclntShareModeShared, flags, uintptr(wasapiBufferDuration), 0, uintptr(wfx), 0)
	if err := hresultCheck("IAudioClient.Initialize", r); err != nil {
		return err
	}
	r, _, _ = syscall.SyscallN(comMethod(s.client, clientServiceGet), uintptr(s.client),
		uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&s.capture)))
	if err := hresultCheck("IAudioClient.GetService(IAudioCaptureClient)", r); err != nil {
		return err
	}
	r, _, _ = syscall.SyscallN(comMethod(s.client, clientStart), uintptr(s.client))
	return hresultCheck("IAudioClient.Start", r)
}

func (s *wasapiStream) release() {
	if s.client != nil {
		_, _, _ = syscall.SyscallN(comMethod(s.client, clientStop), uintptr(s.client))
	}
	comObjectRelease(s.capture)
	comObjectRelease(s.client)
}

// packetsRead takes every packet waiting and returns their bytes, and whether
// there were any.
func (s *wasapiStream) packetsRead() ([]byte, bool, error) {
	var raw []byte
	got := false
	for {
		var next uint32
		r, _, _ := syscall.SyscallN(comMethod(s.capture, captureNextPacketSizeGet), uintptr(s.capture), uintptr(unsafe.Pointer(&next)))
		if err := hresultCheck("IAudioCaptureClient.GetNextPacketSize", r); err != nil {
			return raw, got, err
		}
		if next == 0 {
			return raw, got, nil
		}
		var buf unsafe.Pointer
		var frames, flags uint32
		r, _, _ = syscall.SyscallN(comMethod(s.capture, captureBufferGet), uintptr(s.capture),
			uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0)
		if err := hresultCheck("IAudioCaptureClient.GetBuffer", r); err != nil {
			return raw, got, err
		}
		n := int(frames) * s.frameLen
		if flags&audclntBufferFlagSilent != 0 || buf == nil {
			raw = append(raw, make([]byte, n)...)
		} else {
			raw = append(raw, unsafe.Slice((*byte)(buf), n)...)
		}
		got = true
		r, _, _ = syscall.SyscallN(comMethod(s.capture, captureBufferRelease), uintptr(s.capture), uintptr(frames))
		if err := hresultCheck("IAudioCaptureClient.ReleaseBuffer", r); err != nil {
			return raw, got, err
		}
	}
}

// start is Start through WASAPI, on o with its defaults set.
//
// "monitor" is WASAPI loopback of the default output, what is playing. ""
// and "default" are the default input. Both are converted from the device's
// mix format to o's rate and channels.
func (o Options) start(write func([]float32) error) (func(), error) {
	var loopback bool
	switch o.Source {
	case "", "default":
	case "monitor":
		loopback = true
	default:
		return nil, fmt.Errorf("audio source %q: on Windows the source is monitor (what is playing) or default (the input)", o.Source)
	}

	opened := make(chan error, 1)
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		// COM objects belong to the thread that made them.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED)
		switch {
		case err == nil, errors.Is(err, syscall.Errno(1)): // S_OK, S_FALSE
			defer windows.CoUninitialize()
		case errors.Is(err, syscall.Errno(windows.RPC_E_CHANGED_MODE)):
			// Already initialized as apartment threaded; WASAPI works in either.
		default:
			opened <- fmt.Errorf("CoInitializeEx: %w", err)
			return
		}
		s, err := wasapiOpen(loopback)
		if err != nil {
			opened <- err
			return
		}
		defer s.release()
		opened <- nil
		what := "the default input"
		if loopback {
			what = "what the default output plays (loopback)"
		}
		log.Printf("audiocap: capturing %s through WASAPI (%v)", what, s.format)
		if err := s.run(o, write, quit); err != nil {
			log.Printf("audiocap: %v", err)
		}
	}()
	if err := <-opened; err != nil {
		<-done
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			close(quit)
			<-done
		})
	}, nil
}

// run polls the stream until quit closes or write fails.
func (s *wasapiStream) run(o Options, write func([]float32) error, quit <-chan struct{}) error {
	conv, err := converterNew(s.format, o.SampleRate, o.Channels)
	if err != nil {
		return err
	}
	period := min(max(time.Duration(o.Latency*float64(time.Second))/2, 5*time.Millisecond), 20*time.Millisecond)
	if o.Latency == 0 {
		period = 10 * time.Millisecond
	}
	tick := time.NewTicker(period)
	defer tick.Stop()
	lastAudio, filledTo := time.Now(), time.Time{}
	for {
		select {
		case <-quit:
			return nil
		case <-tick.C:
		}
		raw, got, err := s.packetsRead()
		now := time.Now()
		if got {
			lastAudio, filledTo = now, time.Time{}
		} else if s.loopback && now.Sub(lastAudio) > loopbackSilenceAfter {
			from := filledTo
			if from.IsZero() {
				from = lastAudio
			}
			frames := int(now.Sub(from).Seconds() * float64(s.format.rate))
			// Advanced by exactly the frames made, so rounding never adds up.
			raw = make([]byte, frames*s.frameLen)
			filledTo = from.Add(time.Duration(frames) * time.Second / time.Duration(s.format.rate))
		}
		if len(raw) > 0 {
			if p := conv.convert(raw); len(p) > 0 {
				if werr := write(p); werr != nil {
					return nil // the reader went away
				}
			}
		}
		if err != nil {
			return err
		}
	}
}
