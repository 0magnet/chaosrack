//go:build !js

package audiows

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"github.com/0magnet/chaosrack/pkg/audiocap"
)

// A page that asks /ws for two channels gets two: it splits the stream into
// left and right whatever comes, so mono would play as half of each.
func TestThePageGetsTheChannelsItAsksFor(t *testing.T) {
	asked := make(chan int, 1)
	srv := httptest.NewServer(wsServer(func(o audiocap.Options, _ *websocket.Conn) { asked <- o.Channels }))
	defer srv.Close()
	for query, want := range map[string]int{"?ch=2": 2, "": 0} {
		c, err := websocket.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws"+query, "", srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-asked:
			if got != want {
				t.Errorf("/ws%s captures %d channels, want %d", query, got, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the capture was not asked for")
		}
		_ = c.Close() //nolint:errcheck // the test is over with it
	}
}
