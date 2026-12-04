# AERO-X Protocol

<p align="center">
  <img src="https://tanvirsparklegifts.github.io/assets/aero-x-logo.svg" alt="AERO-X Protocol logo" width="150">
</p>

<p align="center">
  <a href="https://tanvirsparklegifts.github.io/">EliteAxis Global portfolio</a> · <a href="https://github.com/tanvirsparklegifts">GitHub profile</a>
</p>

[![Go CI](https://github.com/tanvirsparklegifts/aero-x-protocol/actions/workflows/go-ci.yml/badge.svg)](https://github.com/tanvirsparklegifts/aero-x-protocol/actions/workflows/go-ci.yml)

**Edge Telemetry & Agent Orchestration Simulation — architecture prototype**

AERO-X is an exploratory Go simulation of three cooperating software components: edge telemetry state, a heartbeat-based agent registry, and a bounded priority-aware in-memory message queue. It is not flight-control software and has not been validated for real aerospace or safety-critical deployment.

## Current implementation

- pkg/edge: mutex-protected telemetry state and snapshot reads.
- pkg/swarm: in-memory agent registration, heartbeat timestamps, stale-agent pruning, and task-routing checks.
- pkg/nexus: bounded in-memory queues that process MissionCritical/Reliable packets before BestEffort packets, preserve FIFO within each priority class, and honor context cancellation.
- cmd/agent: a short local simulation wiring the components together.

## Requirements

- Go 1.22+

## Run locally

    go test ./...
    go vet ./...
    go build ./...
    go run ./cmd/agent

## Repository layout

    cmd/agent/             simulation entry point
    pkg/edge/              telemetry state
    pkg/swarm/             agent registry and heartbeat handling
    pkg/nexus/             bounded in-memory priority queue
    proto/telemetry.proto  protocol schema draft
    docs/                  architecture assets and engineering walkthrough

See [docs/architecture.md](docs/architecture.md) for the component model and [docs/ENGINEERING_WALKTHROUGH.md](docs/ENGINEERING_WALKTHROUGH.md) for implementation details, test coverage, trade-offs, limitations, and technical discussion topics.

## Scope and limitations

This repository currently demonstrates an in-process simulation. It does not implement real aircraft interfaces, distributed networking, protobuf code generation, durable messaging, real-time guarantees, or flight-certified safety controls. Queue capacity is fixed at construction time and rejected packets are reported to the caller; no persistent queue or retry mechanism is implemented. Latency values printed by the demo are observations from a local simulation, not a verified latency SLO.

## Engineering workflow

Pull requests should include focused tests and explain behavior changes. GitHub Actions runs unit tests, go vet, and a build on pushes and pull requests.

See LICENSE for licensing terms.
