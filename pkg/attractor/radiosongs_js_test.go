//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

func radioFile(name, folder, mediaType string) any {
	path := ""
	if folder != "" {
		path = folder + "/" + name
	}
	return map[string]any{"name": name, "webkitRelativePath": path, "type": mediaType}
}

func TestSongsAmongFilesAreTheSoundAlone(t *testing.T) {
	files := []any{radioFile("cover.jpg", "A", "image/jpeg"), radioFile("1.mp3", "A", "audio/mpeg"), radioFile("clip.mp4", "", "video/mp4")}
	for len(files) < radioFilesAtOnce+10 {
		files = append(files, radioFile("notes.txt", "A", ""))
	}
	files = append(files, radioFile("2.ogg", "", "video/ogg"))
	got := songsAmong(js.ValueOf(files), false)
	names := []string{}
	for _, s := range got {
		names = append(names, s.name)
	}
	if want := []string{"A/1.mp3", "2.ogg"}; !slices.Equal(names, want) {
		t.Fatalf("%q, want %q", names, want)
	}
	if n := got[1].file.Get("name").String(); n != "2.ogg" {
		t.Errorf("the last song's file is %s", n)
	}
	if got := songsAmong(js.ValueOf([]any{}), false); len(got) != 0 {
		t.Errorf("%d songs among no files", len(got))
	}
}

func TestASongsAddressIsGivenBack(t *testing.T) {
	urls := js.Global().Get("URL")
	made, gone := urls.Get("createObjectURL"), urls.Get("revokeObjectURL")
	defer func() { urls.Set("createObjectURL", made); urls.Set("revokeObjectURL", gone) }()
	var revoked []string
	create := js.FuncOf(func(_ js.Value, a []js.Value) any { return "blob:" + a[0].Get("name").String() })
	revoke := js.FuncOf(func(_ js.Value, a []js.Value) any { revoked = append(revoked, a[0].String()); return nil })
	defer create.Release()
	defer revoke.Release()
	urls.Set("createObjectURL", create)
	urls.Set("revokeObjectURL", revoke)
	s := &radioSongs{loaded: songsAmong(js.ValueOf([]any{radioFile("1.mp3", "", ""), radioFile("2.mp3", "", "")}), false),
		served: []radioSong{{name: "a b/50% #1?.mp3"}}}
	for i, want := range []string{"blob:1.mp3", "blob:2.mp3", "/music/a%20b/50%25%20%231%3F.mp3"} {
		addr, release := s.address(i)
		release()
		if addr != want {
			t.Errorf("song %d is at %s, want %s", i, addr, want)
		}
	}
	if want := []string{"blob:1.mp3", "blob:2.mp3"}; !slices.Equal(revoked, want) {
		t.Errorf("gave back %q, want %q", revoked, want)
	}
}

func TestASongIsNeverInTheLink(t *testing.T) {
	was := aud.tuned
	defer func() { aud.tuned = was }()
	r := &radioTuner{onAir: radiobrowser.Station{URL: "https://a", UUID: "u"}}
	if aud.tuned = "https://a"; r.linkStation() != "u" {
		t.Error("a station is not in the link")
	}
	r.songs.onAir = true
	if aud.tuned = "blob:x"; r.linkStation() != "" {
		t.Error("a song puts a station in the link")
	}
}

func TestASongStartsWherePOSWasLeft(t *testing.T) {
	for _, c := range []struct {
		at, play int
		onAir    bool
		over     bool
	}{{-1, 0, false, false}, {-1, 2, false, true}, {2, 2, false, false}, {2, 0, false, true}, {2, 2, true, true}} {
		s := radioSongs{at: c.at, onAir: c.onAir}
		if got := s.startsOver(c.play); got != c.over {
			t.Errorf("song %d after %d, on air %v, starts over: %v", c.play, c.at, c.onAir, got)
		}
	}
}
