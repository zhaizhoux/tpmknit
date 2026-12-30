#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/tpmknit" ./cmd/tpmknit

"$TMP_DIR/tpmknit" version | grep -q "tpmknit v"
"$TMP_DIR/tpmknit" tiers | grep -q "openai-tier4"

"$TMP_DIR/tpmknit" demo > "$TMP_DIR/demo.txt"
grep -q "TP001" "$TMP_DIR/demo.txt"
grep -q "TP005" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

"$TMP_DIR/tpmknit" plan examples/workload.json --html "$TMP_DIR/capacity.html" --fail-on none > /dev/null
grep -q "<svg" "$TMP_DIR/capacity.html"

echo "smoke test passed"
