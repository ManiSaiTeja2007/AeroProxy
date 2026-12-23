# AeroProxy

Distributed Layer-7 reverse proxy, load balancer, and edge gateway written in **Go**, featuring EWMA/P2C predictive latency routing, stateful circuit breaking, HashiCorp `memberlist` gossip synchronization, field-level AES-GCM JSON middleware (`DataShifter`), and Prometheus telemetry.

---

## Architecture

```mermaid
graph LR
    Req[Client Request] --> Metrics[Metrics Middleware]
    Metrics --> RL[Token-Bucket Rate Limiter]
    RL --> DS[DataShifter AES-GCM Middleware]
    DS --> LB[EWMA / P2C Load Balancer + Circuit Breaker]
    LB --> Backend[Backend Pool]
    RL <-. Gossip :7946 .-> Peer[Peer AeroProxy Node]
```

### Network Ports

| Port | Protocol | Service |
| :--- | :--- | :--- |
| `8080` | TCP | Public reverse proxy data plane |
| `9090` | TCP | Prometheus `/metrics` & dynamic service discovery API |
| `7946` | TCP / UDP | `memberlist` gossip membership, rate-limit & backend sync |

---

## Key Capabilities

- **Predictive Latency Routing (`internal/proxy/pool.go`):** Routes traffic using exponentially weighted moving average latency and active requests (`score = EWMA × (ActiveRequests + 1)`) with Power-of-Two-Choices (P2C) selection.
- **Stateful Circuit Breaking:** Trips to `Open` after **3 consecutive errors / HTTP 5xx** (default cooldown `30s`, configurable), transitions to `Half-Open` single-probe recovery, and closes on probe success.
- **Decentralized Cluster Sync (`internal/cluster/gossip.go`):** Uses HashiCorp `memberlist` gossip to replicate IP rate-limit blocks and dynamically registered backends across nodes with zero external KV dependency.
- **Dynamic Control Plane (`internal/discovery/api.go`):** Add/remove backends at runtime over HTTP without reloads.
- **Payload Encryption Middleware (`internal/pipeline/`, `internal/encryption/`):** `DataShifter` scans JSON payloads and encrypts sensitive fields using AES-GCM.
- **Graceful Shutdown:** Handles `SIGINT`/`SIGTERM` with a 5 s drain window, clean gossip leave, and health-checker teardown.

---

## Verified Benchmarks

Full 10-test stress report: [`benchmark/benchmark_results.md`](benchmark/benchmark_results.md)  
*(Host: Windows `amd64`, Intel Core i7-13620H, 16 logical cores, 16 GB RAM, Podman cluster)*

| Test | Measured Result |
| :--- | :--- |
| **Concurrency Scaling (50 workers)** | **3,580 RPS** · p50 `11.97 ms` · p99 `43.31 ms` · `100%` success |
| **Asymmetric P2C Routing (`5/30/200 ms`)** | `69.5%` fast · `30.5%` medium · `0.0%` slow backend |
| **Gossip Rate-Limit Sync Delay** | **32.89 ms** across cluster nodes |
| **Gossip Discovery Sync (5 backends)** | **103.38 ms** average (`97.06–119.64 ms`) |
| **Circuit Breaker Failover (20 workers)** | Tripped after **3** leaked requests out of `6,940` |
| **Rate-Limiter Latency Shielding** | **2.5× faster** rejection (`0.634 ms` vs `1.612 ms`) |
| **JSON AES-GCM Middleware (20 workers)** | `3,715.81 RPS` vs `3,718.29 RPS` plaintext (`-0.1%`) |

---

## Tests

Verified on Linux `amd64` with the Go race detector enabled (`go test -race -v ./...`):

- `TestIntegration` — **PASS** (`0.27s`)
- `TestEncryptionPipeline` — **PASS** (`0.00s`)
- `TestCircuitBreaker` — **PASS** (`0.01s`)
- `TestDynamicDiscovery` — **PASS** (`0.00s`)
- `TestClusterSync` — **PASS** (`0.01s`)
- `TestHalfOpenState` — **PASS** (`0.07s`)

---

## Quick Start

| Command | Action |
| :--- | :--- |
| `make build` | Build static binary (`aeroproxy` / `aeroproxy.exe`) |
| `make test` | Run integration tests with `-race` |
| `make docker-build` | Build Alpine container image (`aeroproxy:latest`) |
| `make cluster-up` | Launch 2-node gossip-synchronized Podman/Docker cluster |
| `make clean` | Remove build artifacts |

```bash
# Launch 2-node cluster
make cluster-up

# Register a backend dynamically (add -H "X-Admin-Token: $ADMIN_TOKEN" if ADMIN_TOKEN is set)
curl -X POST http://localhost:9090/backends/add \
  -H "Content-Type: application/json" \
  -d '{"url": "http://localhost:8084"}'

# Scrape Prometheus metrics
curl http://localhost:9090/metrics
```

### Security Environment Variables

| Variable | Purpose |
| :--- | :--- |
| `ENCRYPTION_KEY` | 32-byte key for `DataShifter` AES-GCM middleware (logs a warning once if unset and falls back to dev key) |
| `ADMIN_TOKEN` | Optional shared secret enabling auth on `POST /backends/add` via `X-Admin-Token` or `Authorization: Bearer <token>` |

---

## Repository Layout

```text
cmd/aeroproxy/        # Entry point and lifecycle wiring
internal/cluster/     # HashiCorp memberlist gossip sync
internal/config/      # Viper YAML + env configuration
internal/discovery/   # Dynamic backend control-plane API
internal/encryption/  # AES-GCM cipher helpers
internal/health/      # Active backend health checker
internal/logger/      # Zap structured logging
internal/metrics/     # Prometheus instrumentation
internal/pipeline/    # DataShifter request/JSON interceptor
internal/proxy/       # EWMA/P2C pool & circuit breaker
internal/ratelimit/   # Token-bucket limiter
test/                 # Race-checked integration suite
benchmark/            # Containerized stress tests & report
```

---

## License

MIT — see [`LICENSE`](LICENSE).
