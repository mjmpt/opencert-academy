---
id: redis-l-022
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-3.3
lang: en
title: Rename keys safely and understand database moves
summary: Use RENAME and RENAMENX for key names, and distinguish them from MOVE between logical databases.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/commands/rename/
  title: RENAME command
  checked: '2026-12-13'
  expect:
  - Renames a key and overwrites the destination
  - RENAME key newkey
- url: https://redis.io/docs/latest/commands/renamenx/
  title: RENAMENX command
  checked: '2026-12-13'
  expect:
  - Renames a key only when the target key name doesn't exist
  - RENAMENX key newkey
- url: https://redis.io/docs/latest/commands/move/
  title: MOVE command
  checked: '2026-12-13'
  expect:
  - Move key from the currently selected database
  - 1 if key was moved
- url: https://redis.readthedocs.io/en/stable/commands.html
  title: Redis Commands in redis-py
  checked: '2026-12-13'
  expect:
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
A media platform changes its key namespace after a tenant identifier is normalized. The migration must publish the new key name without accidentally replacing another tenant's record. A separate developer proposes using `MOVE` to shift data into a new database, so the team must distinguish renaming a key from moving a key across logical databases.
:::

## What you need to know

### RENAME changes a key's name, not its value model

`RENAME source destination` changes the name associated with a key in the current database. The value remains the same Redis object, so the operation is useful when an application changes a namespace or when a temporary key is promoted to its final name. The command is O(1) according to Redis documentation. This avoids reading a potentially large value into the application and writing it back under another name.

The important safety property is that `RENAME` overwrites an existing destination key. If `media:tenant:0042:profile` already exists, renaming another key to that name replaces the destination's prior value. A migration that assumes the target is empty can therefore destroy data while still receiving a successful response. Before using RENAME, establish the target-name precondition through application coordination or choose a no-overwrite operation.

`RENAMENX` provides that no-overwrite behavior. It renames only if the destination does not exist. Its reply indicates whether the rename occurred. This is often the right primitive when an application is claiming a destination name, though the application still must decide what to do when the destination already exists. A zero result is a conflict, not a successful migration. Do not follow a failed RENAMENX with an unconditional RENAME unless overwriting is explicitly intended.

Both commands act within the currently selected database. The names are complete Redis keys. A colon has no built-in namespace meaning to Redis; it is a naming convention. Renaming `a:b` to `a:c` does not update references stored inside other keys, application caches, search indexes, or external systems. The application must update those references or retain a compatibility strategy during rollout.

### MOVE changes the logical database index

`MOVE key db` transfers a key from the currently selected logical database to another database index on the same Redis server. It does not rename the key. If the key is absent in the source or already exists in the destination database, the command does nothing and returns zero. A reply of one means it moved. The operation has O(1) complexity in the command reference.

Logical databases are selected by index, commonly through a client connection's database setting or `SELECT`. They share the Redis server process and are not separate clusters, hosts, or independent capacity boundaries. A key name can exist independently in more than one logical database. That is why MOVE checks whether the destination database already contains the same key name.

Product support matters. Redis documents that Redis Software and Redis Cloud standard and Active-Active configurations do not support shared databases and block related commands. Therefore, do not design a portable application migration around MOVE when the target deployment does not support multiple logical databases. Confirm the deployment's database model before relying on it. For moving data to another server, MOVE is the wrong command; use a documented migration or replication approach suited to the deployment.

### Method names and client selection

redis-py exposes core Redis operations as connection methods. Use `client.rename(old, new)` for RENAME, `client.renamenx(old, new)` for RENAMENX, and `client.move(key, db)` for MOVE where the server supports it. The client method does not alter server semantics. A method returning true or a success reply means the command executed under its documented conditions, not that every application-side reference has been migrated.

For key migrations across a large namespace, do not rename a key discovered by a broad scan without considering races. A concurrent writer may update the old key after the scan or recreate it after the rename. Pause writers, dual-write carefully, or use an application migration design that controls the transition. Verify that destination keys represent the intended source values before retiring compatibility reads.

| Requirement | Command | Destination behavior | Scope |
|---|---|---|---|
| Rename and replace an existing target | `RENAME` | Existing target is overwritten | Same logical database |
| Rename only if target name is free | `RENAMENX` | Existing target is preserved; reply indicates no rename | Same logical database |
| Move same key name to another logical DB | `MOVE` | Existing destination prevents move | Same Redis server, database index |
| Move data to another Redis server | Deployment migration procedure | Depends on migration method | Across server or service boundary |

## How it works in practice

The media platform has a legacy profile key and wants to publish a normalized name. The new name may already have been created by a retrying worker, so preserving it is more important than forcing the old value into place. The application performs an atomic no-overwrite rename and branches on the result.

```python
import os
import redis

client = redis.Redis.from_url(
    os.environ["REDIS_URL"],
    decode_responses=True,
    socket_timeout=2.0,
)

source = "media:tenant:0042:profile:v1"
target = "media:tenant:42:profile"
renamed = client.renamenx(source, target)

if renamed:
    print("normalized key claimed")
else:
    print("target already exists or source is absent; reconcile")
```

This avoids a separate `EXISTS` check followed by `RENAME`. Two commands would create a race: another client could create the target after the check and before the rename. RENAMENX expresses the condition and rename as one Redis command. The code treats false as a branch requiring investigation. It does not delete the source or overwrite the target to force completion.

A reviewer checks whether the two names are in the same selected database, whether a previous deployment already created the destination, and whether the source has dependent references. The application may need to update a relational mapping or cache pointer too. The Redis operation alone cannot discover or repair those external references.

If the team has a standalone Redis deployment that supports multiple logical databases, a controlled one-key move could look like this:

```python
moved = client.move("maintenance:job:842", 3)
if not moved:
    raise RuntimeError("key was absent or already present in database 3")
```

The source client must be connected to the database currently holding the key. The integer argument is a database index, not a server number. On Redis Software or Redis Cloud standard deployments, the command is unsupported, so the application should not rely on this example there. It also does not move a key to another server. A server-to-server migration needs a different, deployment-supported process with its own consistency and verification plan.

Before a namespace change, the team can deploy readers that understand both key formats, then migrate keys in a controlled way, and finally remove legacy reads after verification. The sequence depends on write traffic and consistency requirements. For a low-write maintenance operation, pausing writes may be simplest. For continuous service, use an explicit dual-read or dual-write design and measure how many legacy keys remain. Never infer completion only from the number of rename commands attempted, because source absence and destination conflicts affect the result.

### Worked case: an alias cutover with a live destination

At 09:10, the support team reports that a cache lookup still returns the previous customer's profile after an account merge. The change ticket says the canonical key should be `profile:customer:731`, while the legacy key is `profile:customer:old-731`. The operator captures three observations before touching data: `EXISTS profile:customer:731` returns 1, `GET profile:customer:731` returns the new account's JSON, and `GET profile:customer:old-731` returns the previous account's JSON. Application logs show that one older worker still requests the legacy name. These facts support two plausible explanations: the old worker is reading a stale alias, or an earlier rename overwrote the canonical record with legacy data.

The timestamps resolve the ambiguity. The canonical value's audit marker is newer than the merge ticket, and the legacy value has the old account identifier. A plain `RENAME old new` would overwrite the valid destination, so it is unsafe here. `RENAMENX old new` also cannot perform the desired cutover while the destination exists. The safe response is to pause or redirect the legacy reader through the approved application change, preserve both values for review, then remove the obsolete key only after ownership confirms its contents. `MOVE` is irrelevant because it changes the logical database location rather than the key name. Record the observed return values and the reason no rename ran in the ticket.

:::predict Case evidence: `EXISTS profile:customer:731` is 1, its value has the new account ID, and the legacy key has the old account ID. Which operation should the on-call engineer run now: `RENAME`, `RENAMENX`, or neither?
Neither. Preserve the verified canonical key and stop the stale reader through the approved rollout. `RENAME` would overwrite the destination; `RENAMENX` would fail because that destination already exists. Recheck both values after the reader change, then remove the legacy key only under the data-retention procedure.
:::

```oca-lab
{
  "id": "redis-associate-022-key-cutover",
  "type": "branch",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "Ticket evidence: destination exists and contains the confirmed current account; source exists and contains the previous account. Choose the safe next action.",
      "choices": [
        {
          "label": "Pause the stale reader, preserve both keys, and verify ownership",
          "next": "verify",
          "outcome": "The valid destination remains intact while the old reader is addressed.",
          "verdict": "best",
          "explain": "The destination is already correct. A rename risks replacing it, so first remove the stale read path and preserve evidence."
        },
        {
          "label": "Run RENAME from the source onto the destination",
          "outcome": "The current destination is overwritten by legacy data.",
          "verdict": "avoid",
          "explain": "RENAME overwrites an existing destination. The observations make that destructive outcome predictable."
        }
      ]
    },
    "verify": {
      "prompt": "After the reader change, logs show no legacy-key requests for the agreed observation window. Both keys still exist and their values match the recorded evidence. What should close the ticket?",
      "choices": [
        {
          "label": "Record the checks, obtain data-owner confirmation, then remove the obsolete key under the approved procedure",
          "outcome": "The stale path is retired with a traceable decision.",
          "verdict": "best",
          "explain": "The change is verified, ownership is confirmed, and cleanup remains controlled and auditable."
        },
        {
          "label": "Delete the legacy key immediately without recording the check",
          "outcome": "The evidence trail is lost and the cleanup is not auditable.",
          "verdict": "avoid",
          "explain": "A quiet interval alone is not a record. Cleanup must follow the retention and change procedure."
        }
      ]
    }
  },
  "title": "Protect the current profile during a key migration"
}
```

:::warning Common pitfalls
- **Assuming RENAME refuses to replace a target.** It overwrites the destination. Use RENAMENX when preserving an existing target is required.
- **Checking existence and then renaming.** Another client can alter the target between commands. Use the conditional command where it matches the requirement.
- **Treating a key rename as a namespace-wide reference update.** Update indexes and external references in the application migration plan.
- **Confusing MOVE with cross-server migration.** MOVE targets another logical database on the same Redis server.
- **Ignoring deployment compatibility.** Redis Software and Redis Cloud standard deployments block shared-database commands such as MOVE.
- **Discarding a false result.** It signals that conditions for the operation were not met and needs reconciliation.
:::

:::exam-lens Exam focus
- Identify the overwrite behavior of RENAME and the guarded behavior of RENAMENX.
- Interpret the result of RENAMENX or MOVE as a condition outcome.
- Distinguish key-name changes from logical database changes.
- Recognize that MOVE does not copy data to another Redis server.
- Select redis-py methods that map to the intended Redis command.
:::

## Summary

- RENAME changes a key's name and replaces an existing destination.
- RENAMENX renames only when the destination name is absent.
- MOVE transfers a key between logical database indexes on one Redis server.
- Logical databases are not separate servers or independent capacity boundaries.
- Check deployment support and application references before planning key lifecycle changes.
