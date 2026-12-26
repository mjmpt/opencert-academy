---
id: redis-l-027
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-5.1
lang: en
title: Prevent lost updates with atomic Redis operations
summary: Compare client-side read and write races with server-side atomic commands and optimistic locking.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/using-commands/transactions/
  title: Transactions (Redis)
  checked: '2026-12-13'
  expect:
  - All the commands in a transaction are serialized
  - optimistic locking
- url: https://redis.io/docs/latest/develop/clients/redis-py/transpipe/
  title: Pipelines and transactions (Redis)
  checked: '2026-12-13'
  expect:
  - Redis supports optimistic locking
  - WatchError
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
A clinic's appointment service keeps a daily count of available walk-in slots in Redis. Two intake workers read a count of 12, each admit one patient, and each writes 11. The service now reports 11 slots although only 10 remain. The team needs an update pattern that makes each admission visible as one indivisible change.
:::

## What you need to know

### Where the race comes from

Redis processes each individual command atomically. A single `INCR`, `DECR`, or `SET` is not interleaved halfway through its execution. A client-side sequence is different. If the application sends `GET`, calculates a new value locally, and later sends `SET`, another client can run between those commands. Both clients may calculate from the same old value. This is a lost update, sometimes called a read-modify-write race.

For a numeric counter, use a command that expresses the mutation on the server. `DECR` applies the change to the value currently stored, so two requests decrement twice even when they arrive close together. `INCRBY` and `DECRBY` express larger adjustments. Redis returns the resulting integer, which the caller can use for a response or audit event. Avoid using a client read followed by a write when the update can be represented by one command.

### When a single command is not enough

Some decisions depend on a value that the application must inspect. Suppose an account can accept a reservation only when its remaining capacity is positive. A blind decrement can go below zero. One choice is a transaction with optimistic locking: watch the relevant key, read the current value, calculate the proposed state, then queue a write only if the value still meets the condition. `WATCH` marks keys for change detection. If a watched key changes before `EXEC`, Redis aborts the transaction instead of applying the stale decision. The client must reread and retry, or report a conflict after a bounded number of attempts.

This is optimistic because clients proceed without holding a lock while they compute. It works well when collisions are uncommon. If the same key changes continuously, retries consume work and add latency. Keep the watched set small, the computation short, and the retry policy bounded. Never loop forever on `WatchError`; report contention and use backoff or a different design when conflict rates are high.

### Atomicity has a defined boundary

Redis transaction commands run sequentially without commands from other clients appearing in the middle of execution. This gives isolation for the queued sequence. It does not mean SQL-style rollback. A runtime command error can be returned among the `EXEC` results while other queued commands still execute. Validate key types and inputs before queuing work, and inspect results. If a sequence needs conditional behavior based on values, `WATCH` supplies the optimistic check. If complex business logic must be indivisible, consider whether a server-side script or a single-purpose data model is appropriate, then verify its operational and compatibility requirements separately.

### Match the invariant to the data model

An invariant states what must remain true, such as “available slots never fall below zero.” First ask whether one atomic command preserves it. A simple increment or decrement handles a counter mutation, but not a conditional floor. Then identify every key needed for the decision. Watching a counter protects decisions based on that counter. Watching one key does not protect an unrelated value that also influences the calculation. Avoid splitting one invariant across keys unless the transaction watches all relevant keys and handles conflict retries.

| Requirement | Suitable pattern | Main limit |
|---|---|---|
| Add or subtract a known amount | `INCRBY` or `DECRBY` | Does not enforce a business threshold |
| Set a value only if absent | `SET` with `NX` | Does not coordinate a multi-key decision |
| Conditional update from current state | `WATCH`, read, `MULTI`, write, `EXEC` | Conflict requires retry or rejection |
| Read many independent values efficiently | Pipeline | Batching alone does not make a client-side decision atomic |

## How it works in practice

For the clinic's basic count, store one integer and decrement it directly. With redis-py, response decoding is optional for integers, but can make string responses easier to use consistently.

```python
import redis

client = redis.Redis(host="localhost", port=6379, decode_responses=True)
client.set("clinic:walkin:available", 12)
remaining = client.decr("clinic:walkin:available")
if remaining >= 0:
    print(f"Admission recorded; {remaining} slots remain")
else:
    # This request must be rejected and compensated by an explicit policy.
    print("No slot available")
```

This protects the decrement from a lost update, but it does not prevent the value becoming negative. If a negative value is unacceptable, use a watched conditional update or a purpose-built server-side operation. The following illustrates a bounded optimistic retry. A production service should emit a metric for retries and final contention, and should decide how to respond if it cannot complete promptly.

```python
from redis.exceptions import WatchError


def reserve_one(client, key, attempts=4):
    for _ in range(attempts):
        with client.pipeline() as pipe:
            try:
                pipe.watch(key)
                current = int(pipe.get(key) or 0)
                if current <= 0:
                    pipe.unwatch()
                    return False
                pipe.multi()
                pipe.set(key, current - 1)
                pipe.execute()
                return True
            except WatchError:
                continue
    raise RuntimeError("reservation contention exceeded retry limit")
```

The read happens after `WATCH` and before `MULTI`. Calling `MULTI` switches the pipeline into transaction mode; the `SET` is queued and `EXECUTE` attempts it. A concurrent change to the watched key makes execution raise `WatchError`, so the loop starts again from a fresh read. The context manager resets the pipeline after each attempt. A bounded retry avoids an overloaded hot key turning into an unbounded request.

For a true application, key initialization and the reservation endpoint need a consistent policy. If the key is absent, decide whether absence means zero, a configuration error, or an uninitialized day. Do not silently interpret a missing count as unlimited capacity. Also consider what happens when the process loses its response after Redis executed `EXEC`: a retry from the caller could reserve twice. Idempotency tokens or a request record may be needed for that separate failure mode. Atomicity at Redis does not automatically make a network request exactly once.

### Worked case: preserving a capacity floor

A clinic's daily appointment counter is 12 at the start of a shift. Two intake workers each admit one patient. The audit stream contains two accepted admission events, but a later `GET` shows 11. One explanation is a lost update from two client-side read and write sequences. Another is that one admission was rejected after the counter changed. The request logs show both workers read 12, each calculated 11, and each issued `SET`; both received success. The two audit events confirm that both admissions were accepted. This is direct evidence of a lost update, not a Redis command executing partially.

Changing the update to `DECR` would preserve both decrements because the mutation occurs on the current server value. However, the business invariant is that available slots must not become negative. A blind decrement alone does not enforce that threshold. The team uses a short `WATCH` transaction: watch the counter, read it, verify it is positive, queue the decrement, and execute. If another worker changes the watched key before `EXEC`, the attempt conflicts and must reread the current value. The retry count is bounded and contention is recorded.

During a test with one slot left, two requests race. One transaction succeeds and the other receives `WatchError`, rereads zero, and declines the reservation. The audit trail contains one acceptance and one rejection, and the final counter is zero. This demonstrates both the conflict check and the business rule. The test also reveals a separate boundary: if the successful response is lost, the caller cannot infer that the decrement failed. An idempotency record or reconciliation rule is needed for retries at the request layer. Redis transaction isolation alone does not promise exactly-once delivery.

:::predict Case evidence: two accepted requests both read 12 and both write 11. The counter must never go below zero. What should the team use for the next implementation?
Use a watched conditional update with bounded conflict handling. A plain `DECR` fixes the lost update but cannot enforce the zero floor. `WATCH` makes each decision depend on a value that remains unchanged through `EXEC`, or forces a reread after conflict.
:::

```oca-lab
{
  "id": "redis-associate-027-counter-floor",
  "type": "branch",
  "start": "race",
  "nodes": {
    "race": {
      "prompt": "Evidence: two accepted requests each read 12 and each wrote 11. The counter must stay at or above zero. Choose the correction.",
      "choices": [
        {
          "label": "Keep GET followed by SET but add a short sleep",
          "outcome": "The race remains possible and the delay increases latency.",
          "verdict": "avoid",
          "explain": "Timing does not make a client-side read and write atomic."
        },
        {
          "label": "Use WATCH, reread, check the floor, then execute a bounded transaction",
          "next": "timeout",
          "outcome": "Concurrent changes abort stale decisions and the floor is checked on current data.",
          "verdict": "best",
          "explain": "The operation is conditional, so the checked value must be protected until execution."
        }
      ]
    },
    "timeout": {
      "prompt": "A transaction was dispatched but the client timed out before receiving the result. What should the caller do before repeating the reservation?",
      "choices": [
        {
          "label": "Reconcile the reservation using an idempotency record or approved state check",
          "outcome": "The retry decision accounts for the uncertain first attempt.",
          "verdict": "best",
          "explain": "Atomic execution does not provide exactly-once behavior across a lost network response."
        },
        {
          "label": "Repeat the decrement immediately",
          "outcome": "A reservation that already succeeded may be counted twice.",
          "verdict": "avoid",
          "explain": "The timeout leaves execution uncertain; it does not prove the transaction failed."
        }
      ]
    }
  },
  "title": "Prevent lost reservations"
}
```

:::warning Common pitfalls
- **Reading then writing a counter.** Use an atomic numeric command for an unconditional adjustment.
- **Assuming decrement enforces a lower bound.** Add a conditional check that is protected against concurrent changes.
- **Treating a transaction as rollback-capable.** Redis transactions serialize execution but do not undo successful commands after a runtime error.
- **Retrying every conflict forever.** Bound retries, measure contention, and return a clear service response.
- **Watching too few keys.** Watch every key that affects the conditional decision.
- **Ignoring a lost response.** Add request idempotency when clients may retry after an uncertain result.
:::

:::exam-lens Exam focus
- Distinguish an atomic Redis command from a multi-command client-side read-modify-write sequence.
- Select `INCRBY` or `DECRBY` when a numeric mutation is unconditional.
- Explain how `WATCH` detects concurrent changes before `EXEC`.
- Recognize that a `WatchError` requires rereading and retrying or returning a conflict.
- Do not infer rollback or exactly-once network behavior from transaction isolation.
:::

## Summary

- A single Redis command is atomic, but a client-side read and later write can race.
- Numeric commands update the server's current value without a lost update.
- Use optimistic locking when application logic must inspect current state before writing.
- A watched-key conflict aborts the attempted transaction and requires a fresh decision.
- Bound retries and design separately for request retries after uncertain responses.
