#!/bin/sh
# check-dco.sh BASE HEAD: every commit between them, except merges, must have a
# Signed-off-by line with the address of its author.
set -eu
commits=$(git rev-list --no-merges "$1..$2")
bad=0
for c in $commits; do
	author=$(git log -1 --format='%ae' "$c")
	if ! git log -1 --format='%(trailers:key=Signed-off-by,valueonly)' "$c" | grep -qiF "<$author>"; then
		echo "commit $(git log -1 --format='%h %s' "$c"): no Signed-off-by for <$author>"
		bad=1
	fi
done
exit $bad
