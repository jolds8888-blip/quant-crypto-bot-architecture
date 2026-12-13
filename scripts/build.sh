#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export PATH="/usr/local/go/bin:$HOME/.cargo/bin:$PATH"
export GOTOOLCHAIN=local

mkdir -p "$ROOT/bin"

echo "==> Building Go execution gateway binary..."
(cd "$ROOT/go" && go test -race ./... && go build -o "$ROOT/bin/exec-gateway" ./cmd/exec-gateway)
echo "Built: $ROOT/bin/exec-gateway"

if command -v cargo >/dev/null 2>&1; then
  echo "==> Building Rust L2 orderbook binary..."
  (cd "$ROOT/rust" && cargo test && cargo build --release)
  cp "$ROOT/rust/target/release/orderbook_core" "$ROOT/bin/orderbook-core"
  echo "Built: $ROOT/bin/orderbook-core"
else
  echo "Note: cargo not installed locally; skipping Rust release binary (verified in GitHub CI)."
fi

echo "==> Running Go binary benchmark..."
"$ROOT/bin/exec-gateway" -events 50000 -workers 8
