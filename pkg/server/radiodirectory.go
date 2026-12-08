//go:build !js

package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// radioDirectory relays the few directory requests the Radio module makes.
// The directory answers 502 or 503 on every mirror at once for 15 s and
// more at times, without CORS headers, which a page can only see as a failed
// fetch. A server can wait that out, and keeps each answer for every page
// it serves.
type radioDirectory struct {
	servers []string
	client  *http.Client
	retries []time.Duration
	now     func() time.Time

	mu   sync.Mutex
	kept map[string]radioAnswer
	// asking is the requests out to the directory, by key, each closed when
	// its answer is kept, so a second page asking the same waits for it.
	// slots holds at most four different ones out at once.
	asking map[string]chan struct{}
	slots  chan struct{}
}

// radioAnswer is a body from the directory and when it goes stale.
type radioAnswer struct {
	body  []byte
	until time.Time
}

// radioKeptMost is how many answers are kept at once. A search is a few tens
// of kilobytes, so this is a few megabytes at most.
const radioKeptMost = 400

func newRadioDirectory() *radioDirectory {
	return &radioDirectory{
		servers: radiobrowser.Servers,
		client:  &http.Client{Timeout: 20 * time.Second},
		retries: []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second},
		now:     time.Now,
		kept:    map[string]radioAnswer{},
		asking:  map[string]chan struct{}{},
		slots:   make(chan struct{}, 4),
	}
}

// radioKeepFor is how long an answer for path is kept: a day for the lists
// of countries and states and for a station looked up by its id (a link's
// station), ten minutes for a search, and 0 for any path the module does not
// ask for, which is refused.
func radioKeepFor(path string) time.Duration {
	switch {
	case path == "/json/countries", strings.HasPrefix(path, "/json/states/"), strings.HasPrefix(path, "/json/stations/byuuid/"):
		return 24 * time.Hour
	case path == "/json/stations/search":
		return 10 * time.Minute
	}
	return 0
}

// mountRadioDirectory serves the relay at radiobrowser.RelayPrefix.
func mountRadioDirectory(r *gin.Engine, d *radioDirectory) {
	r.GET(radiobrowser.RelayPrefix+"/*path", func(c *gin.Context) {
		c.Header(radiobrowser.RelayHeader, "1")
		path := c.Param("path")
		keep := radioKeepFor(path)
		if keep == 0 {
			c.String(http.StatusNotFound, "not a directory request the Radio module makes")
			return
		}
		key := path
		if q := c.Request.URL.RawQuery; q != "" {
			key += "?" + q
		}
		body, err := d.answer(c.Request.Context(), key, keep)
		if err != nil {
			c.String(http.StatusBadGateway, err.Error())
			return
		}
		c.Header("Cache-Control", fmt.Sprintf("max-age=%d", int(keep.Seconds())))
		c.Data(http.StatusOK, "application/json; charset=utf-8", body)
	})
}

// answer is the directory's body for key, kept or fetched. One request at a
// time goes out for a key, and those asking meanwhile wait for its answer.
func (d *radioDirectory) answer(ctx context.Context, key string, keep time.Duration) ([]byte, error) {
	for {
		d.mu.Lock()
		if a, ok := d.kept[key]; ok && d.now().Before(a.until) {
			d.mu.Unlock()
			return a.body, nil
		}
		out, waiting := d.asking[key]
		if !waiting {
			out = make(chan struct{})
			d.asking[key] = out
		}
		d.mu.Unlock()
		if !waiting {
			break
		}
		select {
		case <-out:
			// Answered, or failed: look again, and ask if it failed.
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	defer func() {
		d.mu.Lock()
		close(d.asking[key])
		delete(d.asking, key)
		d.mu.Unlock()
	}()
	select {
	case d.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-d.slots }()
	body, err := d.fetch(ctx, key)
	if err != nil {
		return nil, err
	}
	d.keep(key, body, keep)
	return body, nil
}

// keep stores body for key, first dropping what is stale, and everything if
// that is not enough room.
func (d *radioDirectory) keep(key string, body []byte, keep time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	if len(d.kept) >= radioKeptMost {
		for k, a := range d.kept {
			if !now.Before(a.until) {
				delete(d.kept, k)
			}
		}
		if len(d.kept) >= radioKeptMost {
			clear(d.kept)
		}
	}
	d.kept[key] = radioAnswer{body: body, until: now.Add(keep)}
}

// fetch asks each mirror in turn, and all of them again after each of
// d.retries, for key.
func (d *radioDirectory) fetch(ctx context.Context, key string) ([]byte, error) {
	err := fmt.Errorf("no directory server")
	for round := 0; round <= len(d.retries); round++ {
		if round > 0 {
			select {
			case <-time.After(d.retries[round-1]):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		for _, s := range d.servers {
			b, e := d.fetchFrom(ctx, s+key)
			if e == nil {
				return b, nil
			}
			err = e
		}
	}
	return nil, err
}

// fetchFrom is the body at u when it answers 200.
func (d *radioDirectory) fetchFrom(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, err
	}
	// The directory asks clients to name themselves.
	req.Header.Set("User-Agent", "chaosrack (+https://github.com/0magnet/chaosrack)")
	resp, err := d.client.Do(req) //nolint:gosec // a mirror of the directory, with an allowlisted path
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck // a read body's close has nothing to report
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", u, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
