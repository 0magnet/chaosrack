package rackmcp

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMIDIBytesTakesDataPathOrURL(t *testing.T) {
	want := []byte("MThd fake")
	file := filepath.Join(t.TempDir(), "song.mid")
	if err := os.WriteFile(file, want, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write(want); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	for _, c := range []struct {
		a    MIDIPlayArgs
		name string
	}{
		{MIDIPlayArgs{Data: base64.StdEncoding.EncodeToString(want)}, "agent.mid"},
		{MIDIPlayArgs{Path: file}, "song.mid"},
		{MIDIPlayArgs{URL: srv.URL + "/tunes/rag.mid"}, "rag.mid"},
	} {
		b, name, err := midiBytes(ctx, c.a)
		if err != nil || string(b) != string(want) || name != c.name {
			t.Errorf("%+v: %q %q %v", c.a, b, name, err)
		}
	}
	for _, a := range []MIDIPlayArgs{{}, {Data: "eA==", Path: file}, {URL: "file:///etc/passwd"}} {
		if _, _, err := midiBytes(ctx, a); err == nil {
			t.Errorf("%+v was taken", a)
		}
	}
}
