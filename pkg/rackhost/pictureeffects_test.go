package rackhost

import (
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// pictureTurned is a rack with a green video on that has a white bar, and the
// video, its effects' controls set to pairs.
func pictureTurned(t *testing.T, pairs ...string) (*Rack, *videoMade) {
	t.Helper()
	r := newRack(t)
	if _, ok := r.byID["vfx-key-on"]; !ok {
		t.Skip("the catalog has no Picture module yet")
	}
	v := &videoMade{closed: make(chan struct{})}
	v.frame = pictureFrame(1, 10)
	r.mu.Lock()
	r.videoIn.src = v
	r.mu.Unlock()
	for i := 0; i+1 < len(pairs); i += 2 {
		set(t, r, pairs[i], pairs[i+1])
	}
	return r, v
}

func pictureFrame(seq uint64, bar int) *videoin.Frame {
	f := &videoin.Frame{W: 64, H: 48, Seq: seq, Pix: make([]byte, 4*64*48)}
	for i := range 64 * 48 {
		c := [4]byte{0, 200, 0, 255}
		if x := i % 64; x >= bar && x < bar+6 {
			c = [4]byte{250, 250, 250, 255}
		}
		copy(f.Pix[4*i:], c[:])
	}
	return f
}

func (r *Rack) pictureNow() *videoin.Frame {
	r.mu.Lock()
	r.pictureSync()
	r.mu.Unlock()
	return r.camFrame()
}

func TestPictureEffectsAreOffAsItOpens(t *testing.T) {
	r, v := pictureTurned(t)
	if f := r.pictureNow(); f != v.frame {
		t.Error("the picture is not the one that came")
	}
}

func TestPictureEffectsReachWhatReadsTheCamera(t *testing.T) {
	r, v := pictureTurned(t, "vfx-mir-on", "1", "vfx-mir-fold", "1", "vfx-mir-angl", "180")
	f := r.pictureNow()
	if a, b := f.Pix[4*(20*64+12)], f.Pix[4*(20*64+51)]; a != 250 || b != 250 {
		t.Errorf("the bar is %d on the left and %d on the right", a, b)
	}
	if r.pictureNow() != f {
		t.Error("it is made again with nothing new")
	}
	set(t, r, "vfx-mir-on", "0")
	if r.pictureNow() != v.frame {
		t.Error("switched off, it is not the picture that came")
	}
}

func TestPictureKeyShowsWhatIsBehind(t *testing.T) {
	r, _ := pictureTurned(t, "vfx-key-on", "1")
	f := r.pictureNow()
	if !f.Holes || f.Pix[3] != 0 {
		t.Fatalf("the green is %v", f.Pix[:4])
	}
	m := r.camBehind(64, 48)
	if got := m.RGBAAt(40, 20); got != sceneBack {
		t.Errorf("BEHIND has %v where the green was", got)
	}
	if got := m.RGBAAt(12, 20).R; got != 250 {
		t.Errorf("BEHIND has the bar at %d", got)
	}
}

func TestPictureTrailsStandWhilePaused(t *testing.T) {
	r, v := pictureTurned(t, "vfx-trl-on", "1", "vfx-trl-time", "2")
	r.pictureNow()
	time.Sleep(20 * time.Millisecond)
	v.frame = pictureFrame(2, 40)
	f := r.pictureNow()
	if trail := f.Pix[4*(20*64+12)]; trail < 100 {
		t.Errorf("the trail is at %d", trail)
	}
	time.Sleep(20 * time.Millisecond)
	if r.pictureNow() != f {
		t.Error("it goes on while no picture comes")
	}
}

func TestPictureEffectsAreOnTheModMatrix(t *testing.T) {
	r, _ := pictureTurned(t)
	if r.modRow("vfx-mir-angl") >= 0 {
		t.Error("the mirror has rows while it is off")
	}
	set(t, r, "vfx-mir-on", "1")
	for _, d := range r.mod.dests {
		if d.id == "vfx-mir-angl" {
			return
		}
	}
	t.Errorf("the mirror has no rows in %s", attractor.PictureEffectControls)
}

// broadcastTurned is pictureTurned with a Broadcast in the catalog.
func broadcastTurned(t *testing.T, pairs ...string) (*Rack, *videoMade) {
	t.Helper()
	r, v := pictureTurned(t)
	if _, ok := r.byID[attractor.BroadcastDecoder]; !ok {
		t.Skip("the catalog has no Broadcast module yet")
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		set(t, r, pairs[i], pairs[i+1])
	}
	return r, v
}

// broadcastNext is the next picture that comes off the air, after was.
func (r *Rack) broadcastNext(t *testing.T, was *videoin.Frame) *videoin.Frame {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if f := r.pictureNow(); f != was {
			return f
		}
	}
	t.Fatal("no more pictures are sent")
	return nil
}

func TestTheBroadcastSendsWhatReadsTheCamera(t *testing.T) {
	r, v := broadcastTurned(t, "air-delay", "5")
	if r.pictureNow() != v.frame {
		t.Fatal("a delay by itself changes the picture")
	}
	set(t, r, "air-tint", "180")
	f := r.broadcastNext(t, r.pictureNow()) // the first is as it came
	if f == v.frame || f.Pix[4*(20*64+40)] < 40 {
		t.Errorf("green sent with its burst the other way round is %v", f.Pix[4*(20*64+40):][:4])
	}
	f = r.broadcastNext(t, f) // a still picture is sent again and again
	set(t, r, "vfx-mir-on", "1")
	if g := r.pictureNow(); g == nil || len(g.Pix) != len(f.Pix) {
		t.Error("the mirror does not have it")
	}
	set(t, r, "vfx-mir-on", "0")
	set(t, r, "air-tint", "0")
	if r.pictureNow() != v.frame {
		t.Error("with every knob at rest it is not the picture that came")
	}
}

func TestTheBroadcastIsOnTheModMatrixWhileItIsOn(t *testing.T) {
	r, _ := broadcastTurned(t)
	rows := func() (n int) {
		for _, d := range r.mod.dests {
			if strings.HasPrefix(d.id, attractor.BroadcastControls) {
				n++
			}
		}
		return n
	}
	if rows() != 0 {
		t.Error("it has rows while it is off")
	}
	set(t, r, "air-decoder", "notch")
	if rows() != 8 {
		t.Errorf("it has %d rows", rows())
	}
}
