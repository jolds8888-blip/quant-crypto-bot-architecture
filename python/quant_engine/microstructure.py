"""Deterministic market microstructure utilities & fixed-point price quantizer."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Sequence


@dataclass(frozen=True)
class TickQuantizer:
    """Eliminates IEEE-754 floating-point drift before exchange order submission."""

    tick_size_micros: int = 100  # e.g. $0.01 = 100 micros in 1e-4 precision

    def quantize_price(self, raw_price_micros: int) -> int:
        if self.tick_size_micros <= 0:
            raise ValueError("tick_size_micros must be positive")
        return (raw_price_micros // self.tick_size_micros) * self.tick_size_micros


def orderbook_imbalance(bids_qty: Sequence[int], asks_qty: Sequence[int]) -> float:
    """Computes L2 Order Book Imbalance in [-1.0, +1.0] across matched depth levels."""
    bid_sum = sum(max(0, q) for q in bids_qty)
    ask_sum = sum(max(0, q) for q in asks_qty)
    total = bid_sum + ask_sum
    if total == 0:
        return 0.0
    return (bid_sum - ask_sum) / float(total)
