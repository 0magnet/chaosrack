package attractor

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
)

// RoomSlots is how many curves can be kept.
const RoomSlots = 6

// RoomLine is a way out to the speakers and one back in, for a single sweep.
type RoomLine interface {
	// Rates are the rates sound is played and recorded at, 0 until sound comes in.
	Rates() (play, record int, err error)
	// Play plays s once, and records from its first sample on for seconds.
	Play(s acoustics.LogSweep, seconds float64) error
	// Heard is how many samples the recording has.
	Heard() (int, error)
	// Take is the recording. One channel comes as two alike.
	Take() (left, right []float32)
	// Close stops the sweep if it still sounds, and lets go of the input.
	Close()
}

// RoomStore keeps text by name.
type RoomStore = lookdeck.Store

// roomStage is where a measurement is.
type roomStage int

const (
	roomIdle roomStage = iota
	roomOpening
	roomPlaying
	roomWorking
)

// How long to wait: for the input, which somebody may have to allow first, and for the
// end of a recording past its due time.
const (
	roomOpenMost = 60_000.0
	roomLateMost = 8_000.0
	// An input that has just opened skips and repeats a little at first.
	roomSettle = 1_000.0
)

// RoomMeter measures a room or a loudspeaker with one sweep, and keeps what it found. It
// is stepped once a frame, by one goroutine or under one lock.
type RoomMeter struct {
	stage roomStage
	said  string // of the last measurement or button
	line  RoomLine
	level float64
	since float64 // when the stage began, in ms
	heard float64 // when the input's first sound came, 0 before
	sweep acoustics.LogSweep
	needs int // samples
	work  *roomWork

	last *acoustics.SweepResponse
	kept [RoomSlots]acoustics.ResponseCurve
	full [RoomSlots]bool

	mic     acoustics.Calibration
	micName string
	micOff  bool

	// changed counts what the pictures are made from.
	changed   int
	corrected acoustics.ResponseCurve
	of        int // changed as corrected was made
}

// roomWork is a response being worked out beside the picture.
type roomWork struct {
	stop     atomic.Bool
	done     chan struct{}
	response *acoustics.SweepResponse
	err      error
}

const (
	// roomSlice is how long the work goes on between two rests, well under a frame.
	roomSlice = 6 * time.Millisecond
	roomRest  = time.Millisecond
)

// restingBeside is what a goroutine calls often to leave the others time, on a page of
// one thread. It ends the goroutine once stop is set.
func restingBeside(stop *atomic.Bool) func() {
	since := time.Now()
	return func() {
		if stop.Load() {
			runtime.Goexit()
		}
		if time.Since(since) >= roomSlice {
			time.Sleep(roomRest)
			since = time.Now()
		}
	}
}

func roomWorkStart(left, right []float32, rate int, s acoustics.LogSweep) *roomWork {
	w := &roomWork{done: make(chan struct{})}
	go func() {
		defer close(w.done)
		w.response, w.err = acoustics.SweepResponseOf(louderOf(left, right), rate, s, restingBeside(&w.stop))
	}()
	return w
}

// louderOf is the channel with more in it: a microphone is often on one of the two.
func louderOf(left, right []float32) []float32 {
	var l, r float64
	for i := range min(len(left), len(right)) {
		l += float64(left[i]) * float64(left[i])
		r += float64(right[i]) * float64(right[i])
	}
	if r > l {
		return right
	}
	return left
}

// Busy reports whether a measurement is under way.
func (m *RoomMeter) Busy() bool { return m.stage != roomIdle }

// Press begins a measurement at level, in dBFS, over the line that open opens, or stops
// the one under way.
func (m *RoomMeter) Press(open func() (RoomLine, error), level, nowMs float64) {
	if m.Busy() {
		m.end("stopped")
		return
	}
	line, err := open()
	if err != nil {
		m.say(roomTrouble(err))
		return
	}
	m.stage, m.since, m.heard, m.line = roomOpening, nowMs, 0, line
	m.level = min(max(level, roomLevelLeast), roomLevelMost)
}

// Stop gives up a measurement under way, as the power goes.
func (m *RoomMeter) Stop() {
	if m.Busy() {
		m.end("stopped")
	}
}

func (m *RoomMeter) say(what string) { m.said = what }

func (m *RoomMeter) end(what string) {
	if m.line != nil {
		m.line.Close()
		m.line = nil
	}
	if m.work != nil {
		m.work.stop.Store(true)
		m.work = nil
	}
	m.stage = roomIdle
	m.say(what)
}

// Step runs the measurement on, and reports whether it has just come to a result.
func (m *RoomMeter) Step(nowMs float64) (measured bool) {
	var err error
	switch m.stage {
	case roomOpening:
		err = m.opened(nowMs)
	case roomPlaying:
		err = m.recorded(nowMs)
	case roomWorking:
		select {
		case <-m.work.done:
		default:
			return false
		}
		if err = m.work.err; err == nil {
			m.last = m.work.response
			m.changed++
			m.end("done")
			return true
		}
	}
	if err != nil {
		m.end(roomTrouble(err))
	}
	return false
}

func (m *RoomMeter) opened(nowMs float64) error {
	play, record, err := m.line.Rates()
	switch {
	case err != nil:
		return err
	case record <= 0 || play <= 0:
		if nowMs-m.since > roomOpenMost {
			return errors.New("no input")
		}
		return nil
	case m.heard == 0:
		m.heard = nowMs
		return nil
	case nowMs-m.heard < roomSettle:
		return nil
	}
	m.sweep = acoustics.LogSweepFor(m.level, play, record)
	seconds := m.sweep.Seconds + acoustics.SweepTailSeconds
	m.needs = int(seconds * float64(record))
	if err := m.line.Play(m.sweep, seconds); err != nil {
		return err
	}
	m.stage, m.since = roomPlaying, nowMs
	return nil
}

func (m *RoomMeter) recorded(nowMs float64) error {
	n, err := m.line.Heard()
	if err != nil {
		return err
	}
	if n < m.needs {
		if nowMs-m.since > 1000*(m.sweep.Seconds+acoustics.SweepTailSeconds)+roomLateMost {
			return errors.New("the input stopped")
		}
		return nil
	}
	_, rate, err := m.line.Rates()
	if err != nil {
		return err
	}
	left, right := m.line.Take()
	m.line.Close()
	m.line = nil
	m.work = roomWorkStart(left, right, rate, m.sweep)
	m.stage, m.since = roomWorking, nowMs
	return nil
}

// Response is the last measurement, nil before there is one.
func (m *RoomMeter) Response() *acoustics.SweepResponse { return m.last }

// Curve is the last measurement's, less the microphone's own.
func (m *RoomMeter) Curve() *acoustics.ResponseCurve {
	if m.last == nil {
		return &acoustics.ResponseCurve{}
	}
	if m.of != m.changed {
		m.of, m.corrected = m.changed, m.last.Curve.CalibrationTake(m.Calibration())
	}
	return &m.corrected
}

// noCalibration is a microphone that adds nothing.
var noCalibration acoustics.Calibration

// Calibration is what is taken off, which with CAL off is nothing.
func (m *RoomMeter) Calibration() *acoustics.Calibration {
	if m.micOff {
		return &noCalibration
	}
	return &m.mic
}

// CalibrationOn turns CAL.
func (m *RoomMeter) CalibrationOn(on bool) {
	if m.micOff == on {
		m.micOff = !on
		m.changed++
	}
}

// Kept yields the kept curves with their slots, from 0.
func (m *RoomMeter) Kept(yield func(slot int, c *acoustics.ResponseCurve) bool) {
	for i := range m.kept {
		if m.full[i] && !yield(i, &m.kept[i]) {
			return
		}
	}
}

// The names things are kept under.
const (
	roomKeptName    = "chaosrack-room-curve-"
	roomMicName     = "chaosrack-room-cal"
	roomMicFileName = "chaosrack-room-cal-name"
)

func roomSlotOf(knob float64) int { return min(max(int(math.Round(knob)), 1), RoomSlots) - 1 }

// Keep keeps the last measurement in the slot that SLOT is at.
func (m *RoomMeter) Keep(knob float64, store RoomStore) {
	if m.last == nil {
		m.say("nothing to keep yet")
		return
	}
	i := roomSlotOf(knob)
	m.kept[i], m.full[i] = *m.Curve(), true
	text := m.kept[i].String()
	store.Save(roomSlotName(i), text)
	m.say(fmt.Sprintf("kept in slot %d", i+1))
	if back, _ := store.Load(roomSlotName(i)); back != text {
		m.say("kept, not for next time")
	}
}

// Clear empties the slot that SLOT is at.
func (m *RoomMeter) Clear(knob float64, store RoomStore) {
	i := roomSlotOf(knob)
	m.kept[i], m.full[i] = acoustics.ResponseCurve{}, false
	store.Save(roomSlotName(i), "")
	m.say(fmt.Sprintf("slot %d cleared", i+1))
}

func roomSlotName(i int) string { return roomKeptName + strconv.Itoa(1+i) }

// Load reads what was kept the last time.
func (m *RoomMeter) Load(store RoomStore) {
	for i := range m.kept {
		if text, ok := store.Load(roomSlotName(i)); ok && text != "" {
			if c, err := acoustics.ResponseCurveParse(text); err == nil {
				m.kept[i], m.full[i] = c, true
			}
		}
	}
	if text, ok := store.Load(roomMicName); ok && text != "" {
		if mic, err := acoustics.CalibrationParse(text); err == nil {
			m.mic = mic
			m.micName, _ = store.Load(roomMicFileName)
			m.changed++
		}
	}
}

// CalibrationLoad takes the calibration file name with text in it. One that is none is
// refused, and the one before stays.
func (m *RoomMeter) CalibrationLoad(name, text string, store RoomStore) error {
	mic, err := acoustics.CalibrationParse(text)
	if err != nil {
		m.say("cal: " + err.Error())
		return fmt.Errorf("%s: %w", name, err)
	}
	m.mic, m.micName, m.micOff = mic, name, false
	m.changed++
	store.Save(roomMicName, text)
	store.Save(roomMicFileName, name)
	m.say("calibration loaded")
	if back, _ := store.Load(roomMicName); back != text {
		m.say("cal: not for next time")
	}
	return nil
}

// Refuse has the display say why something could not be done.
func (m *RoomMeter) Refuse(err error) { m.say(roomTrouble(err)) }

// RoomFace is what the module's display shows.
type RoomFace struct {
	State, Reverb, Delay, Level, Mic string
	Full                             [RoomSlots]bool
	Slot                             int
}

// Face is the display now, with SLOT at knob.
func (m *RoomMeter) Face(knob, nowMs float64) RoomFace {
	f := RoomFace{State: "ready", Reverb: "---", Delay: "---", Level: "---", Mic: "none", Full: m.full, Slot: roomSlotOf(knob)}
	switch m.stage {
	case roomIdle:
		if m.said != "" {
			f.State = m.said
		}
	case roomOpening:
		f.State = "waiting for the input"
	case roomPlaying:
		f.State = "listening"
		if left := m.sweep.Seconds - (nowMs-m.since)/1000; left > 0 {
			f.State = fmt.Sprintf("playing  %d s", int(math.Ceil(left)))
		}
	case roomWorking:
		f.State = "working it out"
	}
	if r := m.last; r != nil {
		f.Reverb = m.ReverbText()
		f.Delay = fmt.Sprintf("%.1f ms", 1000*r.DelaySeconds)
		f.Level = fmt.Sprintf("%+.0f dB  noise %.0f", m.Curve().MiddleDB(), max(r.NoiseDB, -99))
	}
	if !m.mic.Empty() {
		if f.Mic = m.micName; m.micOff {
			f.Mic = "off"
		}
	}
	return f
}

// ReverbText is the reverberation time, or dashes where the recording does not show one.
func (m *RoomMeter) ReverbText() string {
	if m.last == nil || m.last.ReverbSeconds == 0 {
		return "--- s"
	}
	return led.Format(m.last.ReverbSeconds, 1, 2, false) + " s"
}

// QuietNeeds is what model says in silence while its knob shows the last measurement:
// nothing once there is one, and needs for a knob that stands elsewhere.
func (m *RoomMeter) QuietNeeds(model, needs string, knob func(id string) string) string {
	id, position, ok := RoomShown(model)
	if !ok || needs == "" || knob(id) != position {
		return needs
	}
	if m.last != nil || model == modelTransfer.Key && m.full != [RoomSlots]bool{} {
		return ""
	}
	return "Press MEASURE on the Console, with a microphone in the room"
}

// DelayText is the round trip's delay, as the Transfer Function's display writes one.
func (m *RoomMeter) DelayText() string {
	if m.last == nil {
		return "-- ms"
	}
	return fmt.Sprintf("+%.2fms", 1000*m.last.DelaySeconds)
}
