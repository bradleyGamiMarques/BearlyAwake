#!/usr/bin/env bash
set -euo pipefail

echo "Running go test...🧨"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go is not installed or not in PATH.💥"
  echo "Install it by visiting https://go.dev/dl/"
  echo ""
  exit 1
fi

# We grep for node_modules here because some of our JS dependencies ship Go source and we don't want go test running against those dependencies
if ! go list ./... | grep -v '/node_modules/' | xargs go test; then
  echo ""
  echo "go test failed.💥"
  exit 1
fi

echo "go test passed ✅"
