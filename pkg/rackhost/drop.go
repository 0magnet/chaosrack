package rackhost

import (
	"errors"
	"fmt"
	"io"

	"github.com/0magnet/chaosrack/pkg/filedrop"
)

// Files dropped on the window (pkg/filedrop), which load as ones chosen with LOAD do.

// dropFileMost is the largest shader file read, a Synesthesia scene's .zip included.
const dropFileMost = 64 << 20

// FilesDrop takes the files and folders at paths, as the page does ones dropped on
// it, and answers why it took nothing, or what went wrong with one it took.
func (r *Rack) FilesDrop(paths []string) error {
	r.dropping.Lock()
	defer r.dropping.Unlock()
	p := filedrop.PlanOf(paths)
	wrong := []error{p.Refused}
	if p.Shader != "" {
		wrong = append(wrong, r.dropShader(p))
	}
	if len(p.Videos) > 0 {
		wrong = append(wrong, r.dropFiles(p.Videos, true, p.VideosQuiet))
	}
	if p.MIDI != "" {
		wrong = append(wrong, r.dropMIDI(p.MIDI))
	}
	if len(p.Songs) > 0 {
		wrong = append(wrong, r.dropFiles(p.Songs, false, false))
	}
	for _, err := range wrong {
		if err != nil {
			return err // the status line has room for one
		}
	}
	return nil
}

func (r *Rack) dropShader(p filedrop.Plan) error {
	read := func(name string) ([]byte, error) {
		at, ok := p.Files[name]
		if !ok {
			return nil, fmt.Errorf("%s was not dropped with it", name)
		}
		f, err := fileOpen(at)
		if err != nil {
			return nil, err
		}
		defer f.Close() //nolint:errcheck // only read
		b, err := io.ReadAll(io.LimitReader(f, dropFileMost+1))
		if err == nil && len(b) > dropFileMost {
			err = fmt.Errorf("%s is larger than %d MB", name, dropFileMost>>20)
		}
		return b, err
	}
	src, err := read(p.Shader)
	if err != nil {
		return err
	}
	return r.ShaderLoad(p.Shader, src, read)
}

// dropFiles puts songs on the Radio's FILE band, or videos and pictures on the
// Video bay's, quiet with its SOUND off.
func (r *Rack) dropFiles(paths []string, videos, quiet bool) error {
	r.mu.Lock()
	from := r.loader.from
	r.mu.Unlock()
	if from == nil {
		return errors.New("this rack plays no files")
	}
	files := from.FilesOf(paths, videos)
	r.mu.Lock()
	defer r.mu.Unlock()
	if !videos {
		r.songsLoaded(files)
		return nil
	}
	if quiet {
		_ = r.set(videoSound, "0") //nolint:errcheck // a switch it has
	}
	r.videosLoaded(files)
	return nil
}

// dropMIDI loads a MIDI file into the Player and plays it.
func (r *Rack) dropMIDI(path string) error {
	if err := r.midiFileSet(path); err != nil {
		if why := errors.Unwrap(err); why != nil {
			err = why // without the control's name
		}
		return err
	}
	if r.poweredNow() {
		r.playerStart()
	}
	return nil
}
