#!/bin/sh
# Redraw the dependency graph docs/developing.md shows, and rewrite the pages
# of the models and the modules.
#
#   ./gendocs.sh          (or: make docs)
#
# Needs goda and graphviz's dot:
#   go install github.com/loov/goda@latest
set -eu

cd "$(dirname "$0")"

mod=$(awk '/^module /{print $2; exit}' go.mod)
svg="docs/${mod##*/}-goda-graph.svg"

for t in goda dot; do
	command -v "$t" >/dev/null 2>&1 || { echo "gendocs: $t not found on PATH" >&2; exit 1; }
done

# A wasm program's import edges live in js/wasm-tagged files, and a run in the
# host build context cannot see them: the graph comes out all but empty.
env GOOS=js GOARCH=wasm goda graph "$mod/..." | dot -Tsvg -o "$svg"

# No browser needed: this reads the mode catalog, the module manifest and the
# image files. Recapturing the images themselves is `chaosrack uitool portraits`
# and `chaosrack uitool modules`, which do need a tab.
go run . uitool readme

echo "gendocs: $svg and the generated pages are up to date"
