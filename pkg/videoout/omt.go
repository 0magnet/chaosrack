package videoout

import (
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/omt"
)

// omtNameDefault is the source's name when --video-out is a bare "omt".
const omtNameDefault = "chaosrack"

// omtTarget reports whether target asks for an Open Media Transport source,
// omt or omt:NAME, and its name.
func omtTarget(target string) (string, bool) {
	if target == "omt" {
		return omtNameDefault, true
	}
	name, ok := strings.CutPrefix(target, "omt:")
	if !ok {
		return "", false
	}
	if name == "" {
		name = omtNameDefault
	}
	return name, true
}

// omtSink sends frames as an OMT source (pkg/omt), found on the network
// by DNS-SD as "HOST (NAME)".
type omtSink struct {
	s     *omt.Sender
	fps   int
	bgra  []byte
	audio sync.Mutex
	plane []float32
}

func omtOpen(name string, fps int) (*omtSink, error) {
	s, err := omt.SenderListen(omt.SenderConfig{Name: name,
		Identity: &omt.Identity{ProductName: "chaosrack", Manufacturer: "0magnet"}})
	if err != nil {
		return nil, err
	}
	return &omtSink{s: s, fps: fps}, nil
}

func (o *omtSink) frame(rgb []byte, w, h int) error {
	o.bgra = grow(o.bgra, 4*w*h)
	for i := range w * h {
		o.bgra[4*i], o.bgra[4*i+1], o.bgra[4*i+2], o.bgra[4*i+3] = rgb[3*i+2], rgb[3*i+1], rgb[3*i], 255
	}
	cs := omt.ColorSpaceBT601
	if h >= 720 {
		cs = omt.ColorSpaceBT709
	}
	_, err := o.s.VideoSend(&omt.VideoFrame{Codec: omt.CodecBGRA, Width: w, Height: h, Stride: 4 * w,
		FrameRateN: o.fps, FrameRateD: 1, AspectRatio: float32(w) / float32(h), ColorSpace: cs,
		Timestamp: -1, Data: o.bgra})
	return err
}

// audioSend sends stereo samples at rate.
func (o *omtSink) audioSend(left, right []float32, rate int) error {
	o.audio.Lock()
	defer o.audio.Unlock()
	n := len(left)
	if cap(o.plane) < 2*n {
		o.plane = make([]float32, 2*n)
	}
	o.plane = o.plane[:2*n]
	copy(o.plane, left)
	copy(o.plane[n:], right[:n])
	_, err := o.s.AudioSend(&omt.AudioFrame{SampleRate: rate, Channels: 2, SamplesPerChannel: n, Timestamp: -1, Samples: o.plane})
	return err
}

func (o *omtSink) Close() error { return o.s.Close() }
