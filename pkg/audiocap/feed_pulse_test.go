//go:build !js && !windows && !darwin

package audiocap

import (
	"context"
	"encoding/binary"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/jfreymuth/pulse/proto"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// fakeServer is a sound server as PipeWire's is seen to be: a stream that is
// paused can be asked to be recorded, and there is no answer until it plays.
// What was asked for is made all the same.
type fakeServer struct {
	mu       sync.Mutex
	f        *feedPulse
	streams  map[uint32]*fakeStream
	records  map[uint32]*fakeRecord
	last     uint32
	patience time.Duration // the client's, for an answer
	slow     time.Duration // how long a list of the streams takes
	at       int           // frames played
	subbed   bool          // the client is told of changes
	done     chan struct{}
	written  []float32 // what the listener got
	told     audiosrc.OwnWord
}

type fakeStream struct {
	playing bool
	hz      float64
	asked   int // how often it was asked for while paused
}

type fakeRecord struct {
	input uint32
	mark  proto.PropListEntry
	flows bool
}

const fakeMonitor = proto.Undefined

func (s *fakeServer) Request(ask proto.RequestArgs, reply proto.Reply) error {
	switch ask := ask.(type) {
	case *proto.Subscribe:
		s.mu.Lock()
		s.subbed = true
		s.mu.Unlock()
	case *proto.GetServerInfo:
		reply.(*proto.GetServerInfoReply).DefaultSinkName = "speakers"
	case *proto.GetSinkInfo:
		*reply.(*proto.GetSinkInfoReply) = proto.GetSinkInfoReply{SinkIndex: 1, SinkName: "speakers", MonitorSourceIndex: 2}
	case *proto.GetSinkInputInfoList:
		s.mu.Lock()
		list := reply.(*proto.GetSinkInputInfoListReply)
		for index, i := range s.streams {
			*list = append(*list, &proto.GetSinkInputInfoReply{SinkInputIndex: index, SinkIndex: 1, Corked: !i.playing})
		}
		slow := s.slow
		s.mu.Unlock()
		time.Sleep(slow)
	case *proto.GetSourceOutputInfoList:
		s.mu.Lock()
		defer s.mu.Unlock()
		list := reply.(*proto.GetSourceOutputInfoListReply)
		for index, r := range s.records {
			*list = append(*list, &proto.GetSourceOutputInfoReply{SourceOutpuIndex: index, Properties: proto.PropList{feedRecordMark: r.mark}})
		}
	case *proto.CreateRecordStream:
		s.mu.Lock()
		s.last++
		index := s.last
		s.records[index] = &fakeRecord{input: ask.DirectOnInputIndex, mark: ask.Properties[feedRecordMark]}
		i := s.streams[ask.DirectOnInputIndex]
		if i != nil && !i.playing {
			i.asked++
		}
		s.mu.Unlock()
		for end := time.Now().Add(s.patience); i != nil; time.Sleep(time.Millisecond) {
			s.mu.Lock()
			plays := i.playing
			s.mu.Unlock()
			if plays {
				break
			}
			if time.Now().After(end) {
				return context.DeadlineExceeded
			}
		}
		reply.(*proto.CreateRecordStreamReply).StreamIndex = index
	case *proto.CorkRecordStream:
		s.mu.Lock()
		s.records[ask.StreamIndex].flows = !ask.Corked
		s.mu.Unlock()
	case *proto.DeleteRecordStream:
		s.mu.Lock()
		delete(s.records, ask.StreamIndex)
		s.mu.Unlock()
	case *proto.KillSourceOutput:
		s.mu.Lock()
		delete(s.records, ask.SourceOutputIndex)
		s.mu.Unlock()
	}
	return nil
}

// set has stream index play or pause, or be made.
func (s *fakeServer) set(index uint32, playing bool, hz float64) {
	s.mu.Lock()
	i := s.streams[index]
	if i == nil {
		i = &fakeStream{hz: hz}
		s.streams[index] = i
	}
	i.playing = playing
	subbed := s.subbed
	s.mu.Unlock()
	if subbed {
		s.event(index)
	}
}

func (s *fakeServer) event(index uint32) {
	s.f.come(&proto.SubscribeEvent{Event: proto.EventSinkSinkInput | proto.EventChange, Index: index})
}

// play sends the records their sound in time.
func (s *fakeServer) play() {
	const n = 512
	tick := time.NewTicker(n * time.Second / 48000)
	defer tick.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-tick.C:
		}
		s.mu.Lock()
		sound := func(input uint32) []byte {
			b := make([]byte, 0, 8*n)
			for k := range n {
				v := 0.0
				for index, i := range s.streams {
					if i.playing && (input == fakeMonitor || input == index) {
						v += 0.2 * math.Sin(2*math.Pi*i.hz*float64(s.at+k)/48000)
					}
				}
				bits := math.Float32bits(float32(v))
				b = binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(b, bits), bits)
			}
			return b
		}
		sent := map[uint32][]byte{}
		var whole []uint32
		for index, r := range s.records {
			switch i := s.streams[r.input]; {
			case !r.flows:
			case r.input == fakeMonitor:
				whole = append(whole, index)
			case i != nil && i.playing:
				sent[index] = sound(r.input)
			}
		}
		all := sound(fakeMonitor)
		s.at += n
		s.mu.Unlock()
		for index, b := range sent {
			s.f.come(&proto.DataPacket{StreamIndex: index, Data: b})
		}
		for _, index := range whole {
			s.f.come(&proto.DataPacket{StreamIndex: index, Data: all})
		}
	}
}

// fakeFeed is a feed of a server on which the listener's stream is 7, at 440
// Hz, and another of its program's is 8, at 1000 Hz. prepare adds to it.
func fakeFeed(t *testing.T, prepare func(*fakeServer)) (*fakeServer, *Feed) {
	s := &fakeServer{
		streams: map[uint32]*fakeStream{}, records: map[uint32]*fakeRecord{}, last: 100,
		patience: 300 * time.Millisecond, done: make(chan struct{}),
	}
	s.f = feedPulseNew(Options{SampleRate: 48000, Channels: 2, Source: "monitor"}, func(p []float32) error {
		s.mu.Lock()
		s.written = append(s.written, p...)
		s.mu.Unlock()
		return nil
	}, func(w audiosrc.OwnWord) {
		s.mu.Lock()
		s.told = w
		s.mu.Unlock()
	})
	s.f.c, s.f.hang = s, func() {}
	prepare(s)
	go s.play()
	feed, err := s.f.start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { feed.Stop(); close(s.done) })
	return s, feed
}

// tone is the level of hz in what the listener gets from now on.
func (s *fakeServer) tone(hz float64) float64 {
	time.Sleep(150 * time.Millisecond)
	s.mu.Lock()
	s.written = nil
	s.mu.Unlock()
	time.Sleep(200 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	return toneAt(s.written, hz)
}

func (s *fakeServer) toldNow() audiosrc.OwnWord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.told
}

// want fails unless the listener is told word and is sent what that says: its
// own sound or not, and the other stream always.
func (s *fakeServer) want(t *testing.T, word audiosrc.OwnWord) {
	t.Helper()
	own, other, told := s.tone(440), s.tone(1000), s.toldNow()
	if told != word {
		t.Errorf("the listener is told %q, want %q", told, word)
	}
	if left := own < 0.01; left != (told == audiosrc.OwnOut) {
		t.Errorf("the listener is told %q and its own sound is there at %.3f", told, own)
	}
	if other < 0.19 {
		t.Errorf("the other stream is there at %.3f, want 0.2", other)
	}
}

// within waits for the listener to be told word.
func (s *fakeServer) within(t *testing.T, most time.Duration, word audiosrc.OwnWord) {
	t.Helper()
	for end := time.Now().Add(most); s.toldNow() != word; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the listener is told %q after %v, want %q", s.toldNow(), most, word)
		}
	}
}

func fakePaused(s *fakeServer) {
	s.set(8, true, 1000)
	s.set(20, false, 2000)
	s.set(21, false, 3000)
}

// The two paused streams of the bug: they hold up nothing, are not asked for
// again and again, and leave no record behind.
func TestPausedStreamsHoldUpNothing(t *testing.T) {
	s, feed := fakeFeed(t, fakePaused)
	feed.Hear(audiosrc.OwnIdle)
	s.within(t, 100*time.Millisecond, audiosrc.OwnOut)
	time.Sleep(20 * time.Millisecond)
	feed.Hear(audiosrc.OwnStarting)
	s.set(7, true, 440)
	feed.Hear(audiosrc.OwnStarted)
	time.Sleep(50 * time.Millisecond)
	s.want(t, audiosrc.OwnOut)
	for range 10 {
		s.event(20)
		time.Sleep(50 * time.Millisecond)
	}
	s.mu.Lock()
	for _, index := range []uint32{20, 21} {
		if n := s.streams[index].asked; n > 1 {
			t.Errorf("stream %d, paused, was asked for %d times", index, n)
		}
	}
	if n := len(s.records); n != 3 {
		t.Errorf("%d records, want those of the whole and of the two streams that play", n)
	}
	s.mu.Unlock()

	// One that goes on is there again.
	s.set(20, true, 0)
	if v := s.tone(2000); v < 0.19 {
		t.Errorf("a stream that goes on is there at %.3f, want 0.2", v)
	}
	s.want(t, audiosrc.OwnOut)
}

// The page stops its audio for a moment, and the server is too slow to see it.
// Its stream still plays, so it is not to be told that it is left out.
func TestAStopTooShortToBeSeenProvesNothing(t *testing.T) {
	s, feed := fakeFeed(t, func(s *fakeServer) {
		s.set(7, true, 440)
		fakePaused(s)
		s.slow = 250 * time.Millisecond
	})
	feed.Hear(audiosrc.OwnPlaying)
	time.Sleep(time.Second)
	s.want(t, audiosrc.OwnUnclear)
	s.event(8) // it is looking now
	time.Sleep(50 * time.Millisecond)
	feed.Hear(audiosrc.OwnStopping)
	s.set(7, false, 0)
	feed.Hear(audiosrc.OwnStopped)
	time.Sleep(60 * time.Millisecond)
	feed.Hear(audiosrc.OwnStarting)
	s.set(7, true, 0)
	feed.Hear(audiosrc.OwnStarted)
	time.Sleep(1500 * time.Millisecond)
	s.want(t, audiosrc.OwnUnclear)
}

// A stream that starts while the server is slow is taken to have started when
// it did.
func TestAStartSeenLateIsStillThePages(t *testing.T) {
	s, feed := fakeFeed(t, func(s *fakeServer) {
		fakePaused(s)
		s.slow = 600 * time.Millisecond
	})
	feed.Hear(audiosrc.OwnIdle)
	time.Sleep(300 * time.Millisecond)
	feed.Hear(audiosrc.OwnStarting)
	s.set(7, true, 440)
	feed.Hear(audiosrc.OwnStarted)
	time.Sleep(2 * time.Second)
	s.want(t, audiosrc.OwnOut)
}

// A page that was there before the server and sounds without a pause is known
// by what it plays. One whose sound no stream has is not.
func TestAPageThatSoundsOnIsKnownByItsPrint(t *testing.T) {
	printOf := func(hz float64) audiosrc.OwnWord {
		x := make([]float32, 9000)
		for i := range x {
			x[i] = float32(0.6 * math.Sin(2*math.Pi*hz*float64(i)/48000))
		}
		p, ok := audiosrc.OwnPrintOf(x, x, 48000)
		if !ok {
			t.Fatal("no print")
		}
		return p.Word()
	}
	s, feed := fakeFeed(t, func(s *fakeServer) {
		s.set(7, true, 440)
		fakePaused(s)
	})
	feed.Hear(audiosrc.OwnPlaying)
	time.Sleep(100 * time.Millisecond)
	for range 3 {
		feed.Hear(printOf(300))
		time.Sleep(400 * time.Millisecond)
	}
	time.Sleep(700 * time.Millisecond)
	s.want(t, audiosrc.OwnUnclear)
	feed.Hear(printOf(440))
	time.Sleep(1200 * time.Millisecond)
	s.want(t, audiosrc.OwnUnclear) // once may be chance
	feed.Hear(printOf(440))
	s.within(t, 10*time.Second, audiosrc.OwnOut)
	s.want(t, audiosrc.OwnOut)
}

// What a datagram told may be lost, so it is told again.
func TestTheListenerIsToldAgain(t *testing.T) {
	s, feed := fakeFeed(t, func(s *fakeServer) { s.set(7, true, 440); s.set(8, true, 1000) })
	feed.Hear(audiosrc.OwnPlaying)
	s.within(t, 100*time.Millisecond, audiosrc.OwnUnclear)
	s.mu.Lock()
	s.told = ""
	s.mu.Unlock()
	s.within(t, 1500*time.Millisecond, audiosrc.OwnUnclear)
}
