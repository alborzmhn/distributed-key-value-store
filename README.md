
# Distributed Key-Value Store

A distributed replicated key-value store implemented in Go to explore consistency models, replication protocols, versioning, conflict resolution, and fault tolerance in distributed systems.

The project implements multiple replica nodes communicating over HTTP and supports both Eventual Consistency and Strong Consistency modes, together with automated experimental evaluation.

---

## Overview

This project demonstrates how replicated storage systems behave under different consistency guarantees.

Each replica is an independent process maintaining its own local storage while synchronizing updates with peer replicas.

The implementation allows comparing:

- Eventual Consistency
- Strong Consistency
- Replica synchronization
- Conflict resolution
- Failure handling
- Network delay impact

---

## Architecture

```

               Client
                  │
        ┌─────────┴─────────┐
        │                   │
        ▼                   ▼
   Replica 1  ◄────────────► Replica 2
        ▲                   ▲
        │                   │
        └─────────► Replica 3 ◄──────────┘

```

Every replica:

- runs as an independent HTTP server
- stores data locally
- exchanges replication messages with peer replicas
- maintains version information for every key

---

## Features

- Distributed replicated key-value store
- Independent replica nodes
- HTTP-based communication
- Eventual Consistency
- Strong Consistency (majority quorum)
- Versioned records
- Conflict detection
- Conflict resolution
- Replica synchronization
- Artificial network delay simulation
- Automated scenario execution
- Performance measurement

---

## Data Model

Each record contains:

```json
{
    "key": "x",
    "value": "10",
    "version": 3,
    "updated_by": "replica1"
}
```

---

# Consistency Models

## Eventual Consistency

- Local write is committed immediately.
- Replication happens asynchronously.
- Temporary stale reads may occur.
- All replicas eventually converge.

Advantages

- Low write latency
- High availability
- Better throughput

Trade-offs

- Temporary inconsistency
- Stale reads

---

## Strong Consistency

Writes succeed only after acknowledgement from a majority of replicas.

For three replicas:

```
Majority = 2
```

Advantages

- No stale reads
- Predictable behavior
- Strong consistency guarantees

Trade-offs

- Higher write latency
- Reduced availability during failures

---

# Versioning

Each update increments the record version.

Incoming updates are accepted only if:

- newer version
- or conflict resolution selects the incoming value

Older versions are rejected automatically.

---

# Conflict Resolution

Concurrent updates with identical versions are resolved using:

```
Larger Replica ID Wins
```

Example:

```
replica3 > replica2 > replica1
```

This guarantees deterministic convergence across all replicas.

---

# Failure Handling

Strong consistency requires a majority quorum.

If fewer than two replicas are available:

- PUT request fails
- HTTP 503 is returned
- Local write is rolled back

Eventual consistency continues serving writes asynchronously whenever possible.

---

# Network Delay Simulation

Artificial replication delay can be introduced:

```
--delay 0
--delay 500
--delay 2000
```

This enables measuring the impact of latency on replica convergence and stale reads.

---

# Experimental Scenarios

The project includes an automated scenario runner for evaluating distributed behavior.

### Scenario 1

Temporary inconsistency

Measures:

- stale reads
- convergence time

---

### Scenario 2

Replica failures

Evaluates:

- write availability
- majority quorum
- rollback behavior

---

### Scenario 3

Concurrent conflicting updates

Evaluates:

- version conflicts
- deterministic conflict resolution

---

### Scenario 4

Network delay

Measures:

- convergence time
- write latency
- stale reads

under different artificial network delays.

---

# Components

```
replica/
    main.go

client/
    main.go
    scenario_runner.go

configs/
    replica1.json
    replica2.json
    replica3.json

results/
```

---

# Running

Replica 1

```bash
go run replica/main.go \
  --config configs/replica1.json \
  --mode eventual
```

Replica 2

```bash
go run replica/main.go \
  --config configs/replica2.json \
  --mode eventual
```

Replica 3

```bash
go run replica/main.go \
  --config configs/replica3.json \
  --mode eventual
```

For strong consistency:

```bash
--mode strong
```

---

# Running Experiments

Example:

```bash
go run client/scenario_runner.go \
--mode eventual scenario1
```

Available scenarios:

```
scenario1
scenario2
scenario3
scenario4
```

Results are automatically stored inside:

```
results/
```

---

# Technologies

- Go
- HTTP
- JSON
- Distributed Systems
- Replication
- Versioning
- Quorum-based Consistency

---

# Future Improvements

- Vector Clocks
- Raft Consensus
- Paxos
- gRPC Communication
- Persistent Storage
- Docker Deployment
- Kubernetes Deployment
- Metrics Dashboard
- Prometheus Integration
