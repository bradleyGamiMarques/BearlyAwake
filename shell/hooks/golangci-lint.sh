#!/usr/bin/env bash
set -euo pipefail

echo "Running golangci-lint...🧨"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go is not installed or not in PATH.💥"
  echo "Install it by visiting https://go.dev/dl/"
  echo ""
  exit 1
fi

if ! command -v golangci-lint >/dev/null 2>&1; then
  echo "Error: golangci-lint is not installed or not in PATH.💥"
  echo "Install it on macOS with:"
  echo '  curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.12.2'
  echo ""
  exit 1
fi

if ! golangci-lint run ./...; then
  echo ""
  echo "golangci-lint failed.💥"
  exit 1
fi

echo "golangci-lint passed ✅"
