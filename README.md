# paper_trail_golang

**Audit logging for [GORM](https://gorm.io), inspired by Ruby's [PaperTrail](https://github.com/paper-trail-gem/paper_trail).**
Every create, update and delete your service makes through GORM becomes a structured audit event on **Kafka**, ready for any downstream consumer (for example, a MongoDB audit store), with no audit code in your business logic.

Built while working on Go microservices at Vegrow, where it fed a MongoDB audit consumer.

---

## How it works

```mermaid
flowchart LR
    A[Your service<br/>GORM Create / Update / Delete] --> B[GORM callbacks<br/>registered by auditer]
    B --> C[AuditLog event<br/>table, row, user, metadata]
    C -->|after commit| D[(Kafka topic)]
    D --> E[Audit consumer<br/>e.g. MongoDB]
```

1. `auditer` registers GORM callbacks for **create**, **update** and **delete**.
2. Each callback captures the affected rows and builds an `AuditLog` event.
3. Events are published to a Kafka topic with a synchronous [Sarama](https://github.com/IBM/sarama) producer, asynchronously from your request path.
4. A separate consumer (not part of this repo) stores them, for example in MongoDB.

## Features

- **Zero-touch auditing.** Global callbacks audit every GORM write once configured.
- **Transaction-aware.** Inside a `Txn`, audits are buffered in the context and **published only after `Commit()`**, so rolled-back changes are never emitted.
- **Who and why.** Attach a user ID and free-form metadata (request ID, source, etc.) to every audit in a transaction.
- **Deletes keep the old data.** Before a `DELETE` runs, the statement is rewritten to `SELECT *` with the same `WHERE`, so the event contains the full rows being removed.
- **Bulk updates (optional).** For `Updates(map...)` / column updates where GORM has no struct, the `UPDATE` can be converted to a `SELECT` (via `sqlparser`) to fetch the affected rows.
- **Panic-safe transactions.** `HandleTransaction()` rolls back on panic and commits otherwise.

## Installation

```bash
go get github.com/DejoeNithin/paper_trail_golang
```

```go
import auditer "github.com/DejoeNithin/paper_trail_golang"
```

Requires GORM v2 with the **MySQL** driver.

## Quick start

### 1. Configure once at startup

```go
err := auditer.SetConfigs(auditer.Config{
    Service:                 "orders-service",
    DB:                      db,   // your *gorm.DB (MySQL)
    RegisterGlobalCallbacks: true, // audit every GORM write on db
    UseQueryConversionLogic: true, // capture rows for map/column updates
    PushToAuditLogMS:        true, // publish to Kafka
    AuditLogConfig: auditer.AuditLogConfig{
        KafkaBrokerURLs: []string{"localhost:9092"},
        Topic:           "audit_logs",
    },
    EnableDebugLogs: false,
})
if err != nil {
    log.Fatal(err)
}
```

With `RegisterGlobalCallbacks: true`, ordinary GORM calls are audited automatically:

```go
db.Create(&Order{Status: "NEW"})          // -> INSERT event
db.Model(&order).Update("status", "PAID") // -> UPDATE event
db.Delete(&order)                         // -> DELETE event (with the deleted row)
```

### 2. Transactions with user and metadata

```go
txn, tx := auditer.Begin()
defer txn.HandleTransaction() // rollback on panic, commit otherwise

txn.SetUserId(currentUser.ID)
txn.AddMetaData("request_id", reqID)

tx.Create(&Payment{OrderID: order.ID, Amount: 499})
tx.Model(&order).Update("status", "PAID")

// On commit, all audits from this transaction are published together.
```

## Event format

Each message on the topic is JSON:

```json
{
  "service": "orders-service",
  "event": "UPDATE",
  "resource": "orders",
  "resource_id": 42,
  "record_changes": { "orders": { "ID": 42, "Status": "PAID" } },
  "user": { "id": 7 },
  "meta_data": { "request_id": "c1f3..." },
  "timestamp": "2024-03-01T10:15:30Z"
}
```

`event` is one of `INSERT`, `UPDATE`, `DELETE`. Rows without a resolvable ID are skipped.

## Configuration

| Field | Description |
|---|---|
| `Service` | Name stamped on every event |
| `DB` | Your `*gorm.DB` (MySQL) |
| `RegisterGlobalCallbacks` | Audit all writes on `DB` |
| `UseQueryConversionLogic` | Convert `UPDATE` to `SELECT` to capture rows for non-struct updates |
| `PushToAuditLogMS` | Publish events to Kafka |
| `AuditLogConfig.KafkaBrokerURLs` | Kafka brokers |
| `AuditLogConfig.Topic` | Topic for audit events (required when publishing) |
| `DefaultUserId` | Fallback user ID |
| `EnableDebugLogs` | Verbose zap logging |
| `IsTestEnv` | No-op mode for unit tests (no DB or Kafka needed) |

## Limitations and roadmap

- **MySQL only** for now (the transaction DB is opened with the MySQL driver).
- **PaperTrail-style version table** (`PushVersionInDB`) is **not implemented yet**; Kafka publishing is the supported path.
- `Actions` and `SkipTables` are accepted in the config but **not applied yet**.
- No test suite yet. Contributions welcome.

## Contributing

Issues and pull requests are welcome.
