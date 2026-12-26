package songdeck

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// folderMade is a folder of files, each holding its own name, with a song and a
// text beside it, and links to them in it.
func folderMade(t *testing.T, names ...string) *Folder {
	t.Helper()
	top := t.TempDir()
	dir := filepath.Join(top, "music")
	put := func(file string) {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(filepath.Base(file)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(top, "outside", "secret.mp3"))
	for _, n := range names {
		put(filepath.Join(dir, n))
	}
	for link, to := range map[string]string{
		"out.mp3": "../outside/secret.mp3", "outdir": "../outside", "whole.mp3": filepath.Join(top, "outside", "secret.mp3"),
		"text.mp3": "notes.txt", "in.mp3": "a.mp3",
	} {
		if err := os.Symlink(to, filepath.Join(dir, link)); err != nil {
			t.Skip("no links here:", err)
		}
	}
	f, err := FolderOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() }) //nolint:errcheck,gosec // read only
	return f
}

func TestAFolderListsItsSongsAlone(t *testing.T) {
	f := folderMade(t, "b.flac", "a.mp3", "sub/2.ogg", "notes.txt", ".hidden.mp3", ".git/x.mp3", "cover.jpg")
	got, err := f.Files()
	if want := []string{"a.mp3", "b.flac", "sub/2.ogg"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("%q, %v, want %q", got, err, want)
	}
	for _, name := range got {
		file, _, err := f.Open(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if b, err := io.ReadAll(file); err != nil || string(b) != filepath.Base(name) {
			t.Errorf("%s holds %q, %v", name, b, err)
		}
		file.Close() //nolint:errcheck,gosec // read only
	}
}

func TestAFolderOpensNothingElse(t *testing.T) {
	f := folderMade(t, "a.mp3", "notes.txt", ".hidden.mp3", ".git/x.mp3", "dir.mp3/a.mp3")
	for _, name := range []string{
		"", ".", "..", "/", "notes.txt", "missing.mp3", ".hidden.mp3", ".git/x.mp3", "dir.mp3",
		"../outside/secret.mp3", "sub/../../outside/secret.mp3", "./a.mp3", "a.mp3/", "//a.mp3", "/etc/passwd.mp3",
		"out.mp3", "outdir/secret.mp3", "whole.mp3", "text.mp3", "in.mp3", "a.mp3\x00", `..\outside\secret.mp3`,
	} {
		file, _, err := f.Open(name)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q opened: %v", name, err)
		}
		if file != nil {
			file.Close() //nolint:errcheck,gosec // read only
		}
	}
}

func TestAFolderMustBeOne(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{file, filepath.Join(t.TempDir(), "none")} {
		if _, err := FolderOpen(dir); err == nil {
			t.Errorf("%s opened as a folder", dir)
		}
	}
}
