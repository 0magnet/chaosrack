package omt

import (
	"bytes"
	"context"
	"errors"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFrameRoundTrip(t *testing.T) {
	frames := []Frame{
		{Type: FrameMetadata, Timestamp: 7, Data: []byte(commandSubscribeVideo)},
		{Type: FrameVideo, Timestamp: 1 << 40, Video: VideoHeader{CodecVMX1, 1920, 1080, 60000, 1001, 16.0 / 9, VideoAlpha | VideoPreview, ColorSpaceBT709},
			Data: []byte{1, 2, 3, 4, 5}, Metadata: metadataBytes(`<a b="c" />`)},
		{Type: FrameAudio, Timestamp: -3, Audio: AudioHeader{CodecFPA1, 48000, 2, 2, 3, 0}, Data: make([]byte, 16)},
	}
	var wire []byte
	for i := range frames {
		wire = frames[i].Append(wire)
	}
	// The header is little-endian: version, type, timestamp, metadata
	// length and the data length after the header (PROTOCOL.md).
	if !bytes.Equal(wire[:16], []byte{1, 1, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 29, 0, 0, 0}) {
		t.Fatalf("metadata header % x", wire[:16])
	}
	r := bytes.NewReader(wire)
	var buf []byte
	for i, want := range frames {
		var got Frame
		var err error
		if buf, err = FrameRead(r, &got, buf); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if got.Type != want.Type || got.Timestamp != want.Timestamp || got.Video != want.Video || got.Audio != want.Audio ||
			!bytes.Equal(got.Data, want.Data) || !bytes.Equal(got.Metadata, want.Metadata) {
			t.Errorf("frame %d: got %+v, want %+v", i, got, want)
		}
	}
	if MetadataText(frames[1].Metadata) != `<a b="c" />` {
		t.Errorf("metadata text %q", MetadataText(frames[1].Metadata))
	}
	bad := append([]byte(nil), wire...)
	bad[0] = 2
	if _, err := FrameRead(bytes.NewReader(bad), &Frame{}, nil); !errors.Is(err, ErrVersion) {
		t.Errorf("version 2: %v", err)
	}
	big := append([]byte(nil), wire[:16]...)
	big[12], big[13], big[14] = 0, 0, 2 // 128 KB of metadata frame
	if _, err := FrameRead(bytes.NewReader(big), &Frame{}, nil); !errors.Is(err, ErrFrameSize) {
		t.Errorf("oversized: %v", err)
	}
}

func TestCommands(t *testing.T) {
	if got := tallyCommand(Tally{Program: true}); got != `<OMTTally Preview="false" Program=="true" />` {
		t.Errorf("tally %q", got)
	}
	for _, tl := range []Tally{{}, {true, false}, {false, true}, {true, true}} {
		if got, ok := tallyParse(tallyCommand(tl)); !ok || got != tl {
			t.Errorf("tally %+v back as %+v", tl, got)
		}
	}
	if got := qualityCommand(QualityHigh); got != `<OMTSettings Quality="High" />` {
		t.Errorf("quality %q", got)
	}
	if q, ok := qualityCommandParse(`<OMTSettings Quality="Medium" />`); !ok || q != QualityMedium {
		t.Errorf("quality parse %v %v", q, ok)
	}
	id := Identity{"chaosrack", "0magnet", "1.0"}
	if got := id.XML(); got != `<OMTInfo ProductName="chaosrack" Manufacturer="0magnet" Version="1.0" />` {
		t.Errorf("identity %q", got)
	}
	if got, ok := identityParse(id.XML()); !ok || got != id {
		t.Errorf("identity back %+v", got)
	}
	if got := AddressFullName("HOST", strings.Repeat("n", 80)); len(got) != fullNameMax || !strings.HasPrefix(got, "HOST (nnn") {
		t.Errorf("full name %q (%d)", got, len(got))
	}
	if m, n, ok := AddressSplit("HOST (A (b))"); !ok || m != "HOST" || n != "A (b)" {
		t.Errorf("split %q %q", m, n)
	}
}

func TestFPA1(t *testing.T) {
	a := &AudioFrame{SampleRate: 48000, Channels: 3, SamplesPerChannel: 4,
		Samples: []float32{0.5, -1, 0.25, 0, 0, 0, 0, 0, 1, 2, 3, float32(math.Inf(1))}}
	data, active := fpa1Encode(nil, a)
	if active != 0b101 || len(data) != 2*4*4 {
		t.Fatalf("active %b, %d bytes", active, len(data))
	}
	got, err := fpa1Decode(nil, data, &AudioHeader{Codec: CodecFPA1, SampleRate: 48000, SamplesPerChannel: 4, Channels: 3, ActiveChannels: active})
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		if math.Float32bits(got[i]) != math.Float32bits(a.Samples[i]) {
			t.Fatalf("sample %d: %v, want %v", i, got[i], a.Samples[i])
		}
	}
}

func uyvyTest(w, h int) []byte {
	b := make([]byte, w*h*2)
	for y := range h {
		for x := 0; x < w; x += 2 {
			o := b[(y*w+x)*2:]
			o[0], o[1], o[2], o[3] = byte(64+x*128/w), byte(16+y*200/h), byte(64+y*128/h), byte(16+(x+1)*200/w) //nolint:gosec // small test values
		}
	}
	return b
}

func loopbackSender(t *testing.T, cfg SenderConfig) *Sender {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Listener, cfg.AdvertiseOff = l, true
	s, err := SenderListen(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() }) //nolint:errcheck // test
	return s
}

// eventually retries f until it holds or the test's time runs out.
func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	for range 500 {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSendReceive(t *testing.T) {
	id := Identity{"chaosrack", "0magnet", "test"}
	s := loopbackSender(t, SenderConfig{Name: "Rack", Identity: &id})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := ReceiverDial(ctx, ReceiverConfig{Address: "omt://127.0.0.1:" + strconv.Itoa(s.Port()), Quality: QualityHigh})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	eventually(t, "the receiver to subscribe", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.conns) == 2 && s.conns[0].subscriptions()|s.conns[1].subscriptions() == FrameVideo|FrameAudio|FrameMetadata
	})
	w, h := 320, 180
	src := uyvyTest(w, h)
	var stop sync.WaitGroup
	sending, quit := make(chan struct{}), make(chan struct{})
	stop.Go(func() {
		close(sending)
		for {
			select {
			case <-quit:
				return
			default:
			}
			if _, err := s.VideoSend(&VideoFrame{Codec: CodecUYVY, Width: w, Height: h, Stride: w * 2, FrameRateN: 30, FrameRateD: 1,
				AspectRatio: 16.0 / 9, Timestamp: -1, Data: src, Metadata: `<frame n="1" />`}); err != nil {
				t.Error(err)
				return
			}
			if _, err := s.AudioSend(&AudioFrame{SampleRate: 48000, Channels: 2, SamplesPerChannel: 4, Timestamp: -1,
				Samples: []float32{0.1, 0.2, 0.3, 0.4, 0, 0, 0, 0}}); err != nil {
				t.Error(err)
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
	defer func() { close(quit); stop.Wait() }()
	<-sending
	v, err := r.VideoReceive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Width != w || v.Height != h || v.Codec != CodecUYVY || v.FrameRateN != 30 || v.Metadata != `<frame n="1" />` {
		t.Errorf("video frame %dx%d codec %08x rate %d metadata %q", v.Width, v.Height, uint32(v.Codec), v.FrameRateN, v.Metadata)
	}
	var sum float64
	for i := range src {
		d := float64(src[i]) - float64(v.Data[i])
		sum += d * d
	}
	if psnr := 10 * math.Log10(255*255*float64(len(src))/max(sum, 1e-9)); psnr < 35 {
		t.Errorf("PSNR %.1f dB", psnr)
	}
	a, err := r.AudioReceive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if a.Channels != 2 || a.SamplesPerChannel != 4 || a.Samples[2] != 0.3 || a.Samples[5] != 0 {
		t.Errorf("audio %+v", a)
	}
	// The receiver's quality reaches the encoder's profile.
	eventually(t, "the high quality profile", func() bool {
		s.videoMu.Lock()
		defer s.videoMu.Unlock()
		return s.codecKey[2] == 199
	})
	if err := r.TallySet(Tally{Program: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the sender's tally", func() bool { return s.Tally() == Tally{Program: true} })
	eventually(t, "the receiver to hear the tally", func() bool { return r.SenderTally() == Tally{Program: true} })
	if got := r.SenderIdentity(); got != id {
		t.Errorf("identity %+v", got)
	}
	if err := r.MetadataSend(`<hello />`); err != nil {
		t.Fatal(err)
	}
	m, err := s.MetadataReceive(ctx)
	if err != nil || m.XML != `<hello />` {
		t.Errorf("sender got %q, %v", m.XML, err)
	}
	s.MetadataSend(`<back />`)
	for {
		m, err := r.MetadataReceive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if m.XML == `<back />` {
			break
		}
	}
	if err := r.PreviewSet(true); err != nil {
		t.Fatal(err)
	}
	for {
		v, err := r.VideoReceive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Flags&VideoPreview != 0 {
			if v.Width != 40 || v.Height != 22 || len(v.Data) != 40*22*2 || v.Metadata != `<frame n="1" />` {
				t.Errorf("preview %dx%d, %d bytes, metadata %q", v.Width, v.Height, len(v.Data), v.Metadata)
			}
			break
		}
	}
	r.Close()
	eventually(t, "the sender to drop the receiver", func() bool { return s.Connections() == 0 })
	if s.Tally() != (Tally{}) {
		t.Errorf("tally after the receiver left %+v", s.Tally())
	}
}

func TestAlphaBGRA(t *testing.T) {
	s := loopbackSender(t, SenderConfig{Name: "Alpha"})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := ReceiverDial(ctx, ReceiverConfig{Address: "127.0.0.1:" + strconv.Itoa(s.Port()), Types: FrameVideo, Format: CodecBGRA})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	eventually(t, "the receiver", func() bool { return s.Connections() == 1 })
	w, h := 64, 32
	src := make([]byte, w*h*4)
	for i := range w * h {
		src[4*i], src[4*i+1], src[4*i+2], src[4*i+3] = 200, 100, 50, byte(i%w*4) //nolint:gosec // small test values
	}
	eventually(t, "a frame", func() bool {
		n, err := s.VideoSend(&VideoFrame{Codec: CodecBGRA, Width: w, Height: h, Stride: w * 4, FrameRateN: 25, FrameRateD: 1,
			Flags: VideoAlpha, Timestamp: -1, Data: src})
		return err == nil && n == 1
	})
	v, err := r.VideoReceive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Flags&VideoAlpha == 0 {
		t.Fatal("no alpha flag")
	}
	for _, i := range []int{0, 17, w*h - 1} {
		if d := int(v.Data[4*i+3]) - int(src[4*i+3]); d < -3 || d > 3 {
			t.Errorf("alpha at %d: %d, want %d", i, v.Data[4*i+3], src[4*i+3])
		}
	}
}
