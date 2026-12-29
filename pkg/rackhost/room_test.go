package rackhost

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// TestRoomMeasured has the speakers' sound be the microphone's, a tenth of a second late.
func TestRoomMeasured(t *testing.T) {
	r := newRack(t)
	r.SetSpeaker(&fakeSpeaker{r: r})
	defer func(was func(string, func([]float32) error) (func(), error)) { startCapture = was }(startCapture)
	var write func([]float32) error
	source, open := "", 0
	startCapture = func(from string, to func([]float32) error) (func(), error) {
		source, write = from, to
		open++
		return func() { open-- }, nil
	}
	late := make([]float32, 2*sampleRate/10)
	left, right := make([]float32, sampleRate/20), make([]float32, sampleRate/20)
	pass := func() (peak float64) {
		r.Fill(left, right)
		for i, v := range left {
			late = append(late, 0.5*v, 0.5*v)
			peak = max(peak, math.Abs(float64(v)), math.Abs(float64(right[i])))
		}
		if write != nil {
			_ = write(late[:2*len(left)]) //nolint:errcheck // it never fails
		}
		late = late[2*len(left):]
		return peak
	}
	if pass() != 0 {
		t.Fatal("it plays with no press")
	}
	press := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.roomSet(attractor.RoomMeasure, "1") {
			t.Fatal("no such button")
		}
	}
	busy := func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.roomStep()
		return r.room.meter.Busy()
	}
	press()
	peak := 0.0
	for deadline := time.Now().Add(time.Minute); busy(); {
		if time.Now().After(deadline) {
			t.Fatal("it never ends")
		}
		peak = max(peak, pass())
		time.Sleep(time.Microsecond) // under js nothing else runs until this waits
	}
	r.mu.Lock()
	face, got := r.room.meter.Face(1, 0), r.room.meter.Response()
	r.mu.Unlock()
	if got == nil {
		t.Fatalf("no measurement: %s", face.State)
	}
	if source != captureMic || open != 0 {
		t.Errorf("it listened to %q and left %d open", source, open)
	}
	if math.Abs(got.DelaySeconds-0.1) > 0.0001 || math.Abs(got.Curve.MiddleDB()+6.02) > 0.1 {
		t.Errorf("%g s late at %g dB", got.DelaySeconds, got.Curve.MiddleDB())
	}
	if peak < 0.01 || peak > 0.75 {
		t.Errorf("the sweep peaks at %g", peak)
	}
	if m := r.model(); m != attractor.RoomModel {
		t.Errorf("the model is %s", m)
	}
	if pass() != 0 {
		t.Error("it goes on playing")
	}
	press()
	press()
	if busy() || open != 0 {
		t.Error("the second press does not stop it")
	}
}

func TestRoomCalibrationFile(t *testing.T) {
	r := newRack(t)
	store := mapStore{}
	r.StoreSet(store)
	name := filepath.Join(t.TempDir(), "mic.txt")
	if err := os.WriteFile(name, []byte("\"Sens Factor =-1dB\"\n20 1\n20000 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r.Set(roomPath, name); err != nil {
		t.Fatal(err)
	}
	if got := r.room.meter.Face(1, 0).Mic; got != "mic.txt" {
		t.Errorf("the calibration is %q", got)
	}
	for _, bad := range []string{filepath.Dir(name), name + "x"} {
		if err := r.Set(roomPath, bad); err == nil || !strings.HasPrefix(err.Error(), roomPath) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	again := newRack(t)
	again.StoreSet(store)
	if again.roomMeter().Calibration().Empty() {
		t.Error("it is gone the next time")
	}
}

// TestRoomControls waits for the catalog to have the module.
func TestRoomControls(t *testing.T) {
	r := newRack(t)
	if _, ok := r.byID[attractor.RoomMeasure]; !ok {
		t.Skip("the catalog has no Measure yet")
	}
	for _, id := range []string{attractor.RoomLevel, attractor.RoomSlot, attractor.RoomCalibration, attractor.RoomKeep, attractor.RoomClear, attractor.RoomLoad} {
		if _, ok := r.byID[id]; !ok {
			t.Errorf("no %s", id)
		}
	}
	for _, model := range []string{"xfer", "waterfall"} {
		id, position, _ := attractor.RoomShown(model)
		set(t, r, r.selector, model, id, position)
	}
	set(t, r, attractor.RoomLoad, "1")
	if id, _, ok := r.Prompt(); roomFiles && (!ok || id != roomPath) {
		t.Error("LOAD CAL asks for no file")
	}
	if r.value(attractor.RoomLoad) != "0" {
		t.Error("LOAD CAL stays pressed")
	}
}
