//go:build linux && !js

package audiocap

import (
	"encoding/binary"
	"math"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jfreymuth/pulse/proto"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// tonePlayer plays a sine in a stream of a connection of its own.
type tonePlayer struct {
	t      *testing.T
	c      *proto.Client
	stream uint32
}

func tonePlayerNew(t *testing.T, hz float64) *tonePlayer {
	t.Helper()
	c, conn, err := proto.Connect("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() }) //nolint:errcheck // a test's
	at := 0
	c.Callback = func(m any) {
		ask, ok := m.(*proto.Request)
		if !ok {
			return
		}
		b := make([]byte, 0, ask.Length)
		for ; len(b)+8 <= int(ask.Length); at++ {
			v := math.Float32bits(float32(0.2 * math.Sin(2*math.Pi*hz*float64(at)/48000)))
			b = binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(b, v), v)
		}
		_ = c.Send(ask.StreamIndex, b) //nolint:errcheck // the test hears that it is not there
	}
	props := proto.PropList{
		"application.name":       proto.PropListString("chaosrack test"),
		"application.process.id": proto.PropListString(strconv.Itoa(os.Getpid())),
	}
	if err := c.Request(&proto.SetClientName{Props: props}, &proto.SetClientNameReply{}); err != nil {
		t.Fatal(err)
	}
	const buffer = 8 * 9600 // 0.2 s
	var made proto.CreatePlaybackStreamReply
	if err := c.Request(&proto.CreatePlaybackStream{
		SampleSpec:            proto.SampleSpec{Format: proto.FormatFloat32LE, Channels: 2, Rate: 48000},
		ChannelMap:            proto.ChannelMap{proto.ChannelLeft, proto.ChannelRight},
		SinkIndex:             proto.Undefined,
		BufferMaxLength:       2 * buffer,
		BufferTargetLength:    buffer,
		BufferPrebufferLength: 8,
		BufferMinimumRequest:  proto.Undefined,
		ChannelVolumes:        proto.ChannelVolumes{0x10000, 0x10000},
		Properties:            proto.PropList{"media.name": proto.PropListString("a tone")},
	}, &made); err != nil {
		t.Fatal(err)
	}
	c.Callback(&proto.Request{StreamIndex: made.StreamIndex, Length: made.BufferTargetLength})
	return &tonePlayer{t, c, made.StreamIndex}
}

// play has it play, or pause.
func (p *tonePlayer) play(on bool) {
	p.t.Helper()
	if err := p.c.Request(&proto.CorkPlaybackStream{StreamIndex: p.stream, Corked: !on}, nil); err != nil {
		p.t.Fatal(err)
	}
}

// recordCount is how many records of this package's the sound server has.
func recordCount(t *testing.T) int {
	t.Helper()
	c, conn, err := proto.Connect("")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close() //nolint:errcheck // a test's
	if err := c.Request(&proto.SetClientName{Props: proto.PropList{}}, &proto.SetClientNameReply{}); err != nil {
		t.Fatal(err)
	}
	var list proto.GetSourceOutputInfoListReply
	if err := c.Request(&proto.GetSourceOutputInfoList{}, &list); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range list {
		if _, ok := r.Properties[feedRecordMark]; ok {
			n++
		}
	}
	return n
}

// The same against a sound server, as PipeWire with a sink that nobody hears.
// It plays tones, so it is only run when CHAOSRACK_TEST_SOUND_SERVER is set.
func TestFeedOfASoundServer(t *testing.T) {
	if os.Getenv("CHAOSRACK_TEST_SOUND_SERVER") == "" {
		t.Skip("CHAOSRACK_TEST_SOUND_SERVER is not set")
	}
	own := tonePlayerNew(t, 440)
	tonePlayerNew(t, 1000)
	paused := []*tonePlayer{tonePlayerNew(t, 2000), tonePlayerNew(t, 3000)}
	time.Sleep(200 * time.Millisecond)
	for _, p := range append(paused, own) {
		p.play(false)
	}
	time.Sleep(500 * time.Millisecond)

	var mu sync.Mutex
	var written []float32
	var told audiosrc.OwnWord
	began := time.Now()
	feed, err := Options{Source: "monitor", Channels: 2, SampleRate: 48000}.FeedStart(func(p []float32) error {
		mu.Lock()
		written = append(written, p...)
		mu.Unlock()
		return nil
	}, func(w audiosrc.OwnWord) {
		mu.Lock()
		if w != told {
			t.Logf("%v: told %q", time.Since(began).Round(time.Millisecond), w)
		}
		told = w
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	defer feed.Stop()
	t.Logf("a feed after %v", time.Since(began))
	tones := func() map[float64]float64 {
		time.Sleep(400 * time.Millisecond)
		mu.Lock()
		written = nil
		mu.Unlock()
		time.Sleep(500 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		level := map[float64]float64{}
		if len(written) < 9600 {
			t.Fatalf("%d samples in half a second", len(written))
		}
		for _, hz := range []float64{440, 1000, 2000, 3000} {
			level[hz] = toneAt(written, hz)
		}
		top := float32(0)
		for _, v := range written {
			top = max(top, v)
		}
		t.Logf("%d samples, peak %.4f, tones %.3f", len(written), top, level)
		return level
	}
	want := func(what string, word audiosrc.OwnWord, wanted map[float64]float64) {
		t.Helper()
		got := tones()
		mu.Lock()
		defer mu.Unlock()
		if told != word {
			t.Errorf("%s: told %q, want %q", what, told, word)
		}
		for hz, v := range got {
			if math.Abs(v-wanted[hz]) > 0.02 {
				t.Errorf("%s: %g Hz at %.3f, want %.3f", what, hz, v, wanted[hz])
			}
		}
	}

	feed.Hear(audiosrc.OwnIdle)
	want("idle", audiosrc.OwnOut, map[float64]float64{1000: 0.2})
	feed.Hear(audiosrc.OwnStarting)
	own.play(true)
	feed.Hear(audiosrc.OwnStarted)
	want("started", audiosrc.OwnOut, map[float64]float64{1000: 0.2})
	time.Sleep(1500 * time.Millisecond) // the paused ones are not waited for by now
	if n := recordCount(t); n != 3 {
		t.Errorf("%d records, want those of the output and of the two streams that play", n)
	}
	paused[0].play(true)
	want("one goes on", audiosrc.OwnOut, map[float64]float64{1000: 0.2, 2000: 0.2})
	paused[0].play(false)

	// What starts and stops without a word of the page's may be another's.
	own.play(false)
	time.Sleep(100 * time.Millisecond)
	own.play(true)
	want("unclear", audiosrc.OwnUnclear, map[float64]float64{440: 0.2, 1000: 0.2})
	for range 3 {
		x := make([]float32, 9000)
		for i := range x {
			x[i] = float32(0.6 * math.Sin(2*math.Pi*440*float64(i)/48000))
		}
		p, _ := audiosrc.OwnPrintOf(x, x, 48000)
		feed.Hear(p.Word())
		time.Sleep(500 * time.Millisecond)
	}
	time.Sleep(700 * time.Millisecond)
	want("known by its print", audiosrc.OwnOut, map[float64]float64{1000: 0.2})

	// A trial of the page's.
	feed.Hear(audiosrc.OwnStopping)
	own.play(false)
	feed.Hear(audiosrc.OwnStopped)
	time.Sleep(60 * time.Millisecond)
	feed.Hear(audiosrc.OwnStarting)
	own.play(true)
	feed.Hear(audiosrc.OwnStarted)
	want("after a trial", audiosrc.OwnOut, map[float64]float64{1000: 0.2})
}
