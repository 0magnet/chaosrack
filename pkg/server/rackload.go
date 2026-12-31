//go:build !js

package server

import (
	"context"
	"errors"

	"github.com/0magnet/chaosrack/pkg/filechooser"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/screengrab"
	"github.com/0magnet/chaosrack/pkg/songplay"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// rackLoader is LOAD of a rack run here, by the desktop's file chooser. Songs play at
// rate samples a second.
type rackLoader struct{ rate int }

func (l rackLoader) Load(ctx context.Context, videos, folder bool) (rackhost.FileList, error) {
	ask := filechooser.Ask{Title: "Songs for the Radio", Folder: folder, KindsName: "Songs", Kinds: []string{"audio/*"}}
	missing, nothing := "no file chooser here: start with --music FOLDER", "no songs in what was picked"
	if videos {
		ask.Title, ask.KindsName, ask.Kinds = "Videos and pictures", "Videos and pictures", []string{"video/*", "image/png", "image/jpeg", "image/webp", "image/gif", "image/avif"}
		missing, nothing = "no file chooser here: start with --videos FOLDER", "no videos or pictures in it"
	}
	paths, err := filechooser.Open(ctx, ask)
	if errors.Is(err, filechooser.ErrMissing) {
		return rackhost.FileList{}, errors.New(missing)
	}
	if err != nil || len(paths) == 0 {
		return rackhost.FileList{}, err
	}
	files := songplay.FilesPicked(paths, videos, l.rate)
	if folder && videos {
		files, err = songplay.VideosOpen(paths[0], l.rate)
	} else if folder {
		files, err = songplay.FoldersOf(paths[:1], l.rate)
	}
	if err != nil {
		return rackhost.FileList{}, err
	}
	names, err := files.Songs()
	if err == nil && len(names) == 0 {
		return rackhost.FileList{}, errors.New(nothing)
	}
	if len(names) == 0 {
		return rackhost.FileList{}, err
	}
	return fileList(files, names), nil
}

// FilesOf is rackhost.FileLoader's.
func (l rackLoader) FilesOf(paths []string, videos bool) rackhost.FileList {
	files := songplay.FilesPicked(paths, videos, l.rate)
	names, _ := files.Songs() //nolint:errcheck // paths given have none
	return fileList(files, names)
}

// fileList are the files names of f for the rack.
func fileList(f *songplay.Folder, names []string) rackhost.FileList {
	return rackhost.FileList{
		Names: names,
		Sound: func(name string, percent float64) rackhost.SongPlaying { return f.Open(name, percent) },
		Picture: func(name string, seconds float64) (videoin.Source, error) {
			path, err := f.Path(name)
			if err != nil {
				return nil, err
			}
			if videodeck.Picture(name, "") {
				return videoin.OpenStill(path)
			}
			return videoin.OpenOnce(path, seconds)
		},
	}
}

// rackScreen is the screen of this machine for the Video bay.
type rackScreen struct{}

func (rackScreen) Views() ([]rackhost.ScreenView, error) {
	views, err := screengrab.Views()
	out := make([]rackhost.ScreenView, len(views))
	for i, v := range views {
		out[i] = rackhost.ScreenView{ID: v.ID, Name: v.Name}
	}
	return out, err
}

func (rackScreen) Open(id uint32) (videoin.Source, error) { return screengrab.Open(id) }
