---
id: redis-l-007
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.4
lang: en
title: Choose Lists and Sets for application collections
summary: Model ordered work queues with Lists and unique membership with Sets using redis-py.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/lists/
  title: Redis Lists
  checked: '2026-12-13'
  expect:
  - 'Queue pattern: Use LPUSH to add items and RPOP to remove them in FIFO order'
- url: https://redis.io/docs/latest/develop/data-types/sets/
  title: Redis Sets
  checked: '2026-12-13'
  expect:
  - A Redis Set is an unordered collection of unique strings
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide
  checked: '2026-12-13'
  expect:
  - The Python client for Redis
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
A regional support team has a small dispatch service that accepts repair tickets. Dispatchers need to see tickets in arrival order, while the service must also answer whether a ticket is already assigned to a particular response group. The team currently stores both views in Python lists, so each worker downloads a growing collection and performs duplicate checks locally. You will choose Redis collections that fit each operation and use redis-py to maintain them.
:::

## What you need to know

### Model the operation, not the word “collection”

Redis Lists and Sets both hold multiple string values, but they make different promises. A List preserves positional order and permits repeated values. A Set represents unique membership without a defined order. Before selecting a structure, write down the operations the application needs: append, remove by value, inspect a bounded range, test membership, or compute overlap. The structure should make the frequent operation natural and keep edge cases visible.

In the dispatch example, arrival order is meaningful. A list can hold ticket identifiers in that order. A set can hold ticket identifiers assigned to a group because membership and uniqueness matter more than order. If the application needs both views, keep both representations deliberately and update them through one controlled code path. They are separate data structures. Redis does not infer a set membership change from a list push.

### Lists represent ordered sequences

List commands operate on the ends or positions of a sequence. `LPUSH` and `RPUSH` insert at the left or right end. `LPOP` and `RPOP` remove and return an end element. `LRANGE` reads a range by zero-based indexes, with the stop index included. A queue convention must define which end receives new work and which end workers consume. For example, `RPUSH` followed by `LPOP` gives oldest-first consumption. Reversing one side changes the behavior, so name and document the convention.

Lists are not automatically durable business queues. A process that pops an item has removed it from the list; if that process crashes before completing work, another worker will not see that item in the original queue. For reliable work delivery, use a design with acknowledgement and recovery semantics, such as Redis Streams or an application-level processing list. A basic List is appropriate for a simple ordered collection, bounded recent history, or a queue whose loss behavior is acceptable and handled elsewhere.

Index access is another tradeoff. Reading a range from the head suits small pages and diagnostics. Repeatedly reading deep offsets is a poor pagination design for a growing sequence. Lists allow duplicate identifiers, which may be useful for events but wrong for unique assignments.

### Sets represent unique membership

Set members are unique strings. `SADD` inserts one or more members and ignores duplicates. `SISMEMBER` checks one member; `SMISMEMBER` checks multiple members where the server version and client command support it. `SREM` removes named members. `SCARD` returns the number of unique members. `SMEMBERS` retrieves every member, but the result order is not guaranteed. Use it only when the full set is appropriately small or the full result is truly needed.

Set algebra answers relationship questions. `SINTER` finds shared members, `SUNION` combines members, and `SDIFF` returns members from the first set that are absent from later sets. Argument order matters for difference. Cost depends on input sizes, and a large result adds server work, network traffic, and client memory pressure. Prefer membership checks or bounded designs when they fit.

### Python values and key discipline

redis-py exposes Redis commands as methods on a client object. With the default response decoding disabled, returned string values are bytes. Setting `decode_responses=True` makes string responses easier to compare with Python `str` values. Choose one representation consistently. Do not compare bytes from Redis to text identifiers and silently assume they match.

Namespaced keys help distinguish collection purpose and ownership. For example, `support:queue:region-7` identifies a queue while `support:group:field:ticket-82` could identify group membership. The exact namespace is an application convention, not a Redis feature. Keep identifiers stable, avoid embedding sensitive data in key names, and define how a ticket moves between groups. If two related writes must not be observed halfway through by another client, treat atomicity as a separate concurrency requirement rather than assuming two method calls form one transaction.

## How it works in practice

The dispatch service stores ticket IDs in arrival order and keeps a separate membership set for each response group. The following example assumes a Redis instance has already been provisioned and its connection details are injected through the deployment environment. It uses redis-py’s synchronous client. The code creates a list and a set, enqueues one ticket, assigns it to a group, checks membership, and reads only the first few queue entries.

```python
import os
import redis

client = redis.Redis.from_url(
    os.environ["REDIS_URL"],
    decode_responses=True,
)

queue_key = "support:queue:region-7"
group_key = "support:group:field"
ticket_id = "ticket-82"

# New tickets go to the right; workers consume from the left.
client.rpush(queue_key, ticket_id)
client.sadd(group_key, ticket_id)

assigned = client.sismember(group_key, ticket_id)
next_tickets = client.lrange(queue_key, 0, 4)
print(assigned, next_tickets)
```

First, make the end convention explicit: `lpop` removes the first ticket inserted at the right. Second, use `sadd` because a repeated assignment leaves one member. With `decode_responses=True`, `lrange` yields text strings and membership returns a Boolean. Constrain diagnostic reads to indexes 0 through 4, not the full list.

This example deliberately has two writes. If a reader can act on intermediate state, a ticket may briefly appear in one structure but not the other. Decide whether this is acceptable. If not, use a transaction, Lua script, or a data model that avoids duplicating the fact. Also decide how to recover if a worker removes a queue entry and then fails. A basic pop is destructive. A production workflow that needs recovery should use a reliable delivery pattern instead of adding ad hoc retries around this snippet.

For bounded recent history, trim older items after appending and choose the cap from a retention requirement. Remove group membership with `srem` when assignment ends. Removing an absent member is safe for idempotent cleanup. List removal by value requires a deliberate `LREM` count and direction. Inspect the target key before live cleanup.

### Compare collection choices

| Requirement | List | Set | Practical decision |
|---|---|---|---|
| Preserve arrival or display order | Yes | No defined order | Use a List for a sequence |
| Prevent duplicate members | No | Yes | Use a Set for membership |
| Test whether an ID is present | Requires a scan or another index | `SISMEMBER` | Prefer a Set for frequent membership tests |
| Read a range by position | `LRANGE` | Not applicable | Use a List for bounded ordered views |
| Find overlap between groups | Not the natural operation | `SINTER` | Use Sets when overlap is a real query |
| Recover work after consumer failure | A plain pop does not provide acknowledgement | Not a queue | Choose a reliable queue design when required |

### Diagnostic follow-up

A worker removes a ticket from the queue, then crashes before updating assignment membership. The ticket is absent from the List but the Set still indicates assignment, and a basic pop has no acknowledgement or automatic recovery in this design. Correlate queue state, set membership, and the ticket's durable job record before deciding whether to requeue it. Use a documented recovery procedure for the specific ticket and ensure operators can detect duplicate processing. For a service that requires recovery after consumer failure, adopt a reliable delivery pattern rather than wrapping ad hoc retries around a destructive pop. Verify the resulting state in both structures after remediation.

:::predict A worker crashes after popping a ticket but before updating assignment state. Which records should be compared before requeueing, and what design limitation must be addressed?
Compare the ticket's durable record, queue membership, assignment Set, and any processing evidence before requeueing. A destructive pop has no acknowledgement or automatic recovery here. Use a documented per-ticket recovery path and a reliable delivery design if worker failure must not lose work.
:::

:::warning Common pitfalls
- **Pushing and popping from the same end by accident.** That creates last-in-first-out behavior. State the producer and consumer ends in code review.
- **Using `SMEMBERS` as a routine membership check.** It transfers the whole set. Use `SISMEMBER` for one identifier.
- **Assuming Set results have a stable order.** Sort in the application only when a complete, suitably small result needs display order.
- **Treating a List pop as acknowledged delivery.** A popped item is removed. Use a recoverable workflow when worker failure must not lose work.
- **Mixing bytes and strings.** Configure response decoding consistently and test boundaries with real Redis values.
- **Updating duplicate views without considering partial state.** Two commands are not automatically one atomic unit. Choose transaction or script semantics when readers need all-or-nothing visibility.
:::

:::exam-lens Exam focus
- Distinguish an ordered sequence from a unique membership collection.
- Select List ends to implement FIFO or LIFO behavior intentionally.
- Choose membership and set-algebra operations for group relationships.
- Recognize that full collection reads can be expensive and Set order is undefined.
- Identify when a basic List does not meet delivery and recovery requirements.
:::

## Summary

- Lists preserve order and allow duplicate string values.
- Sets provide unique membership without a guaranteed order.
- Match the structure to the operation that dominates the application path.
- In redis-py, response decoding affects whether returned values are bytes or strings.
- A basic pop removes an item and does not provide acknowledgement or recovery.
- Separate List and Set views require an explicit consistency decision.
