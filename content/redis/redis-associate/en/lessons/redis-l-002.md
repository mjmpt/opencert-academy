---
id: redis-l-002
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.1
lang: en
title: Model a service workflow with Redis collections
summary: Translate queues, membership, rankings, and record updates into distinct Redis operations with redis-py.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types (Redis)
  checked: '2026-12-13'
  expect:
  - tradeoffs in terms of performance, memory usage, and functionality
- url: https://redis.io/docs/latest/develop/data-types/hashes/
  title: Redis hashes (Redis)
  checked: '2026-12-13'
  expect:
  - Returns all fields and values in a hash
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python) (Redis)
  checked: '2026-12-13'
  expect:
  - Connect your Python application to a Redis database
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A facilities team runs an internal repair service. New jobs arrive throughout the day, dispatchers need to claim the next job, supervisors need to see which crews can handle each specialty, and managers want a prioritized view. The original Python service put all jobs in a JSON string and sorted them in application memory. A growing work queue now causes needless data transfer and makes duplicate specialty tags hard to notice.
:::

## What you need to know

### Model the query, not just the entity

A Redis model can distribute an application's logical entity across keys to support different operations. One hash can hold a job's current descriptive fields. A list can hold FIFO work waiting for processing. A set can represent the distinct capabilities assigned to a crew. A sorted set can maintain a ranking. The data model should name each view according to the behavior it promises, such as `pending` for queue order or `priority` for score order.

A structure does not automatically maintain every other structure that refers to the same entity. If a job changes from pending to assigned, the service must update the queue and record. If one update succeeds and another fails, the model can temporarily disagree. Redis supports atomic command patterns, but the client must issue the right operation and the chosen semantics must match the requirement. Do not call a set of sequential Python statements “atomic” merely because they run in one function.

### Lists are sequences

A list is appropriate when insertion and removal at the ends define the workflow. For a simple FIFO queue, add new identifiers at one end and remove from the other. The direction must be consistent across all producers and consumers. A list can contain repeated values, so it does not enforce one occurrence per job. If the same producer retries an enqueue, the application needs an idempotency check or a different design. A list's position is not the same concept as a numeric priority score.

### Sets represent membership

A set stores unique members, which makes it useful for labels, feature flags, or membership groups when ordering is irrelevant. Additions are naturally idempotent for the same member. Removing a member from a set expresses that the membership no longer applies. If the application needs to preserve repeated events, a set loses that multiplicity and is the wrong model. If the application needs sorted access by timestamp or score, a sorted set expresses that requirement more directly.

### Sorted sets represent ranking

A sorted set stores a score for each unique member. Updating the score changes where the member appears in score order. This is useful for ranking jobs, tracking a leaderboard, or scheduling by an application-defined numeric value. Decide what the score means, which direction is preferred, and how ties should be handled by the application. Do not assume insertion order is retained as a tie-breaking contract unless the documentation for the exact command and version says so.

### Keep records and indexes coherent

A hash is a convenient location for a job's current state and metadata, while lists and sets answer other questions. Namespaced keys make those roles visible. A job identifier can appear in the record key and in an index key. The application should define lifecycle transitions: when a job is created, claimed, cancelled, or completed, which keys change? Document that mapping so a repair tool can inspect it without guessing.

A read path should be as selective as practical. `HGET` retrieves one field. `HGETALL` returns every field and value, which is convenient for a small record but can be wasteful for a large hash or a high-frequency request. Redis command references classify operations by behavior and complexity; application developers should still measure payload sizes and call patterns in their own workload. Avoid fetching an entire dataset to Python just to perform a membership or ordering operation Redis already provides.

## How it works in practice

The following service uses a list for FIFO pending work, a set for crew capabilities, and a hash for job state. It creates a separate sorted set for a supervisor's priority board. The example uses explicit keys and redis-py commands. A connected client `r` should use a deliberate response-decoding policy so identifiers are consistently strings in Python.

```python
job_id = "job-581"
job_key = f"facility:job:{job_id}"

r.hset(job_key, mapping={
    "state": "pending",
    "site": "west-wing",
    "requester": "fac-204",
})
r.lpush("facility:queue:pending", job_id)
r.zadd("facility:jobs:priority", {job_id: 12.0})
r.sadd("facility:crew:electrical", "crew-8", "crew-11")

next_job = r.rpop("facility:queue:pending")
crew_can_handle = r.sismember("facility:crew:electrical", "crew-8")
job_state = r.hget(job_key, "state")
priority_view = r.zrange("facility:jobs:priority", 0, 4, withscores=True)
```

`LPUSH` followed by `RPOP` provides a FIFO convention: newer items are inserted on the left and the oldest item is removed on the right. Verify that every producer and consumer follows this same convention. If one consumer uses the opposite ends, it changes the queue behavior. The list operation removes the item from the queue, but the sample does not change the hash state. A real claim flow must update the job record and handle failure between steps.

`SADD` stores each crew identifier once. A repeated addition does not create duplicate membership. `SISMEMBER` asks a direct question without returning every crew member. The priority sorted set uses the job identifier as its member. `ZRANGE` returns the lowest scores first unless the application uses the reverse variant. If lower numeric values mean more urgent, that is consistent with the example. If higher values mean more urgent, either reverse the read or define a transformed score carefully. Use one convention across writers, dashboards, and repair scripts.

A safe rollout starts with a small sample in a non-production database. Seed a test job, inspect its key types with `TYPE`, and verify expected values with narrow reads. Then exercise the full lifecycle, including retries, duplicate enqueue attempts, claim failures, and cancellation. Do not use `KEYS *` against a busy production database to discover the model. Maintain an explicit list of known key patterns and inspect specific identifiers or use an approved incremental scan process when inventory is needed.

## Comparison

| Requirement | Structure | Why it fits | What it does not provide by itself |
|---|---|---|---|
| FIFO work at sequence ends | List | Enqueue and dequeue at opposite ends | Duplicate prevention or job state transition |
| Unique crew capabilities | Set | Membership is unique and directly testable | Ordering or repeated occurrence counts |
| Supervisor ranking | Sorted set | Each member has a numeric score | Business meaning for score or lifecycle consistency |
| Current job fields | Hash | Field-level reads and updates | Automatic queue/index maintenance |

### Diagnostic follow-up

A pending job appears twice in the list after a producer retry, while the crew set still reports one membership and the priority board has one member. The different outcomes are expected from the structures: a Set suppresses duplicate membership, while a List permits repeated entries. Before deleting list values, inspect the exact queue and determine whether both entries refer to one logical job or two valid attempts. Check the job hash state and any active claim record. Then make the producer idempotent or introduce a coordinated enqueue rule; do not assume that changing the priority score also removes duplicate queue entries. Test retries and cancellation against a disposable job before rollout.

:::predict A producer retry creates two identical job IDs in the pending List, while the Set and sorted set each show one member. What does this tell the operator, and what should be verified before cleanup?
List entries are ordered occurrences and may repeat; Set and sorted-set membership is unique per member. Inspect the specific queue positions, job state, and claim status to distinguish a duplicate enqueue from two intended attempts. Then correct producer idempotency and test the lifecycle.
:::

```oca-lab
{
  "id": "redis-l-002-repair-a-duplicate-pendin",
  "type": "branch",
  "title": "Repair a duplicate pending job",
  "prompt": "Follow the data model evidence before changing queue state.",
  "trademark": "Illustrative Redis administration exercise based on Redis documentation. OpenCert Academy is independent of Redis.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A job ID appears twice in the pending List, once in the crew Set, and once in the priority sorted set. What should be checked first?",
      "choices": [
        {
          "label": "Inspect the exact list positions, job hash state, and claim status to determine whether this is one retried enqueue or two valid occurrences.",
          "verdict": "best",
          "outcome": "The operator establishes the lifecycle meaning before deleting data.",
          "explain": "A List can contain duplicates while Set and sorted-set members are unique.",
          "next": "second"
        },
        {
          "label": "Delete every occurrence of the job ID immediately.",
          "verdict": "avoid",
          "outcome": "A valid pending job may be removed from dispatch.",
          "explain": "Confirm the queue occurrence and job state before cleanup."
        },
        {
          "label": "Rewrite the whole service data model into a JSON string.",
          "verdict": "avoid",
          "outcome": "The change does not establish the intended queue lifecycle and affects unrelated views.",
          "explain": "Use the existing structure semantics to isolate the issue."
        }
      ]
    },
    "second": {
      "prompt": "Evidence shows the same job was enqueued twice by a retried producer, and no worker has claimed it. What is the safe correction?",
      "choices": [
        {
          "label": "Clear the entire pending queue and repopulate it from memory.",
          "verdict": "avoid",
          "outcome": "Other work can be lost and ordering may change.",
          "explain": "Limit repair to the confirmed job occurrence."
        },
        {
          "label": "Change the score so the job appears only once in the priority board.",
          "verdict": "avoid",
          "outcome": "A sorted-set score does not alter duplicate List entries.",
          "explain": "Fix the producer/list lifecycle separately from ranking."
        },
        {
          "label": "Remove only the confirmed duplicate occurrence through the approved procedure, then make producer enqueue idempotent and test retries with a disposable job.",
          "verdict": "best",
          "outcome": "The correction addresses the duplicate while preserving the valid queue entry.",
          "explain": "Verify queue order, job state, and priority member after the test."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Mixing list ends across workers.** That silently changes FIFO to LIFO or another ordering. Document and test the direction.
- **Expecting a list to deduplicate.** Use an idempotent application workflow or a structure that enforces unique membership.
- **Using a set for a ranked result.** A set has no score ordering. Use a sorted set if rank is part of the query.
- **Treating several client calls as one transaction.** A Python function boundary does not create Redis atomicity.
- **Fetching all fields on every read.** Use field-specific commands when the caller needs only one value.
- **Deleting suspicious production keys to resolve a model mismatch.** Inspect type, producer, and ownership before applying a correction.
:::

:::exam-lens Exam focus
- Map sequence, membership, and rank requirements to lists, sets, and sorted sets.
- Identify the difference between a job's record and its secondary indexes.
- Reason about duplicate behavior and update lifecycle.
- Read a redis-py example by the Redis operation it invokes.
:::

## Summary

- Lists model ordered sequences, sets model unique membership, and sorted sets model scored ranking.
- Hashes keep record fields addressable independently.
- Separate indexes require a lifecycle and repair plan.
- Use selective reads and production-safe inspection methods.
- Redis data type choice follows the application's required operations.
