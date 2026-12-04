# AERO-X Engineering Walkthrough

## Project status

AERO-X is an exploratory Go, in-process simulation of edge telemetry state, an agent heartbeat registry, and a bounded priority-aware message queue. It is a software architecture prototype only. It is not an aircraft control system, a distributed deployment, or safety-certified software.

## Architecture

```text
cmd/agent
   |
   +--> pkg/edge   -- mutex-protected telemetry state and snapshots
   |
   +--> pkg/swarm  -- in-memory agent registry and heartbeat timestamps
   |
   +--> pkg/nexus  -- bounded in-memory priority queue
```

### Components

- **edge**: `EdgeEngine` updates and returns a telemetry snapshot under a read/write mutex.
- **swarm**: `SwarmRegistry` stores agent telemetry and last-seen timestamps, prunes stale agents, and checks whether any agents are active for a task.
- **nexus**: `NexusFabric` has a fixed total capacity. MissionCritical and Reliable packets share a high-priority FIFO; BestEffort packets use a separate FIFO. Processing checks context cancellation and leaves unprocessed packets queued.

## Run and verify

Requires Go 1.22 or newer.

```bash
go test ./...
go vet ./...
go build ./...
go run ./cmd/agent
```

GitHub Actions runs unit tests, `go vet`, and `go build` on pushes and pull requests to `main`.

## Current test coverage

- Edge: telemetry updates and safe snapshot reads.
- Swarm: agent registration and stale-agent pruning.
- Nexus: queue draining, priority-first dispatch, FIFO within priority classes, capacity rejection, and cancellation with pending packets retained.

The latest recorded Go CI run for the current main commit is linked from the repository's Actions tab. Re-run the commands above locally before making any new performance or correctness claim.

## Engineering trade-offs and limitations

- All state is in process memory; there is no network transport, persistence, replication, or multi-node deployment.
- The queue rejects new packets when full; it does not persist, retry, or apply backpressure to producers.
- Strict priority can delay BestEffort traffic under a continuous high-priority load.
- The registry's task coordination method checks active-agent availability; it does not implement a real scheduler or remote task dispatch.
- Telemetry fields are a simulation data model, not validated sensor inputs.
- Printed timing values are observations, not latency guarantees or an SLO.
- No flight-control, aerospace safety, or real-time certification is claimed.

## Suggested discussion topics

1. Why protect shared state with `sync.RWMutex` and what read/write contention means.
2. How bounded queues limit memory growth and how callers should react to rejected publishes.
3. How priority classes and FIFO ordering interact, including starvation risk.
4. Why context cancellation must be checked at processing boundaries.
5. What would be needed before evolving this prototype into a networked service: transport protocol, authentication, persistence, observability, load tests, failure semantics, and safety analysis.

## Repository entry points

- `cmd/agent/main.go`
- `pkg/edge/perception.go`
- `pkg/swarm/orchestration.go`
- `pkg/nexus/nexus.go`
- `.github/workflows/go-ci.yml`
