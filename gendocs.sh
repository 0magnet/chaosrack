#!/bin/sh
# Redraw the dependency graph and count the lines of code at the end of
# README.md, and rewrite the pages of the models and the modules.
#
#   ./gendocs.sh          (or: make docs)
#
# Needs goda, graphviz's dot, and gocloc:
#   go install github.com/loov/goda@latest
#   go install github.com/hhatto/gocloc/cmd/gocloc@latest
set -eu

cd "$(dirname "$0")"

mod=$(awk '/^module /{print $2; exit}' go.mod)
svg="docs/${mod##*/}-goda-graph.svg"

for t in goda dot gocloc; do
	command -v "$t" >/dev/null 2>&1 || { echo "gendocs: $t not found on PATH" >&2; exit 1; }
done

# A wasm program's import edges live in js/wasm-tagged files, and a run in the
# host build context cannot see them: the graph comes out all but empty.
env GOOS=js GOARCH=wasm goda graph "$mod/..." | dot -Tsvg -o "$svg"

# No browser needed: this reads the mode catalog, the module manifest and the
# image files. Recapturing the images themselves is `chaosrack uitool portraits`
# and `chaosrack uitool modules`, which do need a tab.
go run . uitool readme

# After the pages, which count as well. The README ends with these two sections.
skip='(vendor|node_modules|\.git|\.claude)'
cloc=$(gocloc --not-match-d="$skip" .)
new=$(mktemp)
awk '/^## Dependency Graph$/{exit} {print}' README.md > "$new"
cat >> "$new" <<END
## Dependency Graph

Made with [goda](https://github.com/loov/goda) by \`make docs\`. Click it for full size.

[![The packages of chaosrack and which imports which]($svg)]($svg)

## Lines of Code

Counted with [gocloc](https://github.com/hhatto/gocloc) by \`make docs\`, without \`vendor/\`:

\`\`\`
$cloc
\`\`\`
END
cat "$new" > README.md
rm "$new"

echo "gendocs: $svg, the README's last two sections and the generated pages are up to date"
