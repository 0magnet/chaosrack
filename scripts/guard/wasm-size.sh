#!/bin/sh
# Fails when a wasm build has grown past what wasm-sizes.txt allows it: the
# visitor downloads it gzipped, and nothing else notices when it gets bigger.
# Give the builds to check as arguments, or none for all that are listed.
set -eu
cd "$(dirname "$0")/../.."
sizes=scripts/guard/wasm-sizes.txt
grown=0
while read -r file recorded; do
	case "$file" in '' | '#'*) continue ;; esac
	if [ $# -gt 0 ]; then
		case " $* " in *" $file "*) ;; *) continue ;; esac
	fi
	if [ ! -f "$file" ]; then
		echo "wasm-size: $file is not built" >&2
		exit 1
	fi
	now=$(gzip -6 -c "$file" | wc -c | tr -d ' ')
	most=$((recorded + recorded * 3 / 100))
	echo "$file: $now bytes gzipped, recorded $recorded, at most $most"
	if [ "$now" -gt "$most" ]; then grown=1; fi
done <"$sizes"
if [ "$grown" = 1 ]; then
	echo "wasm-size: a build has grown more than 3%. Find what it pulled in ('go list -deps'), or write its new size in $sizes and say why in the commit." >&2
	exit 1
fi
