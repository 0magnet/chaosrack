//go:build linux && !android

package midiport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

// The ALSA sequencer's user interface, from the kernel's sound/asequencer.h,
// with no libasound. It is used and not the raw /dev/snd/midi*: any number of
// programs hear one keyboard through it, others can connect to the rack, it
// tells of devices coming and going, and the kernel undoes running status.

// seqPath is the sequencer's device.
const seqPath = "/dev/snd/seq"

// The events read here, SNDRV_SEQ_EVENT_*.
const (
	eventNoteOn       = 6
	eventNoteOff      = 7
	eventKeyPress     = 8
	eventController   = 10
	eventProgram      = 11
	eventChannelPress = 12
	eventPitchBend    = 13
	eventControl14    = 14
	eventNonRegParam  = 15
	eventRegParam     = 16
	eventClientExit   = 61
	eventPortStart    = 63
	eventPortExit     = 64
	eventPortChange   = 65
	eventUnsubscribed = 67
)

const (
	eventSize           = 28     // struct snd_seq_event
	eventLengthMask     = 3 << 2 // SNDRV_SEQ_EVENT_LENGTH_MASK
	eventLengthVariable = 1 << 2 // SNDRV_SEQ_EVENT_LENGTH_VARIABLE
	eventVariableMask   = 1<<30 - 1

	portRead     = 1 << 0 // SNDRV_SEQ_PORT_CAP_*
	portWrite    = 1 << 1
	portSubsRead = 1 << 5
	portSubsWrit = 1 << 6
	portNoExport = 1 << 7
	portEndpoint = 1 << 9

	portGeneric     = 1 << 1 // SNDRV_SEQ_PORT_TYPE_*
	portHardware    = 1 << 16
	portSoftware    = 1 << 17
	portApplication = 1 << 20

	systemClient = 0
	announcePort = 1
	clientUser   = 1 // USER_CLIENT
)

// address is struct snd_seq_addr.
type address struct{ Client, Port uint8 }

// clientInfo is struct snd_seq_client_info.
type clientInfo struct {
	Client          int32
	Type            int32
	Name            [64]byte
	Filter          uint32
	MulticastFilter [8]byte
	EventFilter     [32]byte
	Ports           int32
	EventLost       int32
	Card            int32
	PID             int32
	MIDIVersion     uint32
	GroupFilter     uint32
	_               [48]byte
}

// portInfo is struct snd_seq_port_info.
type portInfo struct {
	Address     address
	Name        [64]byte
	Capability  uint32
	Type        uint32
	Channels    int32
	Voices      int32
	SynthVoices int32
	ReadUse     int32
	WriteUse    int32
	Kernel      uintptr
	Flags       uint32
	TimeQueue   uint8
	Direction   uint8
	Group       uint8
	_           [57]byte
}

// portSubscribe is struct snd_seq_port_subscribe.
type portSubscribe struct {
	Sender, Dest address
	Voices       uint32
	Flags        uint32
	Queue        uint8
	_            [3]uint8
	_            [64]byte
}

// The ioctls, as _IOR, _IOW and _IOWR make them.
func ioc(dir, nr, size uintptr) uintptr { return dir<<30 | size<<16 | 'S'<<8 | nr }

var (
	ioctlClientID    = ioc(2, 0x01, 4)
	ioctlClientGet   = ioc(3, 0x10, unsafe.Sizeof(clientInfo{}))
	ioctlClientSet   = ioc(1, 0x11, unsafe.Sizeof(clientInfo{}))
	ioctlPortCreate  = ioc(3, 0x20, unsafe.Sizeof(portInfo{}))
	ioctlPortGet     = ioc(3, 0x22, unsafe.Sizeof(portInfo{}))
	ioctlSubscribe   = ioc(1, 0x30, unsafe.Sizeof(portSubscribe{}))
	ioctlClientsNext = ioc(3, 0x51, unsafe.Sizeof(clientInfo{}))
	ioctlPortsNext   = ioc(3, 0x52, unsafe.Sizeof(portInfo{}))
)

// client is a client of the sequencer with one port.
type client struct {
	file *os.File
	at   address
}

func ioctl[T any](c *client, req uintptr, arg *T) error {
	conn, err := c.file.SyscallConn()
	if err != nil {
		return err
	}
	var errno unix.Errno
	err = conn.Control(func(fd uintptr) {
		for {
			_, _, errno = unix.Syscall(unix.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(arg))) //nolint:gosec // the kernel fills arg, laid out as it wants
			if errno != unix.EINTR {
				return
			}
		}
	})
	if err != nil {
		return err
	}
	if errno != 0 {
		return errno
	}
	return nil
}

// clientOpen is a new client with a port of the given abilities and type.
func clientOpen(name, port string, capability, kind uint32) (*client, error) {
	f, err := os.OpenFile(seqPath, os.O_RDWR|unix.O_NONBLOCK, 0)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("no keyboard can be heard: this machine has no ALSA sequencer (%s)", seqPath)
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("no keyboard can be heard: this user may not read %s", seqPath)
	case err != nil:
		return nil, fmt.Errorf("the ALSA sequencer: %w", err)
	}
	c := &client{file: f}
	fail := func(what string, err error) (*client, error) {
		f.Close() //nolint:errcheck,gosec // it is of no use
		return nil, fmt.Errorf("the ALSA sequencer, %s: %w", what, err)
	}
	var id int32
	if err := ioctl(c, ioctlClientID, &id); err != nil {
		return fail("its client", err)
	}
	info := clientInfo{Client: id}
	if err := ioctl(c, ioctlClientGet, &info); err != nil {
		return fail("its client", err)
	}
	info.Type, info.Name = clientUser, [64]byte{}
	copy(info.Name[:63], name)
	if err := ioctl(c, ioctlClientSet, &info); err != nil {
		return fail("its name", err)
	}
	p := portInfo{Address: address{Client: uint8(id)}, Capability: capability, Type: kind, Channels: 16} //nolint:gosec // a client's number is a byte
	copy(p.Name[:63], port)
	if err := ioctl(c, ioctlPortCreate, &p); err != nil {
		return fail("its port", err)
	}
	c.at = p.Address
	return c, nil
}

// subscribe has what port from says come here.
func (c *client) subscribe(from address) error {
	return ioctl(c, ioctlSubscribe, &portSubscribe{Sender: from, Dest: c.at})
}

// keyboardHear subscribes to p if it is a device's. A port already heard, or one
// that lets nobody hear it, stays as it is.
func (c *client) keyboardHear(p *portInfo) {
	const heard = portRead | portSubsRead
	if p.Address.Client == systemClient || p.Address.Client == c.at.Client || p.Type&portHardware == 0 ||
		p.Capability&heard != heard || p.Capability&(portNoExport|portEndpoint) != 0 {
		return
	}
	_ = c.subscribe(p.Address) //nolint:errcheck // said above
}

// keyboardsHear subscribes to every device there is.
func (c *client) keyboardsHear() {
	other := clientInfo{Client: -1}
	for ioctl(c, ioctlClientsNext, &other) == nil {
		// The kernel looks for the port after this one, from 0 at 255.
		p := portInfo{Address: address{Client: uint8(other.Client), Port: 255}} //nolint:gosec // a client's number is a byte
		for ioctl(c, ioctlPortsNext, &p) == nil {
			c.keyboardHear(&p)
		}
	}
}

// Open hears every MIDI device there is and each that is plugged in later, until
// stop. take has each message, and gone is told when a device or a program that
// played has left, or messages were lost, whose keys may still be down. Both are
// called one at a time from one goroutine, and stop does not wait for them.
func Open(take func(midicontrol.Message), gone func()) (stop func(), err error) {
	c, err := clientOpen("chaosrack", "chaosrack MIDI", portWrite|portSubsWrit, portGeneric|portSoftware|portApplication)
	if err != nil {
		return nil, err
	}
	// First the news of what comes, so that nothing plugged in meanwhile is missed.
	if err := c.subscribe(address{systemClient, announcePort}); err != nil {
		c.file.Close() //nolint:errcheck,gosec // it is of no use
		return nil, fmt.Errorf("the ALSA sequencer's announcements: %w", err)
	}
	c.keyboardsHear()
	l := listener{client: c, take: take, gone: gone, players: map[address]bool{}}
	go l.run()
	return func() { c.file.Close() }, nil //nolint:errcheck,gosec // only read
}

// listener reads what comes to a client.
type listener struct {
	client  *client
	take    func(midicontrol.Message)
	gone    func()
	players map[address]bool // who has sent anything
}

func (l *listener) run() {
	buf := make([]byte, 64*eventSize)
	for {
		n, err := l.client.file.Read(buf)
		if errors.Is(err, unix.ENOSPC) {
			l.gone() // more came than the kernel keeps: a note off may be among it
			continue
		}
		if err != nil || n == 0 {
			return
		}
		for b := buf[:n]; len(b) >= eventSize; {
			l.event(b[:eventSize])
			b = b[min(eventLength(b), len(b)):]
		}
	}
}

// eventLength is how many bytes the event at the start of b takes, with what
// follows a variable one, in whole events.
func eventLength(b []byte) int {
	if b[1]&eventLengthMask != eventLengthVariable {
		return eventSize
	}
	extra := int(binary.NativeEndian.Uint32(b[16:]) & eventVariableMask)
	return eventSize * (1 + (extra+eventSize-1)/eventSize)
}

// event is one event's 28 bytes: type, flags, tag, queue, the time in 8, the
// source and the destination in 2 each, and 12 of what it says.
func (l *listener) event(b []byte) {
	from, about := address{b[12], b[13]}, address{b[16], b[17]}
	if from != (address{systemClient, announcePort}) {
		for _, m := range eventMessages(b) {
			l.players[from] = true
			l.take(m)
		}
		return
	}
	switch b[0] {
	case eventPortStart, eventPortChange:
		p := portInfo{Address: about}
		if ioctl(l.client, ioctlPortGet, &p) == nil {
			l.client.keyboardHear(&p)
		}
	case eventUnsubscribed: // about is who was heard, and then who heard it
		if (address{b[18], b[19]}) == l.client.at {
			l.left(func(a address) bool { return a == about })
		}
	case eventPortExit:
		l.left(func(a address) bool { return a == about })
	case eventClientExit:
		l.left(func(a address) bool { return a.Client == about.Client })
	}
}

// left tells gone if any of the players that left played.
func (l *listener) left(who func(address) bool) {
	played := false
	for a := range l.players {
		if who(a) {
			delete(l.players, a)
			played = true
		}
	}
	if played {
		l.gone()
	}
}

// eventMessages are the MIDI messages of the event in b, none for one that is no
// channel message. The controllers of 14 bits are more than one.
func eventMessages(b []byte) []midicontrol.Message {
	message := func(kind, first, second int) midicontrol.Message {
		return midicontrol.Message{Kind: kind, Channel: int(b[16] & 0x0F), First: first & 0x7F, Second: second & 0x7F}
	}
	one := func(kind, first, second int) []midicontrol.Message {
		return []midicontrol.Message{message(kind, first, second)}
	}
	control := func(number, v int) midicontrol.Message { return message(midicontrol.KindControl, number, v) }
	// A note's key and velocity, or a controller's number and value.
	key, velocity := int(b[17]), int(b[18])
	param := int(binary.NativeEndian.Uint32(b[20:]))
	value := int(int32(binary.NativeEndian.Uint32(b[24:]))) //nolint:gosec // a signed value
	switch b[0] {
	case eventNoteOn:
		return one(midicontrol.KindNoteOn, key, velocity)
	case eventNoteOff:
		return one(midicontrol.KindNoteOff, key, velocity)
	case eventKeyPress:
		return one(midicontrol.KindKeyPressure, key, velocity)
	case eventProgram:
		return one(midicontrol.KindProgram, value, 0)
	case eventChannelPress:
		return one(midicontrol.KindChannelPressure, value, 0)
	case eventPitchBend: // -8192 to 8191
		return one(midicontrol.KindPitchBend, value+8192, (value+8192)>>7)
	case eventController:
		return one(midicontrol.KindControl, param, value)
	case eventControl14:
		if param < 32 {
			return []midicontrol.Message{control(param, value>>7), control(param+32, value)}
		}
		return one(midicontrol.KindControl, param, value)
	case eventNonRegParam:
		return []midicontrol.Message{control(99, param>>7), control(98, param), control(6, value>>7), control(38, value)}
	case eventRegParam:
		return []midicontrol.Message{control(101, param>>7), control(100, param), control(6, value>>7), control(38, value)}
	}
	return nil
}
