//go:build !js

// Package songplay reads song files for the native rack: WAV by itself, and any
// other kind through ffmpeg where that is installed.
package songplay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/resample"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// folderFiles are the files of a songdeck.Folder, or of songdeck.Folders.
type folderFiles interface {
	Files() ([]string, error)
	Open(name string) (*os.File, fs.FileInfo, error)
	Place(name string) string
}

// Folder is a folder of songs, or several, to play at rate samples a second.
type Folder struct {
	files  folderFiles
	rate   int
	videos bool // whose sound this is, which may be none
}

// FoldersOf are the folders dirs, which need not be there yet.
func FoldersOf(dirs []string, rate int) (*Folder, error) {
	f, err := songdeck.FoldersOf(dirs)
	if err != nil {
		return nil, err
	}
	return &Folder{files: f, rate: rate}, nil
}

// VideosOpen opens the folder dir of videos, to play their sound.
func VideosOpen(dir string, rate int) (*Folder, error) {
	f, err := videodeck.FolderOpen(dir)
	if err != nil {
		return nil, err
	}
	return &Folder{files: f, rate: rate, videos: true}, nil
}

// Path is where file name of the folder is, for another reader.
func (f *Folder) Path(name string) (string, error) {
	file, _, err := f.files.Open(name)
	if err != nil {
		return "", err
	}
	return f.files.Place(name), file.Close()
}

// Songs are the songs in the folder, by their paths in it, and what is wrong with
// one that could not be read.
func (f *Folder) Songs() ([]string, error) { return f.files.Files() }

// Open starts reading song name, from percent through it, on a goroutine of its
// own: what is wrong with it is in the song's Err.
func (f *Folder) Open(name string, from float64) *Song {
	ctx, stop := context.WithCancel(context.Background())
	s := &Song{stop: stop, room: make(chan struct{}, 1)}
	go func() {
		err := f.read(ctx, name, from, s)
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		s.done, s.err = true, err
		s.mu.Unlock()
	}()
	return s
}

// read reads the song into s until its end.
func (f *Folder) read(ctx context.Context, name string, from float64, s *Song) error {
	file, _, err := f.files.Open(name)
	if err != nil {
		return err
	}
	defer file.Close() //nolint:errcheck // read only
	if strings.EqualFold(filepath.Ext(name), ".wav") {
		if w, err := wavOpen(file); err == nil {
			return s.wavRead(ctx, w, from, f.rate)
		}
	}
	path := f.files.Place(name)
	if err := s.ffmpegRead(ctx, path, from, f.rate); !f.videos || errors.Is(err, ErrNoDecoder) || ctx.Err() != nil {
		return err
	}
	return s.quietRest(ctx, filepath.Base(path), f.rate)
}

// songAhead is how many seconds of a song are read before they are played.
const songAhead = 1

// Song is a song being read. Its samples are taken with Take.
type Song struct {
	stop    context.CancelFunc
	room    chan struct{} // told that samples were taken
	mu      sync.Mutex
	ahead   []float32 // left and right in turn
	brought int       // samples read
	length  float64
	start   float64
	done    bool
	err     error
}

// Take fills l and r with the next samples and answers how many there were: the
// file may be slow, and it never waits.
func (s *Song) Take(l, r []float32) int {
	s.mu.Lock()
	n := min(len(l), len(s.ahead)/2)
	for i := range n {
		l[i], r[i] = s.ahead[2*i], s.ahead[2*i+1]
	}
	s.ahead = s.ahead[2*n:]
	s.mu.Unlock()
	select {
	case s.room <- struct{}{}:
	default:
	}
	return n
}

// Length is how long the song is and Start where in it the reading began, in
// seconds, 0 while that is not known.
func (s *Song) Length() (length, start float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.length, s.start
}

// Ended reports whether every sample has been taken, and why there were no more
// if that was not the song's end.
func (s *Song) Ended() (ended bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done && len(s.ahead) == 0, s.err
}

// Close stops the reading.
func (s *Song) Close() { s.stop() }

// lengthSet is the song's length found, and the seconds from percent of it are.
func (s *Song) lengthSet(length, from float64) (start float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.length, s.start = length, length*min(max(from, 0), 100)/100
	return s.start
}

// sampleMost is the loudest sample let through, 12 dB over full scale: what the
// effects take one as at most.
const sampleMost = 4

// samplesClean leaves out of p what is no sound, which a float file can hold.
func samplesClean(p []float32) {
	for i, v := range p {
		if v != v {
			v = 0
		}
		p[i] = min(max(v, -sampleMost), sampleMost)
	}
}

// put adds samples, left and right in turn, once there is room for them.
func (s *Song) put(ctx context.Context, p []float32, rate int) error {
	for {
		s.mu.Lock()
		if len(s.ahead) < 2*songAhead*rate {
			s.ahead = append(s.ahead, p...)
			s.brought += len(p) / 2
			s.mu.Unlock()
			return nil
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.room:
		}
	}
}

// quietRest goes on in silence to the end of a video, whose sound is shorter than
// its picture or is not there.
func (s *Song) quietRest(ctx context.Context, name string, rate int) error {
	length, start := s.Length()
	if length == 0 {
		return fmt.Errorf("%s is not a video ffmpeg reads", name)
	}
	s.mu.Lock()
	rest := int((length-start)*float64(rate)) - s.brought
	s.mu.Unlock()
	for quiet := make([]float32, 2*4096); rest > 0; rest -= 4096 {
		if err := s.put(ctx, quiet[:2*min(rest, 4096)], rate); err != nil {
			return err
		}
	}
	return nil
}

// wavRead reads w to its end.
func (s *Song) wavRead(ctx context.Context, w *wavFile, from float64, rate int) error {
	if err := w.seek(s.lengthSet(w.length(), from)); err != nil {
		return err
	}
	var rs *resample.Resampler
	if w.rate != rate {
		rs = resample.New(w.rate, rate, 2)
	}
	for {
		p, err := w.next()
		samplesClean(p) // before the filter of rs, which would spread one
		if rs != nil {
			p = rs.Push(p)
		}
		if perr := s.put(ctx, p, rate); perr != nil {
			return perr
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading it: %w", err)
		}
	}
}

// filesPicked are files by their paths, as a person chose them.
type filesPicked []string

func (f filesPicked) Files() ([]string, error) { return f, nil }

func (f filesPicked) Place(name string) string { return name }

func (f filesPicked) Open(name string) (*os.File, fs.FileInfo, error) {
	file, err := os.Open(name) //nolint:gosec // one that a person chose
	if err != nil {
		return nil, nil, err
	}
	is, err := file.Stat()
	if err == nil && !is.Mode().IsRegular() {
		err = fmt.Errorf("%s is no file", filepath.Base(name))
	}
	if err != nil {
		file.Close() //nolint:errcheck,gosec // read only
		return nil, nil, err
	}
	return file, is, nil
}

// FilesPicked are the songs among paths, or with videos the videos and pictures, to
// play at rate samples a second.
func FilesPicked(paths []string, videos bool, rate int) *Folder {
	var picked filesPicked
	for _, p := range paths {
		wanted := songdeck.Song(p, "")
		if videos {
			wanted = videodeck.Video(p, "") || videodeck.Picture(p, "")
		}
		if wanted && len(picked) < songdeck.SongsMost {
			picked = append(picked, p)
		}
	}
	songdeck.Sort(picked, func(p string) string { return p })
	return &Folder{files: picked, rate: rate, videos: videos}
}
