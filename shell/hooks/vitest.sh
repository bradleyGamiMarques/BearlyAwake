#!/usr/bin/env bash
set -euo pipefail

# Runs the web workspace's vitest suite. Deliberately scoped to `web`
# only — `apps/about` has no test infrastructure yet. When `about`
# gets its first test, extend this script to run `yarn workspaces
# foreach -A --include 'about' --include 'web' run test` (or similar)
# rather than spawning a second job in lefthook.yml.

echo "Running vitest...🧨"

if ! command -v yarn >/dev/null 2>&1; then
  echo "Error: yarn is not installed or not in PATH.💥"
  echo ""
  exit 1
fi

if ! yarn workspace web test; then
  echo ""
  echo "vitest failed.💥"
  exit 1
fi

echo "vitest passed ✅"
