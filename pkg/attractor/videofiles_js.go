//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"syscall/js"
	"time"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The Video bay's FILE and HOST bands: videos from LOAD or dropped on the page,
// and those in the folder of chaosrack serve --videos.

// wireFiles wires LOAD and asks for the server's folder. The drop is camBoot's.
func (b *videoBay) wireFiles() {
	for button, picker := range map[string]string{"video-load-files": "video-files-pick", "video-load-folder": "video-folder-pick"} {
		pick := dom.Doc.Call("getElementById", picker)
		dom.On(dom.Doc.Call("getElementById", button), "click", func(js.Value, []js.Value) any {
			pick.Call("click")
			return nil
		})
		dom.On(pick, "change", func(js.Value, []js.Value) any {
			picked := js.Global().Get("Array").Call("from", pick.Get("files"))
			pick.Set("value", "") // so that picking the same again is a change
			go func() {
				if picked.Length() > 0 && !b.load(videosAmong(picked, true)) {
					b.say("no videos in what was picked", "fail")
				}
			}()
			return nil
		})
	}
	if js.Global().Get("__crVideos").Truthy() {
		go b.askServer()
	}
}

// videosAmong are the videos among files, a list of them, letting the page draw
// as it goes through thousands if it may pause.
func videosAmong(files js.Value, pause bool) (clips []videoClip) {
	for from, n := 0, files.Length(); from < n; from += radioFilesAtOnce {
		if pause && from > 0 {
			time.Sleep(time.Millisecond)
		}
		read := strings.Split(radioFilesRead().Invoke(files, from, from+radioFilesAtOnce).String(), "\x00")
		for i := 0; i+1 < len(read) && len(clips) < songdeck.SongsMost; i += 2 {
			if videodeck.Video(read[i], read[i+1]) {
				clips = append(clips, videoClip{name: read[i], file: files.Index(from + i/2)})
			}
		}
	}
	return clips
}

// load puts clips on the FILE band in place of those loaded before, and the first
// of them on the monitor. It answers whether there were any.
func (b *videoBay) load(clips []videoClip) bool {
	if len(clips) == 0 || !b.face.Truthy() {
		return false
	}
	songdeck.Sort(clips, func(c videoClip) string { return c.name })
	b.loaded = clips
	b.bandChoose(videodeck.BandFile)
	b.way = 1
	b.playing.from = 0
	b.play(0)
	return true
}

// foldersDropped loads the videos among files, by path, of folders dropped on the
// page. It answers whether there were any.
func (b *videoBay) foldersDropped(files map[string]js.Value) bool {
	var clips []videoClip
	for name, f := range files {
		if len(clips) < songdeck.SongsMost && videodeck.Video(name, f.Get("type").String()) {
			clips = append(clips, videoClip{name: name, file: f})
		}
	}
	return b.load(clips)
}

// askServer asks the page's server for the videos of its folder.
func (b *videoBay) askServer() {
	resp, err := scene.Await(js.Global().Call("fetch", videodeck.ServedPath))
	if err != nil || !resp.Get("ok").Bool() {
		return
	}
	text, err := scene.Await(resp.Call("text"))
	if err != nil {
		return
	}
	var list videodeck.Listing
	if json.Unmarshal([]byte(text.String()), &list) != nil {
		return
	}
	b.served = slices.Grow(b.served, len(list.Videos))
	for _, name := range list.Videos {
		parts := strings.Split(name, "/")
		for i, p := range parts {
			parts[i] = url.PathEscape(p)
		}
		b.served = append(b.served, videoClip{name: name, url: videodeck.ServedPath + strings.Join(parts, "/")})
	}
	if b.band == videodeck.BandHost {
		b.show()
	}
}
