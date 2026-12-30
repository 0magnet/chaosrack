//go:build linux && !android

package midiport

import (
	"encoding/binary"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/midicontrol"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// The structures are the kernel's, as sound/asequencer.h has them on 64 bits.
func TestTheStructuresAreTheKernels(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the numbers are for 64 bits")
	}
	for what, c := range map[string][2]uintptr{
		"CLIENT_ID":         {ioctlClientID, 0x80045301},
		"GET_CLIENT_INFO":   {ioctlClientGet, 0xc0bc5310},
		"SET_CLIENT_INFO":   {ioctlClientSet, 0x40bc5311},
		"CREATE_PORT":       {ioctlPortCreate, 0xc0a85320},
		"GET_PORT_INFO":     {ioctlPortGet, 0xc0a85322},
		"SUBSCRIBE_PORT":    {ioctlSubscribe, 0x40505330},
		"QUERY_NEXT_CLIENT": {ioctlClientsNext, 0xc0bc5351},
		"QUERY_NEXT_PORT":   {ioctlPortsNext, 0xc0a85352},
		"flags of a port":   {unsafe.Offsetof(portInfo{}.Flags), 0x68},
	} {
		if c[0] != c[1] {
			t.Errorf("%s is %#x, want %#x", what, c[0], c[1])
		}
	}
}

// eventNote is a note's event, eventControl a controller's kind.
func eventNote(kind, channel, note, velocity byte) []byte {
	b := make([]byte, eventSize)
	b[0], b[16], b[17], b[18] = kind, channel, note, velocity
	return b
}

func eventControl(kind, channel byte, param uint32, value int32) []byte {
	b := make([]byte, eventSize)
	b[0], b[16] = kind, channel
	binary.NativeEndian.PutUint32(b[20:], param)
	binary.NativeEndian.PutUint32(b[24:], uint32(value)) //nolint:gosec // its bits
	return b
}

func TestEventsAreMessages(t *testing.T) {
	m := func(kind, channel, first, second int) midicontrol.Message {
		return midicontrol.Message{Kind: kind, Channel: channel, First: first, Second: second}
	}
	for _, c := range []struct {
		what  string
		event []byte
		want  []midicontrol.Message
	}{
		{"a note", eventNote(eventNoteOn, 3, 60, 100), []midicontrol.Message{m(0x90, 3, 60, 100)}},
		{"its end", eventNote(eventNoteOff, 3, 60, 10), []midicontrol.Message{m(0x80, 3, 60, 10)}},
		{"a key pressed", eventNote(eventKeyPress, 0, 60, 90), []midicontrol.Message{m(0xA0, 0, 60, 90)}},
		{"a controller", eventControl(eventController, 1, 74, 127), []midicontrol.Message{m(0xB0, 1, 74, 127)}},
		{"a program", eventControl(eventProgram, 0, 0, 5), []midicontrol.Message{m(0xC0, 0, 5, 0)}},
		{"the keys pressed", eventControl(eventChannelPress, 0, 0, 80), []midicontrol.Message{m(0xD0, 0, 80, 0)}},
		{"the wheel at rest", eventControl(eventPitchBend, 0, 0, 0), []midicontrol.Message{m(0xE0, 0, 0, 64)}},
		{"the wheel down", eventControl(eventPitchBend, 0, 0, -8192), []midicontrol.Message{m(0xE0, 0, 0, 0)}},
		{"the wheel up", eventControl(eventPitchBend, 0, 0, 8191), []midicontrol.Message{m(0xE0, 0, 127, 127)}},
		{"14 bits", eventControl(eventControl14, 0, 1, 300), []midicontrol.Message{m(0xB0, 0, 1, 2), m(0xB0, 0, 33, 44)}},
		{"a registered parameter", eventControl(eventRegParam, 0, 1, 129), []midicontrol.Message{m(0xB0, 0, 101, 0), m(0xB0, 0, 100, 1), m(0xB0, 0, 6, 1), m(0xB0, 0, 38, 1)}},
		{"the clock", eventControl(36, 0, 0, 0), nil},
	} {
		if got := eventMessages(c.event); !slices.Equal(got, c.want) {
			t.Errorf("%s is %v, want %v", c.what, got, c.want)
		}
	}
}

func TestVariableEventsArePassedOver(t *testing.T) {
	for data, want := range map[uint32]int{0: 28, 1: 56, 28: 56, 29: 84, 1<<30 | 28: 56} {
		b := make([]byte, eventSize)
		b[0], b[1] = 130, eventLengthVariable
		binary.NativeEndian.PutUint32(b[16:], data)
		if got := eventLength(b); got != want {
			t.Errorf("a system exclusive of %d bytes takes %d, want %d", data, got, want)
		}
	}
	if got := eventLength(eventNote(eventNoteOn, 0, 255, 255)); got != eventSize {
		t.Errorf("a note takes %d", got)
	}
}

// sequencer has a test use the machine's own sequencer, which hears the devices
// plugged into it: only where asked for.
func sequencer(t *testing.T) {
	t.Helper()
	if os.Getenv("MIDI_SEQUENCER") == "" {
		t.Skip("set MIDI_SEQUENCER=1 to play a keyboard of its own through " + seqPath)
	}
}

// keyboardPlug is a keyboard as a device's driver would show it, and play sends
// what is played on it.
func keyboardPlug(t *testing.T) *client {
	t.Helper()
	c, err := clientOpen("chaosrack test", "test keyboard", portRead|portSubsRead, portGeneric|portHardware)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.file.Close() }) //nolint:errcheck,gosec // it may be closed already
	return c
}

func (c *client) play(t *testing.T, events ...[]byte) {
	t.Helper()
	for _, e := range events {
		b := slices.Clone(e)
		// At once (SNDRV_SEQ_QUEUE_DIRECT), to all who listen (ADDRESS_SUBSCRIBERS).
		b[3], b[13], b[14], b[15] = 253, c.at.Port, 254, 253
		if _, err := c.file.Write(b); err != nil {
			t.Fatal(err)
		}
	}
}

func sysex(data string) []byte {
	b := make([]byte, eventSize, eventSize+len(data))
	b[0], b[1] = 130, eventLengthVariable
	binary.NativeEndian.PutUint32(b[16:], uint32(len(data))) //nolint:gosec // short
	return append(b, data...)
}

func TestAKeyboardIsHeardWhenever(t *testing.T) {
	sequencer(t)
	before := keyboardPlug(t)
	heard, left := make(chan midicontrol.Message, 2000), make(chan bool, 100)
	stop, err := Open(func(m midicontrol.Message) { heard <- m }, func() { left <- true })
	if err != nil {
		t.Fatal(err)
	}
	expect := func(what string, want ...midicontrol.Message) {
		t.Helper()
		for _, w := range want {
			select {
			case m := <-heard:
				if m != w {
					t.Fatalf("%s: heard %v, want %v", what, m, w)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("%s: %v was not heard", what, w)
			}
		}
	}
	note := func(n int) midicontrol.Message {
		return midicontrol.Message{Kind: midicontrol.KindNoteOn, First: n, Second: 100}
	}
	before.play(t, eventNote(eventNoteOn, 0, 60, 100))
	expect("one there before", note(60))

	after := keyboardPlug(t)
	time.Sleep(100 * time.Millisecond) // its announcement
	after.play(t, eventNote(eventNoteOn, 0, 61, 100), sysex("\xf0a message longer than one event's twenty-eight bytes\xf7"), eventNote(eventNoteOn, 0, 62, 100))
	expect("one plugged in", note(61), note(62))

	after.file.Close() //nolint:errcheck,gosec // pulled out
	select {
	case <-left:
	case <-time.After(2 * time.Second):
		t.Error("nothing said it was pulled out")
	}
	for i := range 1500 {
		before.play(t, eventNote(eventNoteOn, 0, byte(i%128), 100))
		if i%50 == 49 {
			time.Sleep(time.Millisecond)
		}
	}
	for i := range 1500 {
		expect("a run", note(i%128))
	}
	stop()
	time.Sleep(20 * time.Millisecond)
	before.play(t, eventNote(eventNoteOn, 0, 63, 100))
	select {
	case m := <-heard:
		t.Errorf("after stop it heard %v", m)
	case <-time.After(100 * time.Millisecond):
	}
}

// pacedSpeaker asks the rack for a block as often as a sound card would, whether
// it was told to play or not, and says when a sound began.
type pacedSpeaker struct{ began chan time.Time }

func (*pacedSpeaker) Play() error { return nil }
func (*pacedSpeaker) Pause()      {}

func (p *pacedSpeaker) run(r *rackhost.Rack, block int, done chan bool) {
	l, rt := make([]float32, block), make([]float32, block)
	every := time.Duration(block) * time.Second / time.Duration(r.SampleRate())
	silent := true
	for next := time.Now(); ; next = next.Add(every) {
		time.Sleep(time.Until(next))
		select {
		case <-done:
			return
		default:
		}
		at := time.Now()
		r.Fill(l, rt)
		i := slices.IndexFunc(l, func(x float32) bool { return x != 0 })
		if i >= 0 && silent {
			select {
			case p.began <- at.Add(time.Duration(i) * time.Second / time.Duration(r.SampleRate())):
			default: // the last one is not waited for
			}
		}
		silent = i < 0
	}
}

// How long a key takes from the sequencer to the rack's samples. MIDI_BLOCK is how
// many samples the speakers ask for at a time.
func TestHowSoonAKeySounds(t *testing.T) {
	sequencer(t)
	keyboard := keyboardPlug(t)
	heard := make(chan time.Time, 1)
	var way []float64
	stop, err := Open(func(midicontrol.Message) { heard <- time.Now() }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	for range 300 {
		at := time.Now()
		keyboard.play(t, eventNote(eventNoteOn, 0, 60, 100))
		way = append(way, float64((<-heard).Sub(at))/float64(time.Microsecond))
		time.Sleep(time.Millisecond)
	}
	stop()
	t.Logf("from the keyboard to the rack: %s microseconds", spread(way))

	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.MIDISourceSet(Open)
	for _, s := range [][2]string{{"midi-sw", "1"}, {"mix-sl-ky", "1"}, {"keys-lvl", "100"}, {"syn-rel", "0.01"}, {"syn-atk", "0"}, {"syn-verb", "0"}, {"syn-echo", "0"}} {
		if err := r.Set(s[0], s[1]); err != nil {
			t.Log(err)
		}
	}
	for _, block := range []int{128, 512, 1200} {
		sp, done := &pacedSpeaker{began: make(chan time.Time, 1)}, make(chan bool)
		go sp.run(r, block, done)
		var sound []float64
		for i := range 60 {
			time.Sleep(time.Duration(300+i*7%23) * time.Millisecond)
			select {
			case <-sp.began: // the end of the last block's note
			default:
			}
			at := time.Now()
			keyboard.play(t, eventNote(eventNoteOn, 0, 60, 100))
			select {
			case b := <-sp.began:
				sound = append(sound, float64(b.Sub(at))/float64(time.Millisecond))
			case <-time.After(time.Second):
				t.Fatal("the key does not sound")
			}
			keyboard.play(t, eventNote(eventNoteOff, 0, 60, 0))
		}
		close(done)
		t.Logf("to its first sample, %d at a time (%.1f ms): %s ms", block, float64(block)/48, spread(sound))
		if most := slices.Max(sound); most > float64(block)/48+10 {
			t.Errorf("a key took %.1f ms", most)
		}
	}
}

func spread(x []float64) string {
	slices.Sort(x)
	text := ""
	for _, q := range []struct {
		name string
		at   float64
	}{{"median", 0.5}, {"95%", 0.95}, {"most", 1}} {
		text += q.name + " " + strconv.FormatFloat(x[int(math.Ceil(q.at*float64(len(x))))-1], 'f', 2, 64) + "  "
	}
	return text
}
