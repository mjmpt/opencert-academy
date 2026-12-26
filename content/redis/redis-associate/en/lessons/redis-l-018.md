---
id: redis-l-018
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-3.1
lang: en
title: Use AOF and combined persistence deliberately
summary: Evaluate write logging, fsync policy, rewrite behavior, and the role of combined persistence.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/operate/oss_and_stack/management/persistence/
  title: Redis persistence
  checked: '2026-12-13'
  expect:
  - AOF persistence logs every write operation received by the server
  - With the default policy of fsync every second
- url: https://redis.io/docs/latest/operate/oss_and_stack/management/optimization/latency/
  title: Diagnosing latency issues
  checked: '2026-12-13'
  expect:
  - 'AOF + fsync every second: this is a good compromise'
  - latency due to AOF and disk I/O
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
A subscription platform records entitlement changes in Redis while a durable account service remains authoritative. Its product owner accepts a small recovery gap but rejects losing an entire snapshot interval of updates. A storage engineer proposes AOF, while the application team worries about write latency and disk growth. They need to compare fsync choices and understand what an AOF rewrite changes.
:::

## What you need to know

### AOF records write operations

Append Only File persistence records write operations received by Redis. During startup, Redis replays the log to reconstruct the dataset. This gives a recovery history that is generally more current than a periodic snapshot alone, depending on the configured fsync policy and the state of the storage device. The log is not simply a transaction audit report for humans. It is a persistence mechanism whose contents and lifecycle are managed by Redis.

AOF's durability depends on when buffered writes are synchronized to durable storage. Redis documents policies that include no fsync, fsync every second, and fsync for every query. A more frequent sync can narrow the potential loss window, but raises disk I/O and latency concerns. With the every-second policy, Redis documentation describes a compromise that can lose about one second of writes in a failure scenario. Actual behavior still depends on operating system and storage guarantees, so teams should use the deployment's supported durability guidance.

### Rewrite controls log growth

As commands accumulate, the AOF can grow larger than the minimal operation history needed to recreate the current dataset. Redis can rewrite the AOF in the background. The rewrite produces a smaller representation of the current data while writes continue to be captured. Once the new representation is ready, Redis switches to it. This is different from deleting an arbitrary section of the active file: rewriting is a server-managed process intended to preserve the current dataset.

A rewrite consumes CPU, memory, and disk bandwidth. It can overlap with application writes and may affect latency. The team should monitor disk space and rewrite outcomes, especially during high write volume. If disk is nearly full, persistence can fail or interfere with other operations. Capacity planning should include the active file, temporary rewrite needs, snapshots if enabled, and retained backup artifacts.

### AOF compared with RDB

RDB represents a dataset at a point in time. AOF captures write operations and replays them. RDB files are compact and useful for backups and faster restarts with large datasets. AOF generally provides stronger durability when its synchronization policy is configured for that goal, but replay and disk activity have costs. Redis supports using both modes together. This can pair a compact snapshot and an operation log, but it requires operators to understand which files are active and how recovery is performed.

No persistence is also a valid intentional design for rebuildable cache data. It is not a substitute for backups when Redis holds the only copy of business state. Replication and persistence solve different failure cases: a replica can improve availability, but an unwanted write or deletion may also propagate. Persistence provides a restart recovery mechanism; backup retention preserves selected historical copies. Neither one should be mistaken for the other.

| Choice | Recovery shape | Main operational tradeoff |
|---|---|---|
| RDB | Load a point-in-time dataset | Potentially lose writes since the snapshot; compact backup |
| AOF, fsync every second | Replay recent write history | Disk I/O and possible recent-write loss bounded by sync behavior |
| AOF, fsync every query | Synchronize each query's changes | Stronger durability goal with greater latency cost |
| AOF, no fsync | Rely on operating system timing | Lower explicit sync work with wider uncertain loss window |
| RDB plus AOF | Snapshot and operation log available | More storage, recovery choices, and operational complexity |
| No persistence | Rebuild from source | Appropriate only when loss and rebuild behavior are acceptable |

## How it works in practice

The subscription platform first writes down its recovery point and latency targets. Suppose product accepts a narrow recent-write gap and the service has measured headroom for background disk work. The team evaluates the documented every-second AOF policy in a staging environment representative of production. It compares request latency, disk throughput, restart duration, and the consistency checks the application performs after recovery.

At a high level, configuration enables AOF and sets the desired synchronization policy through the deployment's managed configuration channel. Operators should consult the exact Redis version's configuration reference and platform controls before changing values. Avoid copying configuration from an unrelated release or managed service, because available controls can differ.

After enabling AOF, the team watches persistence information and server logs for write errors, rewrite status, and disk pressure. A planned test restarts an isolated instance from its persistence files. The test confirms that recent entitlement changes appear and that application validation can reconcile records against the authoritative account service. It also measures how long replay takes. A smaller data set in a developer laptop does not predict production replay time.

When a rewrite is due, the server creates a compact representation while continuing to process writes. The operator should not manually truncate or edit the active AOF to reduce size. If disk use is rising unexpectedly, inspect write volume, rewrite activity, free space, and backup retention. Preserve required files and involve the service owner before cleanup. A cleanup command aimed at the wrong directory can destroy the recovery path.

The final design may enable both RDB and AOF. Document which recovery path the runbook uses, what evidence identifies a complete file set, and which recovery point is expected. Test that exact procedure. Keep the backup copy process distinct from Redis's local persistence. Restrict access to persistence files because their content can reveal application data.

### Operational review

A good change review records baseline and post-change measurements. Compare p95 and p99 application latency, Redis persistence events, storage utilization, rewrite duration, and restart time under representative load. Define rollback criteria before enabling a stricter fsync policy. If the latency budget is exceeded, revisit the requirement with the product owner instead of silently weakening durability. If the recovery gap remains too wide, test a different policy or architecture with explicit approval.

```oca-lab
{
  "id": "redis-associate-018-decision-branch",
  "type": "branch",
  "title": "Assess AOF recovery evidence",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Writes were acknowledged, AOF uses fsync every second, the RDB file predates changes, and disk pressure occurred during rewrite. What conclusion is justified?",
      "choices": [
        {
          "label": "Treat the exact recovered write boundary as unconfirmed; inspect persistence errors and storage, then reconcile with the authoritative service.",
          "verdict": "best",
          "outcome": "Evidence interpreted",
          "explain": "The policy informs a possible loss window but does not prove a specific write was durable.",
          "next": "files"
        },
        {
          "label": "Assume every acknowledged write is durable because AOF is enabled.",
          "verdict": "avoid",
          "outcome": "Next diagnostic selected",
          "explain": "AOF does not mean every write was synchronously persisted."
        }
      ]
    },
    "files": {
      "prompt": "The runbook review finds disk pressure and an active rewrite. What is the safe next action?",
      "choices": [
        {
          "label": "Preserve files, inspect status and capacity, and test the documented recovery path on an isolated copy.",
          "verdict": "best",
          "outcome": "Safe action selected",
          "explain": "Redis-managed persistence and isolated restore checks preserve evidence."
        },
        {
          "label": "Manually truncate the active AOF to free space, then restart Redis.",
          "verdict": "avoid",
          "outcome": "Operational result interpreted",
          "explain": "Manual edits can destroy the recovery path."
        }
      ]
    }
  },
  "trademark": "Redis is a trademark of Redis Ltd. OpenCert Academy is not affiliated with or endorsed by Redis Ltd."
}
```

### Worked incident: entitlement recovery and rising disk use

Several entitlement changes accepted shortly before a host restart are absent after recovery. The timeline shows AOF enabled with every-second fsync, an earlier RDB snapshot, and an AOF rewrite active during a disk alert. Application logs confirm successful write replies but do not prove which bytes reached durable storage. Free space was low. Competing explanations include a write gap consistent with synchronization policy, a persistence error caused by disk pressure, or recovery selecting an older file set. The evidence does not justify blaming rewrite alone.

The operator preserves persistence files and logs, confirms the exact recovery files selected, and checks Redis persistence status for errors and rewrite completion. The owner compares affected identifiers with the authoritative account service. No one truncates the active AOF or deletes files to reclaim space. The team tests recovery from a copied dataset in isolation and measures replay duration, then reviews disk alert thresholds, rewrite headroom, backup retention, and the accepted recovery gap.

The design records separate criteria for acceptable recent-write loss, request latency, free disk during rewrite, and restart duration. A stricter fsync setting is not selected by intuition because it can add I/O and latency. If RDB and AOF are both enabled, the runbook identifies the tested recovery path and evidence for a complete file set. The investigation narrows the incident while preserving recovery artifacts.

:::predict An entitlement write succeeds, then the host fails before the next snapshot. AOF uses fsync every second and rewrite is running. What evidence should be checked before estimating the recoverable write window?
Check configured fsync policy, persistence status and errors, storage health, and the recovery files selected by the deployment. The every-second policy narrows the expected loss window but does not prove a specific write reached durable storage. Preserve files, avoid manual edits, and validate recovery on an isolated copy against the authoritative account service.
:::


:::warning Common pitfalls
- **Assuming AOF means every write is synchronously durable.** Inspect the configured fsync policy and storage behavior.
- **Ignoring replay time.** Measure restart recovery using production-like data volume.
- **Treating rewrite as a harmless maintenance event.** Observe CPU, memory, disk, and request latency.
- **Manually editing or truncating the active log.** Use Redis-managed persistence behavior and preserve recovery files.
- **Equating replicas with backups.** Retain independent historical copies for accidental changes and host loss.
:::

:::exam-lens Exam focus
- Explain how AOF reconstructs data by replaying logged writes.
- Compare synchronization frequency against durability and latency needs.
- Recognize why Redis rewrites an AOF and why that work consumes resources.
- Distinguish persistence, replication, and backup retention.
- Select RDB, AOF, combined, or disabled persistence from an explicit recovery requirement.
:::

## Summary

- AOF records write operations and replays them during recovery.
- Fsync policy trades write latency against the potential loss window.
- Background rewrite controls log growth but uses host resources.
- RDB and AOF have different recovery shapes and can be combined.
- Test the full recovery procedure and preserve independent backups.
