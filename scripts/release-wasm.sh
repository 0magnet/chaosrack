#!/bin/sh
# Puts the page's wasm builds for this commit into assets/, from the rolling
# "wasm" release ci publishes, or the newest there when this commit has none.
# Every release build embeds them.
set -eu
mine="chaosrack-wasm-$(git rev-parse --short=12 HEAD).tar.gz"
gh release download wasm -p "$mine" -O wasm.tar.gz || gh release download wasm -p chaosrack-wasm.tar.gz -O wasm.tar.gz
tar -xzf wasm.tar.gz -C assets
rm wasm.tar.gz
# scene export writes the standalone scene player from the binary, so a
# release without it would fail there instead of here.
test -s assets/sceneplayer/player.wasm || { echo "release-wasm: the bundle has no scene player" >&2; exit 1; }
test -s assets/sceneplayer/player-tiny.wasm || { echo "release-wasm: the bundle has no TinyGo scene player" >&2; exit 1; }
