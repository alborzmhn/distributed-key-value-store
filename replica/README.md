# Replica Service

## Overview

This component implements a replicated key-value store replica for the Distributed Systems course project.

Each replica runs as an independent HTTP service and maintains its own local copy of the data. Replicas communicate through HTTP requests and support both **Eventual Consistency** and **Strong Consistency** modes.

The replica provides:

* Local key-value storage
* GET and PUT operations
* Replica-to-replica synchronization
* Versioning support
* Conflict resolution
* Artificial network delay simulation
* Majority-based strong consistency

---

## Architecture

Each replica runs as a separate process.

Example deployment:

Replica1 (localhost:8001)

Replica2 (localhost:8002)

Replica3 (localhost:8003)

Each replica stores data locally and communicates with its peers through HTTP.

Communication endpoints:

* `/get`
* `/put`
* `/replicate`

---

## Data Model

Each stored value is represented by the following structure:

```json
{
  "key": "x",
  "value": "10",
  "version": 3,
  "updated_by": "replica1"
}
```

Fields:

| Field      | Description                      |
| ---------- | -------------------------------- |
| key        | Record key                       |
| value      | Stored value                     |
| version    | Version number                   |
| updated_by | Replica that produced the update |

---

## Configuration

Each replica is configured using a JSON configuration file.

Example:

```json
{
  "id": "replica1",
  "address": "localhost:8001",
  "peers": [
    "http://localhost:8002",
    "http://localhost:8003"
  ]
}
```

Configuration fields:

| Field   | Description                 |
| ------- | --------------------------- |
| id      | Replica identifier          |
| address | HTTP address of the replica |
| peers   | List of peer replicas       |

---

## Running a Replica

### Eventual Consistency Mode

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

---

### Strong Consistency Mode

Replica 1

```bash
go run replica/main.go \
  --config configs/replica1.json \
  --mode strong
```

Replica 2

```bash
go run replica/main.go \
  --config configs/replica2.json \
  --mode strong
```

Replica 3

```bash
go run replica/main.go \
  --config configs/replica3.json \
  --mode strong
```

---

### Running with Artificial Delay

Example:

```bash
go run replica/main.go \
  --config configs/replica1.json \
  --mode eventual \
  --delay 500
```

Available examples:

```bash
--delay 0
--delay 500
--delay 2000
```

The delay is applied before replication messages are sent to peer replicas.

---

## API Endpoints

### GET /get

Returns the current value for a key.

Request:

```http
GET /get?key=x
```

Successful response:

```json
{
  "key": "x",
  "value": "10",
  "version": 1,
  "updated_by": "replica1"
}
```

---

### POST /put

Creates or updates a value.

Request:

```json
{
  "key": "x",
  "value": "10"
}
```

---

### POST /replicate

Internal endpoint used by replicas to exchange updates.

This endpoint is not intended for direct client use.

Request:

```json
{
  "key": "x",
  "value": "10",
  "version": 1,
  "updated_by": "replica1"
}
```

---

## Versioning

Every key maintains a version number.

Rules:

* New keys start with version 1.
* Each successful update increments the version.
* Incoming updates with older versions are rejected.
* Newer versions always replace older versions.

Example:

Version 1 → Version 2 → Version 3

This prevents old replication messages from overwriting newer data.

---

## Conflict Resolution

Conflicts occur when two replicas generate different values with the same version.

Example:

Replica1:

```json
{
  "key": "x",
  "value": "100",
  "version": 1,
  "updated_by": "replica1"
}
```

Replica2:

```json
{
  "key": "x",
  "value": "200",
  "version": 1,
  "updated_by": "replica2"
}
```

Conflict policy:

**Replica with the larger replica ID wins.**

Result:

```
replica2 > replica1
```

Final value:

```json
{
  "key": "x",
  "value": "200",
  "version": 1,
  "updated_by": "replica2"
}
```

---

## Failure Handling

Strong consistency mode includes majority validation.

If a majority of replicas is unavailable:

* The PUT operation fails.
* HTTP status 503 is returned.
* The local update is rolled back.

This prevents inconsistent committed writes.

---

## Logging

The replica produces logs for:

* Local writes
* Incoming replications
* Version rejections
* Conflict resolution decisions
* Replication failures
* Strong consistency acknowledgements
* Rollback operations

These logs are useful for debugging and analyzing replication behavior.
