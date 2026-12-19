//go:build js && wasm && !canvasonly

package attractor

// A playlist of scenes in the page, each crossfading into the next as
// render's set does (scene.Set): the sound by equal power on the Mixer's
// SCENE columns, both scenes playing through the crossfade, and the
// picture by the playlist's transition.
//
// The page draws one model, so the scene a crossfade leaves is held as
// its last picture, as a transition within a scene holds it, while the
// next one plays under it. The next scene is loaded while one plays, so
// the crossfade starts on time. A playlist goes round for as long as it
// plays.

import (
	"context"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// scenePlaylistEntry is one scene of a playlist: its wasm, or a URL to
// fetch it from each time it comes round.
type scenePlaylistEntry struct {
	name, url string
	wasm      []byte
}

// scenePlaylist is the playlist playing and where it has got to.
type scenePlaylist struct {
	entries    []scenePlaylistEntry
	index      int     // the scene playing
	each, fade float64 // seconds each plays (0 for its own length) and crosses
	transition scene.TransitionStep
	// next is the next scene once it has loaded, for entry nextIndex.
	next      *scene.Conductor
	nextIndex int
	loading   bool
	// switchAt is the context time the next scene starts at, its
	// crossfade with it. pictureAt is when the crossfade under way is
	// heard, and pictureDue says its picture has not started yet.
	switchAt   float64
	pictureAt  float64
	pictureDue bool
	tail       *sceneTail
}

// sceneTail is the scene a crossfade leaves, stepped on for its sound
// until the crossfade is over.
type sceneTail struct {
	cond            *scene.Conductor
	start           float64
	made            int64
	fadeIn, fadeOut float64
}

// playlistLoad plays entries one after another, each for each seconds
// (or its own loop or track), crossing over fade seconds by tr. One entry
// plays as a scene alone.
func (s *scenePlayer) playlistLoad(entries []scenePlaylistEntry, each, fade float64, tr scenekit.Transition) {
	s.stop()
	s.loads++
	mine := s.loads
	if len(entries) == 0 {
		return
	}
	step, err := sceneTransitionStepOf(tr)
	if err != nil {
		s.fail(err)
		return
	}
	wasm, err := entries[0].bytes()
	if err != nil {
		s.fail(err)
		return
	}
	if !s.loadStart(entries[0].name, wasm, mine) || len(entries) == 1 {
		return
	}
	s.playlist = &scenePlaylist{entries: entries, each: each, fade: max(fade, 0), transition: step}
	if err := s.playlistSchedule(); err != nil {
		s.fail(err)
		return
	}
	s.showBar(s.cond.Plan())
}

// sceneTransitionStepOf is tr's first step, its defaults filled in. Two
// scenes share no numbers to morph, so a morph dissolves.
func sceneTransitionStepOf(tr scenekit.Transition) (scene.TransitionStep, error) {
	if tr.Kind == scenekit.TransitionMorph {
		tr.Kind = scenekit.TransitionDissolve
	}
	full, err := scene.TransitionOf(&tr)
	if err != nil {
		return scene.TransitionStep{}, err
	}
	return scene.TransitionStepOf(full)
}

// bytes is the entry's wasm, fetched when it has a URL.
func (e scenePlaylistEntry) bytes() ([]byte, error) {
	if e.url == "" {
		return e.wasm, nil
	}
	resp, err := scene.Await(js.Global().Call("fetch", e.url))
	if err == nil && !resp.Get("ok").Bool() {
		err = fmt.Errorf("%s: %s", e.url, resp.Get("statusText").String())
	}
	if err != nil {
		return nil, err
	}
	ab, err := scene.Await(resp.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	return arrayBytes(ab), nil
}

// playlistSchedule works out when the scene playing, which started at
// s.start, gives way to the next, and starts loading the next.
func (s *scenePlayer) playlistSchedule() error {
	pl := s.playlist
	tl, _ := s.cond.Track()
	secs, err := scene.SetPlaySeconds(s.cond.Plan(), s.cond.Source(), float64(len(tl))/float64(s.rate), pl.each)
	if err != nil {
		return err
	}
	// A scene crosses in and out, and the two must not meet.
	pl.fade = min(pl.fade, secs/2)
	pl.switchAt = s.start + secs - pl.fade
	s.fadeOut = pl.switchAt

	s.playlistPrepare()
	return nil
}

// playlistPrepare loads the scene after the one playing, in the
// background.
func (s *scenePlayer) playlistPrepare() {
	pl := s.playlist
	i := (pl.index + 1) % len(pl.entries)
	if pl.loading || (pl.next != nil && pl.nextIndex == i) {
		return
	}
	pl.loading = true
	mine, rate := s.loads, s.rate
	go func() {
		e := pl.entries[i]
		wasm, err := e.bytes()
		var cond *scene.Conductor
		if err == nil {
			cond, err = sceneConductorMake(e.name, wasm, rate)
		}
		if mine != s.loads || s.playlist != pl {
			return
		}
		pl.loading = false
		if err != nil {
			s.fail(err)
			return
		}
		pl.next, pl.nextIndex = cond, i
	}()
}

// playlistTick moves the playlist on at context time now: the next scene
// takes over when its crossfade is due, the one it left plays on for its
// sound, and the picture's transition starts when the crossfade is heard.
// It is false when the playlist failed.
func (s *scenePlayer) playlistTick(now float64) bool {
	pl := s.playlist
	if pl == nil {
		return true
	}
	if pl.pictureDue && now >= pl.pictureAt {
		pl.pictureDue = false
		step := pl.transition
		step.Start, step.Seconds = true, pl.fade
		sceneTransition.followPlaylist(step, pl.pictureAt)
	}
	if pl.tail != nil && !s.playlistTailStep(now) {
		return false
	}
	if now+sceneLead < pl.switchAt || pl.next == nil || pl.tail != nil {
		return true
	}
	// The scene playing becomes the tail, and the next takes the clock
	// from the crossfade's start.
	at := pl.switchAt
	pl.tail = &sceneTail{cond: s.cond, start: s.start, made: s.made, fadeIn: s.fadeIn, fadeOut: at}
	s.cond, pl.next = pl.next, nil
	pl.index = pl.nextIndex
	s.start, s.made, s.queue, s.fadeIn = at, 0, nil, at
	s.trans = scene.TransitionTracker{}
	clear(s.set)
	clear(s.routes)
	s.keys.close()
	s.keys, s.fx = nil, nil
	pl.pictureAt, pl.pictureDue = at, true
	if err := s.playlistSchedule(); err != nil {
		s.fail(err)
		return false
	}
	s.planApply(s.cond.Plan())
	return true
}

// playlistTailStep steps the scene a crossfade leaves up to the audio
// clock, for its sound, and lets it go when the crossfade is over. It is
// false when the scene failed.
func (s *scenePlayer) playlistTailStep(now float64) bool {
	pl, t := s.playlist, s.playlist.tail
	rate := float64(s.rate)
	end := int64((t.fadeOut + pl.fade - t.start) * rate)
	target := min(int64((now+sceneLead-t.start)*rate), end)
	for t.made < target {
		n := int(min(target-t.made, sceneChunk))
		at := t.start + float64(t.made)/rate
		l, r := s.heard(n)
		m, err := t.cond.Step(context.Background(), l, r, n)
		if err != nil {
			s.fail(err)
			return false
		}
		s.play(m, n, at, now, t.fadeIn, t.fadeOut)
		t.made += int64(n)
	}
	if t.made >= end {
		pl.tail = nil
	}
	return true
}

// playlistTailDrop lets go of the scene a crossfade leaves, as a seek or
// a pause does.
func (s *scenePlayer) playlistTailDrop() {
	if s.playlist != nil {
		s.playlist.tail = nil
		s.playlist.pictureDue = false
	}
}

// playlistTitle is the bar's title with where the playlist has got to.
func (s *scenePlayer) playlistTitle(title string) string {
	if pl := s.playlist; pl != nil {
		return fmt.Sprintf("%s · %d of %d", title, pl.index+1, len(pl.entries))
	}
	return title
}

// playlistURLs reads a playlist from a link: scene names a list of URLs
// separated by commas, each, crossfade and transition its timing.
func playlistURLs(scenes, each, crossfade, transition string) ([]scenePlaylistEntry, float64, float64, scenekit.Transition, error) {
	var entries []scenePlaylistEntry
	for u := range strings.SplitSeq(scenes, ",") {
		if u = strings.TrimSpace(u); u != "" {
			entries = append(entries, scenePlaylistEntry{name: path.Base(u), url: u})
		}
	}
	num := func(name, v string, def float64) (float64, error) {
		if v == "" {
			return def, nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || math.IsInf(f, 0) {
			return 0, fmt.Errorf("%s=%q is not a number of seconds", name, v)
		}
		return f, nil
	}
	e, err := num("each", each, 0)
	if err != nil {
		return nil, 0, 0, scenekit.Transition{}, err
	}
	c, err := num("crossfade", crossfade, scene.SetCrossfadeDefault)
	if err != nil {
		return nil, 0, 0, scenekit.Transition{}, err
	}
	tr := scenekit.Transition{}
	if transition != "" {
		if tr, err = scene.TransitionParse(transition); err != nil {
			return nil, 0, 0, scenekit.Transition{}, err
		}
	}
	return entries, e, c, tr, nil
}
