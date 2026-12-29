//go:build !js

package server

import (
	"bytes"
	"compress/gzip"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/assets/giowasm"
)

// gioPageURL is where the native window built for a browser is served, here
// and on the site.
const gioPageURL = "/gio/"

// gioPageDir is --gio-page, the folder `make gio-wasm` made.
var gioPageDir string

// gioPageFirst has the window at / too, as chaosrack gio serve does. The
// standard page is at /go/ then.
var gioPageFirst bool

// pagePrefix goes before the standard page's own /, so its links open it
// whichever page is first.
func pagePrefix() string {
	if gioPageFirst {
		return "/go"
	}
	return ""
}

// GioServe is chaosrack gio serve: serve, with the window at /.
func GioServe() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "serve this window to a browser, with the standard page beside it",
		Long: `Serve this window, built for a browser, as chaosrack serve does the page, and
with the same flags. Open it at:

  /           the window (docs/gio-wasm.md)
  /go/        the standard page
  /tinygo/, /canvas/ and /hybrid/ as in chaosrack serve

The window is in this program when make gio-wasm-embed ran before it was
built. --gio-page serves another build of it from a folder.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			gioPageFirst = true
			defer func() { gioPageFirst = false }() // a window runs serve after it
			return runCmd.RunE(cmd, args)
		},
	}
	cmd.Flags().AddFlagSet(runCmd.Flags())
	return cmd
}

// gioPageFile is a file of the window's page: its type, and this program's copy
// of it, gzipped or not.
type gioPageFile struct {
	contentType string
	carried     []byte
	gzipped     bool
}

// gioPageFiles are what is served of the folder: nothing else in it is.
func gioPageFiles() map[string]gioPageFile {
	return map[string]gioPageFile{
		"index.html":         {"text/html; charset=utf-8", giowasm.Index, false},
		"wasm_exec.js":       {"application/javascript", giowasm.WasmExec, false},
		"chaosrack-gio.wasm": {"application/wasm", giowasm.WasmGz, true},
	}
}

// mountGioPage serves the window at gioPageURL, and at / when first is set, from
// dir or else from files, this program's own.
func mountGioPage(r *gin.Engine, dir string, files map[string]gioPageFile, first bool) {
	serve := func(name string) gin.HandlerFunc {
		file := files[name]
		return func(c *gin.Context) {
			switch {
			case dir != "":
				f := filepath.Join(dir, name)
				if s, err := os.Stat(f); err != nil || s.IsDir() {
					gioPageAbsent(c, "There is no "+name+" in "+dir+", the folder given with --gio-page.")
					return
				}
				c.Header("Content-Type", file.contentType)
				c.Header("Cache-Control", "no-cache") // asks each time, so a new build is seen
				// ServeFile would send a path ending in index.html to its folder.
				if name == "index.html" {
					page, err := os.ReadFile(f) //nolint:gosec // in the folder the user named
					if err != nil {
						gioPageAbsent(c, err.Error())
						return
					}
					serveAsset(c, file.contentType, page)
					return
				}
				http.ServeFile(c.Writer, c.Request, f)
			case len(file.carried) == 0:
				gioPageAbsent(c, "This program was built without it.")
			case file.gzipped:
				serveAssetGz(c, file.contentType, file.carried)
			default:
				serveAsset(c, file.contentType, file.carried)
			}
		}
	}
	at := []string{gioPageURL}
	if first {
		at = append(at, "/")
	}
	for _, url := range at {
		r.GET(url, serve("index.html"))
		for name := range files {
			r.GET(url+name, serve(name))
		}
	}
}

// serveAssetGz is serveAsset for a file this program holds gzipped: as it is to
// a browser that takes gzip, and unpacked to anything else.
func serveAssetGz(c *gin.Context, contentType string, gz []byte) {
	c.Header("Vary", "Accept-Encoding")
	if strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
		c.Header("Content-Encoding", "gzip")
		serveAsset(c, contentType, gz)
		return
	}
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		c.String(http.StatusInternalServerError, "%s", err.Error())
		return
	}
	plain, err := io.ReadAll(z)
	if err != nil {
		c.String(http.StatusInternalServerError, "%s", err.Error())
		return
	}
	serveAsset(c, contentType, plain)
}

func gioPageAbsent(c *gin.Context, why string) {
	c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html lang="en"><meta charset="utf-8"><title>chaosrack: no window here yet</title>
<body style="background:#101215;color:#d2d6dc;font:15px/1.6 monospace;max-width:46em;margin:3em auto;padding:0 1em">
<h1 style="font-size:18px">The native window, in a browser</h1>
<p>`+html.EscapeString(why)+` It is 64 MB (16 MB compressed), so only the build with the gio tag carries it, and that one only if it was made first. Any build serves it from a folder. In a checkout of chaosrack:</p>
<pre>make gio-wasm GIOWASM=/some/folder
chaosrack serve --gio-page /some/folder</pre>
<p>Or have it in the program:</p>
<pre>make gio-wasm-embed
go build -tags gio .
./chaosrack gio serve</pre>
<p>The newest one is on <a style="color:#7fb4ff" href="https://chaosrack.magnetosphere.net/gio/">the site</a>. The rack as a page is <a style="color:#7fb4ff" href="/go/">here</a>.</p>
`))
}
