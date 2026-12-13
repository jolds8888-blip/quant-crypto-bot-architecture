<div align="center">

<p align="center">
  <img src="assets/hero-banner.jpg" alt="Quantitative Crypto Bot Engine Hero Banner" width="100%" />
</p>

<h1>⚡ Quantitative Crypto Bot &amp; n8n Automation Architecture</h1>

<p>
  <strong>Synergy of Go concurrency for high-frequency execution, Python/PyTorch mathematical modeling, and n8n event routing - with local runnable reference code.</strong>
</p>

<p>
  <a href="https://t.me/dmitry_vac"><img src="https://img.shields.io/badge/Telegram-@dmitry__vac-10b981?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram @dmitry_vac"></a>
  <a href="https://github.com/jolds8888-blip"><img src="https://img.shields.io/badge/Profile-@jolds8888--blip-06b6d4?style=for-the-badge&logo=github&logoColor=white" alt="Profile"></a>
  <a href="https://github.com/jolds8888-blip/quant-crypto-bot-architecture/actions"><img src="https://img.shields.io/badge/CI-Go_%2B_Python_%2B_n8n-0284c7?style=for-the-badge&logo=githubactions&logoColor=white" alt="CI Status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-f59e0b?style=for-the-badge" alt="MIT License"></a>
</p>

</div>

---

## 🏗️ System Architecture

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <strong>Neural Automation (n8n + AI)</strong><br/><br/>
      <img src="assets/neural-automation.jpg" alt="Neural Automation n8n and AI" width="100%"/><br/><br/>
      <sub>Autonomous webhook signal routing, threshold gating, and instant Telegram telemetry via <a href="n8n/workflows/quant_signal_alert_workflow.json"><code>quant_signal_alert_workflow.json</code></a>.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <strong>High-Performance Concurrency Core</strong><br/><br/>
      <img src="assets/web-architecture.jpg" alt="High Performance Web Architectures" width="100%"/><br/><br/>
      <sub>Low-latency Go execution pools and zero-allocation WebSocket ingestion paired with deterministic Python async controls.</sub>
    </td>
  </tr>
</table>

---

## 🧬 Core Engine Modules (Visual + Tested Source Code)

### 1. Zero-Allocation Object Pool (Go `sync.Pool`)
<p align="center">
  <img src="assets/code-1-buffer-pool.jpg" alt="Go Zero-Allocation Object Pool" width="84%" />
</p>
<details>
<summary><strong>[Inspect Details &amp; Runnable Go Source: <code>go/pkg/memory/buffer_pool.go</code>]</strong></summary>

- **Source:** [`go/pkg/memory/buffer_pool.go`](go/pkg/memory/buffer_pool.go) | **Unit Test:** [`buffer_pool_test.go`](go/pkg/memory/buffer_pool_test.go)
- Lock-free 4 KB byte buffer pool using `sync.Pool` for high-throughput exchange WebSocket streams. Avoids repetitive heap allocations and reduces GC latency spikes during market volatility bursts.

</details>

---

### 2. Bounded Generic Worker Pool (Go 1.22+ Generics &amp; `context`)
<p align="center">
  <img src="assets/code-2-worker-pool.jpg" alt="Go Generic Worker Pool" width="84%" />
</p>
<details>
<summary><strong>[Inspect Details &amp; Runnable Go Source: <code>go/pkg/concurrency/dispatcher.go</code>]</strong></summary>

- **Source:** [`go/pkg/concurrency/dispatcher.go`](go/pkg/concurrency/dispatcher.go) | **Unit Test:** [`dispatcher_test.go`](go/pkg/concurrency/dispatcher_test.go)
- Type-parameterized dispatcher (`Dispatcher[T any]`) with `context.Context` cancellation and `sync.WaitGroup` draining so parallel execution workers shut down cleanly without goroutine leaks.

</details>

---

### 3. Type-Safe Async Retry Decorator (Python `ParamSpec` / `TypeVar`)
<p align="center">
  <img src="assets/code-3-async-retry.jpg" alt="Python Async Retry Decorator" width="84%" />
</p>
<details>
<summary><strong>[Inspect Details &amp; Runnable Python Source: <code>python/quant_engine/retry.py</code>]</strong></summary>

- **Source:** [`python/quant_engine/retry.py`](python/quant_engine/retry.py) | **Unit Test:** [`tests/test_python_engine.py`](tests/test_python_engine.py)
- Exponential backoff retry decorator preserving exact function call signatures via `ParamSpec` / `TypeVar` for strict static analysis (`mypy`) across unstable exchange REST/WS endpoints.

</details>

---

### 4. Scaled Dot-Product Self-Attention Layer (PyTorch)
<p align="center">
  <img src="assets/code-4-self-attention.jpg" alt="PyTorch Scaled Dot-Product Attention" width="84%" />
</p>
<details>
<summary><strong>[Inspect Details &amp; Python Module: <code>python/quant_engine/attention.py</code>]</strong></summary>

- **Source:** [`python/quant_engine/attention.py`](python/quant_engine/attention.py)
- Clean-room implementation of scaled dot-product attention (`Q * K^T / sqrt(d_model)`) for order-book flow sequence modeling using batched tensor operations.

</details>

---

## 🔀 Architecture Topology (Execution + n8n Alerts)

```mermaid
flowchart LR
    A["🌐 Market Data WSS"] --> B["⚡ Go Zero-Alloc BufferPool\n4KB sync.Pool"]
    B --> C["🐍 Python Strategy Engine\nasync_retry + PyTorch Attention"]
    C -->|"Order Dispatch"| D["⚡ Go Generic Worker Pool\nDispatcher[T any]"]
    D --> E["🏦 Exchange API"]
    C -->|"Webhook Signal"| F["🔄 n8n Signal Router\nconf >= 0.80"]
    F --> G["📱 Telegram Alert\nPush Notification"]
```

---

## ⚡ Quick Verification (Local Go + Python Tests)

```bash
git clone git@github.com:jolds8888-blip/quant-crypto-bot-architecture.git
cd quant-crypto-bot-architecture

# Run Go race-detector unit tests
(cd go && go test -v -race ./...)

# Run Python unit tests + validate n8n workflow JSON
python3 -m unittest discover -s tests -v
```

Import [`n8n/workflows/quant_signal_alert_workflow.json`](n8n/workflows/quant_signal_alert_workflow.json) directly inside your **n8n** instance to wire confidence-filtered webhook alerts to Telegram.

---

## 🤝 Custom Engineering &amp; Bespoke Automation

> Need custom **Go execution backends, n8n workflow automations, quantitative telemetry pipelines, or Telegram trading/ops bots**?
> Message directly on Telegram: **[`t.me/dmitry_vac`](https://t.me/dmitry_vac)** (`@dmitry_vac`) or explore all repositories on [@jolds8888-blip](https://github.com/jolds8888-blip).
