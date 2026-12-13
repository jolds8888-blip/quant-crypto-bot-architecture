"""Unit tests for quant_engine strategy primitives and fixed-point utilities."""

from __future__ import annotations

import asyncio
from pathlib import Path
import sys
import unittest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "python"))

from quant_engine.microstructure import TickQuantizer, orderbook_imbalance
from quant_engine.retry import async_retry


class TestQuantEngine(unittest.TestCase):
    def test_async_retry_recovers_after_transient_failures(self) -> None:
        calls = 0

        @async_retry(retries=3, backoff=1.0, initial_delay=0.001)
        async def fetch_orderbook(symbol: str) -> str:
            nonlocal calls
            calls += 1
            if calls < 3:
                raise TimeoutError("transient timeout")
            return f"ok:{symbol}"

        result = asyncio.run(fetch_orderbook("BTCUSDT"))
        self.assertEqual(result, "ok:BTCUSDT")
        self.assertEqual(calls, 3)

    def test_fixed_point_quantizer_and_imbalance(self) -> None:
        q = TickQuantizer(tick_size_micros=50)
        self.assertEqual(q.quantize_price(9500123), 9500100)
        imb = orderbook_imbalance([120, 80], [40, 60])
        self.assertAlmostEqual(imb, 100 / 300, places=6)


if __name__ == "__main__":
    unittest.main()
