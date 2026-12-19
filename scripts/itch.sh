#!/bin/sh
# Builds the itch.io bundle in OUTDIR: the page with relative paths, the
# runtime files it loads and the wasm builds from the CI tarball.
# usage: scripts/itch.sh OUTDIR [WASM_TARBALL]
set -eu
out=${1:?usage: scripts/itch.sh OUTDIR [WASM_TARBALL]}
tarball=${2:-}
cd "$(dirname "$0")/.."

rm -rf "$out"
mkdir -p "$out/assets/gowasm" "$out/assets/tinywasm" "$out/assets/metersworker"

# Open on the tuned Aizawa mandala when the page has no patch link of its own.
patch='<script>/* itch: default patch — open on the tuned Aizawa mandala when the page has no patch link of its own. */ if (location.hash.length < 2) history.replaceState(null, "", location.pathname + location.search + "#aizawa\&tr=15277\&rf=14.0022\&gs=3\&gc=4\&ar=0\&p.dt=0.006\&p.a=0.85\&p.b=0.654\&p.c=0.623\&p.d=3.07\&p.e=0.236\&p.f=0.02\&rot=0,0,0");</script>'
sed -e 's#"/assets/#"assets/#g' -e "/^<head>\$/a\\
$patch" index.html >"$out/index.html"

cp assets/gowasm/wasm_exec.js "$out/assets/gowasm/"
cp assets/tinywasm/tinygo_wasm_exec.js "$out/assets/tinywasm/"
cp assets/metersworker/worker.js "$out/assets/metersworker/"

if [ -n "$tarball" ]; then
	tar -xzf "$tarball" -C "$out/assets"
	# The standalone scene player rides in the bundle for scene export; the
	# page does not load it.
	rm -rf "$out/assets/sceneplayer"
else
	cp assets/gowasm/chaosrack.wasm assets/gowasm/built-from.txt "$out/assets/gowasm/"
fi
for f in gowasm/chaosrack.wasm tinywasm/chaosrack-tiny.wasm metersworker/meters.wasm; do
	[ -s "$out/assets/$f" ] || { echo "itch.sh: missing assets/$f" >&2; exit 1; }
done
