#!/usr/bin/env bash
# Reproducible AC-3.11 MCP stdio smoke matrix runner.
#
# Usage:
#   scripts/smoke_stdio.sh                       # stub backend (default)
#   SMOKE_MODE=real BITISSUES_URL=http://host:3000/api/v1 BITISSUES_TOKEN=... \
#     scripts/smoke_stdio.sh                     # real backend
#
# Env:
#   SMOKE_MODE   stub (default) | real
#   SMOKE_OUT    output dir (default ../docs/plan/20261028-bitissues-mcp/smoke/<date>-artifacts, i.e. workspace-root docs)
#   BITISSUES_URL / BITISSUES_TOKEN   required for real mode
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/.." && pwd)"
cd "$root"

mode="${SMOKE_MODE:-stub}"
out="${SMOKE_OUT:-../docs/plan/20261028-bitissues-mcp/smoke/$(date +%Y-%m-%d)-artifacts}"
mkdir -p "$out"

echo "building bin/bitissues-cli ..."
go build -o bin/bitissues-cli .

args=(--binary bin/bitissues-cli --mode "$mode" --out "$out")
if [[ "$mode" == "real" ]]; then
  : "${BITISSUES_URL:?BITISSUES_URL is required for real mode}"
  : "${BITISSUES_TOKEN:?BITISSUES_TOKEN is required for real mode}"
  args+=(--base-url "$BITISSUES_URL" --token "$BITISSUES_TOKEN")
fi

python3 scripts/smoke_matrix.py "${args[@]}"
