package songdeck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Folder is a folder of songs, or of videos. Nothing but those in it can be listed or
// opened: no other file, nothing hidden, no link, and nothing outside.
type Folder struct {
	dir    string
	root   *os.Root
	typeOf func(name string) string // "" for a file that is neither listed nor opened
}

// FolderOpen opens the folder of songs dir.
func FolderOpen(dir string) (*Folder, error) { return FolderOf(dir, Type) }

// FolderOf opens the folder dir of the files typeOf has a media type for.
func FolderOf(dir string, typeOf func(name string) string) (*Folder, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Folder{dir: dir, root: root, typeOf: typeOf}, nil
}

// Place is where on this machine file name of the folder is, for another reader of it.
func (f *Folder) Place(name string) string { return filepath.Join(f.dir, filepath.FromSlash(name)) }

// Close lets the folder go.
func (f *Folder) Close() error { return f.root.Close() }

// Files are the songs in the folder and the folders in it, by their paths inside
// it with forward slashes, in the order of the dial.
func (f *Folder) Files() ([]string, error) {
	var songs []string
	err := fs.WalkDir(f.root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case name == ".":
			return err
		case hidden(entry.Name()) || err != nil:
			if entry.IsDir() {
				return fs.SkipDir
			}
		case entry.Type().IsRegular() && f.typeOf(name) != "":
			if songs = append(songs, name); len(songs) == SongsMost {
				return fs.SkipAll
			}
		}
		return nil
	})
	Sort(songs, func(name string) string { return name })
	return songs, err
}

// Open opens song name as Files has it. Any other name is fs.ErrNotExist.
func (f *Folder) Open(name string) (*os.File, fs.FileInfo, error) {
	missing := &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	if !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) || f.typeOf(name) == "" {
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

// ServedPath is where chaosrack serve --music has the folders: their Listing there,
// and each song under it by its path in that.
const ServedPath = "/music/"

// Listing is what a page is told of the folders.
type Listing struct {
	Songs []string `json:"songs"`
}
