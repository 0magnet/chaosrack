//go:build !js

// Package stationplay plays the stations of the native rack, a radio's sound and a
// TV channel's picture and sound, through ffmpeg.
package stationplay

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
	"github.com/0magnet/chaosrack/pkg/songplay"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// ErrMissing is that there is no ffmpeg here, and what to do about it.
var ErrMissing = errors.New("needs ffmpeg: install the package ffmpeg, then press POWER")

const (
	// soundAhead is how much is read before it is played, and soundFirst how much
	// has to be there before it starts, in seconds.
	soundAhead = 2
	soundFirst = 0.5
	// framesAhead is how many pictures wait for their time.
	framesAhead = 24
	// firstWait is how long a station may take to its first sound or picture, and
	// stallWait how long it may stand still later.
	// pageWait is what a page to be read first may take more.
	firstWait = 15 * time.Second
	stallWait = 12 * time.Second
	pageWait  = 60 * time.Second
	// takenWait is how long after the last samples were taken the clock goes by
	// itself, and clockMost the most it goes on between two looks at it.
	takenWait = 250 * time.Millisecond
	clockMost = 100 * time.Millisecond
)

// frameSeqs is what the numbers of the frames begin at, so that none is taken for
// one of a camera's, of a video's or of a pattern's.
const frameSeqs = 1 << 42

var frameSeq atomic.Uint64

// Player opens stations, at rate samples a second.
type Player struct {
	// Pages reads the web pages that have a sound or a video on them, nil for none.
	Pages  PageReader
	client *http.Client
	rate   int
}

// PageReader finds what of the page at address to play: its sound, or its picture.
type PageReader func(ctx context.Context, address string, picture bool) (PageMedia, error)

// PageMedia is where that is. Sound is the address of its sound where that is apart,
// both being HLS then, and Headers what the site is told.
type PageMedia struct {
	Address, Sound string
	Headers        map[string]string
}

// PlayerNew is a player that connects to no address of this machine.
func PlayerNew(rate int) *Player {
	return &Player{client: mediarelay.Client(mediarelay.DialAllowed), rate: rate}
}

// Missing is what this machine lacks to play a station, or nil.
func (p *Player) Missing() error {
	if _, err := ffmpeg.Find(); err != nil {
		return ErrMissing
	}
	return nil
}

// Station is one that is played, or is about to be. Its sound is its clock.
type Station struct {
	rate    int
	picture bool
	stop    context.CancelFunc
	over    chan struct{}
	room    chan struct{} // told that something was taken

	mu     sync.Mutex
	feed   *feed
	ahead  []float32 // left and right in turn
	frames []frameTimed
	silent bool // it has no sound
	flows  bool // enough is there to play
	began  bool // something came
	played float64
	taken  time.Time
	looked time.Time
	fed    time.Time // when something last came, or there was no room for it
	full   int       // readers with no room
	done   bool
	err    error
}

// frameTimed is a frame and when it is to be seen, in seconds.
type frameTimed struct {
	frame *videoin.Frame
	at    float64
}

// Open starts playing what is at address, its sound alone or its picture too. What
// is wrong with it is told by Ended.
func (p *Player) Open(address string, picture bool) *Station {
	ctx, stop := context.WithCancel(context.Background())
	s := &Station{rate: p.rate, picture: picture, stop: stop, over: make(chan struct{}), room: make(chan struct{}, 1), fed: time.Now()}
	go func() {
		defer close(s.over)
		err := s.play(ctx, p, address)
		stop()
		s.mu.Lock()
		s.done, s.err = true, err
		s.mu.Unlock()
	}()
	return s
}

// StopError is why a station does not play, Late where it was only slow or stood still.
type StopError struct {
	Said string
	Late bool
}

func (e *StopError) Error() string { return e.Said }

// Refused reports whether it is worth less to ask it again soon.
func (e *StopError) Refused() bool { return !e.Late }

func (s *Station) play(ctx context.Context, p *Player, address string) error {
	if _, err := ffmpeg.Find(); err != nil {
		return ErrMissing
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if at, trouble := mediaaddress.Read(address); p.Pages != nil && trouble.None() && at.Page() {
		s.mu.Lock()
		s.fed = s.fed.Add(pageWait)
		s.mu.Unlock()
	}
	late := s.watch(ctx, stop)
	f, err := feedOpen(ctx, p, address, s.picture)
	if err != nil {
		if said := late(); said != "" {
			return &StopError{said, true}
		}
		return &StopError{Said: err.Error()}
	}
	defer f.close()
	s.mu.Lock()
	s.feed = f
	s.mu.Unlock()
	said := s.read(ctx, f)
	if s.picture && mapMissing(said, "0:a:0") && ctx.Err() == nil {
		s.mu.Lock()
		s.silent = true
		s.mu.Unlock()
		said = s.read(ctx, f)
	}
	s.mu.Lock()
	began := s.began
	s.mu.Unlock()
	_, why := f.told()
	if mapMissing(said, "0:v:0") {
		why = "there is no picture in it"
	}
	switch said := late(); {
	case said != "":
		return &StopError{said, true}
	case began && f.ends():
		return nil
	case began:
		return &StopError{"it stopped playing", true}
	case why != "":
		return &StopError{Said: why}
	}
	return &StopError{Said: "it does not play here"}
}

// watch ends the station by stop when nothing comes for too long while there is
// room for it, and answers what says so.
func (s *Station) watch(ctx context.Context, stop context.CancelFunc) (late func() string) {
	var said atomic.Value
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			s.mu.Lock()
			wait, why := firstWait, "no answer in time"
			if s.picture {
				why = "no picture in time"
			}
			if s.began {
				wait, why = stallWait, "the stream stopped"
			}
			stalled := s.full == 0 && time.Since(s.fed) > wait
			s.mu.Unlock()
			if stalled {
				said.Store(why)
				stop()
				return
			}
		}
	}()
	return func() string {
		why, _ := said.Load().(string)
		return why
	}
}

// formats are the kinds ffmpeg may take a station for: none that can name a file or
// another address, but HLS, whose addresses are the feed's.
const formats = "hls,mpegts,mpegtsraw,mp3,aac,ogg,flac,wav,mov,mp4,m4a,matroska,webm,flv,avi,mpeg,ac3,eac3,webvtt"

// readArgs are what ffmpeg is asked to do with what f gives.
func (s *Station) readArgs(ctx context.Context, f *feed) (args []string, outs int) {
	probe := "1500000"
	if s.picture {
		probe = "4000000"
	}
	args = []string{"-protocol_whitelist", "http,tcp,crypto", "-format_whitelist", formats, "-analyzeduration", probe, "-threads", "2"}
	if f.hls {
		args = append(args, hlsArgs(ctx)...)
	}
	args = append(args, "-i", f.start())
	sound := func(out int) []string {
		return []string{"-map", "0:a:0", "-af", "aresample=async=1:first_pts=0", "-f", "f32le", "-ac", "2", "-ar", strconv.Itoa(s.rate), ffmpeg.Out(out)}
	}
	if !s.picture {
		return append(args, sound(0)...), 1
	}
	args = append(args, "-map", "0:v:0", "-vf", "fps="+strconv.Itoa(videoin.FPS)+":start_time=0,"+videoin.FitFilter,
		"-f", "yuv4mpegpipe", "-pix_fmt", "yuv420p", ffmpeg.Out(0))
	if s.silent {
		return args, 1
	}
	return append(args, sound(1)...), 2
}

// hlsArgs have ffmpeg take the parts of a stream by what they are and not by the
// ending of their names, which the feed's have not. An older ffmpeg does not have
// all of these options and does not need them.
func hlsArgs(ctx context.Context) []string {
	help := ffmpeg.Help(ctx, "demuxer=hls")
	var args []string
	for _, o := range [][2]string{{"-allowed_extensions", "ALL"}, {"-allowed_segment_extensions", "ALL"}, {"-extension_picky", "0"}} {
		if strings.Contains(help, o[0]+" ") {
			args = append(args, o[0], o[1])
		}
	}
	return args
}

// read has ffmpeg read f to its end, and answers what it said of it.
func (s *Station) read(ctx context.Context, f *feed) (said string) {
	args, outs := s.readArgs(ctx, f)
	run, err := ffmpeg.Start(ctx, outs, args...)
	if err != nil {
		return err.Error()
	}
	defer run.Stop()
	var reading sync.WaitGroup
	if s.picture {
		reading.Go(func() {
			if s.framesRead(ctx, run) != nil {
				run.Stop()
			}
		})
	}
	if !s.silent {
		reading.Go(func() {
			if songplay.SamplesRead(run.Outs[outs-1], func(p []float32) error { return s.put(ctx, p) }) != nil {
				run.Stop()
			}
		})
	}
	reading.Wait()
	run.Wait() //nolint:errcheck,gosec // it says why
	return run.Said()
}

func (s *Station) framesRead(ctx context.Context, run *ffmpeg.Run) error {
	y, err := videoin.Y4MOpen(run.Outs[0])
	if err != nil {
		return nil //nolint:nilerr // ffmpeg says why there is none
	}
	for i := 0; ; i++ {
		frame, err := y.Next()
		if err != nil {
			return nil //nolint:nilerr // the end
		}
		frame.Seq = frameSeqs + frameSeq.Add(1)
		if err := s.framePut(ctx, frameTimed{frame, float64(i) / videoin.FPS}); err != nil {
			return err
		}
	}
}

// putWhen does add once there is room. Its lock is held as both are called.
func (s *Station) putWhen(ctx context.Context, room func() bool, add func()) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for !room() {
		s.full++
		s.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-s.room:
		case <-time.After(clockMost): // two readers may wait for one word
		}
		s.mu.Lock()
		s.full--
		s.fed = time.Now()
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	add()
	s.fed = time.Now()
	return nil
}

func (s *Station) put(ctx context.Context, p []float32) error {
	return s.putWhen(ctx, func() bool { return len(s.ahead) < 2*soundAhead*s.rate }, func() {
		s.ahead = append(s.ahead, p...)
		s.began = s.began || !s.picture && len(p) > 0
	})
}

// framePut adds a frame. With none of the sound there the first goes, or ffmpeg would
// wait here with the sound behind it.
func (s *Station) framePut(ctx context.Context, f frameTimed) error {
	return s.putWhen(ctx, func() bool {
		if len(s.frames) >= framesAhead && !s.silent && len(s.ahead) < s.rate/5 {
			s.frames = slices.Delete(s.frames, 0, 1)
		}
		return len(s.frames) < framesAhead
	}, func() { s.frames, s.began = append(s.frames, f), true })
}

// flowing reports whether there is enough to play, which there has to be again after
// it has run out. Called with the lock held.
func (s *Station) flowing() bool {
	sound := s.silent || float64(len(s.ahead)) >= 2*soundFirst*float64(s.rate) || s.done && len(s.ahead) > 0
	s.flows = s.flows || sound && (!s.picture || len(s.frames) > 0)
	return s.flows
}

// Take fills l and r with the next samples and answers how many there were.
func (s *Station) Take(l, r []float32) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.silent || !s.flowing() {
		return 0
	}
	n := min(len(l), len(s.ahead)/2)
	for i := range n {
		l[i], r[i] = s.ahead[2*i], s.ahead[2*i+1]
	}
	s.pass(n)
	s.taken = time.Now()
	s.flows = n == len(l)
	return n
}

// pass has n samples gone by. Called with the lock held.
func (s *Station) pass(n int) {
	s.ahead = s.ahead[2*n:]
	s.played += float64(n) / float64(s.rate)
	select {
	case s.room <- struct{}{}:
	default:
	}
}

// Frame is the picture to be seen with the sound heard now, nil before the first.
func (s *Station) Frame() *videoin.Frame {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	since := min(now.Sub(s.looked), clockMost).Seconds()
	s.looked = now
	switch {
	case !s.flowing():
	case s.silent:
		if len(s.frames) > 1 {
			s.played += since
		}
	case now.Sub(s.taken) > takenWait: // nobody hears it
		s.pass(min(int(since*float64(s.rate)), len(s.ahead)/2))
	}
	for len(s.frames) > 1 && s.frames[1].at <= s.played {
		s.frames = slices.Delete(s.frames, 0, 1)
		select {
		case s.room <- struct{}{}:
		default:
		}
	}
	if len(s.frames) == 0 {
		return nil
	}
	return s.frames[0].frame
}

// Length is 0: a station has none.
func (s *Station) Length() (length, start float64) { return 0, 0 }

// Title is what the stream says it plays, or "".
func (s *Station) Title() string {
	s.mu.Lock()
	f := s.feed
	s.mu.Unlock()
	if f == nil {
		return ""
	}
	title, _ := f.told()
	return title
}

// Ended reports whether all of it has been taken, and why there is no more.
func (s *Station) Ended() (ended bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done && len(s.ahead) == 0, s.err
}

// Close ends it.
func (s *Station) Close() { s.stop() }

// mapMissing reports whether ffmpeg said that there is no stream like one asked for.
func mapMissing(said, stream string) bool {
	return strings.Contains(said, "matches no streams") && strings.Contains(said, "'"+stream+"'")
}
