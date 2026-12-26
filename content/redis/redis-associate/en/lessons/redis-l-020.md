---
id: redis-l-020
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-3.2
lang: en
title: Validate scan findings before operational action
summary: Turn scan results into a bounded, privacy-aware audit that respects key types and live changes.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/using-commands/keyspace/
  title: Keys and values
  checked: '2026-12-13'
  expect:
  - Every data object that you store in a Redis database has its own unique key
  - TYPE
- url: https://redis.io/docs/latest/commands/scan/
  title: SCAN command reference
  checked: '2026-12-13'
  expect:
  - complete iteration
  - COUNT
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide
  checked: '2026-12-13'
  expect:
  - All responses are returned as bytes in Python.
  - decode_responses=True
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
A subscription platform sees memory growth after a release that introduced a new `subscription:trial:` key family. The on-call engineer needs to determine whether keys have the expected types and whether a deployment created a second naming form. The audit must produce enough evidence for the application team while keeping values, customer identifiers, and command load under control.
:::

## What you need to know

### A key name is not a record description

Every Redis object has a unique key, but Redis does not enforce application namespaces. A prefix such as `subscription:trial:` is a convention, not a server-managed folder or schema registry. The same database can contain unrelated keys, and a release may change naming conventions without removing older forms. An operator should first confirm the intended database and application ownership, then use a pattern to gather candidates.

The keyspace documentation recommends a consistent schema because predictable names improve readability and reduce collisions. Colons commonly divide key components. Long keys consume memory and make comparisons more costly, while opaque abbreviations are hard for operators to review. These are design lessons for the owning application; during an audit, do not rename keys in place simply to make a report tidy. Key changes can break readers and writers that still use the old name.

### Type checks prevent incorrect assumptions

Each key holds one value of one Redis type. A command for the wrong type returns `WRONGTYPE`. `TYPE` is a safe first inspection step when a scan returns a candidate. It distinguishes a string from a hash, list, set, sorted set, stream, or other supported type. The type alone does not establish whether the value is valid, expired, abandoned, or safe to remove.

Key expiration is a separate lifecycle property. A key may have a TTL, no expiration, or an expiration that changes during the audit. Do not equate “no TTL” with “leak” unless the application’s retention design says those keys must expire. Some durable records are intentionally persistent. Conversely, an expected TTL does not prove that the application refreshed the key correctly. Compare observed behavior with the service’s documented lifecycle policy and inspect samples through safe, field-level reads.

### Keep the audit useful and privacy-aware

A useful audit report answers: what database and pattern were scanned, when the scan ran, whether the cursor completed, how many candidates were observed, what types were found, and what limitations apply. Avoid attaching raw values or full customer-bearing keys to a broad ticket. If support staff need examples, hash or redact identifiers and retain raw data only in the approved restricted system.

For redis-py, responses default to bytes. Setting `decode_responses=True` makes textual responses convenient, as shown in the Redis guide. This setting changes client decoding behavior, not the underlying Redis key or value. If binary data is possible, decode only values known to be text. Always close the client when the audit is complete. Keep credentials in the approved secret mechanism and do not print connection URLs that contain passwords.

| Observation | What it establishes | What it does not establish |
|---|---|---|
| Matching key name | The name matched the pattern during iteration | Ownership, age, or business status |
| `TYPE` result | The stored Redis value type at that moment | Schema validity or safe deletion |
| TTL result | Expiration information observed at that moment | Whether policy requires an expiration |
| Completed cursor pass | The iteration reached cursor zero | A transactionally consistent snapshot |

## How it works in practice

The on-call engineer first gets an approved read-only connection configuration and confirms the database with the service owner. The scan output goes to a restricted incident record. A bounded pass can count types without reading customer fields:

```python
from collections import Counter
import redis

client = redis.Redis.from_url(redis_url, decode_responses=True)
types = Counter()
samples = []
for key in client.scan_iter(match="subscription:trial:*", count=80):
    kind = client.type(key)
    types[kind] += 1
    if len(samples) < 10:
        samples.append((key, kind, client.ttl(key)))
print(dict(types))
print(samples)
client.close()
```

This produces type counts over the keys seen during the completed iteration, plus a small sample. It does not retrieve the stored values. The TTL observations can vary while the scan runs, so label them with the audit time rather than treating them as permanent facts. If identifiers in keys are sensitive, replace sample names with redacted labels before sharing the report.

Assume the results show mostly hashes and a small set of strings. That difference is evidence for the application team, not a reason to run `HGETALL` or `GET` indiscriminately. Ask the owner which fields are safe to inspect. A field-level query can limit exposure, but even a field name such as `email` can return personal data. Prefer testing against a sanitized staging dataset when the question is structural rather than incident-specific.

The team finds both `subscription:trial:<id>` and `subscription:trial:v2:<id>`. A scan cannot tell whether one form is obsolete. Search the application’s current and previous deployment code, inspect write telemetry, and ask whether rollback paths still read the older key. The resulting change plan may use an application migration that reads both forms and gradually writes one canonical form. Redis key scanning supports discovery; application compatibility determines safe migration.

If a scan is interrupted, start a new iteration at cursor zero rather than claiming that a saved cursor resumes a stable view later. If a repeatable inventory is required, define the needed consistency and coordinate a suitable snapshot process. An operational scan can be repeated to compare approximate counts, but differences may reflect normal traffic. Record the deployment version, time interval, pattern, and scan completion state so reviewers can compare like with like.

For a proposed cleanup, require a separate approval that identifies the exact key family, expected count, exclusion rules, and recovery path. Use the owning service’s cleanup process where it exists. If direct deletion is approved, make a dry-run inventory first, bound the mutation batch, monitor application errors and latency, and stop on unexpected results. This lesson’s audit commands remain read-only by design.

### Worked incident: type drift without exposing customer data

After a subscription release, memory usage rises and the audit ticket asks whether a new trial-key family created duplicates. A read-only scan returns both `subscription:trial:<id>` and `subscription:trial:v2:<id>` forms. Type counts show that most of the first form are hashes, while the second form includes strings. A small sample includes one persistent key and several keys with positive TTLs. The application owner explains that the release supports a gradual migration and rollback readers may still consume the older form. Competing explanations include an abandoned old namespace, deliberate dual-read migration, and a writer bug that assigns the wrong type. The scan alone cannot distinguish them.

The operator records the selected database, pattern, scan interval, completion cursor, and aggregate type counts. Sample names are redacted before the incident ticket is shared broadly. No values are dumped. The owner compares both name forms with deployed reader and writer versions, then checks write telemetry to see whether either form is still created. A staging dataset is used to inspect field shape because the structural question does not require production customer content. Evidence shows that the older form remains readable during rollback, so immediate deletion could break recovery.

The team documents a migration gate: confirm that new writes use the canonical form, observe that older-form writes have stopped, verify that rollback compatibility is no longer required, and obtain separate cleanup approval. Any cleanup uses a bounded candidate inventory and post-change checks. The report states that the cursor pass was complete but not atomic, and that type counts are observations rather than proof of validity. This gives the application team useful evidence while limiting data exposure and avoiding an unsupported destructive conclusion.

:::predict A completed scan found two naming forms and different Redis types. A reviewer asks for all stored values to decide which form is obsolete. What should the audit provide first?
Report the database, pattern, cursor completion, time window, type counts, and redacted samples. Ask the owning service team to map each name form to its schema and lifecycle. Do not dump every value. If a structural question remains, use approved field-level reads or a sanitized staging dataset. A completed scan is not an atomic snapshot and does not establish that either form is safe to remove.
:::


:::warning Common pitfalls
- **Treating a prefix as a namespace enforced by Redis.** It is a convention. Validate ownership with the service team.
- **Reading every value to classify keys.** Start with names, types, and approved metadata. Minimize sensitive output.
- **Assuming TTL answers the retention question.** Compare it with the application’s documented lifecycle.
- **Sharing raw key names in broad incident channels.** Redact customer identifiers and keep evidence in an approved restricted location.
- **Calling a completed scan a snapshot.** Report that concurrent changes may affect observed membership.
:::

:::exam-lens Exam focus
- Use `TYPE` before selecting a type-specific inspection command.
- Separate key discovery from validation and cleanup approval.
- Explain what a matching prefix, type, and TTL can and cannot prove.
- Apply redis-py decoding deliberately and close the client after use.
:::

## Summary

- Redis key prefixes are application conventions, not server-enforced namespaces.
- `TYPE` helps choose valid inspection commands but does not validate business meaning.
- TTL is a point-in-time lifecycle observation.
- Use bounded, redacted audit output and limit value access.
- A cursor-complete scan is still not an atomic snapshot.
