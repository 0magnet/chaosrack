//go:build !js

package server

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/pairing"
	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// musicDir is --music: a folder whose songs stand on the Radio's FILE band.
var musicDir string

// musicAllowed reports whether a request may read the folder: one from this
// machine, by one of its names, and no other site's. A page's GET carries no
// Origin, so the name and Sec-Fetch-Site are what tell another site's.
func musicAllowed(r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	return pairing.Loopback(r.RemoteAddr) && trustedPageHost(r) && browserOK(r) &&
		(site == "" || site == "same-origin" || site == "none")
}

// musicOffered reports whether the page asked for by r is told of the folder.
func musicOffered(r *http.Request) bool {
	return musicDir != "" && pairing.Loopback(r.RemoteAddr) && trustedPageHost(r)
}

// mountMusic serves the songs of --music, and their list, to this machine.
func mountMusic(r *gin.Engine) error {
	if musicDir == "" {
		return nil
	}
	folder, err := songdeck.FolderOpen(musicDir)
	if err != nil {
		return fmt.Errorf("--music: %w", err)
	}
	serve := func(c *gin.Context) {
		if !musicAllowed(c.Request) {
			c.Status(http.StatusForbidden)
			return
		}
		c.Header("Cross-Origin-Resource-Policy", "same-origin")
		c.Header("X-Content-Type-Options", "nosniff")
		if name := strings.TrimPrefix(c.Param("name"), "/"); name != "" {
			musicSongServe(c, folder, name)
			return
		}
		songs, err := folder.Songs()
		if err != nil {
			log.Printf("music: %v", err)
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, songdeck.Listing{Songs: songs})
	}
	r.GET(songdeck.ServedPath+"*name", serve)
	r.HEAD(songdeck.ServedPath+"*name", serve)
	return nil
}

// musicSongServe answers with song name of folder, or the stretch of it asked
// for, which is how a browser seeks.
func musicSongServe(c *gin.Context, folder *songdeck.Folder, name string) {
	file, info, err := folder.Open(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close() //nolint:errcheck // read only
	c.Header("Content-Type", songdeck.Type(name))
	c.Header("Cache-Control", "private, no-cache")
	http.ServeContent(c.Writer, c.Request, "", info.ModTime(), file)
}
