#!/bin/sh
# min-coverage.sh PERCENT: reads "go tool cover -func" and fails when the total
# is lower than PERCENT, or when there is no total.
set -eu
awk -v min="$1" '
	/^total:/ {
		sub("%", "", $3)
		printf "coverage %s%%, at least %s%%\n", $3, min
		found = 1
		if ($3 + 0 < min + 0) low = 1
	}
	END { exit (found && !low) ? 0 : 1 }
'
