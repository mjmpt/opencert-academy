---
id: redis-l-001
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-1.1
lang: en
title: Match a Redis structure to the access pattern
summary: Choose strings, hashes, JSON, lists, sets, and sorted sets by the operations a Python application needs.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/data-types/
  title: Redis data types (Redis)
  checked: '2026-12-13'
  expect:
  - Redis is a data structure server
- url: https://redis.io/docs/latest/develop/data-types/compare-data-types/
  title: Compare data types (Redis)
  checked: '2026-12-13'
  expect:
  - Choose the best Redis data type for your task
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python) (Redis)
  checked: '2026-12-13'
  expect:
  - Python client for Redis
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
A regional equipment service has a Python portal that shows work orders, technician queues, and a live dispatch board. The first implementation stores every record as one serialized string. A change to one field requires reading and rewriting the whole value, and the team has no direct way to ask which technicians are waiting or to order urgent work. You need to map each feature to the operations it performs before choosing Redis structures.
:::

## What you need to know

### Start with operations

Redis offers native structures rather than only opaque byte strings. The right first question is not whether a record resembles a database row. Ask how the application reads, updates, groups, orders, and expires the data. A dashboard that reads one profile field differs from a queue that removes its oldest item. The data type determines which operations Redis performs directly and which logic the application builds around results.

A Redis key identifies one value, and the value has a type. Commands operate on that type. Trying a hash command against a key that currently contains a string causes a wrong-type error. That is a useful signal that a writer or model assumption differs from reality. It is not a request to delete the key and retry. Inspect the producer, read the key type, and establish which representation the application expects before changing production data.

### Common structures and their shape

A string stores a byte sequence and works well for a single scalar, a small serialized object, or a cache entry. If the application always reads and replaces the whole value, a string can be appropriate. If callers need independent fields, a hash exposes those fields directly. A hash fits a flat record such as work-order status, depot, and assigned technician. It supports field-level reads and updates without making the application parse a complete JSON document for every change.

Redis JSON stores JSON values and supports path-oriented work with nested structures when the Redis deployment provides the JSON capability. It suits records whose nested shape and path updates matter. Do not assume a JSON command exists on every Redis server solely because redis-py can send commands. Confirm the deployment supports the module or feature and use the matching client API. A JSON document and a hash are both record-like, but they have different value models and command families.

Lists represent ordered sequences. They are useful when the application needs operations at sequence ends, such as appending incoming work or taking the next item. Sets represent unique membership with no application-defined order. They support questions such as whether a technician belongs to an active team or which tags are present. Sorted sets associate each unique member with a score, so the application can retrieve members by score order, such as dispatch priority or a timestamp rank.

### Choose for the dominant operation

A structure should make the common operation clear and compact. For a profile that changes one independent field, a hash is often simpler than encoding and decoding a whole document. For a ranked board, a sorted set directly expresses member-plus-score ordering. A set is the natural choice for unique membership when order does not matter. A list is not a substitute for a set when duplicate members must be prohibited, and a set is not a substitute for a sorted set when rank is part of the requirement.

Some models require more than one structure. A work order might have a hash for current fields and a sorted set for dispatch order. The application must keep related updates consistent. Commands on different keys are not automatically one indivisible update. If correctness depends on both, choose an atomic design and understand transaction behavior. Each extra index adds update and repair work.

### Values and client boundaries

Redis command protocols return values that the client maps into Python types. With redis-py, a normal client can be created with `redis.Redis.from_url(...)`, and commands are exposed as methods such as `hset`, `hget`, `sadd`, and `zadd`. The stored representation is still governed by the server-side Redis type. Decide whether the application wants bytes or decoded text, and configure the client consistently. Avoid silently mixing binary values and text assumptions across code paths.

The Python track does not change the underlying data structure semantics. `r.sadd(key, member)` is still a set operation, and other client tracks call the same Redis command family through their own APIs. When reading a question or a production design, separate the choice of structure from the syntax of the selected client. A Python example should not be generalized into a claim that the exam is offered in Python as its language; the guide calls English the exam language and lists Python as a client track.

## How it works in practice

The dispatch portal needs a flat work-order record, a unique set of active skills, and a priority board. The following example makes those separate access patterns visible. It uses redis-py method forms and assumes a client named `r` has already been configured and connected.

```python
import redis

r = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)

r.hset("workorder:{842}:record", mapping={
    "status": "open",
    "depot": "north",
    "technician": "t-17",
})
r.sadd("workorder:{842}:skills", "hydraulics", "electrical")
r.zadd("dispatch:priority", {"842": 30.0})

status = r.hget("workorder:{842}:record", "status")
needs_electrical = r.sismember("workorder:{842}:skills", "electrical")
next_order = r.zrange("dispatch:priority", 0, 0, withscores=True)
```

First, the hash keeps mutable scalar fields grouped under one record key. `HSET` creates or changes fields and leaves unrelated fields in place. The portal can fetch `status` without retrieving the other fields. Second, the set stores skill labels without duplicates. Re-adding `electrical` does not create another copy. Third, the sorted set stores the order identifier as a member and its priority as a score. `ZRANGE` reads members in ascending score order by default, so this example returns the lower score first. If the business rule wants the highest score first, use a reverse range or deliberately define the score convention and test it.

The curly braces in these example keys are a deliberate hash tag for Redis Cluster deployments that use multi-key operations on related records. If the deployment is standalone, they remain ordinary characters in the key name. Do not add them mechanically to every key. Follow the platform's cluster guidance when a future transaction or script needs keys in the same slot.

These commands are separate requests. A failure can leave the hash updated while the set or board is stale. Define a repair strategy or a coordinated atomic operation if partial state violates a business invariant. Identify which cross-key consistency requirements are strict.

## Comparison

| Need | Suitable structure | Typical Python operation | Main tradeoff |
|---|---|---|---|
| Replace or fetch one scalar/cache value | String | `set`, `get` | Application owns serialization for composite values |
| Read or update independent flat fields | Hash | `hset`, `hget`, `hgetall` | Fields are not nested JSON paths |
| Work with nested JSON paths | JSON | Deployment-specific JSON API | Requires JSON support and its command interface |
| Process an ordered sequence at its ends | List | `lpush`, `rpop` | Membership uniqueness and rank are not intrinsic |
| Test unique membership | Set | `sadd`, `sismember` | No rank or stable order |
| Retrieve unique members by score | Sorted set | `zadd`, `zrange` | Score semantics and member updates need clear rules |

### Diagnostic follow-up

A dispatch dashboard shows a job in the open-order list, but the technician lookup returns no matching skill and the priority view ranks another job first. The three views use separate Redis structures, so the first task is to inspect each exact key and its type, then compare the job identifier and score convention. Check the hash for current state, the set for membership, and the sorted set with scores. Do not repair all three by rewriting a serialized record: that would not update the separate indexes. If one structure is stale, identify the writer or interrupted step and apply a controlled repair for the affected identifier. Record whether partial updates are acceptable or require a coordinated operation.

:::predict The order appears in a queue, but its skill membership and priority view disagree. What should the operator compare before repairing data?
Inspect the exact keys and types, then verify the same member ID, set membership, hash state, sorted-set score, and score ordering convention. These are separate structures and writes can partially succeed. Repair the identified stale index through a controlled path.
:::

:::warning Common pitfalls
- **Choosing a list for a ranked board.** Lists express sequence position, not a sortable score. Use a sorted set when score order drives reads.
- **Choosing a set when duplicates matter.** Set members are unique. Use a list or another model if repeated events are meaningful.
- **Serializing every record by habit.** A string is valid when the whole value is read and replaced together, but it hides field-level operations.
- **Assuming JSON is built into every deployment.** Verify server capability and client command support before adopting JSON paths.
- **Treating a client method as a new data type.** redis-py maps Python methods to Redis operations; the server's value type still governs behavior.
- **Repairing a wrong-type error by deleting the key.** Find the conflicting writer and confirm ownership before any destructive action.
:::

:::exam-lens Exam focus
- Infer the structure from the required read and update pattern, not from the source language's object model.
- Distinguish ordered sequences, unique membership, and score ordering.
- Recognize when a flat hash or nested JSON document matches the record shape.
- Separate Redis semantics from redis-py method names.
:::

## Summary

- Redis structures expose different operations and tradeoffs.
- Hashes fit independently accessed flat fields; JSON fits nested documents when supported.
- Lists, sets, and sorted sets express sequence, uniqueness, and ranked membership respectively.
- A string remains useful when the application treats the value as one unit.
- Related structures require an explicit consistency plan.
