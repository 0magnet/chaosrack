//go:build linux

// Package scripts tests the shell of the rolling release against a fake gh
// and git, with a directory for the release.
package scripts

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	oldest = "1111111111111111111111111111111111111111"
	before = "2222222222222222222222222222222222222222"
	newest = "3333333333333333333333333333333333333333"

	macArm   = "chaosrack-gio-darwin-arm64.tar.gz"
	macIntel = "chaosrack-gio-darwin-amd64.tar.gz"
	linux    = "chaosrack-gio-linux-amd64.tar.gz"
)

// ghFake keeps the release in $REL: its files under assets, its text in notes.
// jobs answers with the next of $REL/jobs.1, jobs.2 and so on.
const ghFake = `#!/bin/sh
set -eu
echo "gh $*" >> "$REL/log"
case "$1 $2" in
"release view") [ -e "$REL/notes" ] || exit 1; [ $# -lt 4 ] || cat "$REL/notes" ;;
"release edit" | "release create")
  while [ "$1" != --notes ]; do shift; done; printf '%s\n' "$2" > "$REL/notes" ;;
"release delete-asset") rm "$REL/assets/$4" ;;
"release upload") shift 3; for f in "$@"; do [ "$f" = --clobber ] || cp "$f" "$REL/assets/"; done ;;
"release download") mkdir -p "$7"; cp "$REL/assets/$5" "$7/" ;;
"api --paginate")
  n=$(($(cat "$REL/polls" 2>/dev/null || echo 0) + 1)); echo $n > "$REL/polls"
  jq -r "$5" "$REL/jobs.$n" ;;
"api repos/me/rack/releases/tags/rolling")
  for f in "$REL"/assets/*; do
    [ -e "$f" ] || continue
    d="sha256:$(sha256sum "$f" | cut -d' ' -f1)"; [ -z "${NODIGEST:-}" ] || d=none
    echo "${f##*/} $d"
  done ;;
*) echo "gh fake: $*" >&2; exit 9 ;;
esac
`

type release struct {
	t    *testing.T
	dir  string // the release, the fakes and the build's dist
	envs []string
}

func newRelease(t *testing.T) release {
	t.Helper()
	for _, bin := range []string{"jq", "sha256sum"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(err)
		}
	}
	r := release{t: t, dir: t.TempDir()}
	for name, text := range map[string]string{"bin/gh": ghFake, "bin/git": "#!/bin/sh\necho \"git $*\" >> \"$REL/log\"\n"} {
		r.write(name, text)
		if err := os.Chmod(filepath.Join(r.dir, name), 0o700); err != nil { //nolint:gosec // a script to run
			t.Fatal(err)
		}
	}
	return r
}

func (r release) write(name, text string) {
	r.t.Helper()
	p := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r release) read(name string) string {
	r.t.Helper()
	b, err := os.ReadFile(filepath.Join(r.dir, name)) //nolint:gosec // under the test's own directory
	if err != nil {
		r.t.Error(err)
	}
	return string(b)
}

// run runs a script of this directory where dist is, and is what it printed.
func (r release) run(script string, args ...string) (string, error) {
	r.t.Helper()
	at, err := filepath.Abs(script)
	if err != nil {
		r.t.Fatal(err)
	}
	if _, err := os.Stat(at); err != nil { // and go test's cache learns of it
		r.t.Fatal(err)
	}
	c := exec.Command("sh", append([]string{at}, args...)...) //nolint:gosec // our own script
	c.Dir = r.dir
	c.Env = append(os.Environ(), "REL="+r.dir, "RELEASE_POLL_SECONDS=0", "PATH="+filepath.Join(r.dir, "bin")+":"+os.Getenv("PATH"))
	c.Env = append(c.Env, r.envs...)
	var errs strings.Builder
	c.Stderr = &errs
	out, err := c.Output()
	r.t.Logf("%s %v: %v\n%s%s", script, args, err, out, errs.String())
	return string(out), err
}

// build puts files in dist, each saying the commit it is from.
func (r release) build(sha string, files ...string) {
	r.t.Helper()
	if err := os.RemoveAll(filepath.Join(r.dir, "dist")); err != nil {
		r.t.Fatal(err)
	}
	for _, f := range files {
		r.write("dist/"+f, f+" "+sha)
	}
}

// holds checks that the release has just these files, from these commits, and
// checksums that are right for every one of them.
func (r release) holds(files map[string]string) {
	r.t.Helper()
	es, err := os.ReadDir(filepath.Join(r.dir, "assets"))
	if err != nil {
		r.t.Fatal(err)
	}
	if len(es) != len(files)+1 {
		r.t.Errorf("the release has %v, want %v and the checksums", es, files)
	}
	sums := r.read("assets/checksums.txt")
	if n := strings.Count(sums, "\n"); n != len(files) {
		r.t.Errorf("%d checksums for %d files:\n%s", n, len(files), sums)
	}
	for f, sha := range files {
		b := r.read("assets/" + f)
		if b != f+" "+sha {
			r.t.Errorf("%s is %q, want the one from %s", f, b, sha)
		}
		if want := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(b)), f); !strings.Contains(sums, want) {
			r.t.Errorf("the checksums lack %q:\n%s", want, sums)
		}
	}
}

func (r release) publish(sha string, missing ...string) {
	r.t.Helper()
	if _, err := r.run("release-publish.sh", append([]string{"me/rack", sha}, missing...)...); err != nil {
		r.t.Fatal(err)
	}
}

// A release with no macOS machine free keeps the macOS files it has and says
// which commit they are from, however many releases ago that was, until a
// build brings new ones.
func TestReleaseKeepsTheMacOSFilesOfAnEarlierCommit(t *testing.T) {
	for _, digest := range []string{"NODIGEST=", "NODIGEST=1"} {
		t.Run(digest, func(t *testing.T) {
			r := newRelease(t)
			r.envs = []string{digest}
			r.write("assets/gone.zip", "an asset no longer built")
			r.write("notes", "Built from main at "+oldest+". Each push to main replaces these files.\n")

			r.build(oldest, linux, macArm, macIntel)
			r.publish(oldest)
			r.holds(map[string]string{linux: oldest, macArm: oldest, macIntel: oldest})
			if n := r.read("notes"); strings.Contains(n, " is from ") {
				t.Errorf("all is from one commit, but the text says:\n%s", n)
			}

			r.build(before, linux, macIntel)
			r.publish(before, "arm64")
			r.holds(map[string]string{linux: before, macArm: oldest, macIntel: before})

			r.build(newest, linux)
			r.publish(newest, "arm64", "amd64")
			r.holds(map[string]string{linux: newest, macArm: oldest, macIntel: before})
			n := r.read("notes")
			for _, want := range []string{"Built from main at " + newest, macArm + " is from " + oldest, macIntel + " is from " + before} {
				if !strings.Contains(n, want) {
					t.Errorf("the text lacks %q:\n%s", want, n)
				}
			}

			// A machine came free after all: the macOS file alone is replaced.
			r.write("log", "")
			r.build(newest, linux, macArm)
			r.publish(newest, "amd64")
			r.holds(map[string]string{linux: newest, macArm: newest, macIntel: before})
			if n := r.read("notes"); strings.Contains(n, macArm+" is from") || !strings.Contains(n, macIntel+" is from "+before) {
				t.Errorf("the text after a late macOS file:\n%s", n)
			}
			if log := r.read("log"); digest == "NODIGEST=" && strings.Contains(log, "dist/"+linux) {
				t.Errorf("a file already there was uploaded again:\n%s", log)
			}
		})
	}
}

// The first release of all, with no macOS file to keep.
func TestReleaseWithNoMacOSFileToKeep(t *testing.T) {
	r := newRelease(t)
	if err := os.Mkdir(filepath.Join(r.dir, "assets"), 0o700); err != nil {
		t.Fatal(err)
	}
	r.build(newest, linux)
	r.publish(newest, "arm64", "amd64")
	r.holds(map[string]string{linux: newest})
}

// macOS builds as GitHub's API gives them.
const (
	macQueued  = `{"name":"macos %s","status":"queued","conclusion":null,"runner_id":0}`
	macRunning = `{"name":"macos %s","status":"in_progress","conclusion":null,"runner_id":7}`
	macDone    = `{"name":"macos %s","status":"completed","conclusion":"success","runner_id":7}`
	macFailed  = `{"name":"macos %s","status":"completed","conclusion":"failure","runner_id":7}`
	macUntaken = `{"name":"macos %s","status":"completed","conclusion":"cancelled","runner_id":0}` //nolint:misspell // GitHub's spelling
)

func TestReleaseMacOSBuildsStanding(t *testing.T) {
	for _, c := range []struct {
		name  string
		polls [][2]string // arm64, amd64
		want  string
		fails bool
	}{
		{"both done", [][2]string{{macDone, macDone}}, "", false},
		{"no machine yet", [][2]string{{macQueued, macDone}}, "arm64", false},
		{"no machine ever", [][2]string{{macUntaken, macUntaken}}, "arm64 amd64", false},
		{"one at work is waited for", [][2]string{{macQueued, macRunning}, {macQueued, macDone}}, "arm64", false},
		{"one at work fails", [][2]string{{macQueued, macRunning}, {macQueued, macFailed}}, "", true},
		{"one failed", [][2]string{{macFailed, macRunning}}, "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRelease(t)
			for i, p := range c.polls {
				r.write(fmt.Sprintf("jobs.%d", i+1), fmt.Sprintf(`{"jobs":[{"name":"pure","status":"completed","conclusion":"success"},`+p[0]+`,`+p[1]+`]}`, "arm64", "amd64"))
			}
			out, err := r.run("release-macos.sh", "me/rack", "5")
			if (err != nil) != c.fails || !c.fails && strings.TrimSpace(out) != c.want {
				t.Errorf("missing %q, %v; want %q, failing %v", out, err, c.want, c.fails)
			}
			if polls := strings.TrimSpace(r.read("polls")); polls != fmt.Sprint(len(c.polls)) {
				t.Errorf("asked %s times, want %d", polls, len(c.polls))
			}
		})
	}
}
