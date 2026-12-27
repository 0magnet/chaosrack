//go:build !js

package server

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/pairing"
)

// The folders the operator gives the page of this machine alone: --music and
// --videos.

// ownFolderAllowed reports whether a request may read a folder: one from this
// machine, by one of its names, and no other site's. A page's GET carries no
// Origin, so the name and Sec-Fetch-Site are what tell another site's.
func ownFolderAllowed(r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	return pairing.Loopback(r.RemoteAddr) && trustedPageHost(r) && browserOK(r) &&
		(site == "" || site == "same-origin" || site == "none")
}

// ownFolderOffered reports whether the page asked for by r may be told of one.
func ownFolderOffered(r *http.Request) bool {
	return pairing.Loopback(r.RemoteAddr) && trustedPageHost(r)
}

// ownFolderFiles are the files of a songdeck.Folder, or of songdeck.Folders.
type ownFolderFiles interface {
	Files() ([]string, error)
	Open(name string) (*os.File, fs.FileInfo, error)
}

// ownFolderMount serves folder at path: what listed makes of its files' names
// there, and each file under it as typeOf says.
func ownFolderMount(r *gin.Engine, path string, folder ownFolderFiles, typeOf func(string) string, listed func(names []string) any) {
	serve := func(c *gin.Context) {
		if !ownFolderAllowed(c.Request) {
			c.Status(http.StatusForbidden)
			return
		}
		c.Header("Cross-Origin-Resource-Policy", "same-origin")
		c.Header("X-Content-Type-Options", "nosniff")
		if name := strings.TrimPrefix(c.Param("name"), "/"); name != "" {
			ownFileServe(c, folder, name, typeOf(name))
			return
		}
		names, err := folder.Files()
		if err != nil { // the rest is listed all the same
			log.Printf("%s: %v", path, err)
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, listed(names))
	}
	r.GET(path+"*name", serve)
	r.HEAD(path+"*name", serve)
}

// ownFileServe answers with file name of folder, or the stretch of it asked for,
// which is how a browser seeks.
func ownFileServe(c *gin.Context, folder ownFolderFiles, name, mediaType string) {
	file, info, err := folder.Open(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close() //nolint:errcheck // read only
	c.Header("Content-Type", mediaType)
	c.Header("Cache-Control", "private, no-cache")
	http.ServeContent(c.Writer, c.Request, "", info.ModTime(), file)
}
