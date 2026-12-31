// Package filedrop reads what a file manager drops on the rack's window, and says
// which of the files the rack takes for what, as the page does with ones dropped on it.
package filedrop

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// ListType is the media type of a list of files (RFC 2483, section 5).
const ListType = "text/uri-list"

// Paths are the files that list, a ListType, names on this machine, which is called
// host. A list that names none is an error.
func Paths(list, host string) ([]string, error) {
	var paths []string
	for line := range strings.SplitSeq(list, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if p, ok := pathOf(line, host); ok {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("only files on this machine can be dropped")
	}
	return paths, nil
}

// pathOf is the path in a file address on this machine (RFC 8089, section 2).
func pathOf(address, host string) (string, bool) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "file" || !strings.HasPrefix(u.Path, "/") || strings.ContainsRune(u.Path, 0) {
		return "", false
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") && !strings.EqualFold(u.Host, host) {
		return "", false
	}
	return filepath.Clean(u.Path), true
}

// Plan is what of a drop goes where.
type Plan struct {
	// Shader is the shader file by its name among Files, "" for none, and Files where
	// the ones dropped with it are.
	Shader string
	Files  map[string]string
	// Videos are the videos and pictures for the Video bay, Songs those for the Radio
	// and MIDI the file for the Player.
	Videos, Songs []string
	MIDI          string
	// VideosQuiet is that the songs are to be heard and not the videos.
	VideosQuiet bool
	// Refused is why nothing was taken, or not the folder.
	Refused error
}

// PlanOf looks at the files and folders at paths.
func PlanOf(paths []string) Plan {
	var p Plan
	var loose, folders []string
	var wrong error
	for _, name := range paths {
		info, err := os.Stat(name)
		switch {
		case err != nil:
			err = fmt.Errorf("%s: %w", filepath.Base(name), cause(err))
		case info.IsDir():
			folders = append(folders, name)
		case info.Mode().IsRegular():
			loose = append(loose, name)
		default:
			err = fmt.Errorf("%s is not a file", filepath.Base(name))
		}
		if wrong == nil {
			wrong = err
		}
	}
	first := "" // what the Player and a scene look at, as on the page
	if len(loose) > 0 && loose[0] == paths[0] {
		first = loose[0]
	}
	if len(folders) > 0 {
		p.foldersTake(folders, loose)
		if len(p.Videos) == 0 && videodeck.Picture(first, "") {
			p.Videos = []string{first}
		}
	} else {
		files := map[string]string{}
		for _, name := range loose {
			files[filepath.Base(name)] = name
		}
		p.shaderTake(files)
		p.Videos, p.Songs = videosAmong(loose), songsAmong(loose)
		p.VideosQuiet = len(p.Songs) > 0 && slices.ContainsFunc(p.Videos, func(name string) bool { return !videodeck.Picture(name, "") })
	}
	if midiFile(first) {
		p.MIDI = first
	}
	if p.Refused == nil && p.Shader == "" && p.MIDI == "" && len(p.Videos)+len(p.Songs) == 0 {
		if p.Refused = wrong; len(loose) > 0 {
			p.Refused = refusal(loose[0])
		}
	}
	return p
}

// foldersTake is a shader in the first of folders, or the songs of them all and of
// loose, or their videos and pictures: a folder of songs has its covers in it.
func (p *Plan) foldersTake(folders, loose []string) {
	files, err := folderFiles(folders[0])
	if err != nil {
		p.Refused = err
		return
	}
	p.shaderTake(files)
	if p.Shader != "" {
		return
	}
	all := slices.Clone(loose)
	for i, folder := range folders {
		if i > 0 {
			files, _ = folderFiles(folder) //nolint:errcheck // one that cannot be read leaves the others
		}
		for _, name := range files {
			all = append(all, name)
		}
	}
	if p.Songs = songsAmong(all); len(p.Songs) > 0 {
		return
	}
	if p.Videos = videosAmong(all); len(p.Videos) == 0 {
		p.Refused = fmt.Errorf("%s: no shader, songs, videos or pictures in it", filepath.Base(folders[0]))
	}
}

// shaderTake finds the shader among files: a Synesthesia scene's main.glsl or
// scene.json first, then the first by name that the rack reads as one.
func (p *Plan) shaderTake(files map[string]string) {
	pick := ""
	for name := range files {
		if shader.Known(name) && (pick == "" || name < pick) {
			pick = name
		}
	}
	for _, name := range []string{"scene.json", "main.glsl"} {
		if files[name] != "" {
			pick = name
		}
	}
	if pick != "" {
		p.Shader, p.Files = pick, files
	}
}

// folderFiles are the files in a folder and the folders in it, by their paths inside
// it with forward slashes. Links in it are not followed.
func folderFiles(folder string) (map[string]string, error) {
	files := map[string]string{}
	root, err := filepath.EvalSymlinks(folder)
	if err == nil {
		err = filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				if name == root {
					return err
				}
				return nil // one that cannot be read leaves the others
			}
			if !entry.Type().IsRegular() {
				return nil
			}
			if inside, err := filepath.Rel(root, name); err == nil {
				files[filepath.ToSlash(inside)] = name
			}
			if len(files) == songdeck.SongsMost {
				return fs.SkipAll
			}
			return nil
		})
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(folder), cause(err))
	}
	return files, nil
}

func songsAmong(names []string) []string {
	return among(names, func(name string) bool { return songdeck.Song(name, "") })
}

func videosAmong(names []string) []string {
	return among(names, func(name string) bool { return videodeck.Video(name, "") || videodeck.Picture(name, "") })
}

// among are those of names that are wanted, in the order of a dial.
func among(names []string, wanted func(name string) bool) []string {
	var out []string
	for _, name := range names {
		if wanted(name) {
			out = append(out, name)
		}
	}
	songdeck.Sort(out, func(name string) string { return name })
	return out
}

func midiFile(name string) bool {
	return slices.Contains([]string{".mid", ".midi", ".smf"}, ending(name))
}

func ending(name string) string { return strings.ToLower(path.Ext(name)) }

// refusal is why the rack takes nothing of file name.
func refusal(name string) error {
	why := "not a song, a MIDI file, a video, a picture or a shader"
	switch ending(name) {
	case ".svg":
		why = "no SVG pictures here"
	case ".wasm":
		why = "a scene file plays on the page alone"
	case ".stl":
		why = "the STL File model's load opens it"
	}
	return fmt.Errorf("%s: %s", filepath.Base(name), why)
}

// cause is err in a few words, the same on every system, and without the path in it,
// which is too long for the status line.
func cause(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("no such file")
	case errors.Is(err, fs.ErrPermission):
		return fs.ErrPermission
	}
	var at *fs.PathError
	if errors.As(err, &at) {
		return at.Err
	}
	return err
}
