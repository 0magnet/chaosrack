package songdeck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Folders are folders of songs listed as one. Each is opened only while it is read,
// so a drive may be pulled and put back. With several, a song's path begins with
// a name for its folder.
type Folders []folderNamed

type folderNamed struct{ name, dir string }

// FoldersOf are the folders dirs, a repeated one once, whether they are there or not.
func FoldersOf(dirs []string) (Folders, error) {
	var f Folders
	taken, seen := map[string]bool{}, map[string]bool{}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		base := filepath.Base(abs)
		if base == string(filepath.Separator) {
			base = "songs" // a whole drive has no name of its own
		}
		name := base
		for n := 2; taken[strings.ToLower(name)]; n++ {
			name = base + " " + strconv.Itoa(n)
		}
		taken[strings.ToLower(name)] = true
		f = append(f, folderNamed{name, abs})
	}
	return f, nil
}

// Files are the songs of all the folders, folder by folder as they were given and
// each in the order of the dial, and what is wrong with a folder not read.
func (f Folders) Files() (songs []string, err error) {
	var wrong []error
	for _, part := range f {
		names, err := part.files()
		if err != nil {
			wrong = append(wrong, err)
		}
		for _, name := range names[:min(len(names), SongsMost-len(songs))] {
			if len(f) > 1 {
				name = part.name + "/" + name
			}
			songs = append(songs, name)
		}
	}
	return songs, errors.Join(wrong...)
}

func (f folderNamed) files() ([]string, error) {
	folder, err := FolderOpen(f.dir)
	if err != nil {
		return nil, err
	}
	defer folder.Close() //nolint:errcheck // read only
	names, err := folder.Files()
	if err != nil {
		err = fmt.Errorf("%s: %w", f.dir, err)
	}
	return names, err
}

// find is the folder of song name as Files has it, and its path in that.
func (f Folders) find(name string) (part folderNamed, inside string, ok bool) {
	if len(f) == 1 {
		return f[0], name, true
	}
	first, inside, _ := strings.Cut(name, "/")
	for _, part := range f {
		if part.name == first {
			return part, inside, true
		}
	}
	return folderNamed{}, "", false
}

// Open opens song name as Files has it. Any other name is fs.ErrNotExist.
func (f Folders) Open(name string) (*os.File, fs.FileInfo, error) {
	missing := &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	part, inside, ok := f.find(name)
	if !ok {
		return nil, nil, missing
	}
	folder, err := FolderOpen(part.dir)
	if err != nil {
		return nil, nil, missing
	}
	defer folder.Close() //nolint:errcheck // read only
	return folder.Open(inside)
}

// Place is where on this machine song name is, for another reader of it.
func (f Folders) Place(name string) string {
	part, inside, _ := f.find(name)
	return filepath.Join(part.dir, filepath.FromSlash(inside))
}
