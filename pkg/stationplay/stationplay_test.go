//go:build !js

package stationplay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
)

const testRate = 48000

// made has ffmpeg make files in a folder of the test's.
func made(t *testing.T, args ...string) (dir string) {
	t.Helper()
	bin, err := ffmpeg.Find()
	if err != nil {
		t.Skip("no ffmpeg here")
	}
	dir = t.TempDir()
	cmd := exec.Command(bin, append([]string{"-loglevel", "error", "-nostdin"}, args...)...) //nolint:gosec // the test's own
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("this ffmpeg does not make it: %v %s", err, out)
	}
	return dir
}

// toneOf are the arguments for seconds of a sine of hz.
func toneOf(hz, seconds int) []string {
	return []string{"-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=%d:duration=%d:sample_rate=48000", hz, seconds)}
}

// playerHere is a player that may ask this machine.
func playerHere() *Player {
	return &Player{client: mediarelay.Client(func(netip.AddrPort) error { return nil }), rate: testRate}
}

func serve(t *testing.T, h http.Handler) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(func() { s.CloseClientConnections(); s.Close() })
	return s.URL
}

func opened(t *testing.T, p *Player, address string, picture bool) *Station {
	t.Helper()
	s := p.Open(address, picture)
	t.Cleanup(func() {
		s.Close()
		select {
		case <-s.over:
		case <-time.After(10 * time.Second):
			t.Error("it goes on after Close")
		}
	})
	return s
}

// taken are seconds of s, taken as they come.
func taken(t *testing.T, s *Station, seconds float64) (l []float32) {
	t.Helper()
	want := int(seconds * testRate)
	for deadline := time.Now().Add(20 * time.Second); len(l) < want; {
		a, b := make([]float32, 480), make([]float32, 480)
		n := s.Take(a, b)
		l = append(l, a[:n]...)
		if ended, err := s.Ended(); ended {
			if len(l) < want {
				t.Fatalf("it ended after %d samples: %v", len(l), err)
			}
			return l
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d samples in time, want %d", len(l), want)
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return l
}

// pitchOf is about how high l sounds, by where it crosses zero.
func pitchOf(l []float32) float64 {
	n := 0
	for i := 1; i < len(l); i++ {
		if l[i-1] < 0 && l[i] >= 0 {
			n++
		}
	}
	return float64(n) * testRate / float64(len(l))
}

func soundWanted(t *testing.T, s *Station, hz float64) {
	t.Helper()
	if got := pitchOf(taken(t, s, 1)[testRate/4:]); math.Abs(got-hz) > hz/50 {
		t.Errorf("it sounds at %g Hz, want %g", got, hz)
	}
}

func failed(t *testing.T, s *Station) error {
	t.Helper()
	for range 400 {
		if ended, err := s.Ended(); ended {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("it does not end")
	return nil
}

func TestTheKindsAStationSendsPlay(t *testing.T) {
	kinds := [][]string{{"a.mp3", "audio/mpeg"}, {"a.aac", "audio/aacp", "-f", "adts"}, {"a.ogg", "application/ogg", "-c:a", "libvorbis"}, {"b.ogg", "audio/ogg", "-c:a", "libopus"}}
	for _, kind := range kinds {
		t.Run(kind[0]+" "+kind[1], func(t *testing.T) {
			dir := made(t, append(append(toneOf(500, 6), kind[2:]...), kind[0])...)
			at := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.UserAgent(); got != "chaosrack" {
					t.Errorf("it is told of %q", got)
				}
				w.Header().Set("Content-Type", kind[1])
				b, _ := os.ReadFile(filepath.Join(dir, kind[0])) //nolint:errcheck,gosec // the test's own
				w.Write(b)                                       //nolint:errcheck,gosec // a test's
			}))
			soundWanted(t, opened(t, playerHere(), at+"/live", false), 500)
		})
	}
}

func TestAListLeadsToItsStation(t *testing.T) {
	dir := made(t, append(toneOf(700, 6), "a.mp3")...)
	mux := http.NewServeMux()
	at := serve(t, mux)
	mux.HandleFunc("/a.pls", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/x-scpls")
		io.WriteString(w, "[playlist]\nNumberOfEntries=1\nFile1=/b.m3u\n") //nolint:errcheck,gosec // a test's
	})
	mux.HandleFunc("/b.m3u", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/x-mpegurl")
		io.WriteString(w, "#EXTM3U\n#EXTINF:-1,One\nfile:///etc/passwd\n"+at+"/live\n") //nolint:errcheck,gosec // a test's
	})
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		http.ServeFile(w, r, filepath.Join(dir, "a.mp3"))
	})
	soundWanted(t, opened(t, playerHere(), at+"/a.pls", false), 700)
}

func TestATitleIsReadOutOfTheStream(t *testing.T) {
	dir := made(t, append(toneOf(600, 6), "a.mp3")...)
	sound, err := os.ReadFile(filepath.Join(dir, "a.mp3")) //nolint:gosec // the test's own
	if err != nil {
		t.Fatal(err)
	}
	const every = 4096
	at := serve(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("icy-metaint", strconv.Itoa(every))
		text := "StreamTitle='M\xfcller - It's One';StreamUrl='';"
		size := (len(text) + 15) / 16
		for i := 0; i+every <= len(sound); i += every {
			w.Write(sound[i : i+every]) //nolint:errcheck,gosec // a test's
			if i > 0 {
				w.Write([]byte{0}) //nolint:errcheck,gosec // as it was
				continue
			}
			w.Write([]byte{byte(size)})                                       //nolint:errcheck,gosec // a test's
			io.WriteString(w, text+strings.Repeat("\x00", size*16-len(text))) //nolint:errcheck,gosec // a test's
		}
	}))
	s := opened(t, playerHere(), at+"/live", false)
	soundWanted(t, s, 600)
	if got := s.Title(); got != "Müller - It's One" {
		t.Errorf("it plays %q", got)
	}
}

// tvMade is an HLS stream in a folder: seconds of a picture that turns from black to
// white, and a sound that begins, at turn.
func tvMade(t *testing.T, seconds, turn int, how ...string) string {
	t.Helper()
	args := []string{"-f", "lavfi", "-i", fmt.Sprintf("color=black:s=320x180:r=25:d=%d,drawbox=c=white:t=fill:enable='gte(t,%d)'", seconds, turn),
		"-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=500:duration=%d:sample_rate=48000,volume=0:enable='lt(t,%d)'", seconds, turn),
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-f", "hls", "-hls_time", "2", "-hls_list_size", "0"}
	return made(t, append(append(args, how...), "tv.m3u8")...)
}

// tvWatched plays s for seconds and answers when its picture and its sound turned.
func tvWatched(t *testing.T, s *Station, seconds float64) (seen, heard float64) {
	t.Helper()
	seen, heard = -1, -1
	at, last := 0, time.Now()
	for deadline := time.Now().Add(30 * time.Second); float64(at) < seconds*testRate && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
		n := int(time.Since(last).Seconds() * testRate)
		last = time.Now()
		a, b := make([]float32, n), make([]float32, n)
		n = s.Take(a, b)
		for i, v := range a[:n] {
			if heard < 0 && math.Abs(float64(v)) > 0.02 {
				heard = float64(at+i) / testRate
			}
		}
		at += n
		if f := s.Frame(); f != nil && seen < 0 && f.Pix[4*(f.W*f.H/2+f.W/2)] > 128 {
			seen = float64(at) / testRate
		}
	}
	return seen, heard
}

func TestAPictureIsInStepWithItsSound(t *testing.T) {
	dir := tvMade(t, 8, 3)
	s := opened(t, playerHere(), serve(t, http.FileServer(http.Dir(dir)))+"/tv.m3u8", true)
	seen, heard := tvWatched(t, s, 4)
	if math.Abs(seen-3) > 0.15 || math.Abs(heard-3) > 0.1 || math.Abs(seen-heard) > 0.12 {
		t.Errorf("it is seen to turn at %.3f s and heard at %.3f s, want 3", seen, heard)
	}
	if f := s.Frame(); f.W != 320 || f.H != 180 {
		t.Errorf("the picture is %dx%d", f.W, f.H)
	}
}

func TestAMasterGivesOneStreamAndItsOwnSound(t *testing.T) {
	low, sound := tvMade(t, 6, 2, "-map", "0:v", "-hls_segment_type", "fmp4"), tvMade(t, 6, 2, "-map", "1:a", "-hls_segment_type", "fmp4")
	mux := http.NewServeMux()
	mux.Handle("/low/", http.StripPrefix("/low", http.FileServer(http.Dir(low))))
	mux.Handle("/sound/", http.StripPrefix("/sound", http.FileServer(http.Dir(sound))))
	mux.HandleFunc("/high/", func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the stream too large for the rack is asked for")
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/m.m3u8", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "#EXTM3U\n#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"s\",NAME=\"x\",DEFAULT=YES,URI=\"sound/tv.m3u8\"\n"+ //nolint:errcheck,gosec // a test's
			"#EXT-X-STREAM-INF:BANDWIDTH=9000000,RESOLUTION=1920x1080,AUDIO=\"s\"\nhigh/tv.m3u8\n#EXT-X-STREAM-INF:BANDWIDTH=300000,RESOLUTION=320x180,AUDIO=\"s\"\nlow/tv.m3u8\n")
	})
	seen, heard := tvWatched(t, opened(t, playerHere(), serve(t, mux)+"/m.m3u8", true), 3)
	if math.Abs(seen-2) > 0.15 || math.Abs(heard-2) > 0.1 {
		t.Errorf("it is seen to turn at %.3f s and heard at %.3f s, want 2", seen, heard)
	}
}

func TestAPictureWithNoSoundIsShown(t *testing.T) {
	dir := tvMade(t, 6, 1, "-map", "0:v")
	s := opened(t, playerHere(), serve(t, http.FileServer(http.Dir(dir)))+"/tv.m3u8", true)
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if f := s.Frame(); f != nil && f.Pix[4*(f.W*f.H/2+f.W/2)] > 128 {
			return
		}
	}
	t.Error("its picture does not go on")
}

func TestAnEncryptedStreamPlaysAndAProtectedOneSaysSo(t *testing.T) {
	keys := t.TempDir()
	if err := errors.Join(os.WriteFile(filepath.Join(keys, "key"), bytes.Repeat([]byte{7}, 16), 0o600),
		os.WriteFile(filepath.Join(keys, "about"), []byte("key\n"+filepath.Join(keys, "key")+"\n"), 0o600)); err != nil {
		t.Fatal(err)
	}
	dir := made(t, append(toneOf(500, 6), "-c:a", "aac", "-f", "hls", "-hls_time", "2", "-hls_list_size", "0", "-hls_key_info_file", filepath.Join(keys, "about"), "s.m3u8")...)
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(dir)))
	mux.Handle("/key", http.FileServer(http.Dir(keys)))
	mux.HandleFunc("/p.m3u8", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "#EXTM3U\n#EXT-X-TARGETDURATION:4\n#EXT-X-KEY:METHOD=SAMPLE-AES,URI=\"skd://x\",KEYFORMAT=\"com.apple.streamingkeydelivery\"\n#EXTINF:4,\ns0.ts\n") //nolint:errcheck,gosec // a test's
	})
	at := serve(t, mux)
	soundWanted(t, opened(t, playerHere(), at+"/s.m3u8", false), 500)
	if err := failed(t, opened(t, playerHere(), at+"/p.m3u8", false)); err == nil || !strings.HasPrefix(err.Error(), "copy protected") {
		t.Errorf("a protected one: %v", err)
	}
}

func TestWhatIsNoStationSaysWhy(t *testing.T) {
	if _, err := ffmpeg.Find(); err != nil {
		t.Skip("no ffmpeg here")
	}
	mux := http.NewServeMux()
	at := serve(t, mux)
	answers := map[string][2]string{"/page": {"text/html", "<html>"}, "/text": {"audio/mpeg", "not a sound at all"}, "/list": {"audio/x-scpls", "[playlist]\n"}}
	for path, a := range answers {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", a[0])
			io.WriteString(w, a[1]) //nolint:errcheck,gosec // a test's
		})
	}
	mux.HandleFunc("/round", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/round", http.StatusFound) })
	mux.HandleFunc("/away", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
	})
	for path, want := range map[string]string{
		"/page": "a web page: start with --page-links", "/text": "it does not play here", "/list": "a playlist with no address in it",
		"/nothing": "nothing is at this address", "/round": "its server sends on and on", "/away": "that is not a whole address",
	} {
		err := failed(t, opened(t, playerHere(), at+path, false))
		var stopped *StopError
		if !errors.As(err, &stopped) || stopped.Said != want || !stopped.Refused() {
			t.Errorf("%s says %v, want %q", path, err, want)
		}
	}
	if err := failed(t, opened(t, PlayerNew(testRate), at+"/page", false)); err == nil || err.Error() != "it is on this machine, which is not asked" {
		t.Errorf("one of this machine says %v", err)
	}
	if err := failed(t, opened(t, playerHere(), "-i", false)); err == nil {
		t.Error("an option is taken for an address")
	}
}

func TestWithNoFFmpegItSaysHowToGetIt(t *testing.T) {
	defer func(was string) { ffmpeg.Program = was }(ffmpeg.Program)
	ffmpeg.Program = "no-such-program-here"
	p := playerHere()
	if err := failed(t, opened(t, p, "http://a.example/", false)); !errors.Is(err, ErrMissing) || !errors.Is(p.Missing(), ErrMissing) {
		t.Errorf("it says %v", err)
	}
}

// A station that nobody takes from is not read on without end, and one closed ends
// what it asked for.
func TestAStationWaitsAndCloses(t *testing.T) {
	dir := made(t, append(toneOf(500, 60), "a.mp3")...)
	sound, err := os.ReadFile(filepath.Join(dir, "a.mp3")) //nolint:gosec // the test's own
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	sent, gone := 0, make(chan struct{})
	at := serve(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		defer close(gone)
		w.Header().Set("Content-Type", "audio/mpeg")
		for {
			n, err := w.Write(sound)
			mu.Lock()
			sent += n
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}))
	s := playerHere().Open(at+"/live", false)
	taken(t, s, 0.5)
	time.Sleep(time.Second)
	mu.Lock()
	before := sent
	mu.Unlock()
	time.Sleep(time.Second)
	mu.Lock()
	if sent-before > len(sound) {
		t.Errorf("%d bytes more are read with nobody listening", sent-before)
	}
	mu.Unlock()
	s.Close()
	for _, over := range []chan struct{}{s.over, gone} {
		select {
		case <-over:
		case <-time.After(5 * time.Second):
			t.Fatal("it goes on after Close")
		}
	}
}

// A page's picture and sound that are apart come together again.
func TestAPagesMediaPlay(t *testing.T) {
	dir := made(t, append(toneOf(400, 4), "-f", "lavfi", "-i", "testsrc2=size=64x48:rate=10:duration=4",
		"-map", "0:a", "-c:a", "aac", "-hls_time", "1", "-hls_list_size", "0", "-f", "hls", "a.m3u8",
		"-map", "1:v", "-c:v", "libx264", "-g", "10", "-pix_fmt", "yuv420p", "-hls_time", "1", "-hls_list_size", "0", "-f", "hls", "v.m3u8")...)
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir(dir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Made") != "yes" {
			http.Error(w, "without its header", http.StatusForbidden)
			return
		}
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("/page", func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "text/html") })
	at := serve(t, mux)
	p := playerHere()
	p.Pages = func(_ context.Context, _ string, picture bool) (PageMedia, error) {
		m := PageMedia{Address: at + "/a.m3u8", Headers: map[string]string{"X-Made": "yes"}}
		if picture {
			m.Address, m.Sound = at+"/v.m3u8", m.Address
		}
		return m, nil
	}
	soundWanted(t, opened(t, p, at+"/page", false), 400)
	s := opened(t, p, at+"/page", true)
	soundWanted(t, s, 400)
	if f := s.Frame(); f == nil || f.W != 64 {
		t.Errorf("its picture is %v", f)
	}
	p.Pages = func(context.Context, string, bool) (PageMedia, error) {
		return PageMedia{}, errors.New("nothing on it")
	}
	if err := failed(t, opened(t, p, at+"/page", false)); err == nil || err.Error() != "nothing on it" {
		t.Errorf("it says %v", err)
	}
}
