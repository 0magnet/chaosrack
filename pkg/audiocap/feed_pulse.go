//go:build !js && !windows && !darwin

package audiocap

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/jfreymuth/pulse/proto"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// feedPulse is a Feed from PulseAudio or PipeWire's pulse server: the monitor
// of an output, and each stream that plays on it recorded by itself
// (DirectOnInputIndex), with its volume and its mute, so that all but one can
// be put together again (streamMix).
type feedPulse struct {
	o     Options
	write func([]float32) error
	say   func(audiosrc.OwnWord)
	c     *proto.Client
	conn  net.Conn
	rate  int // recorded at

	moves chan time.Time // the server says its streams or outputs changed
	words chan ownSaid
	out   chan []float32 // on its way to the listener
	done  chan struct{}
	end   sync.Once

	// The sound is mixed as it comes, on the connection's reader, which may
	// ask the server nothing. What asks (run) is a goroutine of its own.
	mu      sync.Mutex
	whole   uint32            // the monitor's record
	records map[uint32]uint32 // each stream's record, and the stream
	own     ownStream
	kept    bool // the listener wants its own sound with the rest
	mix     streamMix
	half    *halfRate
	in      []float32

	// Of run alone.
	sink   uint32
	opened bool
	inputs map[uint32]*feedInput
	heard  bool // the listener has said something
	said   audiosrc.OwnWord
	named  uint32 // the stream said to be left out

	program string // the listener's, or ""
}

// feedInput is a stream as last seen.
type feedInput struct {
	playing bool
	record  uint32
	taped   bool // whether record is
	other   bool // it is not the listener's program's
	name    string
}

type ownSaid struct {
	word audiosrc.OwnWord
	at   time.Time
}

// feedFragment is how many frames come at once if not asked otherwise, the
// piece a browser plays at a time. The sound server runs every program at the
// smallest piece any of them asks for, so a smaller one here would cost all
// of them.
const feedFragment = 512

// feedWaiting is how many pieces may wait for a listener that takes them
// slowly before the oldest is dropped, so that it is never far behind.
const feedWaiting = 48

func (o Options) feedStart(write func([]float32) error, say func(audiosrc.OwnWord)) (*Feed, error) {
	if o.Source == "" || o.Source == "default" {
		return o.feedOfAll(write, say)
	}
	f := &feedPulse{
		o: o, write: write, say: say, rate: o.SampleRate,
		moves: make(chan time.Time, 64), words: make(chan ownSaid, 64),
		out: make(chan []float32, feedWaiting), done: make(chan struct{}),
		records: map[uint32]uint32{}, inputs: map[uint32]*feedInput{},
	}
	f.mix.left = 1
	f.heard = o.OwnProcess != 0
	if f.parted() && o.Listener != "" {
		f.program = programAt(o.Listener)
	}
	if o.SampleRate == 24000 {
		f.rate, f.half = 48000, newHalfRate(o.Channels)
	}
	var err error
	if f.c, f.conn, err = proto.Connect(""); err != nil {
		return nil, fmt.Errorf("no sound server: %w (is PulseAudio/PipeWire running?)", err)
	}
	f.c.Callback = f.come
	err = f.c.Request(&proto.SetClientName{Props: proto.PropList{
		"application.name":       proto.PropListString("chaosrack"),
		"media.name":             proto.PropListString("what is playing"),
		"application.process.id": proto.PropListString(strconv.Itoa(os.Getpid())),
	}}, &proto.SetClientNameReply{})
	if err == nil {
		mask := proto.SubscriptionMaskSinkInput | proto.SubscriptionMaskServer
		err = f.c.Request(&proto.Subscribe{Mask: mask}, nil)
	}
	if err == nil {
		err = f.wholeOpen()
	}
	if err != nil {
		_ = f.conn.Close() //nolint:errcheck // it is given up
		return nil, err
	}
	f.look(time.Now())
	f.moves <- time.Now() // so that run says what it starts with
	go f.send()
	go f.run()
	return &Feed{stop: f.stop, hear: func(w audiosrc.OwnWord) {
		select {
		case f.words <- ownSaid{w, time.Now()}:
		case <-f.done:
		}
	}}, nil
}

func (f *feedPulse) stop() {
	f.end.Do(func() {
		close(f.done)
		_ = f.conn.Close() //nolint:errcheck // nothing is left to tell
	})
}

// send hands the pieces to the listener until it is gone.
func (f *feedPulse) send() {
	for {
		select {
		case p := <-f.out:
			if f.write(p) != nil {
				f.stop()
				return
			}
		case <-f.done:
			return
		}
	}
}

var errNoMonitor = errors.New("no monitor of what is playing")

// output is the sink whose monitor is captured, as the server has it now, or
// nil for a source that is no output's.
func (f *feedPulse) output() (*proto.GetSinkInfoReply, error) {
	ask := proto.GetSinkInfo{SinkIndex: proto.Undefined}
	if f.o.Source == "monitor" {
		var s proto.GetServerInfoReply
		if err := f.c.Request(&proto.GetServerInfo{}, &s); err != nil {
			return nil, fmt.Errorf("%w: %w", errNoMonitor, err)
		}
		ask.SinkName = s.DefaultSinkName
	} else {
		var s proto.GetSourceInfoReply
		if err := f.c.Request(&proto.GetSourceInfo{SourceIndex: proto.Undefined, SourceName: f.o.Source}, &s); err != nil {
			return nil, fmt.Errorf("source %q: %w", f.o.Source, err)
		}
		// The sink it monitors, though this package calls it a source.
		if ask.SinkIndex = s.MonitorSourceIndex; ask.SinkIndex == proto.Undefined {
			return nil, nil
		}
	}
	var sink proto.GetSinkInfoReply
	if err := f.c.Request(&ask, &sink); err != nil {
		return nil, fmt.Errorf("%w: %w", errNoMonitor, err)
	}
	return &sink, nil
}

// wholeOpen records the output's monitor, and lets go of all that was recorded
// of the one before when the output has changed.
func (f *feedPulse) wholeOpen() error {
	sink, err := f.output()
	if err != nil {
		return err
	}
	source, name := uint32(proto.Undefined), f.o.Source
	index := uint32(proto.Undefined)
	if sink != nil {
		source, name, index = sink.MonitorSourceIndex, "", sink.SinkIndex
		if f.opened && index == f.sink {
			return nil
		}
	}
	if f.opened {
		f.mu.Lock()
		old := f.whole
		f.mu.Unlock()
		f.recordClose(old)
		for index, in := range f.inputs {
			f.inputDrop(index, in)
		}
	}
	record, err := f.record(source, name, proto.Undefined, func(r uint32) { f.whole = r })
	if err != nil {
		return err
	}
	f.sink, f.opened = index, true
	log.Printf("audiocap: capturing %s (record %d)", feedNamed(sink, name), record)
	return nil
}

// feedSays is what is in the capture, for the log.
var feedSays = map[audiosrc.OwnWord]string{
	audiosrc.OwnOut:     "the listener's own sound is left out",
	audiosrc.OwnUnclear: "everything is sent: which stream is the listener's is not known yet",
	audiosrc.OwnIn:      "everything is sent",
}

func feedNamed(sink *proto.GetSinkInfoReply, source string) string {
	if sink != nil {
		return "what plays on " + sink.SinkName
	}
	return "source " + source
}

// record starts recording source, or one stream on it. keep is given the
// record's number, holding the lock, before any of it comes.
func (f *feedPulse) record(source uint32, name string, input uint32, keep func(uint32)) (uint32, error) {
	frames := feedFragment * f.rate / 48000
	if f.o.Latency > 0 {
		frames = max(int(math.Round(f.o.Latency*float64(f.rate))), 32)
	}
	frame := uint32(4 * f.channels())  //nolint:gosec // 4 or 8
	fragment := uint32(frames) * frame //nolint:gosec // a fraction of a second
	channels := proto.ChannelMap{proto.ChannelLeft, proto.ChannelRight}
	volume := proto.ChannelVolumes{0x10000, 0x10000}
	if f.channels() == 1 {
		channels, volume = proto.ChannelMap{proto.ChannelMono}, volume[:1]
	}
	var made proto.CreateRecordStreamReply
	err := f.c.Request(&proto.CreateRecordStream{
		SampleSpec:         proto.SampleSpec{Format: proto.FormatFloat32LE, Channels: byte(len(channels)), Rate: uint32(f.rate)}, //nolint:gosec // both small
		ChannelMap:         channels,
		SourceIndex:        source,
		SourceName:         name,
		BufferMaxLength:    8 * fragment,
		BufferFragSize:     fragment,
		AdjustLatency:      true,
		Corked:             true,
		DirectOnInputIndex: input,
		ChannelVolumes:     volume,
		Properties:         proto.PropList{"media.name": proto.PropListString("what is playing")},
	}, &made)
	if err != nil {
		return 0, fmt.Errorf("recording: %w", err)
	}
	f.mu.Lock()
	keep(made.StreamIndex)
	f.mu.Unlock()
	return made.StreamIndex, f.c.Request(&proto.CorkRecordStream{StreamIndex: made.StreamIndex, Corked: false}, nil)
}

func (f *feedPulse) recordClose(record uint32) {
	_ = f.c.Request(&proto.DeleteRecordStream{StreamIndex: record}, nil) //nolint:errcheck // it may have ended by itself
}

// channels is how many are recorded: two where streams are mixed.
func (f *feedPulse) channels() int {
	if f.parted() {
		return 2
	}
	return f.o.Channels
}

// parted reports whether the streams are recorded one by one, so that one can
// be left out: not for a listener that has none here or wants all.
func (f *feedPulse) parted() bool { return !f.o.All && !f.o.Elsewhere }

// come takes what the sound server sends, on the connection's reader.
func (f *feedPulse) come(m any) {
	switch m := m.(type) {
	case *proto.DataPacket:
		f.samples(m.StreamIndex, m.Data)
	case *proto.SubscribeEvent, *proto.RecordStreamKilled, *proto.RecordStreamMoved:
		select {
		case f.moves <- time.Now():
		default: // as many are waiting, and run looks at all there is
		}
	case *proto.ConnectionClosed:
		go f.stop()
	}
}

// samples takes a piece of one record. The whole's is the clock.
func (f *feedPulse) samples(record uint32, b []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.in = f.in[:0]
	for ; len(b) >= 4; b = b[4:] {
		f.in = append(f.in, math.Float32frombits(binary.LittleEndian.Uint32(b)))
	}
	if record != f.whole {
		if input, ok := f.records[record]; ok {
			f.mix.add(input, f.in)
		}
		return
	}
	p := f.in
	if f.parted() {
		out, known := f.own.leftOut()
		f.mix.next(p, out, !known || f.kept)
		if f.o.Channels == 1 {
			for i := range len(p) / 2 {
				p[i] = (p[2*i] + p[2*i+1]) / 2
			}
			p = p[:len(p)/2]
		}
	}
	if f.half != nil {
		p = f.half.next(nil, p)
	} else {
		p = append([]float32(nil), p...)
	}
	if len(p) == 0 {
		return
	}
	for {
		select {
		case f.out <- p:
			return
		default:
		}
		select {
		case <-f.out:
		default:
		}
	}
}

// run follows the streams and what the listener says until it is stopped.
func (f *feedPulse) run() {
	soon := time.NewTicker(5 * time.Millisecond)
	defer soon.Stop()
	soon.Stop()
	for {
		select {
		case <-f.done:
			return
		case at := <-f.moves:
			for more := true; more; {
				select {
				case <-f.moves:
				default:
					more = false
				}
			}
			f.look(at)
		case w := <-f.words:
			f.heard = true
			f.mu.Lock()
			switch w.word {
			case audiosrc.OwnKeep, audiosrc.OwnLeave:
				f.kept = w.word == audiosrc.OwnKeep
			default:
				f.own.hear(w.word, w.at)
			}
			f.mu.Unlock()
		case <-soon.C:
		}
		f.mu.Lock()
		f.own.step(time.Now())
		waiting := f.own.waiting()
		state := audiosrc.OwnOut
		if f.kept || f.o.All {
			state = audiosrc.OwnIn
		} else if f.parted() && !f.own.clear() {
			state = audiosrc.OwnUnclear
		}
		out, known := f.own.leftOut()
		f.mu.Unlock()
		if waiting {
			soon.Reset(5 * time.Millisecond)
		} else {
			soon.Stop()
		}
		if f.heard && state != f.said {
			f.said = state
			log.Printf("audiocap: %s", feedSays[state])
			f.say(state)
		}
		if known && f.heard && state == audiosrc.OwnOut && out != f.named {
			f.named = out
			if in := f.inputs[out]; in != nil {
				log.Printf("audiocap: the listener's is stream %d, %s", out, in.name)
			}
		}
	}
}

// mayBeOwn reports whether a stream of process can be the listener's: not when
// both programs are known and are two. A stream that merely started as the
// page made a sound, a player's, would be left out until it stopped.
func (f *feedPulse) mayBeOwn(process string) bool {
	program := programOf(process)
	return f.program == "" || program == "" || program == f.program
}

// look sees which streams there are and which play, after a change at at.
func (f *feedPulse) look(at time.Time) {
	if err := f.wholeOpen(); err != nil && !errors.Is(err, errNoMonitor) {
		log.Printf("audiocap: %v", err)
	}
	if !f.parted() {
		return
	}
	var list proto.GetSinkInputInfoListReply
	if err := f.c.Request(&proto.GetSinkInputInfoList{}, &list); err != nil {
		return // the next change has it looked at again
	}
	there := map[uint32]bool{}
	for _, i := range list {
		there[i.SinkInputIndex] = true
		in := f.inputs[i.SinkInputIndex]
		if in == nil {
			in = &feedInput{
				other: !f.mayBeOwn(i.Properties["application.process.id"].String()),
				name:  i.Properties["application.name"].String(),
			}
			f.inputs[i.SinkInputIndex] = in
		}
		playing := !i.Corked && i.SinkIndex != proto.Undefined
		if playing != in.playing {
			in.playing = playing
			if !in.other {
				f.mu.Lock()
				f.own.moved(i.SinkInputIndex, playing, at)
				f.mu.Unlock()
			}
		}
		if f.o.OwnProcess != 0 && i.Properties["application.process.id"].String() == strconv.Itoa(f.o.OwnProcess) {
			f.mu.Lock()
			f.own = ownStream{index: i.SinkInputIndex, known: true, plays: true}
			f.mu.Unlock()
		}
		switch on := i.SinkIndex == f.sink; {
		case on && !in.taped:
			index := i.SinkInputIndex
			record, err := f.record(proto.Undefined, "", index, func(r uint32) {
				f.records[r] = index
				f.mix.open(index)
			})
			if err != nil {
				log.Printf("audiocap: stream %d: %v", index, err)
				continue
			}
			in.record, in.taped = record, true
		case !on && in.taped:
			f.inputDrop(i.SinkInputIndex, in)
		}
	}
	for index, in := range f.inputs {
		if there[index] {
			continue
		}
		f.inputDrop(index, in)
		delete(f.inputs, index)
		f.mu.Lock()
		if in.playing && !in.other {
			f.own.moved(index, false, at)
		}
		f.own.gone(index)
		if f.o.OwnProcess != 0 && !f.own.known {
			f.own = ownStream{} // it has none now
		}
		f.mu.Unlock()
	}
}

// inputDrop stops recording a stream by itself.
func (f *feedPulse) inputDrop(index uint32, in *feedInput) {
	if !in.taped {
		return
	}
	in.taped = false
	f.mu.Lock()
	delete(f.records, in.record)
	f.mix.close(index)
	f.mu.Unlock()
	f.recordClose(in.record)
}
