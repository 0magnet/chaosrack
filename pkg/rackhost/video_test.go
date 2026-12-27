package rackhost

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// videoMade is a picture of one gray.
type videoMade struct {
	frame  *videoin.Frame
	closed chan struct{}
}

func (v *videoMade) Frame() *videoin.Frame { return v.frame }
func (v *videoMade) Err() error            { return nil }
func (v *videoMade) Close() error          { close(v.closed); return nil }

// videosOn is a songsOn rack with two videos of a second too, and what was opened
// of their pictures.
func videosOn(t *testing.T) (r *Rack, pictures chan *videoMade) {
	t.Helper()
	r, _ = songsOn(t)
	pictures = make(chan *videoMade, 10)
	r.VideosSet([]string{"a.mp4", "b.mp4"}, func(name string, percent float64) SongPlaying {
		s := &songMade{level: map[string]float32{"a.mp4": 0.5, "b.mp4": 0.6}[name], length: 1, start: percent / 100}
		s.left = int(math.Round((1 - s.start) * sampleRate))
		return s
	}, func(name string, _ float64) (videoin.Source, error) {
		gray := map[string]byte{"a.mp4": 100, "b.mp4": 200}[name]
		f := &videoin.Frame{W: 32, H: 18, Seq: 1, Pix: make([]byte, 4*32*18)}
		for i := range f.Pix {
			f.Pix[i] = gray
		}
		v := &videoMade{frame: f, closed: make(chan struct{})}
		pictures <- v
		return v, nil
	})
	if r.value(videoBand) != videodeck.BandHost {
		t.Skip("the catalog has no Video bay yet")
	}
	return r, pictures
}

// videoGray is the camera's gray once a frame of it has come, or 0.
func videoGray(r *Rack) byte {
	for range 200 {
		r.mu.Lock()
		r.camSync()
		r.mu.Unlock()
		if f := r.camFrame(); f != nil {
			return f.Pix[0]
		}
		time.Sleep(time.Millisecond)
	}
	return 0
}

func TestAVideoIsTheCameraAndIsHeardOnce(t *testing.T) {
	r, pictures := videosOn(t)
	radioTurn(t, r, radioPower, "1")
	radioTurn(t, r, videoPower, "1")
	if p := peakOf(fill(r, 0.2)); math.Abs(p-0.5) > 1e-3 {
		t.Errorf("the video peaks at %g with the Radio on before it, want 0.5 alone", p)
	}
	if g := videoGray(r); g != 100 || r.value(CameraSwitch) != "1" {
		t.Errorf("the camera is gray %d with CAM at %s", g, r.value(CameraSwitch))
	}
	if m := r.videoFrame(64, 64); m.RGBAAt(32, 32).R != 100 || m.RGBAAt(32, 2).R == 100 {
		t.Error("the monitor does not have it whole")
	}
	radioTurn(t, r, attractor.VideoMonitor, "0")
	if m := r.videoFrame(64, 64); m.RGBAAt(32, 32).R == 100 || videoGray(r) != 100 || peakOf(fill(r, 0.1)) == 0 {
		t.Error("MONITOR off leaves the screen lit, or puts the video out")
	}
	radioTurn(t, r, attractor.VideoMonitor, "1")
	if _, err := r.Picture(); err != nil { // the Radio's POWER goes off
		t.Fatal(err)
	}
	radioTurn(t, r, radioPower, "1")
	if p := peakOf(fill(r, 0.1)); math.Abs(p-0.1) > 1e-3 || r.value(videoSound) != "0" || !r.sound.video.on {
		t.Errorf("a song after it peaks at %g, SOUND at %s, the video on %t", p, r.value(videoSound), r.sound.video.on)
	}
	radioTurn(t, r, videoSound, "1")
	if p := peakOf(fill(r, 0.1)); math.Abs(p-0.5) > 1e-3 || r.sound.songs.on {
		t.Errorf("with SOUND on it peaks at %g", p)
	}
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	if lamp := r.pic.Items[r.receiverLampItem("Video")]; lamp.Fill == nil || *lamp.Fill != *radioMix(0x4fe07a, 1, radioGround) {
		t.Error("TUNED is out")
	}
	first := <-pictures
	r.mu.Lock()
	r.press("btn video-next")
	r.mu.Unlock()
	videoGray(r)
	select {
	case <-first.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("the first picture is still open")
	}
	if g := videoGray(r); g != 200 {
		t.Errorf("the next is gray %d", g)
	}
	songsRun(r, 1.1)
	if b := &r.sound.video; b.at != 0 || !b.on {
		t.Errorf("after the last, %d on %t: want the first again", b.at, b.on)
	}
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	radioTurn(t, r, CameraSwitch, "0")
	r.mu.Lock()
	r.camSync()
	r.showVideo()
	r.mu.Unlock()
	if r.sound.video.on || r.value(videoPower) != "0" || r.camFrame() != nil || peakOf(fill(r, 0.1)) != 0 {
		t.Error("the video is on with CAM off")
	}
}

func TestTheBandsAHostHasNotSaySo(t *testing.T) {
	r, _ := videosOn(t)
	for _, band := range []string{videodeck.BandTV, videodeck.BandFile, videodeck.BandScreen} {
		radioTurn(t, r, videoBand, band)
		radioTurn(t, r, videoPower, "1")
		if r.value(videoPower) != "0" || r.sound.video.on {
			t.Errorf("%s is on", band)
		}
		if _, err := r.Picture(); err != nil {
			t.Fatal(err)
		}
		i, _ := r.receiverLines(receiverVideo, attractor.ReceiverStatusChars)
		if want := attractor.DisplayText(band + " is on the page alone"); i < 0 || r.pic.Items[i].Text != want {
			t.Errorf("%s: the bay does not say %q", band, want)
		}
	}
}

func TestAVideoThatDoesNotOpenSaysWhy(t *testing.T) {
	r, _ := videosOn(t)
	r.videoIn.open = func(string, float64) (videoin.Source, error) { return nil, errors.New("no way to show it") }
	radioTurn(t, r, videoPower, "1")
	fill(r, 0.05)
	for range 200 {
		r.mu.Lock()
		r.camSync()
		r.showVideo()
		i, _ := r.receiverLines(receiverVideo, attractor.ReceiverStatusChars)
		said := ""
		if i >= 0 {
			said = r.pic.Items[i].Text
		}
		r.mu.Unlock()
		if said == "no way to show it" {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Error("the bay does not say why")
}

// TUNE puts a song on air in place of a video's sound, and the video's sound
// ends a turn of TUNE that has not come to rest.
func TestTUNEAndTheVideoTakeTurns(t *testing.T) {
	r, _ := videosOn(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	radioTurn(t, r, videoPower, "1")
	radioTurn(t, r, radioTune, "2")
	now = now.Add(time.Second)
	fill(r, 0.1)
	if !r.sound.songs.on || r.sound.songs.at != 1 || !r.sound.video.mute || r.value(videoSound) != "0" {
		t.Errorf("the song on %t at %d, the video muted %t, SOUND at %s", r.sound.songs.on, r.sound.songs.at, r.sound.video.mute, r.value(videoSound))
	}
	radioTurn(t, r, radioTune, "1")
	radioTurn(t, r, videoSound, "1")
	now = now.Add(time.Second)
	if p := peakOf(fill(r, 0.1)); math.Abs(p-0.5) > 1e-3 || r.sound.songs.playing() {
		t.Errorf("with SOUND on after TUNE it peaks at %g, a song playing %t", p, r.sound.songs.playing())
	}
	r.Close()
	if r.sound.video.on || r.sound.video.song != nil {
		t.Error("the video's sound is open after the rack is closed")
	}
}
