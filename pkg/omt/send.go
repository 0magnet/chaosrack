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
// Ported to Go from libomtnet: OMTSend.cs and OMTChannel.cs.

package omt

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/0magnet/chaosrack/pkg/vmx"
)

// Errors of the sender.
var (
	ErrClosed     = errors.New("omt: closed")
	ErrNoPort     = errors.New("omt: no free port in 6400-6600")
	ErrVideo      = errors.New("omt: video frame out of range")
	ErrVideoCodec = errors.New("omt: video codec not supported")
)

// VideoFrame is a picture to send or one received. Data holds the picture
// in Codec's layout, rows Stride bytes apart; UYVA is UYVY followed by an
// alpha plane of half the stride.
type VideoFrame struct {
	Codec       Codec
	Width       int
	Height      int
	Stride      int
	FrameRateN  int
	FrameRateD  int
	AspectRatio float32
	Flags       VideoFlags
	ColorSpace  ColorSpace
	Timestamp   int64 // 100 ns units; -1 has the sender count it
	Data        []byte
	Metadata    string
}

// SenderConfig sets up a Sender.
type SenderConfig struct {
	// Name is the source's name; receivers see it as "HOST (Name)".
	Name string
	// Quality fixes the encoder's profile. QualityDefault follows what the
	// receivers ask for (OMTSend.cs CreateCodec).
	Quality  Quality
	Identity *Identity
	// Listener replaces the dual-stack listener on the first free port of
	// 6400 to 6600.
	Listener net.Listener
	// AdvertiseOff leaves the source out of DNS-SD.
	AdvertiseOff bool
	// Threads is how many goroutines encode a frame, every core by default.
	// The bytes are the same at any count.
	Threads int
}

// Sender serves one source to any number of receivers (OMTSend).
type Sender struct {
	cfg      SenderConfig
	listener net.Listener
	address  string
	advert   *Advertisement

	mu          sync.Mutex
	conns       []*senderConn
	tally       Tally
	metadata    []string // sent to each new connection
	identityXML string
	suggested   Quality
	closed      bool

	videoMu    sync.Mutex
	codec      *vmx.Codec
	codecKey   [5]int
	videoBuf   []byte
	videoClock *clock

	audioMu    sync.Mutex
	audioBuf   []byte
	audioClock *clock

	received chan Metadata
	wg       sync.WaitGroup
}

// Metadata is XML a peer sent, with its timestamp.
type Metadata struct {
	Timestamp int64
	XML       string
	From      net.Addr
}

// senderConn is a receiver's connection (OMTChannel).
type senderConn struct {
	conn      net.Conn
	subs      atomic.Uint32
	preview   atomic.Bool
	tally     Tally // under Sender.mu
	suggested Quality
	queueAV   chan []byte
	queueMeta chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

// subscriptions are the frame types the receiver subscribed to.
func (c *senderConn) subscriptions() FrameType {
	return FrameType(c.subs.Load()) //nolint:gosec // holds FrameType bits alone
}

// SenderListen opens a sender, and advertises it unless cfg says not to.
func SenderListen(cfg SenderConfig) (*Sender, error) {
	s := &Sender{
		cfg:        cfg,
		listener:   cfg.Listener,
		suggested:  cfg.Quality,
		videoClock: clockNew(false),
		audioClock: clockNew(true),
		received:   make(chan Metadata, MetadataQueueMax),
	}
	if s.listener == nil {
		var err error
		if s.listener, err = listenFirstFree(); err != nil {
			return nil, err
		}
	}
	s.address = AddressFullName(Hostname(), cfg.Name)
	if cfg.Identity != nil {
		s.identityXML = cfg.Identity.XML()
	}
	if !cfg.AdvertiseOff {
		a, err := Advertise(s.address, s.Port())
		if err != nil {
			_ = s.listener.Close() //nolint:errcheck // closing on the way out
			return nil, err
		}
		s.advert = a
	}
	s.wg.Go(s.acceptLoop)
	return s, nil
}

// listenFirstFree listens on the first free port of 6400 to 6600, IPv6 and
// IPv4 both (OMTSend.cs, OMTSend's constructor).
func listenFirstFree() (net.Listener, error) {
	for p := PortStart; p <= PortEnd; p++ {
		l, err := net.Listen("tcp", ":"+strconv.Itoa(p)) //nolint:gosec // a source is for every receiver on the network (OMTSend.cs binds IPv6Any)
		if err == nil {
			return l, nil
		}
	}
	return nil, ErrNoPort
}

// Port is the port the sender listens on.
func (s *Sender) Port() int {
	if a, ok := s.listener.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// Address is the source's full name, "HOST (Name)".
func (s *Sender) Address() string { return s.address }

// URL is omt://host:port.
func (s *Sender) URL() string { return URLPrefix + Hostname() + ":" + strconv.Itoa(s.Port()) }

// Connections is how many receivers are connected.
func (s *Sender) Connections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.conns)
}

// Tally is the receivers' tally combined: on preview or program if any
// receiver says so (OMTSend.cs GetTallyInternal).
func (s *Sender) Tally() Tally {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tally
}

// ConnectionMetadataAdd adds XML sent to every receiver as it connects.
func (s *Sender) ConnectionMetadataAdd(xml string) {
	s.mu.Lock()
	s.metadata = append(s.metadata, xml)
	s.mu.Unlock()
}

// IdentitySet sets the sender's OMTInfo and sends it to the receivers.
func (s *Sender) IdentitySet(id Identity) {
	x := id.XML()
	s.mu.Lock()
	s.identityXML = x
	s.mu.Unlock()
	s.MetadataSend(x)
}

// MetadataReceive is the next XML a receiver sent that was not a command.
func (s *Sender) MetadataReceive(ctx context.Context) (Metadata, error) {
	select {
	case m := <-s.received:
		return m, nil
	case <-ctx.Done():
		return Metadata{}, ctx.Err()
	}
}

// Close stops the sender and drops its receivers.
func (s *Sender) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	conns := s.conns
	s.conns = nil
	s.mu.Unlock()
	if s.advert != nil {
		s.advert.Close()
	}
	err := s.listener.Close()
	for _, c := range conns {
		c.close()
	}
	s.wg.Wait()
	return err
}

func (s *Sender) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		c := &senderConn{
			conn:      conn,
			queueAV:   make(chan []byte, 4),
			queueMeta: make(chan []byte, 64),
			done:      make(chan struct{}),
		}
		// A new connection hears the sender's identity, the connection
		// metadata and the tally first (OMTSend.cs OnAccept).
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			_ = conn.Close() //nolint:errcheck // closing on the way out
			return
		}
		if s.identityXML != "" {
			c.enqueue(metadataFrame(s.identityXML), true)
		}
		for _, m := range s.metadata {
			c.enqueue(metadataFrame(m), true)
		}
		c.enqueue(metadataFrame(tallyCommand(s.tally)), true)
		s.conns = append(s.conns, c)
		s.mu.Unlock()
		s.wg.Go(func() { c.writeLoop() })
		s.wg.Go(func() { s.readLoop(c) })
	}
}

// metadataFrame is a metadata frame of xml, as bytes on the wire.
func metadataFrame(xml string) []byte {
	f := Frame{Type: FrameMetadata, Data: []byte(xml)}
	return f.Append(nil)
}

// enqueue queues a frame to write. Video and audio are dropped when the
// connection is behind, as OMTChannel.Send drops them when its send pool
// is spent; metadata waits for room.
func (c *senderConn) enqueue(b []byte, meta bool) bool {
	if meta {
		select {
		case c.queueMeta <- b:
			return true
		case <-c.done:
			return false
		}
	}
	select {
	case c.queueAV <- b:
		return true
	default:
		return false
	}
}

func (c *senderConn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close() //nolint:errcheck // closing on the way out
	})
}

func (c *senderConn) writeLoop() {
	defer c.close()
	w := bufio.NewWriterSize(c.conn, 1<<16)
	for {
		var b []byte
		select {
		case b = <-c.queueMeta:
		default:
			select {
			case b = <-c.queueMeta:
			case b = <-c.queueAV:
			case <-c.done:
				return
			}
		}
		if _, err := w.Write(b); err != nil {
			return
		}
		if len(c.queueMeta) == 0 && len(c.queueAV) == 0 {
			if err := w.Flush(); err != nil {
				return
			}
		}
	}
}

// readLoop reads the receiver's commands and metadata (OMTChannel.cs
// ProcessMetadata).
func (s *Sender) readLoop(c *senderConn) {
	defer s.connRemove(c)
	r := bufio.NewReaderSize(c.conn, 1<<16)
	var f Frame
	var buf []byte
	for {
		var err error
		if buf, err = FrameRead(r, &f, buf); err != nil {
			return
		}
		if f.Type != FrameMetadata {
			continue
		}
		x := MetadataText(f.Data)
		switch {
		case x == commandSubscribeVideo:
			c.subs.Or(uint32(FrameVideo))
		case x == commandSubscribeAudio:
			c.subs.Or(uint32(FrameAudio))
		case x == commandSubscribeMetadata:
			c.subs.Or(uint32(FrameMetadata))
		case x == commandPreviewOn:
			c.preview.Store(true)
		case x == commandPreviewOff:
			c.preview.Store(false)
		case len(x) > len(prefixQuality) && x[:len(prefixQuality)] == prefixQuality:
			if q, ok := qualityCommandParse(x); ok {
				s.mu.Lock()
				c.suggested = q
				s.mu.Unlock()
			}
		default:
			if t, ok := tallyParse(x); ok {
				s.tallySet(c, t)
				continue
			}
			select {
			case s.received <- Metadata{Timestamp: f.Timestamp, XML: x, From: c.conn.RemoteAddr()}:
			default:
			}
		}
	}
}

// tallySet records a receiver's tally and tells the receivers the combined
// one when it changes (OMTSend.cs OnTallyChanged).
func (s *Sender) tallySet(c *senderConn, t Tally) {
	s.mu.Lock()
	c.tally = t
	changed := s.tallyUpdate()
	s.mu.Unlock()
	if changed {
		s.MetadataSend(tallyCommand(s.Tally()))
	}
}

// tallyUpdate combines the tallies, under s.mu, and reports a change.
func (s *Sender) tallyUpdate() bool {
	var t Tally
	for _, c := range s.conns {
		t.Preview = t.Preview || c.tally.Preview
		t.Program = t.Program || c.tally.Program
	}
	changed := t != s.tally
	s.tally = t
	return changed
}

func (s *Sender) connRemove(c *senderConn) {
	c.close()
	s.mu.Lock()
	for i, x := range s.conns {
		if x == c {
			s.conns = append(s.conns[:i:i], s.conns[i+1:]...)
			break
		}
	}
	changed := s.tallyUpdate()
	s.mu.Unlock()
	if changed {
		s.MetadataSend(tallyCommand(s.Tally()))
	}
}

// MetadataSend sends XML to the receivers that subscribed to metadata
// (OMTSend.cs SendMetadata).
func (s *Sender) MetadataSend(xml string) int {
	b := metadataFrame(xml)
	s.mu.Lock()
	conns := append([]*senderConn(nil), s.conns...)
	s.mu.Unlock()
	n := 0
	for _, c := range conns {
		if c.subscriptions()&FrameMetadata != 0 && c.enqueue(b, true) {
			n++
		}
	}
	return n
}

// broadcast queues a video or audio frame to each receiver subscribed to
// it, the preview form to those in preview, and keeps the highest quality
// a video receiver asks for (OMTSend.cs Send).
func (s *Sender) broadcast(t FrameType, full, preview []byte) int {
	s.mu.Lock()
	conns := append([]*senderConn(nil), s.conns...)
	suggested := QualityDefault
	for _, c := range conns {
		if c.subscriptions()&FrameVideo != 0 && c.suggested > suggested {
			suggested = c.suggested
		}
	}
	if s.cfg.Quality == QualityDefault {
		s.suggested = suggested
	}
	s.mu.Unlock()
	n := 0
	for _, c := range conns {
		if c.subscriptions()&t != t {
			continue
		}
		b := full
		if preview != nil && c.preview.Load() {
			b = preview
		}
		if len(b) > VideoMaxSize {
			continue
		}
		if c.enqueue(b, false) {
			n++
		}
	}
	return n
}

// profileOf is the encoder profile for a quality (OMTSend.cs CreateCodec,
// and OMTVMX1Codec.cs taking Default as OMT_SQ).
func profileOf(q Quality) vmx.Profile {
	switch {
	case q >= QualityHigh:
		return vmx.ProfileOMTHQ
	case q >= QualityMedium:
		return vmx.ProfileOMTSQ
	case q >= QualityLow:
		return vmx.ProfileOMTLQ
	}
	return vmx.ProfileOMTSQ
}

// codecFor is the encoder for a frame, made again when the size, profile
// or color space changes, at the last quality (OMTSend.cs CreateCodec).
func (s *Sender) codecFor(v *VideoFrame) (*vmx.Codec, error) {
	s.mu.Lock()
	prof := profileOf(s.suggested)
	s.mu.Unlock()
	fps := 0
	if v.FrameRateD > 0 {
		fps = v.FrameRateN / v.FrameRateD
	}
	key := [5]int{v.Width, v.Height, int(prof), int(v.ColorSpace), fps}
	if s.codec != nil && key == s.codecKey {
		return s.codec, nil
	}
	c, err := vmx.New(v.Width, v.Height, prof, vmx.ColorSpace(v.ColorSpace))
	if err != nil {
		return nil, err
	}
	if s.codec != nil {
		c.QualitySet(s.codec.Quality())
	}
	threads := s.cfg.Threads
	if threads <= 0 {
		threads = runtime.NumCPU()
	}
	c.ThreadsSet(threads)
	s.codec, s.codecKey = c, key
	return c, nil
}

// subscribed reports whether a receiver takes frames of type t.
func (s *Sender) subscribed(t FrameType) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.conns {
		if c.subscriptions()&t == t {
			return true
		}
	}
	return false
}

// VideoSend encodes a picture as VMX1 and sends it to the receivers that
// subscribed to video. It takes UYVY, UYVA, YUY2 and BGRA, and VMX1 as it
// is; BGRA and UYVA keep their alpha only with the VideoAlpha flag
// (OMTSend.cs SendVideo). It reports how many receivers it went to.
func (s *Sender) VideoSend(v *VideoFrame) (int, error) {
	s.videoMu.Lock()
	defer s.videoMu.Unlock()
	if v.Width < 16 || v.Height < 16 || v.Stride < v.Width || len(v.Data) == 0 {
		return 0, fmt.Errorf("%w: %dx%d stride %d", ErrVideo, v.Width, v.Height, v.Stride)
	}
	if !s.subscribed(FrameVideo) {
		return 0, nil // nobody to encode for
	}
	flags := v.Flags
	alpha := flags&VideoAlpha != 0
	var data []byte
	previewLen := 0
	if v.Codec == CodecVMX1 {
		data, previewLen = v.Data, len(v.Data)
	} else {
		c, err := s.codecFor(v)
		if err != nil {
			return 0, err
		}
		switch {
		case v.Codec == CodecUYVY || (v.Codec == CodecUYVA && !alpha):
			err = c.EncodeUYVY(v.Data, v.Stride)
		case v.Codec == CodecUYVA:
			err = c.EncodeUYVA(v.Data, v.Stride)
		case v.Codec == CodecYUY2:
			err = c.EncodeYUY2(v.Data, v.Stride)
		case v.Codec == CodecBGRA && alpha:
			err = c.EncodeBGRA(v.Data, v.Stride)
		case v.Codec == CodecBGRA:
			err = c.EncodeBGRX(v.Data, v.Stride)
		default:
			err = fmt.Errorf("%w: %08x", ErrVideoCodec, uint32(v.Codec))
		}
		if err != nil {
			return 0, err
		}
		s.videoBuf = c.Append(s.videoBuf[:0])
		data, previewLen = s.videoBuf, c.EncodedPreviewLength()
	}
	f := Frame{
		Type:      FrameVideo,
		Timestamp: s.videoClock.stamp(v.Timestamp, v.FrameRateN, v.FrameRateD, 0, 0),
		Video: VideoHeader{Codec: CodecVMX1, Width: int32(v.Width), Height: int32(v.Height), //nolint:gosec // at most 7680x4320
			FrameRateN: int32(v.FrameRateN), FrameRateD: int32(v.FrameRateD), AspectRatio: v.AspectRatio, //nolint:gosec // frame rates are small
			Flags: flags, ColorSpace: v.ColorSpace},
		Data:     data,
		Metadata: metadataBytes(v.Metadata),
	}
	full := f.Append(nil)
	// A receiver in preview gets the DC alone and the frame's metadata
	// (OMTSend.cs:756). libomtnet sends the bytes after the DC in place of
	// the metadata there; this sends the metadata itself.
	f.Video.Flags |= VideoPreview
	f.Data = data[:previewLen]
	preview := f.Append(nil)
	return s.broadcast(FrameVideo, full, preview), nil
}

// AudioSend sends planar float audio to the receivers that subscribed to
// audio, as FPA1 (OMTSend.cs SendAudio).
func (s *Sender) AudioSend(a *AudioFrame) (int, error) {
	s.audioMu.Lock()
	defer s.audioMu.Unlock()
	if a.Channels < 1 || a.Channels > audioChannelsLimit || a.SampleRate <= 0 || a.SamplesPerChannel <= 0 ||
		len(a.Samples) < a.Channels*a.SamplesPerChannel || a.Channels*a.SamplesPerChannel*4 > AudioMaxSize {
		return 0, ErrAudio
	}
	var active uint32
	s.audioBuf, active = fpa1Encode(s.audioBuf[:0], a)
	f := Frame{
		Type:      FrameAudio,
		Timestamp: s.audioClock.stamp(a.Timestamp, 0, 0, a.SampleRate, a.SamplesPerChannel),
		Audio: AudioHeader{Codec: CodecFPA1, SampleRate: int32(a.SampleRate), SamplesPerChannel: int32(a.SamplesPerChannel), //nolint:gosec // checked above
			Channels: int32(a.Channels), ActiveChannels: active}, //nolint:gosec // checked above
		Data:     s.audioBuf,
		Metadata: metadataBytes(a.Metadata),
	}
	return s.broadcast(FrameAudio, f.Append(nil), nil), nil
}
