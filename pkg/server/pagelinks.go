//go:build !js

package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/stationplay"
)

// pageLinks is --page-links: FIND takes the address of a web page with a sound or a
// video on it, which yt-dlp finds. It is played and not kept.
var pageLinks bool

// pageLinksOffered reports whether the page asked for by r may use them.
func pageLinksOffered(r *http.Request) bool { return pageLinks && ownFolderOffered(r) }

const (
	// pageReadWait is how long yt-dlp may take over a page, pageReadsMost how many
	// of it run at a time, and pagePrintedMost the most it may print.
	pageReadWait    = 60 * time.Second
	pageReadsMost   = 2
	pagePrintedMost = 32 << 20
	// pageKept is how long what it found is used again, and pageRefusalKept a
	// failure: a browser asks for a file many times over. Sites change the
	// addresses after an hour or more.
	pageKept        = 45 * time.Minute
	pageRefusalKept = 15 * time.Second
	pagesKeptMost   = 200
)

// pageReader reads pages by read, once for all who ask at a time.
type pageReader struct {
	read  func(ctx context.Context, address string) (pagelink.Extract, error)
	turns chan struct{}

	mu   sync.Mutex
	kept map[string]*pageRead
}

// pageRead is a reading of one page, over when done is closed.
type pageRead struct {
	done    chan struct{}
	extract pagelink.Extract
	err     error
	until   time.Time // zero while it is being read
}

func newPageReader(read func(context.Context, string) (pagelink.Extract, error)) *pageReader {
	return &pageReader{read: read, turns: make(chan struct{}, pageReadsMost), kept: map[string]*pageRead{}}
}

// page is what is on the page at address. The reading goes on when ctx ends, for the
// next who asks.
func (p *pageReader) page(ctx context.Context, address string) (*pageRead, error) {
	p.mu.Lock()
	now := time.Now()
	for at, k := range p.kept {
		if !k.until.IsZero() && (now.After(k.until) || len(p.kept) > pagesKeptMost) {
			delete(p.kept, at)
		}
	}
	k := p.kept[address]
	if k == nil {
		k = &pageRead{done: make(chan struct{})}
		p.kept[address] = k
		go p.fill(k, address) //nolint:gosec // G118: it goes on for the next who asks
	}
	p.mu.Unlock()
	select {
	case <-k.done:
		return k, k.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *pageReader) fill(k *pageRead, address string) {
	p.turns <- struct{}{}
	defer func() { <-p.turns }()
	ctx, stop := context.WithTimeout(context.Background(), pageReadWait)
	defer stop()
	x, err := p.read(ctx, address)
	p.mu.Lock()
	defer p.mu.Unlock()
	k.extract, k.err = x, err
	k.until = time.Now().Add(pageKept)
	if err != nil {
		k.until = time.Now().Add(pageRefusalKept)
	}
	close(k.done)
}

// forget drops reading k of address, so that the page is read anew.
func (p *pageReader) forget(address string, k *pageRead) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.kept[address] == k {
		delete(p.kept, address)
	}
}

// pageRefusalError is why a page is not played, a word of mediaaddress.RelayRefusal.
type pageRefusalError string

func (r pageRefusalError) Error() string { return "the page is not played: " + string(r) }

// pageRefusals are what yt-dlp says, in lower case, and what it comes to.
var pageRefusals = []struct{ said, word string }{
	{"no suitable extractor", mediaaddress.RefusalPageUnknown},
	{"unsupported url", mediaaddress.RefusalPageUnknown},
	{"drm", mediaaddress.RefusalPageProtected},
	{"sign in", mediaaddress.RefusalPageLogin},
	{"log in", mediaaddress.RefusalPageLogin},
	{"login", mediaaddress.RefusalPageLogin},
	{"private", mediaaddress.RefusalPageLogin},
	{"cookies", mediaaddress.RefusalPageLogin},
	{"404", "404"},
	{"unavailable", mediaaddress.RefusalPageEmpty},
}

func pageRefusalOf(said string) pageRefusalError {
	said = strings.ToLower(said)
	for _, r := range pageRefusals {
		if strings.Contains(said, r.said) {
			return pageRefusalError(r.word)
		}
	}
	return mediaaddress.RefusalPageFailed
}

// ytdlpArgs has yt-dlp say what is on a page and fetch nothing. The operator's own
// settings could have it save files or run programs. The generic extractor would
// fetch any address, those of this machine too.
var ytdlpArgs = []string{
	"--ignore-config", "--no-plugin-dirs", "--use-extractors", "default,-generic",
	"--dump-single-json", "--skip-download", "--flat-playlist", "--no-playlist", "--playlist-end", strconv.Itoa(pagelink.TracksMost),
	"--socket-timeout", "15", "--no-warnings", "--no-progress", "--color", "never", "--",
}

// ytdlpRead asks the program at path about the page at address.
func ytdlpRead(path string) func(context.Context, string) (pagelink.Extract, error) {
	return func(ctx context.Context, address string) (pagelink.Extract, error) {
		cmd := exec.CommandContext(ctx, path, append(ytdlpArgs[:len(ytdlpArgs):len(ytdlpArgs)], address)...) //nolint:gosec // an http address after the --, and no shell
		printed, said := &boundedBuffer{most: pagePrintedMost}, &boundedBuffer{most: 64 << 10}
		cmd.Stdout, cmd.Stderr = printed, said
		cmd.WaitDelay = 2 * time.Second
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				return pagelink.Extract{}, pageRefusalError(mediaaddress.RefusalSilent)
			}
			log.Printf("--page-links: yt-dlp: %s", strings.TrimSpace(said.String()))
			return pagelink.Extract{}, pageRefusalOf(said.String())
		}
		x, err := pagelink.ExtractRead(printed.Bytes())
		if err != nil {
			log.Printf("--page-links: %v", err)
			return pagelink.Extract{}, pageRefusalError(mediaaddress.RefusalPageFailed)
		}
		return x, nil
	}
}

// boundedBuffer keeps the first most bytes written to it.
type boundedBuffer struct {
	bytes.Buffer
	most int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if room := b.most - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// mountPageLinks serves the page links, if --page-links is on.
func mountPageLinks(r *gin.Engine, client *http.Client) error {
	if !pageLinks {
		return nil
	}
	path, err := exec.LookPath("yt-dlp")
	if err != nil {
		return fmt.Errorf("--page-links needs yt-dlp (https://github.com/yt-dlp/yt-dlp): %w", err)
	}
	pageLinksServe(r, client, newPageReader(ytdlpRead(path)))
	return nil
}

func pageLinksServe(r *gin.Engine, client *http.Client, pages *pageReader) {
	serve := func(answer func(*gin.Context, string) (int, string)) gin.HandlerFunc {
		return func(c *gin.Context) {
			if !relayAllowed(c.Request) {
				c.Status(http.StatusForbidden)
				return
			}
			c.Header("Cross-Origin-Resource-Policy", "same-origin")
			c.Header("X-Content-Type-Options", "nosniff")
			c.Header("Cache-Control", "no-store")
			code, why := http.StatusBadRequest, mediaaddress.RefusalAddress
			if address, trouble := mediaaddress.Read(c.Query("url")); trouble.None() {
				code, why = answer(c, address.String())
			}
			if why != "" {
				c.Header(mediaaddress.RelayRefusal, why)
				c.Status(code)
			}
		}
	}
	r.GET(pagelink.AboutPath, serve(func(c *gin.Context, address string) (int, string) {
		k, err := pages.page(c.Request.Context(), address)
		if err != nil {
			return http.StatusBadGateway, pageRefusalWord(err)
		}
		about := k.extract.About(address)
		if len(about.Tracks) == 0 {
			return http.StatusBadGateway, mediaaddress.RefusalPageEmpty
		}
		c.JSON(http.StatusOK, about)
		return 0, ""
	}))
	media := serve(func(c *gin.Context, address string) (int, string) {
		code, why := pageMediaServe(c, client, pages, address)
		if why == "403" || why == "404" || why == "410" { // its addresses may have run out
			code, why = pageMediaServe(c, client, pages, address)
		}
		return code, why
	})
	r.GET(pagelink.MediaPath, media)
	r.HEAD(pagelink.MediaPath, media)
}

func pageRefusalWord(err error) string {
	var refusal pageRefusalError
	switch {
	case errors.As(err, &refusal):
		return string(refusal)
	case errors.Is(err, pagelink.ErrOnlyHLS):
		return mediaaddress.RefusalPageHLS
	case errors.Is(err, pagelink.ErrNothing):
		return mediaaddress.RefusalPageEmpty
	}
	return mediaaddress.RefusalSilent
}

// pageMediaServe answers with the sound or the video of the page at address, as the
// relay does.
func pageMediaServe(c *gin.Context, client *http.Client, pages *pageReader, address string) (code int, why string) {
	k, err := pages.page(c.Request.Context(), address)
	if err != nil {
		return http.StatusBadGateway, pageRefusalWord(err)
	}
	stream, err := k.extract.Choose(c.Query("kind"), c.Query("hls") == "1")
	if err != nil {
		return http.StatusUnsupportedMediaType, pageRefusalWord(err)
	}
	if stream.Sound.URL != "" {
		c.Data(http.StatusOK, mediaaddress.TypeHLS, []byte(stream.Playlist()))
		return 0, ""
	}
	at, trouble := mediaaddress.Read(stream.At.URL)
	if !trouble.None() {
		return http.StatusBadGateway, mediaaddress.RefusalAddress
	}
	code, why = relayAddressServe(c, client, at, pageHeaders(stream.At.Headers))
	if why != "" {
		pages.forget(address, k)
	}
	return code, why
}

// pageHeaders are those of headers that a site is told: some give their media only
// to who seems to come from the page.
func pageHeaders(headers map[string]string) map[string]string {
	told := map[string]string{}
	for _, name := range []string{"User-Agent", "Referer"} {
		if v := headers[name]; v != "" {
			told[name] = v
		}
	}
	return told
}

// rackPages reads web pages for the Radio and the Video bay of a rack run here, with
// the same yt-dlp and the same limits.
type rackPages struct{ pages *pageReader }

// rackPagesOpen is that reader, nil without --page-links.
func rackPagesOpen() (*rackPages, error) {
	if !pageLinks {
		return nil, nil
	}
	path, err := exec.LookPath("yt-dlp")
	if err != nil {
		return nil, fmt.Errorf("--page-links needs yt-dlp (https://github.com/yt-dlp/yt-dlp): %w", err)
	}
	return &rackPages{newPageReader(ytdlpRead(path))}, nil
}

// media is what of the page at address to play.
func (p *rackPages) media(ctx context.Context, address string, picture bool) (stationplay.PageMedia, error) {
	k, err := p.pages.page(ctx, address)
	kind := pagelink.KindSound
	if picture {
		kind = pagelink.KindVideo
	}
	var c pagelink.Choice
	if err == nil {
		c, err = k.extract.Choose(kind, true)
	}
	if err != nil {
		return stationplay.PageMedia{}, pageRefusalSaid(err)
	}
	return stationplay.PageMedia{Address: c.At.URL, Sound: c.Sound.URL, Headers: pageHeaders(c.At.Headers)}, nil
}

// tracks are those on the page at address.
func (p *rackPages) tracks(ctx context.Context, address string) ([]rackhost.StationTrack, error) {
	k, err := p.pages.page(ctx, address)
	if err != nil {
		return nil, pageRefusalSaid(err)
	}
	about := k.extract.About(address)
	if len(about.Tracks) == 0 {
		return nil, pageRefusalSaid(pagelink.ErrNothing)
	}
	out := make([]rackhost.StationTrack, len(about.Tracks))
	for i, t := range about.Tracks {
		out[i] = rackhost.StationTrack{Title: t.Title, Address: t.URL}
	}
	return out, nil
}

// pageRefusalSaid is err in the words of the status line.
func pageRefusalSaid(err error) error {
	return errors.New(mediaaddress.Refused(pageRefusalWord(err)).Short)
}
