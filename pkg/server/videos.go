//go:build !js

package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// videosDir is --videos: a folder whose videos and pictures stand on the Video bay's HOST
// band.
var videosDir string

// videosOffered reports whether the page asked for by r is told of the folder.
func videosOffered(r *http.Request) bool { return videosDir != "" && ownFolderOffered(r) }

// mountVideos serves the videos and pictures of --videos, and their list, to this machine.
func mountVideos(r *gin.Engine) error {
	if videosDir == "" {
		return nil
	}
	folder, err := videodeck.FolderOpen(videosDir)
	if err != nil {
		return fmt.Errorf("--videos: %w", err)
	}
	ownFolderMount(r, videodeck.ServedPath, folder, videodeck.Type, func(names []string) any { return videodeck.Listing{Videos: names} })
	return nil
}
