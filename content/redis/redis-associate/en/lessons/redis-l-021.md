---
id: redis-l-021
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-3.3
lang: en
title: Remove Redis keys without creating avoidable latency
summary: Choose DEL or UNLINK based on value size, latency needs, and operational evidence.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/commands/del/
  title: DEL command
  checked: '2026-12-13'
  expect:
  - Deletes one or more keys
  - O(N) where N is the number of keys that will be removed
- url: https://redis.io/docs/latest/commands/unlink/
  title: UNLINK command
  checked: '2026-12-13'
  expect:
  - Asynchronously deletes one or more keys
  - O(1) for each key removed regardless of its size
- url: https://redis.readthedocs.io/en/stable/commands.html
  title: Redis Commands in redis-py
  checked: '2026-12-13'
  expect:
  - Redis Commands
  - Generally they can be used as functions on your redis connection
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
A subscription service removes expired tenant workspaces during a maintenance window. Most workspace keys are small, but a few contain large sets and hashes that take noticeable time to free. The operator needs to select a deletion command that limits foreground work and then confirm exactly which keys were removed.
:::

## What you need to know

### Key deletion and value cleanup are separate costs

Redis stores a key and its value as one entry in the selected database. `DEL` removes one or more named keys. It ignores a name that is absent and returns the number of keys it actually removed. This count is useful evidence, but it does not identify which names existed. If a batch contains ten names and the reply is seven, three were absent when Redis processed the command.

Deletion cost depends on both key count and value structure. Redis documents `DEL` as O(N) in the number of keys removed. For a non-string value, removing an individual key also has work proportional to the number of elements in its list, set, sorted set, or hash. Removing a string key is O(1). A command that removes a single large collection can therefore occupy the server longer than its key count suggests. While a command executes, Redis processes other commands on that server after it completes. Expensive foreground cleanup can increase latency for unrelated clients.

`UNLINK` offers a different cost profile. Redis removes the key from the keyspace in the command path, then reclaims the allocations that made up the value in another thread. Its documented command path is O(1) per removed key regardless of value size. The deferred reclamation still consumes server resources. UNLINK shifts the cleanup work out of the immediate command path; it does not make the memory disappear without cost, and it does not guarantee that the operating system immediately returns memory to the host.

### Pick for latency and inspect the reply

Use `DEL` for a small, bounded set of keys when synchronous cleanup is acceptable. It is straightforward and its returned count can be compared with the expected number of present keys. Use `UNLINK` when large values or latency sensitivity make foreground reclamation undesirable. The command reply likewise counts removed keys. For both, explicit names are safer than constructing a destructive key list from a broad pattern.

Neither command means “delete every key with this prefix.” Redis commands take key arguments, not shell globs. `DEL tenant:*` addresses a literal key named `tenant:*`. To clean a namespace, an application should enumerate keys in bounded batches using a safe scan process, review the candidate set, and then pass each batch to delete or unlink. Avoid `KEYS` on a production database because it can block while walking the keyspace. A scan cursor is incremental, but a scan can return duplicates and keys can change during iteration. Make cleanup idempotent and tolerate a key disappearing before its batch is sent.

### redis-py maps methods to Redis commands

The Python client exposes Redis commands as methods. `client.delete(key1, key2)` sends the deletion command and returns its integer result. `client.unlink(key1, key2)` sends UNLINK and returns the count. The client does not infer a desired policy from the value type or size. The application owner chooses the method based on its workload and operational target.

A successful call confirms that Redis accepted and executed the command. A network timeout is ambiguous: the server may have completed the deletion before the connection failed. Retrying deletion is generally safe for key existence, because deleting an absent key has no effect, but the second reply can be zero and cannot prove whether the first call ran. Record request identifiers or a cleanup ledger if auditability requires matching each ticket to a set of candidate names and outcomes.

### Deletion is not a transactional cleanup plan

A multi-key command is one Redis command, but application-level discovery and deletion may span many commands. Other clients can add or recreate keys during that interval. If a namespace is being retired, first stop or redirect writers, then enumerate and delete in bounded batches, and finally verify the namespace according to the application's key model. Do not treat a scan result as a stable snapshot.

| Need | Command or approach | Main tradeoff |
|---|---|---|
| Remove a few small keys | `DEL` | Immediate cleanup work is in the command path |
| Remove large values with lower foreground work | `UNLINK` | Allocation reclamation continues asynchronously |
| Remove a namespace | Incremental discovery plus bounded `DEL` or `UNLINK` batches | Concurrent writers and scan duplicates require handling |
| Empty an entire database | Administrative flush operation | Broad destructive scope requires explicit authorization and safeguards |

## How it works in practice

The service has approved retirement of workspace `tenant:842`. Its namespace includes a metadata hash, a membership set, and a cached report. The operator first pauses that tenant's writer through the service's normal control plane. Then the operator constructs exact key names from the documented naming scheme. The example uses redis-py and reads connection settings from the deployment environment rather than embedding credentials.

```python
import os
import redis

client = redis.Redis.from_url(
    os.environ["REDIS_URL"],
    decode_responses=True,
    socket_timeout=2.0,
)

keys = [
    "tenant:842:metadata",
    "tenant:842:members",
    "tenant:842:report:latest",
]
removed = client.unlink(*keys)
print(f"removed keys: {removed} of {len(keys)}")
```

The call uses UNLINK because the report can be large and the maintenance objective is to avoid synchronous memory reclamation in the request path. Before running it, the operator confirms the exact environment and key list in the ticket. The result is expected to be three if every listed key exists. A smaller result is not automatically a failure: perhaps a report expired before the cleanup. The operator records the actual count and reconciles missing names with application logs.

For a small follow-up set of temporary markers, `delete` is reasonable. A caller can use `client.delete(*marker_keys)` and compare the result with the number expected to exist. Avoid catching every exception and reporting success. Redis errors, timeouts, and authentication failures have different meanings. Handle connection failures separately, and do not assume a timeout proves that nothing changed.

If the tenant has a large number of generated keys, the operator should not issue a single unbounded command with a guessed prefix. The application can use `scan_iter(match="tenant:842:report:*")`, collect a modest batch, and call `unlink` for each batch. Discovery and removal are not atomic. A writer can create another matching key after the cursor passes its location, which is why the writer was paused first. For high assurance, run a final scan after cleanup and investigate any remaining matching keys before resuming service.

A useful operational record includes the approved namespace, the exact environment, the writer pause time, each batch size, each returned count, errors, and final verification. The record should not include secret connection strings. This makes the work reviewable without exposing credentials. It also avoids a common audit gap where an operator stores only “cleanup succeeded,” with no indication of which database or key set was affected.

### Worked incident: tenant retirement with an ambiguous count

A retirement ticket authorizes removal of three exact keys: metadata hash, membership set, and cached report. The owner confirms that the tenant writer is paused. The report is large, so the operator chooses `UNLINK` to reduce foreground reclamation work on the latency-sensitive instance. Redis replies with a count of two. At nearly the same time, monitoring shows a short latency rise and memory use stays high. Competing explanations are that one key was already absent while reclamation continues asynchronously, or that a writer pause missed a worker and a key was recreated. The count alone cannot identify the cause.

The operator retains the candidate list and checks the restricted lifecycle record. A read-only follow-up shows all three names absent, narrowing the count discrepancy to a key already missing when the command ran. The result is recorded with its timestamp because keyspace state is live. The team checks the writer control-plane status and confirms no matching tenant keys appear during a bounded follow-up inventory. It monitors latency and memory rather than treating the reply as proof that reclamation finished.

The cleanup record includes environment, namespace, pause confirmation, exact names in the restricted ticket, command, reply, follow-up observations, and errors. It contains no connection secret. If a timeout occurred, the outcome would remain ambiguous even if the command completed; an idempotent retry could return zero without identifying the first result. The candidate evidence is therefore retained. `UNLINK` addresses foreground latency, while bounded discovery and reconciliation address lifecycle correctness.

:::predict A cleanup batch contains three exact keys, including a large hash. `UNLINK` returns two and latency rises briefly while memory use stays high. What does the reply establish, and what should be investigated?
Two keys were removed from the keyspace by that command. The reply does not identify which key was absent, and deferred reclamation still consumes resources. Preserve the candidate list, reconcile existence with approved evidence, check server health, and verify the namespace after writers are paused. Do not infer that the large hash was the removed key.
:::


:::warning Common pitfalls
- **Choosing DEL solely because the batch has few keys.** One key may hold a large collection. Consider value size and latency sensitivity.
- **Assuming UNLINK has no resource cost.** It defers allocation reclamation to background work, so monitor server health during large cleanup jobs.
- **Passing a glob as a key.** `tenant:*` is a literal key argument. Discover names explicitly and delete bounded batches.
- **Assuming the count names the missing keys.** The reply is only a count. Keep the candidate list if individual reconciliation matters.
- **Treating a timeout as proof of failure.** The server may have completed the command. Retry idempotently and log ambiguous outcomes.
- **Scanning while writers remain active.** Pause or redirect writers, or design a repeatable cleanup that accounts for concurrent creation.
:::

:::exam-lens Exam focus
- Compare foreground cleanup in `DEL` with deferred reclamation in `UNLINK`.
- Interpret the integer reply as the number of keys removed.
- Relate deletion cost to key count and collection cardinality.
- Recognize why pattern-based namespace cleanup needs incremental discovery.
- Use redis-py methods to issue the corresponding Redis commands.
:::

## Summary

- `DEL` removes keys and performs value cleanup as part of the command work.
- `UNLINK` removes keys from the keyspace and frees their allocations asynchronously.
- Both commands ignore absent keys and return a count of removed keys.
- Large cleanup jobs need bounded batches and a plan for concurrent writers.
- A timeout can leave the outcome ambiguous, so preserve the candidate list and reconcile results.
