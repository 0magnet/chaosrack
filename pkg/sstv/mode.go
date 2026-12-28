// Package sstv sends a still picture as sound and draws it again from the
// sound, as slow-scan television does.
//
// How bright a point is, is how high a tone is: 1500 Hz is black and 2300 Hz
// white. A line begins with a pulse of 1200 Hz, and a picture with a header that
// says in which mode it is. A Sender makes the sound and a Receiver, which knows
// nothing of the Sender, hears it.
//
// The timings are JL Barber's (N7CXI), "Proposal for SSTV Mode Specifications",
// Dayton SSTV forum, 20 May 2000. Those of Robot 8, 12 and 24, which it leaves
// out, are measured in recordings of them.
package sstv

// The tones, in Hz.
const (
	toneSync   = 1200
	toneBlack  = 1500
	toneLeader = 1900
	toneWhite  = 2300
	toneOne    = 1100 // a bit of the header that is 1
	toneZero   = 1300
)

// ms is a thousandth of a second.
const ms = 1e-3

// coding is how a mode has its colors.
type coding int

const (
	codingGray coding = iota
	codingRGB
	codingYUV // brightness, red less brightness and blue less brightness
)

// The channels of codingRGB, and of codingYUV, whose second brightness is that of
// the lower of two rows.
const (
	channelRed = iota
	channelGreen
	channelBlue

	channelLuma       = 0
	channelRedLess    = 1
	channelBlueLess   = 2
	channelLumaSecond = 3

	channels = 4
)

// scan is a channel's part of a line, and tone a part that is one tone. Both are
// in seconds from the line's beginning.
type scan struct {
	channel    int
	from, long float64
}

type tone struct {
	from, long, frequency float64
}

// Mode is a way to send a picture.
type Mode struct {
	Key, Name string
	Wide      int
	High      int

	code     byte    // in the header
	line     float64 // seconds from one line to the next
	syncFrom float64 // where in it the pulse is
	syncLong float64
	rows     int // of the picture, in a line
	coding   coding
	tones    []tone
	scans    []scan
	// halved is that even lines have red less brightness and odd ones blue less
	// brightness, for two rows each.
	halved bool
	first  float64 // a pulse before the first line only
	// odd is that the header has its parity the other way round, as the converters sent it.
	odd bool
}

// Seconds is how long a picture takes, with its header.
func (m *Mode) Seconds() float64 { return headerLong + m.first + float64(m.High/m.rows)*m.line }

// Modes are the modes, the fastest first.
var Modes = []*Mode{
	robotGray("robot8", "Robot 8", 2, 66.9*ms, 7*ms, 59.9*ms),
	robotGray("robot12", "Robot 12", 6, 100*ms, 7*ms, 93*ms),
	robotColor("robot24", "Robot 24", 4, 160, 120, 2.0/3),
	robot36(),
	pd("pd50", "PD 50", 93, 320, 256, 91.52*ms),
	martin("martin2", "Martin 2", 40, 73.216*ms),
	scottie("scottie2", "Scottie 2", 56, 88.064*ms),
	robotColor("robot72", "Robot 72", 12, 320, 240, 1),
	pd("pd90", "PD 90", 99, 320, 256, 170.24*ms),
	scottie("scottie1", "Scottie 1", 60, 138.24*ms),
	martin("martin1", "Martin 1", 44, 146.432*ms),
	pd("pd120", "PD 120", 95, 640, 496, 121.6*ms),
	pd("pd160", "PD 160", 98, 512, 400, 195.584*ms),
	pd("pd180", "PD 180", 96, 640, 496, 183.04*ms),
	scottie("scottiedx", "Scottie DX", 76, 345.6*ms),
}

// ModeOf is the mode with key, or nil.
func ModeOf(key string) *Mode {
	for _, m := range Modes {
		if m.Key == key {
			return m
		}
	}
	return nil
}

// modeOfCode is the mode whose header has code, or nil.
func modeOfCode(code byte) *Mode {
	for _, m := range Modes {
		if m.code == code {
			return m
		}
	}
	return nil
}

// part is a step of a line as the paper has them: a tone, or a channel's scan.
type part struct {
	long      float64
	frequency float64
	channel   int
}

func flat(long, frequency float64) part { return part{long: long, frequency: frequency} }

func sweep(channel int, long float64) part { return part{long: long, channel: channel} }

// lined is m with its line made of parts.
func (m Mode) lined(parts ...part) *Mode {
	for _, p := range parts {
		switch {
		case p.frequency == 0:
			m.scans = append(m.scans, scan{p.channel, m.line, p.long})
		default:
			if p.frequency == toneSync {
				m.syncFrom, m.syncLong = m.line, p.long
			}
			m.tones = append(m.tones, tone{m.line, p.long, p.frequency})
		}
		m.line += p.long
	}
	return &m
}

func robotGray(key, name string, code byte, line, sync, long float64) *Mode {
	return Mode{Key: key, Name: name, code: code, Wide: 160, High: 120, rows: 1, coding: codingGray, odd: code == 6}.
		lined(flat(sync, toneSync), flat(line-sync-long, toneBlack), sweep(channelLuma, long))
}

func robot36() *Mode {
	// The separator's tone is 1500 Hz before red and 2300 Hz before blue, which
	// lineTone does.
	return Mode{Key: "robot36", Name: "Robot 36", code: 8, Wide: 320, High: 240, rows: 1, coding: codingYUV, halved: true}.
		lined(flat(9*ms, toneSync), flat(3*ms, toneBlack), sweep(channelLuma, 88*ms),
			flat(4.5*ms, toneBlack), flat(1.5*ms, toneLeader), sweep(channelRedLess, 44*ms))
}

// robotColor is Robot 72, or a mode that is it at another time.
func robotColor(key, name string, code byte, wide, high int, by float64) *Mode {
	by *= ms
	return Mode{Key: key, Name: name, code: code, Wide: wide, High: high, rows: 1, coding: codingYUV}.
		lined(flat(9*by, toneSync), flat(3*by, toneBlack), sweep(channelLuma, 138*by),
			flat(4.5*by, toneBlack), flat(1.5*by, toneLeader), sweep(channelRedLess, 69*by),
			flat(4.5*by, toneWhite), flat(1.5*by, toneBlack), sweep(channelBlueLess, 69*by))
}

func martin(key, name string, code byte, long float64) *Mode {
	const gap = 0.572 * ms
	return Mode{Key: key, Name: name, code: code, Wide: 320, High: 256, rows: 1, coding: codingRGB}.
		lined(flat(4.862*ms, toneSync), flat(gap, toneBlack), sweep(channelGreen, long), flat(gap, toneBlack),
			sweep(channelBlue, long), flat(gap, toneBlack), sweep(channelRed, long), flat(gap, toneBlack))
}

func scottie(key, name string, code byte, long float64) *Mode {
	const gap = 1.5 * ms
	return Mode{Key: key, Name: name, code: code, Wide: 320, High: 256, rows: 1, coding: codingRGB, first: 9 * ms}.
		lined(flat(gap, toneBlack), sweep(channelGreen, long), flat(gap, toneBlack), sweep(channelBlue, long),
			flat(9*ms, toneSync), flat(gap, toneBlack), sweep(channelRed, long))
}

func pd(key, name string, code byte, wide, high int, long float64) *Mode {
	return Mode{Key: key, Name: name, code: code, Wide: wide, High: high, rows: 2, coding: codingYUV}.
		lined(flat(20*ms, toneSync), flat(2.08*ms, toneBlack), sweep(channelLuma, long), sweep(channelRedLess, long),
			sweep(channelBlueLess, long), sweep(channelLumaSecond, long))
}
