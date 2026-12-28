package rackhost

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// mixedOn is a songsOn rack with a folder of videos of a second and pictures.
func mixedOn(t *testing.T, names ...string) (r *Rack) {
	t.Helper()
	r, _ = songsOn(t)
	var opened uint64
	r.VideosSet(names, func(name string, percent float64) SongPlaying {
		if name[0] == 'p' {
			t.Errorf("the sound of the picture %s is opened", name)
		}
		return &songMade{level: 0.5, length: 1, start: percent / 100, left: int(math.Round((1 - percent/100) * sampleRate))}
	}, func(name string, _ float64) (videoin.Source, error) {
		opened++
		f := &videoin.Frame{W: 32, H: 18, Seq: opened, Still: name[0] == 'p', Pix: make([]byte, 4*32*18)}
		for i := range f.Pix {
			f.Pix[i] = name[1]
		}
		return &videoMade{frame: f, closed: make(chan struct{})}, nil
	})
	radioTurn(t, r, videoPower, "0")
	return r
}

func videoNext(r *Rack) {
	r.mu.Lock()
	r.press("btn video-next")
	r.mu.Unlock()
}

// videoGrayTurns waits for the camera to be gray want.
func videoGrayTurns(r *Rack, want byte) (got byte) {
	for range 200 {
		if got = videoGray(r); got == want {
			break
		}
		time.Sleep(time.Millisecond)
	}
	return got
}

func videoSaid(t *testing.T, r *Rack) string {
	t.Helper()
	if _, err := r.Picture(); err != nil {
		t.Fatal(err)
	}
	i, _ := r.receiverLines(receiverVideo, attractor.ReceiverStatusChars)
	return r.pic.Items[i].Text
}

func TestAPictureStaysAndLetsTheSongPlay(t *testing.T) {
	r := mixedOn(t, "p1.jpg", "p2.png")
	radioTurn(t, r, radioPower, "1")
	radioTurn(t, r, videoPower, "1")
	if g := videoGray(r); g != '1' || r.value(CameraSwitch) != "1" {
		t.Fatalf("the camera is gray %d with CAM at %s", g, r.value(CameraSwitch))
	}
	if p := peakOf(fill(r, 0.1)); math.Abs(p-0.1) > 1e-3 || r.value(videoSound) != "1" {
		t.Errorf("the song beside the picture peaks at %g, SOUND at %s", p, r.value(videoSound))
	}
	if said, want := videoSaid(t, r), attractor.DisplayText("picture, shown at 32x18"); said != want {
		t.Errorf("the bay says %q, want %q", said, want)
	}
	radioTurn(t, r, videoPos, "60")
	fill(r, 3)
	if b := &r.sound.video; b.at != 0 || !b.on || b.starts != 1 || b.from != 0 {
		t.Errorf("after 3 s and a turn of POS it is on %t at %d, started %d times", b.on, b.at, b.starts)
	}
	videoSaid(t, r)
	if v := r.number(videoPos); v != 0 {
		t.Errorf("POS stands at %g on a picture", v)
	}
	videoNext(r)
	if g := videoGrayTurns(r, '2'); g != '2' {
		t.Errorf("the next is gray %d", g)
	}
	radioTurn(t, r, videoPower, "0")
	r.mu.Lock()
	r.camSync()
	r.mu.Unlock()
	radioTurn(t, r, videoPower, "1")
	if g := videoGrayTurns(r, '2'); g != '2' {
		t.Errorf("after POWER off and on it is gray %d", g)
	}
}

func TestAFolderOfBothPlaysOnFromVideoToVideo(t *testing.T) {
	r := mixedOn(t, "p0.jpg", "v1.mp4", "p2.jpg", "p3.jpg", "v4.mp4", "p5.jpg")
	radioTurn(t, r, videoPower, "1")
	videoNext(r)
	var on []int
	for range 5 {
		if at := r.sound.video.at; len(on) == 0 || on[len(on)-1] != at {
			on = append(on, at)
		}
		songsRun(r, 0.6)
	}
	if want := []int{1, 4, 1}; len(on) < 3 || !slices.Equal(on[:3], want) {
		t.Errorf("it goes through %v, want %v first", on, want)
	}
	one := mixedOn(t, "p0.jpg", "v1.mp4", "p2.jpg")
	radioTurn(t, one, videoPower, "1")
	videoNext(one)
	songsRun(one, 1.2)
	if b := &one.sound.video; b.at != 1 || !b.on || b.starts != 3 {
		t.Errorf("the only video is followed by %d, on %t after %d starts", b.at, b.on, b.starts)
	}
}
