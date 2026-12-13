//! Fixed-point L2 Order Book engine with zero floating-point drift and zero GC pauses.

use std::collections::BTreeMap;

/// Exchange order book stored in integer ticks (1e-8 precision units) to eliminate float drift.
#[derive(Debug, Default, Clone)]
pub struct OrderBook {
    pub symbol: String,
    pub bids: BTreeMap<i64, i64>,
    pub asks: BTreeMap<i64, i64>,
    pub updates_applied: u64,
}

impl OrderBook {
    pub fn new(symbol: impl Into<String>) -> Self {
        Self {
            symbol: symbol.into(),
            bids: BTreeMap::new(),
            asks: BTreeMap::new(),
            updates_applied: 0,
        }
    }

    /// Applies one L2 delta update. Zero quantity deletes the price level cleanly.
    pub fn apply_delta(&mut self, is_bid: bool, price_ticks: i64, qty_lots: i64) {
        let side = if is_bid { &mut self.bids } else { &mut self.asks };
        if qty_lots <= 0 {
            side.remove(&price_ticks);
        } else {
            side.insert(price_ticks, qty_lots);
        }
        self.updates_applied += 1;
    }

    /// Returns best (bid_ticks, bid_qty, ask_ticks, ask_qty) if both sides are populated.
    pub fn best_bbo(&self) -> Option<(i64, i64, i64, i64)> {
        let (&bid_p, &bid_q) = self.bids.iter().next_back()?;
        let (&ask_p, &ask_q) = self.asks.iter().next()?;
        Some((bid_p, bid_q, ask_p, ask_q))
    }

    /// Computes Order Book Imbalance in [-1.0, +1.0] across top N levels.
    pub fn imbalance_top_n(&self, depth: usize) -> f64 {
        let bid_vol: i128 = self.bids.iter().rev().take(depth).map(|(_, &q)| q as i128).sum();
        let ask_vol: i128 = self.asks.iter().take(depth).map(|(_, &q)| q as i128).sum();
        let total = bid_vol + ask_vol;
        if total == 0 {
            return 0.0;
        }
        (bid_vol - ask_vol) as f64 / total as f64
    }
}

/// C-ABI export allowing Python ctypes or Go cgo callers to query spread in fixed integer ticks.
#[no_mangle]
pub extern "C" fn spread_ticks(best_bid: i64, best_ask: i64) -> i64 {
    if best_ask <= best_bid {
        return 0;
    }
    best_ask - best_bid
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn maintains_exact_bbo_and_deletes_zero_levels() {
        let mut book = OrderBook::new("BTCUSDT");
        book.apply_delta(true, 95_000_00, 120);
        book.apply_delta(true, 95_010_00, 80);
        book.apply_delta(false, 95_020_00, 50);
        book.apply_delta(false, 95_015_00, 40);

        assert_eq!(book.best_bbo(), Some((95_010_00, 80, 95_015_00, 40)));
        assert_eq!(spread_ticks(95_010_00, 95_015_00), 5_00);

        book.apply_delta(false, 95_015_00, 0);
        assert_eq!(book.best_bbo(), Some((95_010_00, 80, 95_020_00, 50)));
        assert!(book.imbalance_top_n(2) > 0.0);
    }
}
