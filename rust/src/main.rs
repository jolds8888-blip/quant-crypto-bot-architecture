//! Deterministic L2 tick burst simulator demonstrating zero-GC Rust hot-path performance.

use std::time::Instant;
use orderbook_core::OrderBook;

fn main() {
    let mut book = OrderBook::new("BTCUSDT");
    let ticks = 250_000_u64;
    let start = Instant::now();

    for i in 0..ticks {
        let is_bid = (i & 1) == 0;
        let level_offset = (i % 64) as i64;
        let price = if is_bid { 95_000_00 - level_offset * 100 } else { 95_010_00 + level_offset * 100 };
        let qty = if i % 19 == 0 { 0 } else { 10 + (i % 50) as i64 };
        book.apply_delta(is_bid, price, qty);
    }

    let elapsed = start.elapsed();
    let ns_per_op = elapsed.as_nanos() / (ticks as u128);
    println!(
        "[rust-orderbook-core] symbol={} deltas={} elapsed_ms={} ns_per_delta={} imbalance={:.4}",
        book.symbol,
        book.updates_applied,
        elapsed.as_millis(),
        ns_per_op,
        book.imbalance_top_n(5)
    );
}
