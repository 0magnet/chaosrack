package filedrop

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestPathsAreTheFilesOfThisMachine(t *testing.T) {
	for _, test := range []struct{ list, want string }{
		{"file:///a/one.mp3\r\nfile:///a/two.mp3\r\n", "/a/one.mp3|/a/two.mp3"},
		{"file:///a/one.mp3\nfile:///a/two.mp3", "/a/one.mp3|/a/two.mp3"},
		{"# from a file manager\r\n\r\nfile:///a%20b/%C3%A9%23%3F%25.wav\r\n", "/a b/é#?%.wav"},
		{"file://localhost/a\nfile://Rack/b\nfile:/c\nFILE:///d", "/a|/b|/c|/d"},
		{"file://elsewhere/a\nhttps://example.org/b.mp3\nfile:///c", "/c"},
		{"file:///a/../../b//c/", "/b/c"},
		{"file:///a%00b\nfile:///%zz\nfile:c\n/d\nfile://\ne", ""},
		{"https://example.org/a.mp3\r\n", ""},
		{"", ""},
		{"#file:///a", ""},
	} {
		paths, err := Paths(test.list, "rack")
		if got := strings.Join(paths, "|"); got != test.want || (err != nil) != (test.want == "") {
			t.Errorf("%q names %q, %v, want %q", test.list, got, err, test.want)
		}
	}
}

// madeFiles writes files, a name ending in / being an empty folder, and answers where.
func madeFiles(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		at := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		var err error
		if strings.HasSuffix(name, "/") {
			err = os.MkdirAll(at, 0o700)
		} else {
			err = os.WriteFile(at, []byte(name), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestEachKindOfFileGoesWhereThePagePutsIt(t *testing.T) {
	dir := madeFiles(t, "b.mp3", "a.WAV", "c.mid", "v.mp4", "p.png", "q.svg", "x.fs", "x.vs", "main.glsl", "scene.json", "toy.json", "s.wasm", "m.stl", "n.txt",
		"album/2.mp3", "album/10.mp3", "album/cover.jpg", "album/.hidden.mp3", "clips/in/a.mkv", "clips/b.gif", "rings.synScene/main.glsl", "rings.synScene/scene.json", "rings.synScene/script.js", "nothing/read.me", "empty/")
	for _, test := range []struct {
		dropped, want, refused string
	}{
		{"b.mp3 a.WAV", "songs a.WAV b.mp3", ""},
		{"c.mid", "midi c.mid", ""},
		{"c.mid b.mp3", "midi c.mid songs b.mp3", ""},
		{"b.mp3 c.mid", "songs b.mp3", ""},
		{"v.mp4 p.png", "videos p.png v.mp4", ""},
		{"v.mp4 b.mp3", "quiet videos v.mp4 songs b.mp3", ""},
		{"p.png b.mp3", "videos p.png songs b.mp3", ""},
		{"x.fs", "shader x.fs", ""},
		{"x.vs x.fs toy.json", "shader toy.json", ""},
		{"scene.json main.glsl x.fs", "shader main.glsl", ""},
		{"scene.json a.WAV", "shader scene.json songs a.WAV", ""},
		{"q.svg", "", "q.svg: no SVG pictures here"},
		{"s.wasm", "", "s.wasm: a scene file plays on the page alone"},
		{"m.stl", "", "m.stl: the STL File model's load opens it"},
		{"n.txt", "", "n.txt: not a song"},
		{"n.txt a.WAV", "songs a.WAV", ""},
		{"gone.mp3", "", "gone.mp3: no such file"},
		{"gone.mp3 a.WAV", "songs a.WAV", ""},
		{"album", "songs album/2.mp3 album/10.mp3", ""},
		{"album b.mp3", "songs album/2.mp3 album/10.mp3 b.mp3", ""},
		{"clips", "videos clips/b.gif clips/in/a.mkv", ""},
		{"clips album", "songs album/2.mp3 album/10.mp3", ""},
		{"p.png album", "videos p.png songs album/2.mp3 album/10.mp3", ""},
		{"rings.synScene", "shader main.glsl", ""},
		{"rings.synScene album", "shader main.glsl", ""},
		{"nothing", "", "nothing: no shader, songs, videos or pictures in it"},
		{"empty", "", "empty: no shader, songs, videos or pictures in it"},
	} {
		var paths []string
		for _, name := range strings.Fields(test.dropped) {
			paths = append(paths, filepath.Join(dir, name))
		}
		p := PlanOf(paths)
		var got []string
		said := func(kind string, names []string) {
			if len(names) > 0 {
				got = append(append(got, kind), names...)
			}
		}
		if p.VideosQuiet {
			got = append(got, "quiet")
		}
		if p.Shader != "" {
			said("shader", []string{p.Shader})
		}
		if p.MIDI != "" {
			said("midi", []string{p.MIDI})
		}
		said("videos", p.Videos)
		said("songs", p.Songs)
		if got := strings.ReplaceAll(strings.Join(got, " "), dir+"/", ""); got != test.want {
			t.Errorf("%s gives %q, want %q", test.dropped, got, test.want)
		}
		refused := ""
		if p.Refused != nil {
			refused = p.Refused.Error()
		}
		if (refused == "") != (test.refused == "") || !strings.HasPrefix(refused, test.refused) {
			t.Errorf("%s is refused with %q, want %q", test.dropped, refused, test.refused)
		}
	}
	p := PlanOf([]string{filepath.Join(dir, "rings.synScene")})
	if p.Files["script.js"] != filepath.Join(dir, "rings.synScene", "script.js") {
		t.Errorf("beside the shader there are %v", p.Files)
	}
}

func TestADropThatCannotBeReadBreaksNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links and modes are Unix's")
	}
	dir := madeFiles(t, "album/1.mp3", "album/shut/2.mp3", "shut/1.mp3")
	album := filepath.Join(dir, "album")
	for _, link := range [][2]string{{album, filepath.Join(album, "round")}, {filepath.Join(dir, "shut", "1.mp3"), filepath.Join(album, "out.mp3")}, {album, filepath.Join(dir, "linked")}} {
		if err := os.Symlink(link[0], link[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{filepath.Join(dir, "shut"), filepath.Join(album, "shut")} {
		if err := os.Chmod(name, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(name, 0o700) //nolint:errcheck,gosec // so that it can be removed
	}
	for _, name := range []string{"album", "linked"} {
		if p := PlanOf([]string{filepath.Join(dir, name)}); !slices.Contains(p.Songs, filepath.Join(album, "1.mp3")) || os.Getuid() != 0 && len(p.Songs) != 1 {
			t.Errorf("%s has the songs %v", name, p.Songs)
		}
	}
	if os.Getuid() != 0 {
		if p := PlanOf([]string{filepath.Join(dir, "shut")}); p.Refused == nil || !strings.HasPrefix(p.Refused.Error(), "shut: permission denied") {
			t.Errorf("a folder that is shut is refused with %v", p.Refused)
		}
	}
	if p := PlanOf([]string{"/dev/null"}); p.Refused == nil || p.Refused.Error() != "null is not a file" {
		t.Errorf("a device is refused with %v", p.Refused)
	}
	if p := PlanOf(nil); p.Refused != nil || p.Shader != "" {
		t.Errorf("no files give %v", p)
	}
}
