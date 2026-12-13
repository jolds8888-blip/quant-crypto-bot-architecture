<div align="center">

<p align="center">
  <img src="assets/hero-banner.jpg" alt="Quantitative Polyglot Crypto Bot Architecture" width="100%" />
</p>

<h1>⚡ Polyglot HFT Crypto Architecture: Rust + Go + Python</h1>

<p>
  <strong>Why Naive Python-Only Trading Bots Break Under Volatility - and How Institutional Systems Split Execution Across Rust (L2 Core), Go (Concurrent Mesh), and Python/PyTorch (Alpha Modeling)</strong>
</p>

<p>
  <a href="https://t.me/dmitry_vac"><img src="https://img.shields.io/badge/Telegram-@dmitry__vac-10b981?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram @dmitry_vac"></a>
  <a href="https://github.com/jolds8888-blip"><img src="https://img.shields.io/badge/Author-@jolds8888--blip-06b6d4?style=for-the-badge&logo=github&logoColor=white" alt="Author"></a>
  <a href="https://github.com/jolds8888-blip/quant-crypto-bot-architecture/actions"><img src="https://img.shields.io/badge/CI-Rust_+_Go_+_Python-0284c7?style=for-the-badge&logo=githubactions&logoColor=white" alt="CI Status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-f59e0b?style=for-the-badge" alt="MIT License"></a>
</p>

</div>

---

## 🎯 Why Single-Language Python Crypto Bots Fail in Production

Most retail bots lump WebSocket parsing, order-book math, risk checks, and ML inference into a single Python `asyncio` loop. Under calm markets it looks fine - during real liquidity cascades, it quietly bleeds edge:

| Failure Mode | Pure-Python Bot Trap | Split `Rust + Go + Python` Fix |
| :--- | :--- | :--- |
| **Order-Book Tail Latency** | GIL contention + JSON/dict allocation stalls `cancel_order` by `15-120 ms` during spikes | **Rust L2 Core (`i64` ticks):** `0` Garbage Collector, deterministic sub-microsecond BBO updates + C-ABI FFI |
| **WebSocket Multiplexing** | Heavy coroutine queues drop ticks or lag behind exchange bursts | **Go Concurrency Mesh:** `sync.Pool` 4 KB buffers + bounded `Dispatcher[T any]` (measured **50,000 events in 29.24 ms / 584 ns/op**) |
| **Float Rounding Drift** | `0.1 + 0.2 != 0.3` causes exchange `PRICE_FILTER` / `LOT_SIZE` order rejections | **Fixed-Point Integer Math:** integer micro-ticks inside both Rust `OrderBook` and Python `TickQuantizer` |
| **Runaway Execution Loops** | Uncapped async retries or runaway orders drain margin on stale data | **Hard Pre-Trade Guard:** isolated Go `risk.CircuitBreaker` enforcing drawdown & order-rate caps outside strategy code |

---

## 🏗️ Dual-Plane Polyglot Architecture

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <strong>Zero-GC Ingestion &amp; Execution Plane (Rust + Go)</strong><br/><br/>
      <img src="assets/web-architecture.jpg" alt="Rust and Go Execution Core" width="100%"/><br/><br/>
      <sub>Lock-free <code>sync.Pool</code> socket buffers, bounded Go order dispatchers, pre-trade circuit breakers, and Rust fixed-point L2 order books.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <strong>Alpha Modeling &amp; Sequence Plane (Python + PyTorch)</strong><br/><br/>
      <img src="assets/neural-automation.jpg" alt="Python PyTorch Alpha Modeling" width="100%"/><br/><br/>
      <sub>Typed async market adapters, order-book imbalance features, and batched Transformer self-attention isolated off the critical cancel path.</sub>
    </td>
  </tr>
</table>

```mermaid
flowchart LR
    A["🌐 Exchange WSS Feeds"] --> B["⚡ Go Zero-Alloc Mesh\nBufferPool (sync.Pool) + Mux"]
    B --> C["🦀 Rust L2 OrderBook Core\ni64 Fixed-Point + C-ABI (0 GC)"]
    C -->|"Microstructure Snapshot"| D["🐍 Python / PyTorch Engine\nAttention + Imbalance + async_retry"]
    D -->|"Typed Order Intent"| E["🛡️ Go Risk CircuitBreaker\nMax Drawdown + Rate Cap"]
    E --> F["⚡ Go Dispatcher[T any]\nBounded Worker Pool"]
    F --> G["🏦 Exchange Execution API"]
```

---

## 🧬 Reference Code &amp; Compilable Examples

### 1. Rust Fixed-Point L2 Order Book + C-ABI FFI (`rust/src/lib.rs`)
- **Zero-GC State:** `BTreeMap<i64, i64>` maintains sorted price levels in integer ticks with deterministic `apply_delta`, `best_bbo`, `imbalance_top_n`, and `#[no_mangle] extern "C" fn spread_ticks` for native interop.
- **Standalone Burst Simulator Binary:** [`rust/src/main.rs`](rust/src/main.rs) processes `250,000` simulated L2 deltas and prints exact `ns_per_delta` latency.

---

### 2. Zero-Allocation Object Pool (Go `sync.Pool`)
<p align="center">
  <img src="assets/code-1-buffer-pool.jpg" alt="Go Zero-Allocation Object Pool" width="84%" />
</p>
<details>
<summary><strong>[Open Runnable Go Code &amp; Race-Tested Unit Tests: <code>go/pkg/memory/buffer_pool.go</code>]</strong></summary>

- **Source:** [`go/pkg/memory/buffer_pool.go`](go/pkg/memory/buffer_pool.go) | **Unit Test:** [`buffer_pool_test.go`](go/pkg/memory/buffer_pool_test.go)
- Pre-allocates 4 KB `bytes.Buffer` instances in `sync.Pool`, eliminating repetitive heap allocations under high-frequency exchange feeds.

</details>

---

### 3. Bounded Generic Worker Pool &amp; Circuit Breaker (Go 1.21+)
<p align="center">
  <img src="assets/code-2-worker-pool.jpg" alt="Go Generic Worker Pool" width="84%" />
</p>
<details>
<summary><strong>[Open Runnable Go Binary, Dispatcher &amp; Risk Guard: <code>go/cmd/exec-gateway/main.go</code>]</strong></summary>

- **Dispatcher:** [`go/pkg/concurrency/dispatcher.go`](go/pkg/concurrency/dispatcher.go) | **Test:** [`dispatcher_test.go`](go/pkg/concurrency/dispatcher_test.go)
- **Risk Circuit Breaker:** [`go/pkg/risk/circuit_breaker.go`](go/pkg/risk/circuit_breaker.go) | **Test:** [`circuit_breaker_test.go`](go/pkg/risk/circuit_breaker_test.go)
- **Runnable Binary Entry:** [`go/cmd/exec-gateway/main.go`](go/cmd/exec-gateway/main.go) - builds to `bin/exec-gateway` and dispatches **50,000 concurrent ticks across 8 workers in 29.241 ms (`584 ns/op`, 0 errors)** on local hardware.

</details>

---

### 4. Type-Safe Async Retry Decorator (Python `ParamSpec` / `TypeVar`)
<p align="center">
  <img src="assets/code-3-async-retry.jpg" alt="Python Async Retry Decorator" width="84%" />
</p>
<details>
<summary><strong>[Open Python Source &amp; Fixed-Point Quantizer: <code>python/quant_engine/retry.py</code>]</strong></summary>

- **Retry Module:** [`python/quant_engine/retry.py`](python/quant_engine/retry.py)
- **Microstructure &amp; Tick Quantizer:** [`python/quant_engine/microstructure.py`](python/quant_engine/microstructure.py)
- **Unit Tests:** [`tests/test_python_engine.py`](tests/test_python_engine.py)

</details>

---

### 5. Scaled Dot-Product Self-Attention Layer (PyTorch)
<p align="center">
  <img src="assets/code-4-self-attention.jpg" alt="PyTorch Scaled Dot-Product Attention" width="84%" />
</p>
<details>
<summary><strong>[Open PyTorch Strategy Module: <code>python/quant_engine/attention.py</code>]</strong></summary>

- **Source:** [`python/quant_engine/attention.py`](python/quant_engine/attention.py)
- Computes batched scaled dot-product attention (`Q * K^T / sqrt(d_model)`) over order-book depth sequences, running asynchronously off the critical Go/Rust execution path.

</details>

---

## ⚡ Build Binaries &amp; Run Benchmarks Locally

```bash
git clone git@github.com:jolds8888-blip/quant-crypto-bot-architecture.git
cd quant-crypto-bot-architecture

# Compiles Go execution gateway binary (+ Rust orderbook binary if cargo is installed)
./scripts/build.sh

# Run Python unit tests
python3 -m unittest discover -s tests -v
```

Measured output of `bin/exec-gateway -events 50000 -workers 8` (Go 1.21, local Intel i7-2670QM):
```text
[go-exec-gateway] events=50000 workers=8 elapsed=29.241ms ns_per_op=584 errors=0
```

---

## 🤝 Custom Fintech &amp; Polyglot Systems Engineering

> Building **high-throughput trading infrastructure, Rust/Go low-latency backends, exchange connectivity, or bespoke AI systems**?
> Message directly on Telegram: **[`t.me/dmitry_vac`](https://t.me/dmitry_vac)** (`@dmitry_vac`) or explore the full suite on [@jolds8888-blip](https://github.com/jolds8888-blip).
