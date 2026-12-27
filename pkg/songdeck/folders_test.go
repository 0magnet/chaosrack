package songdeck

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// foldersPut writes files in dir, each holding its own path in it.
func foldersPut(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func foldersOf(t *testing.T, dirs ...string) Folders {
	t.Helper()
	f, err := FoldersOf(dirs)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// foldersHeld is what song name holds, "" if it does not open.
func foldersHeld(t *testing.T, f Folders, name string) string {
	t.Helper()
	file, _, err := f.Open(name)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: %v", name, err)
		}
		return ""
	}
	defer file.Close() //nolint:errcheck // read only
	b, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if on, err := os.ReadFile(f.Place(name)); err != nil || string(on) != string(b) {
		t.Errorf("%q is not at its Place: %v", name, err)
	}
	return string(b)
}

func TestSeveralFoldersGoOneAfterAnother(t *testing.T) {
	top := t.TempDir()
	foldersPut(t, top, "z/2.mp3", "z/10.mp3", "z/sub/a.mp3", "z/notes.txt", "a/1.mp3", "more/Z/3.mp3", "Z 2/4.mp3", "secret.mp3")
	at := func(dir string) string { return filepath.Join(top, dir) }
	f := foldersOf(t, at("z"), at("a"), at("more/Z"), at("Z 2"), at("a")+"/", "")
	want := []string{"z/2.mp3", "z/10.mp3", "z/sub/a.mp3", "a/1.mp3", "Z 2/3.mp3", "Z 2 2/4.mp3"}
	held := []string{"2.mp3", "10.mp3", "sub/a.mp3", "1.mp3", "3.mp3", "4.mp3"}
	got, err := f.Files()
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("%q, %v, want %q", got, err, want)
	}
	for i, name := range got {
		if h := foldersHeld(t, f, name); filepath.Base(h) != filepath.Base(held[i]) {
			t.Errorf("%s holds %q, want %q", name, h, held[i])
		}
	}
	if err := os.Symlink(at("secret.mp3"), at("a/link.mp3")); err != nil {
		t.Skip("no links here:", err)
	}
	for _, name := range []string{
		"", "z", "z/", "1.mp3", "b/1.mp3", "z/notes.txt", "a/link.mp3", "a/../secret.mp3", "a/../../secret.mp3", "../secret.mp3",
		"a//1.mp3", "/a/1.mp3", "a/" + at("secret.mp3"), "Z/3.mp3",
	} {
		if h := foldersHeld(t, f, name); h != "" {
			t.Errorf("%q opened %q", name, h)
		}
	}
}

func TestOneFolderHasNoNameInItsPaths(t *testing.T) {
	dir := t.TempDir()
	foldersPut(t, dir, "a.mp3", "sub/b.mp3")
	f := foldersOf(t, dir, dir)
	if got, err := f.Files(); err != nil || !slices.Equal(got, []string{"a.mp3", "sub/b.mp3"}) || foldersHeld(t, f, "sub/b.mp3") != "sub/b.mp3" {
		t.Errorf("%q, %v", got, err)
	}
}

// A drive that is not plugged in leaves out its own songs alone, until it is.
func TestAFolderMayComeAndGo(t *testing.T) {
	top := t.TempDir()
	foldersPut(t, top, "here/a.mp3")
	drive := filepath.Join(top, "drive")
	f := foldersOf(t, drive, filepath.Join(top, "here"))
	for _, in := range []bool{false, true, false, true} {
		want := []string{"here/a.mp3"}
		if in {
			foldersPut(t, drive, "b.mp3")
			want = []string{"drive/b.mp3", "here/a.mp3"}
		} else if err := os.RemoveAll(drive); err != nil {
			t.Fatal(err)
		}
		got, err := f.Files()
		if !slices.Equal(got, want) || (err == nil) != in || !in && !strings.Contains(err.Error(), drive) {
			t.Errorf("with the drive in %v: %q, %v", in, got, err)
		}
		if h := foldersHeld(t, f, "drive/b.mp3"); (h != "") != in {
			t.Errorf("with the drive in %v its song holds %q", in, h)
		}
	}
}

func TestTheMostSongsAreOfAllTheFolders(t *testing.T) {
	top := t.TempDir()
	var names []string
	for i := range SongsMost/2 + 1 {
		names = append(names, "d/"+Clock(float64(i))+".mp3")
	}
	foldersPut(t, filepath.Join(top, "one"), names...)
	foldersPut(t, filepath.Join(top, "two"), names...)
	got, err := foldersOf(t, filepath.Join(top, "one"), filepath.Join(top, "two")).Files()
	if err != nil || len(got) != SongsMost {
		t.Errorf("%d songs, %v, want %d", len(got), err, SongsMost)
	}
}
