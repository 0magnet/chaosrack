//go:build !js

package mediaaddress

import (
	"errors"
	"net/url"
	"testing"
)

func TestEveryAddressInAPlaylistGoesThroughTheRelay(t *testing.T) {
	from, err := url.Parse("https://a.example/tv/live.m3u8?k=1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := PlaylistRelayed("\ufeff#EXTM3U\r\n#EXT-X-VERSION:7\n#EXT-X-KEY:METHOD=NONE\n"+
		"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"a\",NAME=\"URI\",URI=\"en/a.m3u8\"\n#EXT-X-MAP:URI=\"init.mp4\",BYTERANGE=\"9@0\"\n"+
		"#EXTINF:4,a title https://b.example/\n\nseg 1.ts?x=1&y=2\n/abs.ts\n//c.example/2.ts\nhttps://b.example/3.ts\nfile:///etc/passwd\n# a note\n", from)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-KEY:METHOD=NONE\n" +
		"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"a\",NAME=\"URI\",URI=\"/relay?url=https%3A%2F%2Fa.example%2Ftv%2Fen%2Fa.m3u8\"\n" +
		"#EXT-X-MAP:URI=\"/relay?url=https%3A%2F%2Fa.example%2Ftv%2Finit.mp4\",BYTERANGE=\"9@0\"\n" +
		"#EXTINF:4,a title https://b.example/\n\n/relay?url=https%3A%2F%2Fa.example%2Ftv%2Fseg%25201.ts%3Fx%3D1%26y%3D2\n" +
		"/relay?url=https%3A%2F%2Fa.example%2Fabs.ts\n/relay?url=https%3A%2F%2Fc.example%2F2.ts\n/relay?url=https%3A%2F%2Fb.example%2F3.ts\n" +
		"/relay?url=file%3A%2F%2F%2Fetc%2Fpasswd\n# a note\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestAPlaylistThatCannotBeRelayedIsRefused(t *testing.T) {
	from := &url.URL{Scheme: "https", Host: "a.example", Path: "/x.m3u8"}
	for text, want := range map[string]error{
		"#EXTM3U\n#EXTINF:-1,A station\nhttps://b.example/live\n": ErrPlaylistNotHLS,
		"<html>#EXTM3U #EXT-X-</html>":                            ErrPlaylistNotHLS,
		"":                                                        ErrPlaylistNotHLS,
		"#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-KEY:METHOD=AES-128,URI=\"k\"\n1.ts\n": ErrPlaylistEncrypted,
	} {
		if got, err := PlaylistRelayed(text, from); !errors.Is(err, want) || got != "" {
			t.Errorf("%q gave %q %v, want %v", text, got, err, want)
		}
	}
}
