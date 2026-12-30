#!/bin/sh
# Every GIF a document names is there: run where the media branch's GIFs lie
# beside main's files (pages.yml), it lists those that are not and fails.
set -eu
missing=$(git grep -hoE 'img/(gif|model)/[A-Za-z0-9_-]+\.gif' -- '*.md' '*.html' ':!vendor' | sort -u | while read -r f; do
	[ -f "docs/$f" ] || echo "docs/$f"
done)
[ -z "$missing" ] || { echo "named by a document and not there:"; echo "$missing"; exit 1; }
