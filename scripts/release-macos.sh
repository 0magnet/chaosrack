#!/bin/sh
# Prints the architectures whose macOS build in this run no runner has taken,
# because GitHub had no machine free, for release-publish.sh. A build a runner
# is at work on is waited for, and one that failed fails this.
#
# usage: release-macos.sh OWNER/REPO RUN_ID
set -eu
repo=$1 run=$2

while :; do
  # GitHub ends a job no runner took as cancelled, with no runner's ID.
  jobs=$(gh api --paginate "repos/$repo/actions/runs/$run/jobs?per_page=100" --jq '
    .jobs[] | select(.name | startswith("macos ")) | [(.name | ltrimstr("macos ")),
      if .status == "in_progress" then "running"
      elif .status != "completed" then "missing"
      elif .conclusion == "success" then "ready"
      elif (.runner_id // 0) == 0 then "missing"
      else "failed" end] | join(" ")')
  [ -n "$jobs" ] || { echo "release-macos: run $run has no macOS jobs" >&2; exit 1; }
  case $jobs in
  *failed*) break ;;
  *running*) sleep "${RELEASE_POLL_SECONDS:-15}" ;;
  *) break ;;
  esac
done
echo "$jobs" >&2
case $jobs in
*failed*) echo "::error::a macOS build failed" >&2; exit 1 ;;
esac
missing=$(echo "$jobs" | sed -n 's/ missing$//p' | xargs)
[ -z "$missing" ] || echo "::warning::GitHub had no macOS machine free for $missing" >&2
echo "$missing"
