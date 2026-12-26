//go:build !js

package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// musicDir is --music: a folder whose songs stand on the Radio's FILE band.
var musicDir string

// musicOffered reports whether the page asked for by r is told of the folder.
func musicOffered(r *http.Request) bool { return musicDir != "" && ownFolderOffered(r) }

// mountMusic serves the songs of --music, and their list, to this machine.
func mountMusic(r *gin.Engine) error {
	if musicDir == "" {
		return nil
	}
	folder, err := songdeck.FolderOpen(musicDir)
	if err != nil {
		return fmt.Errorf("--music: %w", err)
	}
	ownFolderMount(r, songdeck.ServedPath, folder, songdeck.Type, func(names []string) any { return songdeck.Listing{Songs: names} })
	return nil
}
