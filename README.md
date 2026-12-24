# Nebula — Distributed Computing Runtime

Nebula is a lightweight distributed task runtime. A Go coordinator accepts jobs, tracks workers, leases tasks, and rejects stale results. Independent worker processes claim work and execute a bounded C++ workload.

> Status: prototype. This first slice implements an HTTP/JSON control plane, SQLite persistence, worker registration/heartbeats, leases, fencing tokens, bounded retries, a C++ Monte Carlo π kernel, Docker Compose, and CI. It is not production-grade. gRPC, PostgreSQL, a browser dashboard, authentication, TLS, and multi-coordinator consensus are not implemented yet.

## Architecture

```text
 CLI / HTTP clients
         |
         v
 +----------------------+       SQLite WAL
 | Go coordinator       |<----> durable task state
 | API / leases / retry |
 +----------+-----------+
            | claim / heartbeat / result
       +----+-----+
       |          |
   Go worker   Go worker     ... independent processes / machines
       |          |
   C++ kernel C++ kernel
```

Workers initiate outbound HTTP requests, so they do not need inbound ports. Task execution is **at least once**. Every claim increments a fencing token; only the current lease owner and token can commit a result.

## Run locally with Docker

Requirements: Docker Engine and Docker Compose.

```bash
git clone https://github.com/YujiItad0ri100/Nebula.git
cd Nebula
docker compose up --build
```

Compose starts one coordinator and two workers. Submit an eight-way Monte Carlo π job:

```bash
curl -sS -X POST http://localhost:8080/v1/jobs \
  -H 'Content-Type: application/json' \
  -d '{"type":"monte-carlo-pi","tasks":8,"samples_per_task":250000}'
```

Copy the returned `job_id`, then:

```bash
curl -sS http://localhost:8080/v1/jobs/JOB_ID
curl -sS http://localhost:8080/v1/workers
curl -sS http://localhost:8080/metrics
```

Replace `JOB_ID` with the returned identifier. The final response includes `result.pi_estimate`, which should approach 3.14159; it is a stochastic estimate, not an exact value.

## Run without Docker

Requirements: Go 1.23+, CMake 3.20+, a C++20 compiler, and `nlohmann-json3-dev`.

```bash
sudo apt-get install -y cmake g++ nlohmann-json3-dev
cmake -S compute/cpp -B build/cpp -DCMAKE_BUILD_TYPE=Release
cmake --build build/cpp -j2
go mod tidy
go test ./...
```

Terminal 1 — coordinator:

```bash
NEBULA_DB=./nebula.db NEBULA_ADDR=:8080 go run ./cmd/coordinator
```

Terminal 2 — worker:

```bash
NEBULA_COORDINATOR=http://localhost:8080 \
NEBULA_WORKER_NAME=worker-1 \
NEBULA_CPP_BIN=./build/cpp/nebula-compute \
go run ./cmd/worker
```

Run more workers in additional terminals with unique `NEBULA_WORKER_NAME` values.

## HTTP API

| Method | Route | Purpose |
|---|---|---|
| GET | `/healthz` | Coordinator and database health |
| GET | `/metrics` | Prometheus text metrics |
| POST | `/v1/workers/register` | Register a worker |
| POST | `/v1/workers/heartbeat` | Refresh worker liveness |
| GET | `/v1/workers` | List workers |
| POST | `/v1/jobs` | Submit a Monte Carlo π job |
| GET | `/v1/jobs` | List jobs |
| GET | `/v1/jobs/{id}` | Job, tasks, aggregate result |
| POST | `/v1/tasks/claim` | Atomically claim queued task |
| POST | `/v1/tasks/{id}/renew` | Renew a task lease |
| POST | `/v1/tasks/{id}/result` | Commit result after fencing validation |
| POST | `/v1/tasks/{id}/fail` | Fail/requeue current attempt |

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `NEBULA_ADDR` | `:8080` | Coordinator listen address |
| `NEBULA_DB` | `./nebula.db` | SQLite path |
| `NEBULA_COORDINATOR` | `http://localhost:8080` | Worker coordinator URL |
| `NEBULA_WORKER_NAME` | OS hostname | Worker display name |
| `NEBULA_HEARTBEAT_INTERVAL` | `2s` | Heartbeat cadence |
| `NEBULA_POLL_INTERVAL` | `500ms` | Task polling cadence |
| `NEBULA_LEASE_DURATION` | `30s` | Task lease duration |
| `NEBULA_CPP_BIN` | `./build/cpp/nebula-compute` | C++ executable |

## Correctness properties

- SQLite transactions serialize task claiming in this single-coordinator prototype.
- Claims increment attempt count and a monotonic fencing token.
- Expired leases become queued again or failed after the retry budget is exhausted.
- Results require the current worker ID, current fencing token, and a non-expired lease.
- Coordinator-side timestamps determine lease expiry; workers do not compare clocks.
- SQLite is the source of truth and uses WAL mode.

## Tests

```bash
go test ./...
go test -race ./...
cmake -S compute/cpp -B build/cpp
cmake --build build/cpp -j2
ctest --test-dir build/cpp --output-on-failure
```

See [docs/TESTING.md](docs/TESTING.md) for manual failure-injection scenarios.

## Deployment and security

The coordinator is a long-running process and needs persistent storage for its SQLite database. Dockerfile and Render Blueprint are included. Deploy on a platform with persistent disk support. This prototype has no authentication or TLS; keep it on localhost or a trusted private network. Do not expose worker claim/result endpoints publicly.

## Roadmap

- [x] HTTP coordinator and health endpoint
- [x] SQLite persistence and task queue
- [x] Worker registration and heartbeats
- [x] Leases, retry budget, fencing validation
- [x] Go worker with C++ subprocess execution
- [x] Monte Carlo π workload and aggregation
- [x] Docker Compose and CI
- [ ] gRPC + Protocol Buffers
- [ ] PostgreSQL persistence
- [ ] Resource-aware placement and comparative benchmarks
- [ ] Browser dashboard
- [ ] Authentication, TLS, quotas, multi-tenant isolation
- [ ] Multi-coordinator high availability

License: MIT
