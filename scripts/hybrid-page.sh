#!/bin/sh
# Writes the site's /hybrid/ page (docs/hybrid.md): the saved page at /go/,
# asking for the hybrid build and with no switch to TinyGo.
set -eu
cd "$(dirname "$0")/.."
if ! grep -q '"/assets/gowasm/chaosrack\.wasm"' go/index.html; then
	echo "hybrid-page: go/index.html asks for no build to replace" >&2
	exit 1
fi
sed -e 's|"/assets/gowasm/chaosrack\.wasm"|"/hybrid/chaosrack-hybrid.wasm"|g' \
	-e 's|<script>window\.__crWasmSwitch=[^<]*</script>||' go/index.html
