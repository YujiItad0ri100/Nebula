# Nebula test guide

## Start the local cluster

```bash
docker compose up --build
```

Compose should start the coordinator and two worker processes. Check the control plane:

```bash
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/v1/workers
```

## Submit distributed work

```bash
curl -sS -X POST http://localhost:8080/v1/jobs \
  -H 'Content-Type: application/json' \
  -d '{"type":"monte-carlo-pi","tasks":8,"samples_per_task":250000}'
```

Copy `job_id` from the response. Poll until the status becomes completed:

```bash
curl -sS http://localhost:8080/v1/jobs/JOB_ID
```

The aggregate `result.pi_estimate` should approach 3.14159. Monte Carlo has sampling error, so compare within a tolerance rather than expecting exact equality.

## Inspect metrics

```bash
curl -sS http://localhost:8080/metrics
```

## Failure/fencing scenario

For a controlled test, stop the auto-started workers and run the coordinator with a short lease, such as `NEBULA_LEASE_DURATION=2s`. Register two workers using POST `/v1/workers/register`, submit a one-task job, and claim it as worker A. After the lease expires, claim it as worker B. The second claim must have a larger fencing token. Report a result with A's old token and expect HTTP 409; report with B's current token and expect HTTP 200.

## Worker crash scenario

Submit multiple tasks and stop a worker container during execution. After its task lease expires, another worker should reclaim it. The task may execute more than once; only the current owner/token can commit.

## Persistence scenario

```bash
docker compose down
docker compose up -d
```

The named Docker volume retains SQLite job/task records across coordinator restarts.

## Automated checks

```bash
go mod tidy
go test ./...
go test -race ./...
cmake -S compute/cpp -B build/cpp
cmake --build build/cpp -j2
ctest --test-dir build/cpp --output-on-failure
```

## Current limitations

Single coordinator only; no Raft/HA. HTTP/JSON instead of gRPC. SQLite instead of PostgreSQL. No authentication/TLS. FIFO scheduling, not resource-aware yet. No web dashboard yet. Do not expose the prototype API to an untrusted network.
