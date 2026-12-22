//go:build !js

package uitool

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/shaderegl"
)

// What stands in for this machine in the pictures of the models that show a
// shell: a home with made-up files in it, and for the Host Terminal a script
// that prints a made-up session. Nothing of the machine the pictures are
// made on is run or shown.

// portraitFiles are the files of the made-up home.
var portraitFiles = map[string]string{
	"notes.txt":         "tune the fifth to 3:2\nfold the sphere at drive 6\n",
	"patches/drone.txt": "keys sine, takens tau 55\n",
	"songs/blue.txt":    "A minor, F, C, G\n",
}

// portraitSession is the made-up session the Host Terminal shows.
const portraitSession = `#!/bin/sh
p() { printf '\033[1;32mrack\033[0m:\033[1;34m~\033[0m$ '; sleep 0.4
  s=$1; while [ -n "$s" ]; do r=${s#?}; printf '%s' "${s%"$r"}"; s=$r; sleep 0.04; done; sleep 0.2; echo; }
p 'ls'
printf '\033[1;34mpatches\033[0m  \033[1;34msongs\033[0m  notes.txt\n'
p 'cat songs/blue.txt'
echo 'A minor, F, C, G'
p 'scope --colors'
for r in 0 1 2 3 4 5; do i=0; while [ $i -lt 36 ]; do
  printf '\033[48;5;%dm  ' $((16 + r * 36 + i)); i=$((i+1)); done; printf '\033[0m\n'; sleep 0.12; done
awk 'BEGIN { for (y = 6; y >= -6; y--) { s = ""; for (x = 0; x < 72; x++) {
  v = 6 * sin(x / 5.7) * cos(x / 31); s = s (int(v + 6.5) - 6 == y ? "\033[1;" 31 + int(x / 12) "m*\033[0m" : " ") }
  print s; system("sleep 0.08") } }'
printf '\033[1;32mrack\033[0m:\033[1;34m~\033[0m$ '
sleep 60
`

// portraitHome makes the made-up home and moves this process into it.
func portraitHome() error {
	dir, err := os.MkdirTemp("", "rack")
	if err != nil {
		return err
	}
	atExit = append(atExit, func() { _ = os.RemoveAll(dir) }) //nolint:errcheck // a temp dir
	for name, text := range portraitFiles {
		f := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(f), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			return err
		}
	}
	script := filepath.Join(dir, ".session")
	if err := os.WriteFile(script, []byte(portraitSession), 0o600); err != nil {
		return err
	}
	if err := os.Chmod(script, 0o700); err != nil { //nolint:gosec // it is run
		return err
	}
	if *portDir, err = filepath.Abs(*portDir); err != nil {
		return err
	}
	for k, v := range map[string]string{"HOME": dir, "SHELL": script, "USER": "rack", "LOGNAME": "rack", "HOSTNAME": "rack", "PWD": dir} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	return os.Chdir(dir)
}

// portraitShader has o draw shaders on the GPU, which needs the gio build.
func portraitShader(o *rackhost.Offline) error {
	p, err := shaderegl.PainterNew()
	if err != nil {
		return fmt.Errorf("%w (build with -tags gio)", err)
	}
	o.ShaderPaintSet(p.Canvas().Paint)
	return nil
}
