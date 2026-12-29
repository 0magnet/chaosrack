//go:build !js

package stationplay

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
)

// feed is a server on this machine, for ffmpeg alone, that gives it what a station's
// sites give. ffmpeg itself then connects nowhere else: the feed's client says
// where a stream, a playlist or a redirect may lead.
type feed struct {
	client  *http.Client
	picture bool
	server  *http.Server
	base    string // its address with the word that lets one in
	stop    context.CancelFunc
	ctx     context.Context

	// at is what the station's address led to, hls whether that is a playlist, and
	// held the answer that said so, for ffmpeg's first request.
	at     mediaaddress.Address
	hls    bool
	finite bool // it is a file, or a list with an end
	// master is the playlist a web page's picture and sound make, if it had them
	// apart, and headers what its sites are told besides.
	master  func(relayed func(string) string) string
	headers map[string]string
	mu      sync.Mutex
	held    *http.Response
	// title is what the stream last said it plays, and why the last thing refused.
	title string
	why   string
}

const (
	// feedStall is how long a site may leave a stream waiting for its next bytes.
	feedStall = 12 * time.Second
	// listMost is the longest playlist read, listsMost how many lead to one another,
	// and keyMost the longest key.
	listMost  = 4 << 20
	listsMost = 3
	keyMost   = 1 << 10
)

// refusalError is why a station's address gives nothing to play, a word of
// mediaaddress.RelayRefusal.
type refusalError string

func (r refusalError) Error() string {
	switch string(r) {
	case mediaaddress.RefusalPage:
		return "a web page: start with --page-links"
	case mediaaddress.RefusalPageFailed:
		return "the page could not be read"
	case mediaaddress.RefusalEncrypted:
		return "copy protected: it plays on its site"
	case mediaaddress.RefusalList:
		return "a playlist with no address in it"
	case mediaaddress.RefusalMachine:
		return "it is on this machine, which is not asked"
	}
	return mediaaddress.Refused(string(r)).Short
}

// feedOpen asks for address, follows the lists it leads to, and serves what it is.
func feedOpen(ctx context.Context, p *Player, address string, picture bool) (*feed, error) {
	ctx, stop := context.WithCancel(ctx)
	f := &feed{client: p.client, picture: picture, ctx: ctx, stop: stop}
	at, trouble := mediaaddress.Read(address)
	paged := trouble.None() && at.Page()
	var err error = refusalError(mediaaddress.RefusalPage)
	if !paged {
		err = f.follow(address)
	}
	if errors.Is(err, refusalError(mediaaddress.RefusalPage)) && p.Pages != nil {
		err = f.pageOpen(p.Pages, at)
	}
	if err != nil {
		f.close()
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		f.close()
		return nil, err
	}
	f.base = "http://" + listener.Addr().String() + "/" + rand.Text() + "/"
	f.server = &http.Server{Handler: f, ReadHeaderTimeout: 10 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	go f.server.Serve(listener) //nolint:errcheck // it ends with the feed
	return f, nil
}

func (f *feed) close() {
	f.stop()
	if f.server != nil {
		f.server.Close() //nolint:errcheck,gosec // nobody else reads from it
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.held != nil {
		f.held.Body.Close() //nolint:errcheck,gosec // read only
		f.held = nil
	}
}

// start is the address ffmpeg is given: nothing of the station is in it, as the
// arguments of a program are there for every user of the machine to see.
func (f *feed) start() string { return f.base + "start" }

// pageOpen has pages find what is on the page at at, and follows that.
func (f *feed) pageOpen(pages PageReader, at mediaaddress.Address) error {
	media, err := pages(f.ctx, at.String(), f.picture)
	if err != nil {
		return err
	}
	f.headers = media.Headers
	if media.Sound != "" {
		f.at, f.hls = at, true
		f.master = func(relayed func(string) string) string {
			return "#EXTM3U\n" + `#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="a",NAME="a",DEFAULT=YES,AUTOSELECT=YES,URI="` + relayed(media.Sound) + "\"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1,AUDIO=\"a\"\n" + relayed(media.Address) + "\n"
		}
		return nil
	}
	return f.follow(media.Address)
}

// follow finds out what address is.
func (f *feed) follow(address string) error {
	for range listsMost {
		at, trouble := mediaaddress.Read(address)
		if !trouble.None() {
			return errors.New(trouble.Short)
		}
		resp, cancel, err := f.ask(f.ctx, at, "")
		if err != nil {
			return err
		}
		f.at = at
		kind, why := mediarelay.Type(resp)
		listed := kind == mediaaddress.TypeHLS || why == mediaaddress.RefusalList
		if why != "" && !listed {
			resp.Body.Close() //nolint:errcheck,gosec // read only
			cancel()
			return refusalError(why)
		}
		if !listed {
			f.held, f.finite = resp, resp.ContentLength > 0
			return nil
		}
		text, err := listRead(resp)
		cancel()
		if err != nil {
			return err
		}
		if hlsPlaylist(text) {
			f.hls = true
			return nil
		}
		if address = listFirst(text, resp.Request.URL); address == "" {
			return refusalError(mediaaddress.RefusalList)
		}
	}
	return refusalError(mediaaddress.RefusalRound)
}

// ask requests at from its site. The answer's body ends when it brings nothing for
// feedStall, and cancel ends it before.
func (f *feed) ask(ctx context.Context, at mediaaddress.Address, stretch string) (*http.Response, context.CancelFunc, error) {
	ctx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at.String(), http.NoBody) //nolint:gosec // the client connects to no address of this machine
	if err != nil {
		cancel()
		return nil, nil, refusalError(mediaaddress.RefusalAddress)
	}
	req.Header.Set("User-Agent", "chaosrack")
	req.Header.Set("Icy-MetaData", "1") // titles, where it has them
	for name, value := range f.headers {
		req.Header.Set(name, value)
	}
	if stretch != "" {
		req.Header.Set("Range", stretch)
	}
	resp, err := f.client.Do(req) //nolint:gosec // the client connects to no address of this machine
	if err != nil {
		cancel()
		return nil, nil, refusalError(mediarelay.ErrorWord(err))
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		resp.Body.Close() //nolint:errcheck,gosec // read only
		cancel()
		return nil, nil, refusalError(strconv.Itoa(resp.StatusCode))
	}
	resp.Body = &stallBody{body: resp.Body, cancel: cancel}
	if every, err := strconv.Atoi(resp.Header.Get("Icy-Metaint")); err == nil && every > 0 {
		resp.Body = &titledBody{titled{from: resp.Body, every: every, left: every, told: f.titleSet}, resp.Body}
	}
	return resp, cancel, nil
}

type titledBody struct {
	titled
	io.Closer
}

// stallBody is a body whose request ends when a read of it takes feedStall.
type stallBody struct {
	body   io.ReadCloser
	cancel context.CancelFunc
}

func (s *stallBody) Read(p []byte) (int, error) {
	defer time.AfterFunc(feedStall, s.cancel).Stop()
	return s.body.Read(p)
}

func (s *stallBody) Close() error {
	s.cancel()
	return s.body.Close()
}

func (f *feed) titleSet(title string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.title = title
}

// told is the title of what it plays, and what was last refused.
func (f *feed) told() (title, why string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.title, f.why
}

// ends reports whether what it gives has an end.
func (f *feed) ends() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.finite
}

func listRead(resp *http.Response) (string, error) {
	defer resp.Body.Close() //nolint:errcheck // read only
	text, err := io.ReadAll(io.LimitReader(resp.Body, listMost+1))
	if err != nil || len(text) > listMost {
		return "", refusalError(mediaaddress.RefusalSilent)
	}
	return strings.TrimPrefix(string(text), "\ufeff"), nil
}

// ServeHTTP gives ffmpeg the start, or the list, the part or the key at url.
func (f *feed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	word, what, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if !strings.HasSuffix(f.base, "/"+word+"/") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	at := f.at
	if what != "start" {
		var trouble mediaaddress.Trouble
		if at, trouble = mediaaddress.Read(r.URL.Query().Get("url")); !trouble.None() {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	var err error
	switch {
	case what == "list", what == "start" && f.hls:
		err = f.listServe(w, r, at)
	case what == "key":
		err = f.keyServe(w, r, at)
	default:
		err = f.partServe(w, r, at, what == "start")
	}
	if err != nil {
		var refusal refusalError
		if errors.As(err, &refusal) && r.Context().Err() == nil {
			f.mu.Lock()
			f.why = refusal.Error()
			f.mu.Unlock()
		}
		w.WriteHeader(http.StatusBadGateway)
	}
}

// relayed makes the address that ffmpeg asks the feed for what at address by.
func (f *feed) relayed(what string) func(address string) string {
	return func(address string) string { return f.base + what + "?url=" + url.QueryEscape(address) }
}

func (f *feed) listServe(w http.ResponseWriter, r *http.Request, at mediaaddress.Address) error {
	if f.master != nil && at.String() == f.at.String() {
		w.Header().Set("Content-Type", mediaaddress.TypeHLS)
		_, err := io.WriteString(w, f.master(f.relayed("list")))
		return err
	}
	resp, cancel, err := f.ask(r.Context(), at, "")
	if err != nil {
		return err
	}
	defer cancel()
	text, err := listRead(resp)
	if err != nil {
		return err
	}
	if !hlsPlaylist(text) {
		return refusalError(mediaaddress.RefusalKind)
	}
	if strings.Contains(text, "#EXT-X-STREAM-INF:") {
		text = masterTrimmed(text, resp.Request.URL, f.picture, f.relayed("list"))
	} else if text, err = mediaRelayed(text, resp.Request.URL, f.relayed("part"), f.relayed("key")); err != nil {
		return refusalError(mediaaddress.RefusalEncrypted)
	}
	if strings.Contains(text, "#EXT-X-ENDLIST") {
		f.mu.Lock()
		f.finite = true
		f.mu.Unlock()
	}
	w.Header().Set("Content-Type", mediaaddress.TypeHLS)
	_, err = io.WriteString(w, text)
	return err
}

func (f *feed) keyServe(w http.ResponseWriter, r *http.Request, at mediaaddress.Address) error {
	resp, cancel, err := f.ask(r.Context(), at, "")
	if err != nil {
		return err
	}
	defer cancel()
	defer resp.Body.Close() //nolint:errcheck // read only
	key, err := io.ReadAll(io.LimitReader(resp.Body, keyMost))
	if err != nil {
		return refusalError(mediaaddress.RefusalSilent)
	}
	_, err = w.Write(key)
	return err
}

// partServe passes on what is at at as it comes, or the answer held if it is first
// asked for the start.
func (f *feed) partServe(w http.ResponseWriter, r *http.Request, at mediaaddress.Address, start bool) error {
	stretch := r.Header.Get("Range")
	if stretch == "bytes=0-" {
		stretch = ""
	}
	var resp *http.Response
	if start && stretch == "" {
		f.mu.Lock()
		resp, f.held = f.held, nil
		f.mu.Unlock()
	}
	if resp == nil {
		var cancel context.CancelFunc
		var err error
		if resp, cancel, err = f.ask(r.Context(), at, stretch); err != nil {
			return err
		}
		defer cancel()
	}
	defer resp.Body.Close() //nolint:errcheck // read only
	if mediaaddress.PageType(mediaaddress.TypeOf(resp.Header.Get("Content-Type"))) {
		return refusalError(mediaaddress.RefusalPage)
	}
	for _, name := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(name); v != "" && !(name == "Content-Length" && resp.Header.Get("Icy-Metaint") != "") {
			w.Header().Set(name, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.CopyBuffer(flushWriter{w, http.NewResponseController(w)}, resp.Body, make([]byte, 16<<10)) //nolint:errcheck,gosec // either end going away ends it
	return nil
}

// flushWriter sends each write at once: a slow stream fills no buffer for long.
type flushWriter struct {
	to    io.Writer
	flush *http.ResponseController
}

func (w flushWriter) Write(p []byte) (int, error) {
	n, err := w.to.Write(p)
	if err == nil {
		err = w.flush.Flush()
	}
	return n, err
}
