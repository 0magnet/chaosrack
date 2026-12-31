package rackhost

import (
	"context"
	"errors"

	"github.com/0magnet/chaosrack/pkg/radiobrowser"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// LOAD of the Radio and of the Video bay on this rack: the desktop asks for files or a
// folder, and what is chosen stands on the band FILE in place of what did.

// The bay's two keys of LOAD.
const (
	videoLoadFiles  = "video-load-files"
	videoLoadFolder = "video-load-folder"
)

// FileList is files to play, by names in the order of the dial.
type FileList struct {
	Names []string
	// Sound starts reading the sound of one, percent of the way through it, and
	// Picture its picture, from seconds into it. Songs have none.
	Sound   func(name string, percent float64) SongPlaying
	Picture func(name string, seconds float64) (videoin.Source, error)
}

// FileLoader has a person choose files, and reads ones dropped.
type FileLoader interface {
	// Load answers the songs chosen, or with videos the videos and pictures, from one
	// folder or as files: none if nothing was chosen. It waits for the person.
	Load(ctx context.Context, videos, folder bool) (FileList, error)
	// FilesOf are the songs at paths, or with videos the videos and pictures.
	FilesOf(paths []string, videos bool) FileList
}

// errLoadMissing is what LOAD says on a rack with nothing to ask with.
var errLoadMissing = errors.New("LOAD is on the page alone")

// loader is LOAD's state.
type loader struct {
	from   FileLoader
	asking bool
}

// LoaderSet gives LOAD something to ask with.
func (r *Rack) LoaderSet(l FileLoader) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loader.from = l
}

// loadAsk is a key of LOAD pressed. Called with r.mu held.
func (r *Rack) loadAsk(videos, folder bool) {
	tell := r.radioTell
	if videos {
		tell = func(said string) { r.television.told = said }
	}
	l := &r.loader
	switch {
	case l.from == nil:
		tell(errLoadMissing.Error())
		return
	case l.asking:
		return // one is open
	}
	l.asking = true
	from, ctx := l.from, r.tunerContext()
	go func() {
		files, err := from.Load(ctx, videos, folder)
		r.mu.Lock()
		defer r.mu.Unlock()
		l.asking = false
		switch {
		case err != nil:
			tell(err.Error())
		case len(files.Names) == 0: // nothing was chosen
		case videos:
			r.videosLoaded(files)
		default:
			r.songsLoaded(files)
		}
	}()
}

// songsLoaded puts files on the FILE band and the first of them on air, or any with
// Shuffle on. Called with r.mu held.
func (r *Rack) songsLoaded(files FileList) {
	s := r.sound
	s.mu.Lock()
	s.songs.stop()
	s.songs.at, s.songs.from, s.songs.way = 0, 0, 1
	s.mu.Unlock()
	r.songsPut(files.Names, files.Sound)
	r.radio.band = radiobrowser.BandFile
	if !r.powered() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	first := 0
	if s.songs.shuffled {
		if i, ok := s.songs.order.Next(); ok {
			first = i
		}
	}
	r.videoQuiet()
	s.stations.stop()
	s.songs.start(first, 0)
}

// videosLoaded puts files on the bay's FILE band and the first of them on.
func (r *Rack) videosLoaded(files FileList) {
	s := r.sound
	s.mu.Lock()
	if r.videoIn.from == videodeck.BandFile {
		s.video.stop()
		r.videoIn.from = ""
	}
	s.mu.Unlock()
	r.videoListPut(videodeck.BandFile, files)
	_ = r.set(videoBand, videodeck.BandFile) //nolint:errcheck // a position it has
	if !r.powered() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r.videoListTake(videodeck.BandFile)
	s.video.way = 1
	r.videoStart(func() { s.video.start(0, 0) })
}

// videoList is the videos and pictures of a band, and the one TUNE stands on while the
// other band's are in the bay.
type videoList struct {
	FileList
	at int
}

// videoListed reports whether band is one of files.
func videoListed(band string) bool {
	return band == videodeck.BandHost || band == videodeck.BandFile
}

func (r *Rack) videoListPut(band string, files FileList) {
	v := &r.videoIn
	if v.lists == nil {
		v.lists = map[string]*videoList{}
	}
	v.lists[band] = &videoList{FileList: files}
	v.listed, v.shown = "", ""
}

// videoListTake has the bay play what band has, in place of the other's. What is on
// goes on until then. Called with r.mu and the sound's lock held.
func (r *Rack) videoListTake(band string) {
	v, b := &r.videoIn, &r.sound.video
	list := v.lists[band]
	if v.from == band || list == nil {
		return
	}
	b.stop()
	if was := v.lists[v.from]; was != nil {
		was.at = b.at
	}
	v.from, v.open = band, list.Picture
	b.names, b.open, b.at, b.from = list.Names, list.Sound, list.at, 0
	b.order.Fresh(len(b.names), -1)
}

// videoListAt are the names of band and where TUNE stands among them.
func (r *Rack) videoListAt(band string) (names []string, at int) {
	list := r.videoIn.lists[band]
	switch {
	case list == nil:
		return nil, 0
	case r.videoIn.from == band:
		return list.Names, r.sound.video.at
	}
	return list.Names, list.at
}
