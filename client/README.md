# Client Tools

## Overview

This folder contains client-side tools used to interact with the distributed key-value store and execute experimental scenarios.

The client component consists of two programs:

| File                 | Purpose                                                        |
| -------------------- | -------------------------------------------------------------- |
| `main.go`            | Command-line client for PUT, GET, and replication requests     |
| `scenario_runner.go` | Automated test scenarios used to evaluate consistency behavior |

These tools communicate with replica servers through HTTP APIs.

---

# 1. main.go

## Purpose

`main.go` is a lightweight command-line client used to interact with replicas.

Supported operations:

* PUT
* GET
* REPLICATE (used for testing conflict scenarios)

---

## Build and Run

General syntax:

```bash
go run client/main.go <command> [options]
```

---

## PUT Operation

Stores a key-value pair on a replica.

Example:

```bash
go run client/main.go put \
  --replica http://localhost:8001 \
  --key x \
  --value 10
```

Request:

```json
{
  "key": "x",
  "value": "10"
}
```

---

## GET Operation

Retrieves a value from a replica.

Example:

```bash
go run client/main.go get \
  --replica http://localhost:8002 \
  --key x
```

Example response:

```json
{
  "key": "x",
  "value": "10",
  "version": 1,
  "updated_by": "replica1"
}
```

---

## REPLICATE Operation

Sends a replication message directly to a replica.

This operation bypasses the normal PUT path and is useful for testing:

* Version conflicts
* Concurrent updates
* Conflict resolution policies

Example:

```bash
go run client/main.go replicate \
  --replica http://localhost:8003 \
  --key x \
  --value 200 \
  --version 1 \
  --updated_by replica2
```

Request:

```json
{
  "key": "x",
  "value": "200",
  "version": 1,
  "updated_by": "replica2"
}
```

---

## Command Reference

### PUT

```bash
go run client/main.go put \
  --replica <url> \
  --key <key> \
  --value <value>
```

Required arguments:

| Argument | Description        |
| -------- | ------------------ |
| replica  | Target replica URL |
| key      | Key name           |
| value    | Value              |

---

### GET

```bash
go run client/main.go get \
  --replica <url> \
  --key <key>
```

Required arguments:

| Argument | Description        |
| -------- | ------------------ |
| replica  | Target replica URL |
| key      | Key name           |

---

### REPLICATE

```bash
go run client/main.go replicate \
  --replica <url> \
  --key <key> \
  --value <value> \
  --version <number> \
  --updated_by <replica>
```

Required arguments:

| Argument   | Description        |
| ---------- | ------------------ |
| replica    | Target replica URL |
| key        | Key name           |
| value      | Value              |
| version    | Version number     |
| updated_by | Replica identifier |

---

# 2. scenario_runner.go

## Purpose

`scenario_runner.go` automates the experimental evaluation of the distributed system.

The runner executes predefined scenarios and records measurements such as:

* PUT latency
* GET latency
* Convergence time
* Stale reads
* Conflict resolution results
* Failure handling behavior

Results are printed to the console and stored in the `results/` directory.

---

## Running Scenarios

General syntax:

```bash
go run client/scenario_runner.go <scenario>
```

---

## Scenario 1 – Temporary Inconsistency

Purpose:

Evaluate eventual consistency behavior after a write operation.

Measures:

* Convergence time
* Number of stale reads

Run:

```bash
go run client/scenario_runner.go scenario1
```

Expected behavior:

### Eventual Mode

* Temporary stale reads may occur.
* Replicas converge after replication completes.

### Strong Mode

* Stale reads should be zero.
* Convergence time should be near zero.

---

## Scenario 2 – Failure Handling

Purpose:

Evaluate system behavior when replicas become unavailable.

Measures:

* Write availability
* Majority requirements

Run:

```bash
go run client/scenario_runner.go scenario2
```

Expected behavior:

### Eventual Mode

Writes usually succeed even when some replicas are unavailable because replication is asynchronous.

### Strong Mode

Writes fail if a majority of replicas cannot acknowledge the update.

Expected status:

```text
503 Service Unavailable
```

---

## Scenario 3 – Concurrent Conflict

Purpose:

Evaluate conflict resolution.

The scenario injects two updates with:

* identical version numbers
* different values
* different replica IDs

Run:

```bash
go run client/scenario_runner.go scenario3
```

Expected behavior:

Conflict resolution policy:

```text
Larger Replica ID Wins
```

Example:

```text
replica2 > replica1
```

Therefore:

```text
Value from replica2 becomes the final value.
```

---

## Scenario 4 – Network Delay Impact

Purpose:

Measure the impact of replication delay on system behavior.

Run replicas with different delays:

```bash
--delay 0
--delay 500
--delay 2000
```

Run:

```bash
go run client/scenario_runner.go scenario4
```

Measurements:

* Convergence time
* Stale reads
* Write latency

Expected behavior:

### Eventual Mode

Increasing delay leads to:

* Longer convergence times
* More stale reads

### Strong Mode

Increasing delay primarily affects:

* Write latency

Stale reads should remain close to zero.

---

# Results Directory

Scenario outputs are automatically saved to:

```text
results/
```

Example files:

```text
results/scenario1.txt
results/scenario2.txt
results/scenario3.txt
results/scenario4.txt
```

These files can be used directly when preparing the project report.

---

# Typical Workflow

Start replicas:

```bash
go run replica/main.go --config configs/replica1.json --mode eventual
go run replica/main.go --config configs/replica2.json --mode eventual
go run replica/main.go --config configs/replica3.json --mode eventual
```

Run a scenario:

```bash
go run client/scenario_runner.go scenario1
```

Inspect generated results:

```text
results/scenario1.txt
```

Repeat the same experiment using:

```bash
--mode strong
```

to compare consistency models.
