#!/usr/bin/env bash
# Measures how much test output enters an agent's context with and without
# `maestro run`, on a throwaway Python project with a known rounding bug.
# Deterministic, no model calls. Tokens are estimated as bytes / 4.
# Usage: bash scripts/token-bench.sh   (needs go and python3 with pytest)
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
python3 -c 'import pytest' 2>/dev/null || { echo "token-bench: pytest is required" >&2; exit 2; }
(cd "$root" && go build -o "$work/maestro" ./cmd/maestro)
export MAESTRO_RUN_DIR="$work/runs"
p="$work/shop"
mkdir -p "$p/shop" "$p/tests"
: > "$p/shop/__init__.py"
cat > "$p/shop/pricing.py" <<'EOF'
from decimal import Decimal, ROUND_HALF_UP

def apply_discount(price, percent):
    price, percent = Decimal(str(price)), Decimal(str(percent))
    if percent < 0 or percent > 100:
        raise ValueError("percent out of range")
    return (price * (100 - percent) / 100).quantize(Decimal("0.01"), rounding="ROUND_DOWN")
EOF
cat > "$p/tests/test_pricing.py" <<'EOF'
import pytest
from decimal import Decimal
from shop.pricing import apply_discount
CASES = [(p, d) for p in [1, 9.99, 10, 19.95, 49.9, 99.99, 100, 250.5, 999.99, 1234.56] for d in [0, 5, 10, 15, 25, 33, 50, 75]]
@pytest.mark.parametrize("price,percent", CASES)
def test_discount_rounds_half_up(price, percent):
    exact = Decimal(str(price)) * (100 - Decimal(percent)) / 100
    assert apply_discount(price, percent) == exact.quantize(Decimal("0.01"), rounding="ROUND_HALF_UP")
@pytest.mark.parametrize("bad", [-1, 101, 1000])
def test_discount_rejects(bad):
    with pytest.raises(ValueError):
        apply_discount(10, bad)
EOF
cat > "$p/tests/test_stock.py" <<'EOF'
import pytest
@pytest.mark.parametrize("sku", [f"SKU-{i:03d}" for i in range(100)])
def test_sku_format(sku):
    assert sku.startswith("SKU-") and len(sku) == 7
EOF
cd "$p"
measure() {
  local label=$1; shift
  local raw digest
  raw=$("$@" 2>&1 | wc -c || true)
  digest=$("$work/maestro" run -- "$@" | wc -c || true)
  printf '%-18s %8d %8d %7d %7d %5d%%\n' "$label" "$raw" "$digest" $((raw / 4)) $((digest / 4)) $((100 - 100 * digest / raw))
}
printf '%-18s %8s %8s %7s %7s %6s\n' case raw_B digest_B raw_tok dig_tok saved
measure "failing pytest" python3 -m pytest
measure "failing pytest -v" python3 -m pytest -v
sed 's/rounding="ROUND_DOWN"/rounding=ROUND_HALF_UP/' shop/pricing.py > shop/fixed.py && mv shop/fixed.py shop/pricing.py
measure "passing pytest" python3 -m pytest
measure "passing pytest -v" python3 -m pytest -v
