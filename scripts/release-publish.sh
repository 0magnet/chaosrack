#!/bin/sh
# Publishes the files in dist/ as the rolling release of commit SHA.
#
# usage: release-publish.sh OWNER/REPO SHA ARCH...
#
# Each ARCH is a macOS architecture whose gio build is not in dist/ because
# GitHub had no runner for it. The file the release has for it already stays,
# with its checksum, and the release's text says which commit it is from.
set -eu
repo=$1 sha=$2
shift 2

old=$(mktemp -d)
trap 'rm -rf "$old"' EXIT
exists=
if gh release view rolling >/dev/null 2>&1; then
  exists=1
  gh release view rolling --json body --jq .body > "$old/notes"
  # Each asset's name, and its digest where GitHub gives one.
  gh api "repos/$repo/releases/tags/rolling" --jq '.assets[] | [.name, (.digest // "none")] | join(" ")' > "$old/assets"
else
  : > "$old/notes"
  : > "$old/assets"
fi

digest_of() { awk -v f="$1" '$1 == f { sub(/^sha256:/, "", $2); print $2 }' "$old/assets"; }

rm -f dist/checksums.txt
(cd dist && sha256sum -- *) > "$old/sums"

kept="" from=""
for arch in "$@"; do
  f=chaosrack-gio-darwin-$arch.tar.gz
  [ ! -e "dist/$f" ] || { echo "release-publish: $f is said to be missing, but is in dist" >&2; exit 1; }
  grep -q "^$f " "$old/assets" || { echo "$f: no build, and none in the release to keep"; continue; }
  sum=$(digest_of "$f")
  if [ "$sum" = none ]; then
    gh release download rolling -p "$f" -D "$old/kept"
    sum=$(sha256sum "$old/kept/$f" | cut -d' ' -f1)
  fi
  echo "$sum  $f" >> "$old/sums"
  # The commit the last text gives for the file itself, or else for them all.
  at=$(sed -n "s/^$f is from \([0-9a-f]\{40\}\).*/\1/p" "$old/notes" | head -1)
  [ -n "$at" ] || at=$(sed -n 's/^Built from main at \([0-9a-f]\{40\}\).*/\1/p' "$old/notes" | head -1)
  kept="$kept $f"
  if [ "$at" != "$sha" ]; then
    from="$from$f is from ${at:-an earlier commit}: GitHub had no macOS machine free to build it at this one.
"
  fi
  echo "$f: kept from ${at:-an earlier commit}"
done
sort -k2 "$old/sums" > dist/checksums.txt
cat dist/checksums.txt

[ -z "$from" ] || from="
$from"
notes="Built from main at $sha. Each push to main replaces these files.
$from
chaosrack-<os>-<arch> is the pure Go build. chaosrack-gio-<os>-<arch> is built with the gio tag and cgo: the same program plus chaosrack gio, the window drawn with Gio. Each archive holds one binary named chaosrack.

The macOS gio builds are built here but untested. There is no Windows gio build yet: the Gio terminal (progterm's gioterm) is unix only.

chaosrack-android.apk is the Android app (arm64, arm and x86_64, Android 8 and newer): chaosrack gio start in a window, with audio through AAudio. It was tried in the x86_64 emulator; phones are untested."

git tag -f rolling "$sha"
git push -f origin refs/tags/rolling
if [ -n "$exists" ]; then
  gh release edit rolling --notes "$notes" --latest
else
  gh release create rolling --title "Latest build of main" --notes "$notes" --latest
fi

# Drop assets that are neither from this build nor kept.
while read -r a _; do
  case " $kept " in *" $a "*) continue ;; esac
  [ -e "dist/$a" ] || gh release delete-asset rolling "$a" --yes
done < "$old/assets"

# GitHub answers an upload with a 500 now and then.
upload() {
  for wait in 10 30 60 0; do
    ! gh release upload rolling "$@" --clobber || return 0
    sleep $wait
  done
  return 1
}

# A file the release has already, byte for byte, is left alone. The checksums
# go last, when every file they name is there.
set --
for p in dist/*; do
  f=${p#dist/}
  [ "$f" != checksums.txt ] || continue
  [ "$(digest_of "$f")" != "$(sha256sum "$p" | cut -d' ' -f1)" ] || continue
  set -- "$@" "$p"
done
[ $# = 0 ] || upload "$@"
upload dist/checksums.txt
