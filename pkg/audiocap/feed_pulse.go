//go:build !js && !windows && !darwin

package audiocap

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math"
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
	c     feedServer
	hang  func() // ends the connection
	rate  int    // recorded at

	changes *feedChanges
	words   chan ownSaid
	taped   chan feedTape
	out     chan []float32 // on its way to the listener
	done    chan struct{}
	end     sync.Once

	// The sound is mixed as it comes, on the connection's reader, which may
	// ask the server nothing. What asks (run) is a goroutine of its own.
	mu      sync.Mutex
	whole   uint32            // the monitor's record
	records map[uint32]uint32 // each stream's record, and the stream
	own     ownStream
	kept    bool // the listener wants its own sound with the rest
	sends   feedSends
	mix     streamMix
	half    *halfRate
	in      []float32
	past    map[uint32][]float32 // each stream's last sound, while prints are of use

	// Of run alone.
	sink      uint32
	opened    bool
	inputs    map[uint32]*feedInput
	looked    time.Time // all that the streams did before is known
	lookAgain time.Time // when to look without being told, or zero
	prints    []feedPrint
	tapes     int             // records asked for
	left      map[string]bool // those not waited for any more, by their mark

	program string // the listener's, or ""
}

// feedServer is what is asked of the sound server (proto.Client).
type feedServer interface {
	Request(proto.RequestArgs, proto.Reply) error
}

// feedRecordMark is the property that names a record.
const feedRecordMark = "chaosrack.record"

// feedInput is a stream as last seen.
type feedInput struct {
	playing bool
	on      bool // the output that is captured
	record  uint32
	taped   bool          // whether record is
	asked   bool          // for a record, not answered yet
	failed  bool          // the last time it was asked
	wait    time.Duration // before it is asked again, from when
	again   time.Time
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
	f := feedPulseNew(o, write, say)
	if f.parted() && o.Listener != "" {
		f.program = programAt(o.Listener)
	}
	c, conn, err := proto.Connect("")
	if err != nil {
		return nil, fmt.Errorf("no sound server: %w (is PulseAudio/PipeWire running?)", err)
	}
	c.Callback = f.come
	f.c, f.hang = c, func() {
		_ = conn.Close() //nolint:errcheck // nothing is left to tell
	}
	return f.start()
}

func feedPulseNew(o Options, write func([]float32) error, say func(audiosrc.OwnWord)) *feedPulse {
	f := &feedPulse{
		o: o, write: write, say: say, rate: o.SampleRate, changes: newFeedChanges(),
		words: make(chan ownSaid, 64), taped: make(chan feedTape),
		out: make(chan []float32, feedWaiting), done: make(chan struct{}),
		records: map[uint32]uint32{}, inputs: map[uint32]*feedInput{}, left: map[string]bool{},
	}
	f.mix.left = 1
	if o.SampleRate == 24000 {
		f.rate, f.half = 48000, newHalfRate(o.Channels)
	}
	return f
}

// start captures through the connection made.
func (f *feedPulse) start() (*Feed, error) {
	err := f.c.Request(&proto.SetClientName{Props: proto.PropList{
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
		f.hang() // it is given up
		return nil, err
	}
	f.look()
	f.changes.take(func(*feedChanges) {}) // so that run says what it starts with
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
		f.hang()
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
	record, err := f.record(source, name, proto.Undefined, "the whole", func(r uint32) { f.whole = r })
	if err != nil {
		return err
	}
	f.sink, f.opened = index, true
	log.Printf("audiocap: capturing %s (record %d)", feedNamed(sink, name), record)
	return nil
}

func feedNamed(sink *proto.GetSinkInfoReply, source string) string {
	if sink != nil {
		return "what plays on " + sink.SinkName
	}
	return "source " + source
}

// record starts recording source, or one stream on it, under a name by which
// recordsLeftClose finds it. keep is given the record's number, holding the
// lock, before any of it comes. Without an answer in time it is an error that
// says so (context.DeadlineExceeded), and the record may still be made.
func (f *feedPulse) record(source uint32, name string, input uint32, mark string, keep func(uint32)) (uint32, error) {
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
		Properties: proto.PropList{
			"media.name":   proto.PropListString("what is playing"),
			feedRecordMark: proto.PropListString(mark),
		},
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

// recordsLeftClose ends the records that were made after nobody waited for
// them any more.
func (f *feedPulse) recordsLeftClose() {
	if len(f.left) == 0 {
		return
	}
	var list proto.GetSourceOutputInfoListReply
	if f.c.Request(&proto.GetSourceOutputInfoList{}, &list) != nil {
		return // the next look has them
	}
	for _, r := range list {
		if mark := r.Properties[feedRecordMark].String(); f.left[mark] {
			if f.c.Request(&proto.KillSourceOutput{SourceOutputIndex: r.SourceOutpuIndex}, nil) == nil {
				delete(f.left, mark)
			}
		}
	}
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
	case *proto.SubscribeEvent:
		input := m.Event.GetFacility() == proto.EventSinkSinkInput
		f.changes.take(func(c *feedChanges) {
			if input {
				c.inputs[m.Index] = append(c.inputs[m.Index], time.Now())
			}
		})
	case *proto.RecordStreamKilled:
		f.changes.take(func(c *feedChanges) { c.ended = append(c.ended, m.StreamIndex) })
	case *proto.RecordStreamMoved:
		f.changes.take(func(*feedChanges) {})
	case *proto.ConnectionClosed:
		go f.stop()
	}
}

// feedChanges is what the sound server said since it was last looked at.
type feedChanges struct {
	mu     sync.Mutex
	inputs map[uint32][]time.Time // when each stream changed
	ended  []uint32               // records it ended
	some   chan struct{}          // holds one while there is something new
}

func newFeedChanges() *feedChanges {
	return &feedChanges{inputs: map[uint32][]time.Time{}, some: make(chan struct{}, 1)}
}

func (c *feedChanges) take(add func(*feedChanges)) {
	c.mu.Lock()
	add(c)
	c.mu.Unlock()
	select {
	case c.some <- struct{}{}:
	default:
	}
}

// given hands them over.
func (c *feedChanges) given() (inputs map[uint32][]time.Time, ended []uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	inputs, ended = c.inputs, c.ended
	c.inputs, c.ended = map[uint32][]time.Time{}, nil
	return inputs, ended
}

// back puts streams' changes back that could not be looked at.
func (c *feedChanges) back(inputs map[uint32][]time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for index, at := range inputs {
		c.inputs[index] = append(at, c.inputs[index]...)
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
			f.pastAdd(input)
		}
		return
	}
	p := f.in
	if f.parted() {
		f.mix.next(p, f.sends.out, !f.sends.apart)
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

// pastAdd keeps the last of stream input's sound, f.in, while it is to be
// compared with prints.
func (f *feedPulse) pastAdd(input uint32) {
	if f.past == nil {
		return
	}
	p := f.past[input]
	p = append(p, f.in...)
	if most := f.pastMost(); len(p) > 2*most {
		p = p[:copy(p, p[len(p)-most:])]
	}
	f.past[input] = p
}

// pastMost is how many samples of a stream are compared.
func (f *feedPulse) pastMost() int { return 2 * int(feedPast.Seconds()*float64(f.rate)) }

// feedPast is how much of each stream is kept to be compared with a print, and
// feedPrintWait how long after a print that is done: what the page has made is
// heard, and recorded, later.
const (
	feedPast      = 1600 * time.Millisecond
	feedPrintWait = 900 * time.Millisecond
)

// feedSends is what the listener is sent, all or all but one stream, and what
// it is told that is. samples does as it says, so the two are always one.
type feedSends struct {
	word  audiosrc.OwnWord // what the listener is told
	apart bool             // stream out is left out
	out   uint32
}

// sendsNow is what is to be sent, holding the lock.
func (f *feedPulse) sendsNow() feedSends {
	out, known := f.own.leftOut()
	switch {
	case f.kept || !f.parted():
		if f.o.Elsewhere && !f.kept && !f.o.All {
			return feedSends{word: audiosrc.OwnOut} // its own is in other speakers
		}
		return feedSends{word: audiosrc.OwnIn}
	case known:
		return feedSends{word: audiosrc.OwnOut, apart: true, out: out}
	case f.own.clear():
		return feedSends{word: audiosrc.OwnOut} // it has none to leave out
	}
	return feedSends{word: audiosrc.OwnUnclear}
}

// said is s for the log.
func (f *feedPulse) said(s feedSends) string {
	switch {
	case s.apart:
		name := ""
		if in := f.inputs[s.out]; in != nil {
			name = ", " + in.name
		}
		return fmt.Sprintf("the listener's own sound is left out: stream %d%s", s.out, name)
	case s.word == audiosrc.OwnOut:
		return "everything is sent: the listener has no sound in it"
	case s.word == audiosrc.OwnUnclear:
		return "everything is sent: which stream is the listener's is not known yet"
	}
	return "everything is sent"
}

const (
	// feedStep is how often a window of the listener's words is looked at.
	feedStep = 5 * time.Millisecond
	// feedAgain is how often the listener is told again what it is sent, as a
	// datagram may be lost, and what failed is tried again.
	feedAgain = time.Second
)

// run follows the streams and what the listener says until it is stopped.
func (f *feedPulse) run() {
	soon, again := time.NewTicker(feedStep), time.NewTicker(feedAgain)
	defer soon.Stop()
	defer again.Stop()
	soon.Stop()
	heard := f.o.OwnProcess != 0 // the listener has said something
	var last feedSends
	for {
		tell := false
		select {
		case <-f.done:
			return
		case <-f.changes.some:
			f.look()
		case t := <-f.taped:
			f.tapeDone(t)
		case w := <-f.words:
			heard = true
			f.hear(w)
		case <-soon.C:
		case <-again.C:
			tell = true
			if !f.lookAgain.IsZero() && !time.Now().Before(f.lookAgain) {
				f.look()
			}
		}
		f.mu.Lock()
		until, waits := f.own.waiting()
		f.mu.Unlock()
		if waits && f.looked.Before(until) && !time.Now().Before(until) {
			f.look() // nothing is decided before the last of what happened is known
		}
		f.printsCompare(time.Now())
		f.mu.Lock()
		f.own.step(f.looked)
		_, waits = f.own.waiting()
		f.sends = f.sendsNow()
		sends := f.sends
		if sends.word != audiosrc.OwnUnclear || !heard {
			f.past = nil
		} else if f.past == nil {
			f.past = map[uint32][]float32{}
		}
		f.mu.Unlock()
		if waits || len(f.prints) > 0 {
			soon.Reset(feedStep)
		} else {
			soon.Stop()
		}
		if heard && (tell || sends.word != last.word) {
			f.say(sends.word)
		}
		if heard && sends != last {
			last = sends
			log.Printf("audiocap: %s", f.said(sends))
		}
	}
}

// hear takes a word of the listener's.
func (f *feedPulse) hear(w ownSaid) {
	if p, ok := audiosrc.OwnPrintFrom(w.word); ok {
		if len(f.prints) < feedPrints {
			f.prints = append(f.prints, feedPrint{p, w.at})
		}
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch w.word {
	case audiosrc.OwnKeep, audiosrc.OwnLeave:
		f.kept = w.word == audiosrc.OwnKeep
	default:
		f.own.hear(w.word, w.at)
	}
}

// feedPrints is how many prints may wait. One takes some 10 ms to compare.
const feedPrints = 4

type feedPrint struct {
	print audiosrc.OwnPrint
	at    time.Time
}

// printsCompare compares the prints whose sound has been heard by now with
// each stream that may be the listener's.
func (f *feedPulse) printsCompare(now time.Time) {
	for len(f.prints) > 0 && now.Sub(f.prints[0].at) >= feedPrintWait {
		p := f.prints[0].print
		f.prints = f.prints[1:]
		past := map[uint32][]float32{}
		f.mu.Lock()
		for index, x := range f.past {
			if in := f.inputs[index]; in != nil && in.playing && !in.other {
				past[index] = append([]float32(nil), x[max(len(x)-f.pastMost(), 0):]...)
			}
		}
		f.mu.Unlock()
		alike := map[uint32]float64{}
		for index, x := range past {
			alike[index] = p.Likeness(x, f.rate)
		}
		f.mu.Lock()
		f.own.heard(alike)
		f.mu.Unlock()
	}
}

// mayBeOwn reports whether a stream of process can be the listener's: not when
// both programs are known and are two. A stream that merely started as the
// page made a sound, a player's, would be left out until it stopped.
func (f *feedPulse) mayBeOwn(process string) bool {
	program := programOf(process)
	return f.program == "" || program == "" || program == f.program
}

// look sees which streams there are and which play. Each change is taken to be
// from when the sound server said so, not from now.
func (f *feedPulse) look() {
	f.lookAgain = time.Time{}
	if err := f.wholeOpen(); err != nil && !errors.Is(err, errNoMonitor) {
		log.Printf("audiocap: %v", err)
	}
	if !f.parted() {
		return
	}
	changes, ended := f.changes.given()
	f.recordsEnded(ended)
	began := time.Now()
	var list proto.GetSinkInputInfoListReply
	if err := f.c.Request(&proto.GetSinkInputInfoList{}, &list); err != nil {
		f.changes.back(changes)
		f.lookLater(feedAgain)
		return
	}
	at := func(index uint32) time.Time {
		if c := changes[index]; len(c) > 0 {
			return c[0]
		}
		return began
	}
	if f.looked.IsZero() {
		f.own.met = began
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
		f.inputSeen(i, in, changes[i.SinkInputIndex], at(i.SinkInputIndex))
	}
	for index, in := range f.inputs {
		if there[index] {
			continue
		}
		f.inputDrop(index, in)
		delete(f.inputs, index)
		f.mu.Lock()
		if in.playing && !in.other {
			f.own.moved(index, false, at(index))
		}
		f.own.gone(index)
		if f.o.OwnProcess != 0 && !f.own.known {
			f.own = ownStream{} // it has none now
		}
		f.mu.Unlock()
	}
	f.recordsLeftClose()
	f.looked = began
}

// lookLater has the streams looked at in wait if nothing else has them.
func (f *feedPulse) lookLater(wait time.Duration) {
	if t := time.Now().Add(wait); f.lookAgain.IsZero() || t.Before(f.lookAgain) {
		f.lookAgain = t
	}
}

// inputSeen takes a stream as it is now, which said that it changed at changes
// and first did at at.
func (f *feedPulse) inputSeen(i *proto.GetSinkInputInfoReply, in *feedInput, changes []time.Time, at time.Time) {
	index, process := i.SinkInputIndex, i.Properties["application.process.id"].String()
	playing := !i.Corked && i.SinkIndex != proto.Undefined
	f.mu.Lock()
	switch {
	case in.other:
	case playing && f.looked.IsZero() && len(changes) == 0:
		f.own.found(index)
	case playing != in.playing:
		f.own.moved(index, playing, at)
	case playing:
		for _, t := range changes {
			f.own.changed(index, t)
		}
	}
	if f.o.OwnProcess != 0 && process == strconv.Itoa(f.o.OwnProcess) {
		f.own = ownStream{index: index, known: true, plays: true}
	}
	f.mu.Unlock()
	if playing && !in.playing {
		in.wait, in.again = 0, time.Time{}
	}
	in.playing, in.on = playing, i.SinkIndex == f.sink
	switch {
	case !in.on:
		f.inputDrop(index, in)
	case in.taped || in.asked:
	case !playing && in.failed: // it is asked again when it plays
	case time.Now().Before(in.again):
		f.lookLater(time.Until(in.again))
	default:
		f.tape(index, in)
	}
}

// feedTape is an answer to tape.
type feedTape struct {
	index  uint32
	in     *feedInput
	record uint32
	mark   string
	paused bool // the stream was, when asked
	err    error
}

// tape has stream index recorded by itself. The sound server is not waited
// for: PipeWire does not answer for a stream that is paused.
func (f *feedPulse) tape(index uint32, in *feedInput) {
	in.asked = true
	f.tapes++
	t := feedTape{index: index, in: in, record: proto.Undefined, paused: !in.playing, mark: fmt.Sprintf("%d %p %d", os.Getpid(), f, f.tapes)}
	go func() {
		_, t.err = f.record(proto.Undefined, "", index, t.mark, func(r uint32) {
			t.record = r
			f.records[r] = index
			f.mix.open(index)
		})
		select {
		case f.taped <- t:
		case <-f.done:
		}
	}()
}

// tapeDone takes the answer.
func (f *feedPulse) tapeDone(t feedTape) {
	in := t.in
	in.asked = false
	if t.record != proto.Undefined {
		in.record, in.taped = t.record, true
		if t.err != nil || !in.on || f.inputs[t.index] != in {
			f.inputDrop(t.index, in)
		}
	}
	if t.err == nil {
		in.failed, in.wait = false, 0
		return
	}
	if errors.Is(t.err, context.DeadlineExceeded) && t.record == proto.Undefined {
		f.left[t.mark] = true
		f.recordsLeftClose()
	}
	if f.inputs[t.index] != in {
		return
	}
	if t.paused && in.playing && in.on {
		f.tape(t.index, in) // it started meanwhile
		return
	}
	if in.playing && !in.failed {
		log.Printf("audiocap: stream %d, %s, is not recorded by itself: %v", t.index, in.name, t.err)
	}
	in.failed = true
	if in.playing {
		in.wait = min(max(2*in.wait, feedAgain), feedAgainMost)
		in.again = time.Now().Add(in.wait)
		f.lookLater(in.wait)
	}
}

// feedAgainMost is the longest a stream that plays and could not be recorded
// is left before it is tried again.
const feedAgainMost = 30 * time.Second

// recordsEnded takes the records the sound server ended by itself.
func (f *feedPulse) recordsEnded(ended []uint32) {
	for _, record := range ended {
		for index, in := range f.inputs {
			if in.taped && in.record == record {
				f.inputDrop(index, in)
				in.again = time.Now().Add(feedAgain)
			}
		}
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
