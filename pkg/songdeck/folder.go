package songdeck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Folder is a folder of songs. Nothing but the songs in it can be listed or
// opened: no other file, nothing hidden, no link, and nothing outside.
type Folder struct{ root *os.Root }

// FolderOpen opens the folder dir.
func FolderOpen(dir string) (*Folder, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Folder{root: root}, nil
}

// Close lets the folder go.
func (f *Folder) Close() error { return f.root.Close() }

// Songs are the songs in the folder and the folders in it, by their paths inside
// it with forward slashes, in the order of the dial.
func (f *Folder) Songs() ([]string, error) {
	var songs []string
	err := fs.WalkDir(f.root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case name == ".":
			return err
		case hidden(entry.Name()) || err != nil:
			if entry.IsDir() {
				return fs.SkipDir
			}
		case entry.Type().IsRegular() && Type(name) != "":
			if songs = append(songs, name); len(songs) == SongsMost {
				return fs.SkipAll
			}
		}
		return nil
	})
	Sort(songs, func(name string) string { return name })
	return songs, err
}

// Open opens song name as Songs has it. Any other name is fs.ErrNotExist.
func (f *Folder) Open(name string) (*os.File, fs.FileInfo, error) {
	missing := &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	if !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) || Type(name) == "" {
		return nil, nil, missing
	}
	// The way there is looked at first: a link is not followed, nor a pipe opened.
	parts := strings.Split(name, "/")
	for i, part := range parts {
		info, err := f.root.Lstat(filepath.FromSlash(strings.Join(parts[:i+1], "/")))
		if err != nil || hidden(part) || i < len(parts)-1 && !info.IsDir() || i == len(parts)-1 && !info.Mode().IsRegular() {
			return nil, nil, missing
		}
	}
	file, err := f.root.Open(filepath.FromSlash(name))
	if err != nil {
		return nil, nil, missing
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		file.Close() //nolint:errcheck,gosec // read only
		return nil, nil, missing
	}
	return file, info, nil
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }

// ServedPath is where chaosrack serve --music has the folder: its Listing there,
// and each song under it by its path in the folder.
const ServedPath = "/music/"

// Listing is what a page is told of the folder.
type Listing struct {
	Songs []string `json:"songs"`
}
