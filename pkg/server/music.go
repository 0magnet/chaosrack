//go:build !js

package server

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/songdeck"
)

// musicDirs is --music: folders whose songs stand on the Radio's FILE band.
var musicDirs []string

// musicOffered reports whether the page asked for by r is told of the folders.
func musicOffered(r *http.Request) bool { return len(musicDirs) > 0 && ownFolderOffered(r) }

// mountMusic serves the songs of --music, and their list, to this machine, and
// writes to warnings which of the folders cannot be read now.
func mountMusic(r *gin.Engine, warnings io.Writer) error {
	musicDirs = slices.DeleteFunc(musicDirs, func(dir string) bool { return dir == "" })
	if len(musicDirs) == 0 {
		return nil
	}
	folders, err := songdeck.FoldersOf(musicDirs)
	if err != nil {
		return fmt.Errorf("--music: %w", err)
	}
	if _, err := folders.Files(); err != nil {
		musicWarn(warnings, err, "each time the page is loaded")
	}
	ownFolderMount(r, songdeck.ServedPath, folders, songdeck.Type, func(names []string) any { return songdeck.Listing{Songs: names} })
	return nil
}

// musicWarn writes what is wrong with folders of --music, and when they are
// looked for again.
func musicWarn(w io.Writer, err error, again string) {
	for line := range strings.Lines(err.Error()) {
		fmt.Fprintf(w, "warning: --music: %s; it is looked for again %s\n", strings.TrimSpace(line), again) //nolint:errcheck // a warning
	}
}
