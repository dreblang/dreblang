#!/bin/bash
# Run all tests and fail unless statement coverage is above MIN percent.
# The main() wrappers in cmd/ and the benchmark tool are not counted.
set -euo pipefail

MIN=${MIN:-90}
PROFILE=${PROFILE:-coverage.out}

packages=$(go list ./... | grep -vE '/(cmd|benchmark)(/|$)' | paste -sd, -)
go test -count=1 -coverpkg="$packages" -coverprofile="$PROFILE" ./...

total=$(go tool cover -func="$PROFILE" | awk '/^total:/ { sub("%", "", $NF); print $NF }')
echo "Total coverage: ${total}% (must be above ${MIN}%)"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  echo "coverage=$total" >> "$GITHUB_OUTPUT"
fi

awk -v total="$total" -v min="$MIN" 'BEGIN { exit !(total > min) }' || {
  echo "Coverage is not above ${MIN}%" >&2
  exit 1
}
