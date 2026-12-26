---
id: pde-l-2.3b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.3]
lang: en
title: "Operationalizing pipelines: safe rollout, runbooks and backfill discipline"
summary: "Shadowing proves a change on live data before readers move. Rollback needs triggers, a mechanism, and retained inputs. Canary reader switches bound the audience of a bad release. Runbooks make operations independent of individual heroes. Backfills repair history through validated scratch partitions."
origin: ai-draft
sources:
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Deploy"]
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar (Google Cloud)"
    checked: 2026-12-10
    expect: ["operational excellence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A new streaming parser is ready, but the last parser change silently dropped a field and downstream billing undercounted for a week. Release anxiety now blocks every fix. The lead engineer proposes a calm rollout discipline: shadow the new logic against the old on live traffic, compare outputs, switch readers gradually, and keep a runbook that tells the night operator exactly how to backfill, pause, or roll back without phoning the author. Deployment becomes a rehearsed procedure instead of a personal favour.
:::

## What you need to know

### Shadow first, switch second

Shadowing runs the new pipeline logic on live inputs while readers still consume the old output. Outputs land in a shadow destination where they are compared for counts, schema, and key aggregates without affecting users. Differences get classified: expected changes from the fix, defects to resolve before switch, and data issues the old logic also had. Only after the comparison passes does traffic switch, ideally by reader segment so a problem reaches a small audience first. The billing incident pattern, a dropped field discovered a week later, is exactly what shadowing catches in an hour. Exam stems that fear silent divergence after a change expect shadow comparison before reader switch. Stems that demand instant full cutover without evidence are testing whether the candidate notices the missing safeguard.

### Rollout and rollback are paired designs

Every rollout plan names its rollback trigger and mechanism before the change starts. Triggers include error rate thresholds, reconciliation differences beyond tolerance, and freshness breaches. Mechanisms include flipping readers back to the previous artifact, restoring the prior dataset pointer, or replaying buffered inputs through the old logic. Rollback is credible only while the old path still works and inputs are retained long enough to replay. Retaining raw inputs for a defined window is therefore part of rollout design, not storage waste. Canary reader switches, where a small slice of consumers moves first, bound the audience of a bad change. The exam rewards plans that state trigger, mechanism, and retained inputs together. A rollback promise with discarded inputs is theatre, because history cannot be rebuilt from nothing.

### Runbooks turn incidents into procedures

A runbook is the operator contract for a pipeline: what it computes, where inputs and outputs live, which checks guard publication, common failures with exact remediation steps, backfill commands for a date range, and escalation paths with contact roles. The night operator should be able to pause a DAG, replay a day, switch readers back, and page the right owner using only the runbook. Runbooks also record known quirks, such as a supplier that lands files late on month end, so incidents stop rediscovering settled facts. In exam scenarios, the presence of a current runbook with tested backfill steps marks an operationalized pipeline. Its absence marks heroic personal knowledge, which fails when the hero is on leave. Operationalizing means the procedure works without the author present.

### Backfills under change control

Backfills rewrite history, so they run under the same discipline as releases. The operator selects a date range, runs the current validated logic into a scratch partition, reconciles against source manifests, and swaps partitions only after checks pass. Closed finance periods stay locked unless finance approves reopening. Backfill volume gets scheduled against quotas so a repair does not starve the live flow. Recording each backfill with range, logic version, and validation result closes the audit trail. The exam contrast is between a parameterized, idempotent backfill with validation and an ad hoc script that appends corrections wherever they fit. History repair is normal operations in data engineering. It deserves tooling and gates equal to the original load.

### Input retention as a deployment prerequisite

Safe rollout mechanics quietly assume retained inputs, so retention belongs in release checklists rather than storage afterthoughts. Shadow comparisons need live inputs captured for the comparison period. Rollback replay needs raw files or messages covering the exposure window. Backfill verification needs manifests from the original runs. Teams that delete landing data after successful processing discover during incidents that history cannot be reconstructed from curated outputs alone. Retention windows should cover the longest plausible detection lag for silent defects, which billing experience puts at weeks rather than days for some field faults. Storage cost for retained raw columnar files is usually trivial beside the revenue at risk. Exam stems that promise rollback while discarding inputs test whether candidates notice the missing prerequisite. State retention days in the rollout plan, verify replay from retained inputs during rehearsal, and let lifecycle rules enforce the window automatically. Deployment confidence is physical evidence plus procedure, never procedure alone.

## How it works in practice

The parser rollout writes shadow output to a separate dataset, compares key aggregates daily, and switches the billing reader after three clean days. The SQL below compares old and shadow revenue totals per day during the shadow period.

```sql
SELECT
  production_date,
  SUM(CASE WHEN source = 'current' THEN total END) AS current_total,
  SUM(CASE WHEN source = 'shadow' THEN total END) AS shadow_total,
  SUM(CASE WHEN source = 'shadow' THEN total END)-SUM(CASE WHEN source = 'current' THEN total END) AS difference
FROM `data-prod-01.billing_rollout.daily_totals_long`
WHERE production_date BETWEEN DATE '2026-12-05' AND DATE '2026-12-11'
GROUP BY production_date
ORDER BY production_date
```

Day one shows a small difference traced to the dropped field the new parser restores, which is the intended fix and is documented. Days two and three agree exactly, so the reader switch proceeds for one billing segment while the runbook rollback steps stay one command away. Raw inputs remain retained for thirty days, so even a late rollback could replay billing through the old parser. The release that once blocked fixes now runs on evidence with an exit plan.

Adding retention checks to the release checklist, the parser team extends landing retention to forty five days based on the billing detection lag from the previous incident. The shadow rehearsal replays three retained days through both parsers and compares field level outputs before any reader switch. When a downstream partner reports a subtle code mapping difference during canary, retained inputs let the team replay the exact window through corrected logic within the hour. The rollback path that once existed on paper now has bytes behind it.

### Comparison

| Rollout stage | Evidence required | Exit if evidence fails |
| --- | --- | --- |
| Shadow run | Output comparison classified | Fix logic, stay on current readers |
| Canary switch | Segment metrics within tolerance | Flip readers back to prior artifact |
| Backfill repair | Scratch partition reconciled | Discard scratch, keep published slices |
| Full switch | Clean canary period recorded | Rollback within the input retention window |

Each stage names its exit before it starts. A stage without an exit is a commitment the team cannot safely reverse.

:::warning Common pitfalls
- Switching all readers at once with no shadow comparison.
- Promising rollback after discarding the raw inputs needed to replay.
- Keeping runbooks in personal notes instead of the team repository.
- Backfilling directly over published partitions with no validation swap.
- Rewriting closed finance periods without explicit approval.
:::

:::exam-lens Exam focus
- Shadow new logic on live inputs and classify every difference.
- Pair rollout stages with triggers, mechanisms, and retained inputs.
- Write runbooks that let an operator act without the author.
- Run backfills into scratch partitions with reconciliation before swap.
:::

:::predict A streaming job’s CPU and throughput are steady, but one customer key accounts for 72 percent of records and its window lags while other keys stay current. What should be investigated first?
Inspect key distribution and hot-key behavior, then redesign the aggregation key or use a supported hot-key mitigation while preserving the required result. Uniform CPU does not explain the per-key lag; the measured concentration does.
:::

## Summary

- Shadowing proves a change on live data before readers move.
- Rollback needs triggers, a mechanism, and retained inputs.
- Canary reader switches bound the audience of a bad release.
- Runbooks make operations independent of individual heroes.
- Backfills repair history through validated scratch partitions.
