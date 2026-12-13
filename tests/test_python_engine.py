"""Unit tests for quant_engine retry decorator and n8n workflow JSON."""

from __future__ import annotations

import asyncio
import json
from pathlib import Path
import sys
import unittest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "python"))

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

    def test_n8n_workflow_valid_json(self) -> None:
        wf_path = ROOT / "n8n" / "workflows" / "quant_signal_alert_workflow.json"
        data = json.loads(wf_path.read_text(encoding="utf-8"))
        self.assertIn("nodes", data)
        self.assertGreaterEqual(len(data["nodes"]), 3)


if __name__ == "__main__":
    unittest.main()
