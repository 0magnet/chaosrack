// MIT License
//
// Copyright (c) 2025 Open Media Transport Contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Ported to Go from libomtnet: OMTReceive.cs.

package omt

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"runtime"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/vmx"
)

// ReceiverConfig sets up a Receiver.
type ReceiverConfig struct {
	// Address is omt://host:port or host:port. A full name, "HOST (Name)",
	// needs Browser to find it.
	Address string
	Browser *Browser
	// Types are the frames wanted, video, audio and metadata when 0.
	Types FrameType
	// Preview asks for the 1/8 size preview of the video alone.
	Preview bool
	// Quality is the quality to suggest to the sender.
	Quality Quality
	// Format is the layout video is decoded to: CodecUYVY by default,
	// CodecUYVA, CodecBGRA, or CodecVMX1 to leave it encoded. UYVA and BGRA
	// carry alpha when the frame has it, and are opaque otherwise.
	Format Codec
	// Dialer replaces net.Dialer.
	Dialer interface {
		DialContext(ctx context.Context, network, address string) (net.Conn, error)
	}
}

// Receiver receives one source (OMTReceive). It does not reconnect; once
// a connection drops, the calls return its error.
type Receiver struct {
	cfg   ReceiverConfig
	video *receiverConn // video and metadata, or metadata alone
	audio *receiverConn

	videoQueue chan *VideoFrame
	audioQueue chan *AudioFrame
	metaQueue  chan Metadata
	done       chan struct{}
	closeOnce  sync.Once
	errMu      sync.Mutex
	err        error

	mu       sync.Mutex
	tally    Tally // the sender's, as it reports it
	identity Identity
	codec    *vmx.Codec
}

type receiverConn struct {
	conn net.Conn
	mu   sync.Mutex
	w    *bufio.Writer
}

func (c *receiverConn) send(x string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.w.Write(metadataFrame(x)); err != nil {
		return err
	}
	return c.w.Flush()
}

// addressResolve is host:port for an address (OMTDiscovery.cs:362
// CreateFromUrl, FindByFullNameOrUrl).
func addressResolve(ctx context.Context, cfg *ReceiverConfig) (string, error) {
	a := cfg.Address
	if strings.HasPrefix(strings.ToLower(a), URLPrefix) {
		u, err := url.Parse(a)
		if err != nil || u.Port() == "" {
			return "", fmt.Errorf("omt: address %q has no port", a)
		}
		return u.Host, nil
	}
	if _, _, ok := AddressSplit(a); ok {
		if cfg.Browser == nil {
			return "", fmt.Errorf("omt: %q is a full name and there is no browser to find it", a)
		}
		s, err := cfg.Browser.Find(ctx, a)
		if err != nil {
			return "", err
		}
		return strings.TrimPrefix(s.URL(), URLPrefix), nil
	}
	return a, nil
}

// ReceiverDial connects to a source: a connection for video and metadata
// and one for audio, as OMTReceive.cs:419-453 makes them.
func ReceiverDial(ctx context.Context, cfg ReceiverConfig) (*Receiver, error) {
	if cfg.Types == 0 {
		cfg.Types = FrameVideo | FrameAudio | FrameMetadata
	}
	if cfg.Format == 0 {
		cfg.Format = CodecUYVY
	}
	addr, err := addressResolve(ctx, &cfg)
	if err != nil {
		return nil, err
	}
	dial := cfg.Dialer
	if dial == nil {
		dial = &net.Dialer{}
	}
	r := &Receiver{
		cfg:        cfg,
		videoQueue: make(chan *VideoFrame, 2),
		audioQueue: make(chan *AudioFrame, 8),
		metaQueue:  make(chan Metadata, MetadataQueueMax),
		done:       make(chan struct{}),
	}
	open := func() (*receiverConn, error) {
		conn, err := dial.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, err
		}
		return &receiverConn{conn: conn, w: bufio.NewWriter(conn)}, nil
	}
	var cmds []string
	if cfg.Types&(FrameVideo|FrameMetadata) != 0 {
		if r.video, err = open(); err != nil {
			return nil, err
		}
		cmds = []string{commandSubscribeMetadata}
		if cfg.Types&FrameVideo != 0 {
			if cfg.Preview {
				cmds = append(cmds, commandPreviewOn)
			}
			cmds = append(cmds, commandSubscribeVideo, qualityCommand(cfg.Quality), tallyCommand(Tally{}))
		}
		for _, x := range cmds {
			if err := r.video.send(x); err != nil {
				r.Close()
				return nil, err
			}
		}
		go r.readLoop(r.video)
	}
	if cfg.Types&FrameAudio != 0 {
		if r.audio, err = open(); err != nil {
			r.Close()
			return nil, err
		}
		cmds = nil
		if cfg.Types&FrameVideo == 0 {
			cmds = append(cmds, commandSubscribeMetadata)
		}
		cmds = append(cmds, commandSubscribeAudio)
		for _, x := range cmds {
			if err := r.audio.send(x); err != nil {
				r.Close()
				return nil, err
			}
		}
		go r.readLoop(r.audio)
	}
	return r, nil
}

func (r *Receiver) fail(err error) {
	r.errMu.Lock()
	if r.err == nil {
		r.err = err
	}
	r.errMu.Unlock()
	r.Close()
}

// Err is why the receiver stopped, ErrClosed when it was closed.
func (r *Receiver) Err() error {
	r.errMu.Lock()
	defer r.errMu.Unlock()
	if r.err == nil {
		return ErrClosed
	}
	return r.err
}

func (r *Receiver) readLoop(c *receiverConn) {
	br := bufio.NewReaderSize(c.conn, 1<<16)
	var f Frame
	var buf []byte
	for {
		var err error
		if buf, err = FrameRead(br, &f, buf); err != nil {
			r.fail(err)
			return
		}
		switch f.Type {
		case FrameMetadata:
			r.metadataTake(&f)
		case FrameVideo:
			if v, err := r.videoDecode(&f); err == nil {
				queueLatest(r.videoQueue, v)
			}
		case FrameAudio:
			a := &AudioFrame{SampleRate: int(f.Audio.SampleRate), Channels: int(f.Audio.Channels),
				SamplesPerChannel: int(f.Audio.SamplesPerChannel), Timestamp: f.Timestamp, Metadata: MetadataText(f.Metadata)}
			if f.Audio.Codec != CodecFPA1 {
				continue
			}
			if a.Samples, err = fpa1Decode(nil, f.Data, &f.Audio); err == nil {
				queueLatest(r.audioQueue, a)
			}
		}
	}
}

// queueLatest queues v, dropping the oldest when the queue is full.
func queueLatest[T any](q chan T, v T) {
	for {
		select {
		case q <- v:
			return
		default:
		}
		select {
		case <-q:
		default:
		}
	}
}

// metadataTake keeps the sender's tally and identity, and queues the rest
// (OMTChannel.cs ProcessMetadata, OMTReceive.cs).
func (r *Receiver) metadataTake(f *Frame) {
	x := MetadataText(f.Data)
	if t, ok := tallyParse(x); ok {
		r.mu.Lock()
		r.tally = t
		r.mu.Unlock()
		return
	}
	if id, ok := identityParse(x); ok {
		r.mu.Lock()
		r.identity = id
		r.mu.Unlock()
	}
	select {
	case r.metaQueue <- Metadata{Timestamp: f.Timestamp, XML: x}:
	default:
	}
}

// videoDecode decodes a VMX1 frame to the configured layout; a preview
// frame decodes to the preview's size.
func (r *Receiver) videoDecode(f *Frame) (*VideoFrame, error) {
	h := &f.Video
	v := &VideoFrame{Codec: r.cfg.Format, Width: int(h.Width), Height: int(h.Height), FrameRateN: int(h.FrameRateN),
		FrameRateD: int(h.FrameRateD), AspectRatio: h.AspectRatio, Flags: h.Flags, ColorSpace: h.ColorSpace,
		Timestamp: f.Timestamp, Metadata: MetadataText(f.Metadata)}
	if h.Codec != CodecVMX1 {
		return nil, ErrVideoCodec
	}
	if r.cfg.Format == CodecVMX1 {
		v.Data = append([]byte(nil), f.Data...)
		return v, nil
	}
	r.mu.Lock()
	c := r.codec
	r.mu.Unlock()
	if c == nil || func() bool { w, hh := c.Size(); return w != v.Width || hh != v.Height }() || c.ColorSpace() != colorSpaceOf(h) {
		var err error
		if c, err = vmx.New(v.Width, v.Height, vmx.ProfileDefault, vmx.ColorSpace(h.ColorSpace)); err != nil {
			return nil, err
		}
		c.ThreadsSet(runtime.NumCPU())
		r.mu.Lock()
		r.codec = c
		r.mu.Unlock()
	}
	if err := c.Load(f.Data); err != nil {
		return nil, err
	}
	preview := h.Flags&VideoPreview != 0
	if preview {
		v.Width, v.Height = c.PreviewSize()
	}
	alpha := h.Flags&VideoAlpha != 0
	var err error
	switch r.cfg.Format {
	case CodecUYVA:
		v.Stride = v.Width * 2
		v.Data = make([]byte, v.Stride*v.Height+v.Width*v.Height)
		if !alpha {
			for i := v.Stride * v.Height; i < len(v.Data); i++ {
				v.Data[i] = 255
			}
			err = decodeWith(c, preview, v, (*vmx.Codec).DecodeUYVY, (*vmx.Codec).DecodePreviewUYVY)
		} else {
			err = decodeWith(c, preview, v, (*vmx.Codec).DecodeUYVA, (*vmx.Codec).DecodePreviewUYVA)
		}
	case CodecBGRA:
		v.Stride = v.Width * 4
		v.Data = make([]byte, v.Stride*v.Height)
		if alpha {
			err = decodeWith(c, preview, v, (*vmx.Codec).DecodeBGRA, (*vmx.Codec).DecodePreviewBGRA)
		} else {
			err = decodeWith(c, preview, v, (*vmx.Codec).DecodeBGRX, (*vmx.Codec).DecodePreviewBGRX)
		}
	default:
		v.Codec = CodecUYVY
		v.Stride = v.Width * 2
		v.Data = make([]byte, v.Stride*v.Height)
		err = decodeWith(c, preview, v, (*vmx.Codec).DecodeUYVY, (*vmx.Codec).DecodePreviewUYVY)
	}
	return v, err
}

func decodeWith(c *vmx.Codec, preview bool, v *VideoFrame, full, small func(*vmx.Codec, []byte, int) error) error {
	if preview {
		return small(c, v.Data, v.Stride)
	}
	return full(c, v.Data, v.Stride)
}

// colorSpaceOf is the matrix a frame decodes with, as vmx takes an
// undefined one.
func colorSpaceOf(h *VideoHeader) vmx.ColorSpace {
	switch h.ColorSpace {
	case ColorSpaceBT601:
		return vmx.ColorSpaceBT601
	case ColorSpaceBT709:
		return vmx.ColorSpaceBT709
	}
	if h.Height >= 720 {
		return vmx.ColorSpaceBT709
	}
	return vmx.ColorSpaceBT601
}

// VideoReceive is the next video frame. Frames the caller is too slow for
// are dropped, the newest two kept.
func (r *Receiver) VideoReceive(ctx context.Context) (*VideoFrame, error) {
	select {
	case v := <-r.videoQueue:
		return v, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		return nil, r.Err()
	}
}

// AudioReceive is the next audio frame.
func (r *Receiver) AudioReceive(ctx context.Context) (*AudioFrame, error) {
	select {
	case a := <-r.audioQueue:
		return a, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		return nil, r.Err()
	}
}

// MetadataReceive is the next metadata the sender sent that was not its
// tally, its identity included.
func (r *Receiver) MetadataReceive(ctx context.Context) (Metadata, error) {
	select {
	case m := <-r.metaQueue:
		return m, nil
	case <-ctx.Done():
		return Metadata{}, ctx.Err()
	case <-r.done:
		return Metadata{}, r.Err()
	}
}

// metaConn is the connection commands go on.
func (r *Receiver) metaConn() (*receiverConn, error) {
	if r.video != nil {
		return r.video, nil
	}
	if r.audio != nil {
		return r.audio, nil
	}
	return nil, errors.New("omt: no connection")
}

// MetadataSend sends XML to the sender.
func (r *Receiver) MetadataSend(xml string) error {
	c, err := r.metaConn()
	if err != nil {
		return err
	}
	return c.send(xml)
}

// TallySet tells the sender whether this receiver has it on preview or
// program.
func (r *Receiver) TallySet(t Tally) error { return r.MetadataSend(tallyCommand(t)) }

// QualitySet suggests a quality to the sender.
func (r *Receiver) QualitySet(q Quality) error { return r.MetadataSend(qualityCommand(q)) }

// PreviewSet switches between the preview and the full picture.
func (r *Receiver) PreviewSet(on bool) error {
	if on {
		return r.MetadataSend(commandPreviewOn)
	}
	return r.MetadataSend(commandPreviewOff)
}

// SenderTally is the tally the sender last reported, every receiver's
// combined.
func (r *Receiver) SenderTally() Tally {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tally
}

// SenderIdentity is the OMTInfo the sender last sent.
func (r *Receiver) SenderIdentity() Identity {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.identity
}

// Close disconnects.
func (r *Receiver) Close() {
	r.closeOnce.Do(func() {
		close(r.done)
		for _, c := range []*receiverConn{r.video, r.audio} {
			if c != nil {
				_ = c.conn.Close() //nolint:errcheck // closing on the way out
			}
		}
	})
}
