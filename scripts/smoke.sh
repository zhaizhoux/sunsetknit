#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/sunsetknit" ./cmd/sunsetknit

"$TMP_DIR/sunsetknit" version | grep -q "sunsetknit v"
"$TMP_DIR/sunsetknit" catalog | grep -q "claude-2.1"

"$TMP_DIR/sunsetknit" demo > "$TMP_DIR/demo.txt"
grep -q "SN001" "$TMP_DIR/demo.txt"
grep -q "SN006" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

"$TMP_DIR/sunsetknit" scan examples/models.json --fail-on low | grep -q "100/100 (Grade A)"

echo "smoke test passed"
