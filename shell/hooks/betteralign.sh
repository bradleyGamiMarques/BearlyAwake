#!/usr/bin/env bash
set -euo pipefail

echo "Running betteralign...🧨"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go is not installed or not in PATH.💥"
  echo "Install it by visiting https://go.dev/dl/"
  echo ""
  exit 1
fi

if ! command -v betteralign >/dev/null 2>&1; then
  echo "Error: betteralign is not installed or not in PATH.💥"
  echo "Install it on macOS with:"
  echo "  go install github.com/dkorunic/betteralign/cmd/betteralign@latest"
  echo ""
  exit 1
fi
# We grep for node_modules here because some of our JS dependencies ship Go source and we don't want betteralign running against those dependencies
if ! go list ./... | grep -v '/node_modules/' | xargs betteralign; then
  echo ""
  echo "Warning: betteralign reported misaligned struct(s) above.⚠️"
  echo 'Do NOT blindly run `betteralign -fix` — reordering fields can break:'
  echo "  - positional struct literals (use named fields everywhere first)"
  echo ""
  echo "To inspect the suggested change without writing:"
  echo "  betteralign -fix -diff <package-path>"
  echo ""
  echo "To apply after reviewing and re-running tests:"
  echo "  betteralign -fix <package-path> && go test ./..."
  echo ""
  exit 1
fi

echo "betteralign passed ✅"
