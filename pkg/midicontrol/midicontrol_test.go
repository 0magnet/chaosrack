package midicontrol

import (
	"fmt"
	"slices"
	"testing"
)

// told is a rack that writes down what it is told.
type told struct{ said []string }

func (r *told) say(f string, a ...any) { r.said = append(r.said, fmt.Sprintf(f, a...)) }

func (r *told) KeyStrike(note, velocity int)  { r.say("key %d %d", note, velocity) }
func (r *told) KeyRelease(note int)           { r.say("up %d", note) }
func (r *told) KeysRelease()                  { r.say("all up") }
func (r *told) Pedal(down bool)               { r.say("pedal %v", down) }
func (r *told) DrumStrike(note, velocity int) { r.say("drum %d %d", note, velocity) }
func (r *told) Pressure(share float64)        { r.say("press %.3f", share) }
func (r *told) Bend(semitones float64)        { r.say("bend %.3f", semitones) }
func (r *told) LooperPress(id string)         { r.say("loop %s", id) }
func (r *told) ViewTurn(i, value int)         { r.say("view %s %d", ViewKnobs[i], value) }
func (r *told) ModelTurn(i, value int)        { r.say("model %d %d", i, value) }
func (r *told) Program(number int)            { r.say("program %d", number) }

func TestWhatEachMessageDoes(t *testing.T) {
	for _, c := range []struct {
		sent []byte
		want string // "" for nothing
	}{
		{[]byte{0x90, 60, 100}, "key 60 100"},
		{[]byte{0x9F, 60, 1}, "key 60 1"},
		{[]byte{0x90, 60, 0}, "up 60"},
		{[]byte{0x80, 60, 64}, "up 60"},
		{[]byte{0x99, 38, 90}, "drum 38 90"},
		{[]byte{0x99, 38, 0}, ""},
		{[]byte{0x89, 38, 0}, ""},
		{[]byte{0xB0, 64, 64}, "pedal true"},
		{[]byte{0xB0, 64, 63}, "pedal false"},
		{[]byte{0xB9, 64, 127}, ""},
		{[]byte{0xB0, 120, 0}, "all up"},
		{[]byte{0xB3, 123, 0}, "all up"},
		{[]byte{0xB0, 0, 5}, ""},
		{[]byte{0xB0, 1, 5}, "model 0 5"},
		{[]byte{0xB0, 20, 5}, "model 19 5"},
		{[]byte{0xB0, 21, 5}, "view camera-zoom 5"},
		{[]byte{0xB0, 29, 5}, "view palette-shift 5"},
		{[]byte{0xB0, 30, 5}, "model 29 5"},
		{[]byte{0xC0, 7}, "program 7"},
		{[]byte{0xD0, 127}, "press 1.000"},
		{[]byte{0xD9, 127}, ""},
		{[]byte{0xE0, 0, 64}, "bend 0.000"},
		{[]byte{0xE0, 0, 0}, "bend -2.000"},
		{[]byte{0xE0, 127, 127}, "bend 2.000"},
		{[]byte{0xF8}, ""},
		{[]byte{0xF0, 1, 2}, ""},
		{[]byte{0x90, 60}, ""},
		{[]byte{60, 100, 0}, ""},
		{nil, ""},
	} {
		var h Hand
		r := &told{}
		if m, ok := MessageRead(c.sent); ok {
			h.Take(m, r)
		}
		if got := fmt.Sprint(r.said); got != "["+c.want+"]" {
			t.Errorf("% x does %s, want %q", c.sent, got, c.want)
		}
	}
}

func TestAHandRemembers(t *testing.T) {
	var h Hand
	r := &told{}
	control := func(number int, values ...int) {
		for _, v := range values {
			h.Take(Message{Kind: KindControl, First: number, Second: v}, r)
		}
	}
	press := func(note, force int) {
		h.Take(Message{Kind: KindKeyPressure, First: note, Second: force}, r)
	}
	control(67, 10, 64, 100, 127, 80, 20, 90)
	press(60, 127)
	press(64, 0)
	press(60, 0)
	control(67, 127) // still down
	h.Leave(r)
	control(67, 127) // another pedal
	want := []string{"loop loop-rec", "loop loop-rec", "press 1.000", "press 1.000", "press 0.000", "press 0.000", "all up", "loop loop-rec"}
	if !slices.Equal(r.said, want) {
		t.Errorf("it said %q, want %q", r.said, want)
	}
}
