---
id: pcd-l-1.3b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.3]
lang: en
title: "Model records around transaction and query boundaries"
summary: "Choose structured or document models by access pattern, then preserve invariants with the database's supported transaction scope."
origin: ai-draft
sources:
  - url: https://cloud.google.com/firestore/docs/data-model
    title: "Firestore data model"
    checked: 2026-12-19
    expect: ["organized into collections", "key-value pairs"]
  - url: https://cloud.google.com/spanner/docs/transactions
    title: "Spanner transactions overview"
    checked: 2026-12-19
    expect: ["all operations in a transaction are atomic", "external consistency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A meal delivery application stores restaurants, menus, orders, and courier assignments. The first design puts every object in one database table and uses application code to coordinate related writes. A menu update sometimes succeeds while the order snapshot does not, leaving customer support unable to determine which price applied. The team must match data models to access patterns and identify where a transaction is needed.
:::

## What you need to know

### Model the read and write patterns first

Start by listing the application's operations: create an order, read a menu, update courier status, retrieve a customer's history, or aggregate orders by region. For each operation, record the key, expected read and write rate, transaction boundary, and acceptable staleness. The data shape alone does not determine the database. A document model can fit records naturally, while a relational model can express relationships and constraints. The access path determines the practical schema.

Firestore organizes data as documents within collections. A document contains fields and can contain subcollections. This supports flexible document-oriented access, but document boundaries matter. Data frequently read together may fit in one document if its size and update pattern permit. Repeating a small display field can simplify reads, but duplicated values require a clear update strategy. Unbounded child data should not be placed into one ever-growing document.

Relational services such as Cloud SQL and Spanner use tables, schemas, keys, and queries. Cloud SQL fits applications that need managed relational engines and established SQL compatibility. Spanner suits horizontally scalable relational workloads that need transactions and strong consistency across a distributed service. A key-value or wide-column access pattern may fit Bigtable, while analytical scans often belong in BigQuery rather than a transactional database.

### Transaction scope protects invariants

A transaction groups operations so that the database applies them atomically according to its transaction model. If an order must reserve inventory and record its payment state together, identify whether those records can share a transactional boundary. Spanner transactions provide atomic operations and external consistency. Firestore transactions also support atomic reads and writes within documented limits. The database's semantics and limits vary, so use the service documentation rather than assuming generic SQL behavior.

Transactions may conflict or retry. Application logic should be safe to repeat and should avoid side effects that cannot be rolled back inside the transaction, such as charging a payment provider. Use an outbox or a separate workflow when an external side effect must follow a committed database change. Design idempotency keys so retries do not create duplicate orders or charges.

### Consistency and replication affect user-visible results

Consistency describes which version of data a read can observe after writes. Firestore documents that reads return strongly consistent data. Spanner provides external consistency for transactions. Other databases and read configurations can have different behavior. The application should state what it requires. A user reading an order immediately after checkout may need a current result, while a dashboard can accept a delayed aggregate.

Replication provides durability and availability, but its topology and failover behavior differ by product. A multi-region configuration may improve resilience while changing latency or cost. A replica used for reads may not be suitable for an operation that needs the latest committed data. Match the read endpoint and consistency mode to the business requirement.

| Data need | Candidate model | Key design question |
|---|---|---|
| Related rows with atomic updates | Relational database | Which invariants need one transaction? |
| Flexible records read as a unit | Firestore document model | Which fields share an access and update lifecycle? |
| Large key-based operational workload | Bigtable | What row key supports the dominant lookup? |
| Historical aggregation across many rows | BigQuery | Should this be separated from transactional serving? |
| Binary images and exports | Cloud Storage | What metadata, retention, and access controls apply? |

## How it works in practice

The team models an order with immutable purchase details and a separate mutable fulfillment state. It stores a price snapshot on the order so a later menu change does not rewrite a completed purchase. Courier location updates use a separate record with an explicit retention policy. The team chooses a transactional store for order creation and an analytical path for reporting rather than making every request query the warehouse.

Before implementation, the team writes a transaction table: operations, read set, write set, failure response, and external side effects. It tests concurrent orders for the final item in stock. It tests a retry after a network timeout and confirms that the idempotency key returns the original order rather than creating a duplicate.

```text
Order transaction:
  read inventory item and current quantity
  if quantity is insufficient: return unavailable
  write order with price snapshot and idempotency key
  decrement available quantity
  commit database transaction
After commit:
  publish an order-created event using a retryable outbox process
  request payment authorization with the same idempotency key
```

The exact transaction API depends on the selected datastore. The pattern keeps the inventory invariant inside the database transaction and handles external services after commit. If event publication fails, the outbox remains available for retry. The event consumer must also be idempotent because delivery can repeat.

During load testing, the team measures reads and writes by operation instead of testing only a generic throughput. It checks contention on popular inventory items, index costs, data growth, and query patterns. It confirms the chosen database's consistency behavior and geographic configuration with a test that reads immediately after a committed write. The production design records why the datastore fits each access pattern.

:::warning Common pitfalls
- **Choosing a database from data shape alone.** Map read, write, transaction, and query patterns first.
- **Putting unbounded child data in one document.** Separate high-volume history into a bounded collection or table.
- **Updating external services inside a retried transaction.** Use idempotent post-commit workflows.
- **Assuming every replica returns the latest write.** Check service and read-mode consistency guarantees.
- **Using an analytics warehouse for every request.** Keep transactional and broad analytical workloads distinct.
- **Ignoring duplicate writes after retries.** Use idempotency keys and verify retry safety.
:::

:::exam-lens Exam focus
- Match Cloud SQL, Spanner, Firestore, Bigtable, BigQuery, and Cloud Storage to access patterns.
- Explain how document boundaries and subcollections shape Firestore schemas.
- Identify when an atomic transaction is needed to preserve an invariant.
- Distinguish application consistency needs from replication topology.
- Separate database commits from external side effects and make retries safe.
:::

### Evidence review

The data model should make the common read and write paths explicit. A document model can group fields commonly retrieved together, while a relational schema can represent relationships and constraints across records. Neither choice eliminates the need to identify invariants. Write down what must be true after each operation, which records change together, and which queries must be efficient. A profile update may be a single document write. A transfer between accounts has a cross-record invariant and needs transaction semantics supported by the selected database. Duplicating a display field can improve reads, but it creates a consistency responsibility. Define which copy is authoritative and how updates repair derived values. Review expected contention as well: a frequently updated shared counter can become a hotspot even if the schema looks simple. Validate the model with representative query and write tests.

:::predict Two account records show a transfer debit, but the credit is absent after an application timeout. Should the team add a retry to the second write or use a transaction boundary?
Use a transaction boundary that covers both account changes, with retry behavior appropriate to the database transaction API. Retrying only the credit can duplicate funds if the first request partially succeeded. Confirm atomic behavior and make the operation idempotent where required.
:::

## Summary

- Begin with concrete reads, writes, transaction boundaries, and scale expectations.
- Model records around the access pattern and data lifecycle.
- Use transactions to preserve invariants within a datastore's documented scope.
- Treat retries and external side effects as explicit design concerns.
- Validate consistency and replication behavior with the chosen service.
