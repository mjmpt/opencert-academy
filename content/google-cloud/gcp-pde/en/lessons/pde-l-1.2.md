---
id: pde-l-1.2
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.2]
lang: en
title: "Reliability and fidelity: quotas, retries, backpressure and data quality contracts"
summary: "A data contract turns reliability hopes into testable conditions. Backoff with jitter and a retry budget make retries safe and bounded. Quotas need planning, and bursts need buffers, not hope. Idempotency decides whether a retry helps or harms. Publish only after checks sized to the consumer risk pass."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: reliability pillar (Google Cloud)"
    checked: 2026-12-10
    expect: ["reliability"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Pub/Sub"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A payments data team promises finance a reconciled revenue table by 07:00 every day. Three sources feed the pipeline and each fails differently: a card processor file arrives late twice a month, a database extract dies when the source hits its quota, and a sudden volume spike overwhelms the streaming loader. Finance does not need a perfect pipeline. It needs a predictable one, with a stated freshness target, a completeness check before numbers are published, and a clear signal when the promise will be missed so nobody presents stale revenue as current.
:::

## What you need to know

### Write the promise as a contract

Reliability design starts with a data contract between producer and consumer. The contract states the dataset schema, the expected volume range, the freshness deadline, the completeness rule, and the action when a check fails. For the revenue table the contract might say: the file for day D must land by 05:30, row counts must match the source manifest within an agreed tolerance, and the curated table publishes only after both checks pass. Fidelity means the published data matches reality within that stated tolerance, not that processing never fails. A contract turns vague hopes into testable conditions, and it gives the on call engineer a decision rule at 06:45: publish, publish with a warning, or hold the table and page the producer. Exam stems that mention late files, drifting counts, or finance complaints are usually asking for this contract layer before they ask for a specific tool. Without the contract, every failure becomes an argument about whether the data was acceptable.

### Retries with backoff and jitter

Transient failures such as rate limits, temporary network loss, and quota spikes should be retried, but naive immediate retries make the failure worse. Exponential backoff waits longer after each attempt, and jitter randomizes the wait so many workers do not retry at the same instant and collide again. A retry budget caps total attempts so a permanently broken input does not loop forever. Idempotency decides whether a retry is safe: replaying a load that overwrites by partition is safe, while replaying an append that inserts duplicates is not. The pipeline therefore pairs retry policy with an idempotent sink or a deduplication key, a theme the next lesson develops. Pub/Sub subscriptions, Dataflow jobs, and load jobs all expose retry behavior, but the design responsibility stays with the data engineer, who must set budgets, choose which errors are retryable, and route exhausted items somewhere visible instead of dropping them silently.

### Quotas and backpressure

Cloud services enforce quotas on API calls, concurrent jobs, and throughput. A pipeline that ignores quotas fails sideways: the extract job hits the source database limit, retries pile up, and the warehouse load then arrives in one burst that exhausts its own quota. Backpressure resists that cascade by slowing intake when downstream capacity is full, buffering in a durable queue or staging bucket, and draining at a sustainable rate. Pub/Sub decouples producers from consumers precisely so bursts can buffer as messages instead of crashing the loader. Quota checks belong in planning: read the current quota for the project and region, estimate peak needs from the contract volume range, and request increases before the peak season rather than during the incident. Exam options that simply raise concurrency or add workers often miss the quota ceiling in the stem. The option that respects the stated quota, buffers excess work, and retries with backoff fits the reliability objective.

### Quality gates before publishing

Fidelity checks run at publish time, not in a monthly report. Practical gates include schema validation against the contract, row count and sum reconciliation against manifests, null and duplicate checks on key columns, and freshness checks against the deadline. A gate can block publication, publish with an explicit degraded flag, or route bad records to a quarantine dataset while good records proceed. The choice depends on the consumer: finance revenue must block, because a wrong total is worse than a late one, while an exploratory dashboard can publish with a warning banner. Recording gate results beside the dataset closes the loop, so an auditor can see which checks ran for each day partition. In exam scenarios, look for the gate that matches the stated consequence of bad data. Blocking everything for a minor anomaly, or publishing everything without checks, are both present as distractors.

### Error budgets and freshness burn alerts

Reliability commitments need a budget that converts perfectionism into arithmetic. A freshness promise of publication by 07:00 on 99 percent of days allows roughly three missed mornings a quarter, and the budget tells the operator whether a late source should trigger heroic manual recovery or the contracted hold and alert path. Burn alerts fire when budget consumption accelerates, such as two late files in one week, rather than waiting for the monthly service review to discover exhaustion. Completeness budgets work the same way for quarantined record rates. Error budgets also depoliticise trade offs: shipping a risky parser change during a healthy budget period is reasonable, while spending the last budget on the same change is not. Exam stems that ask whether to hold a launch or rescue a deadline often hide this budget logic in the service level numbers. State the budget, track consumption beside the pipeline, and let the numbers arbitrate incidents that opinions used to settle. Reliability then becomes a managed resource with alerts, like quota and spend.

## How it works in practice

The engineer stages each source file in a landing bucket with its manifest, runs reconciliation checks as SQL against the staged copy, and publishes to the curated table only when counts agree. The query below compares staged row counts with manifest counts per source for one landing date.

```sql
SELECT
  s.source AS source,
  s.rows_staged AS rows_staged,
  m.rows_expected AS rows_expected,
  s.rows_staged-m.rows_expected AS difference
FROM `data-prod-01.quality.staged_counts` AS s
JOIN `data-prod-01.quality.manifest_counts` AS m
  ON s.source = m.source
 AND s.landing_date = m.landing_date
WHERE s.landing_date = DATE '2026-12-09'
ORDER BY s.source
```

The check returns a difference of zero for two sources and a shortfall of forty rows for the card processor, whose file is still arriving. The orchestrator waits for the corrected file inside the retry window, reruns only the missing source task, and publishes at 05:50, inside the deadline. Had the file missed the window entirely, the contract rule would hold the curated table, publish nothing new, and alert finance that revenue for the day is not ready. Nobody guesses at 07:00, because the gate already decided.

Instrumenting the budget, the engineer adds publish success and gate pass counters to the operations dashboard with a monthly burn panel per source. The card processor consumes half the quarterly allowance in one bad week, which pages the producer team under the contract escalation rule before finance feels impact. The following week the team freezes risky changes to that feed until the budget recovers, a decision the dashboard makes uncontroversial. When the next late file arrives, the operator follows the contracted hold path calmly because the budget already recorded the pattern as a producer problem rather than a warehouse mystery.

### Comparison

| Failure shape | First design response | What not to do |
| --- | --- | --- |
| Late source file | Wait inside a bounded window, then alert | Publish partial numbers silently |
| Quota exhaustion | Buffer the burst and retry with backoff | Raise concurrency past the quota |
| Duplicate delivery | Idempotent load keyed by partition or id | Append again and hope consumers dedupe |
| Wrong totals | Reconciliation gate before publishing | Check quality a month later in a report |

Reliability answers pair a prevention or buffering step with a detection step. Either half alone leaves the 07:00 promise exposed.

```oca-lab
{
  "id": "pde12-quota-backpressure",
  "type": "branch",
  "title": "Protect the revenue pipeline during a quota incident",
  "prompt": "At 06:10, the staged source manifest expects 120,000 rows. The stream is arriving at 1.4 times its normal peak, the loader reports quota exhaustion, and the oldest unacknowledged message age has risen from 20 seconds to 11 minutes. Choose an immediate response, then decide when to resume normal intake.",
  "start": "capacity",
  "nodes": {
    "capacity": {
      "prompt": "Given the measured burst, quota errors, and growing message age, what should the on call engineer do first?",
      "choices": [
        {
          "label": "Check the applicable project and regional quota, buffer excess work, and use bounded backoff while assessing a justified quota increase.",
          "next": "publish",
          "verdict": "best",
          "outcome": "The burst is contained while capacity evidence is gathered",
          "explain": "The quota errors identify a capacity limit, and the growing message age shows the backlog is not draining. Buffering and bounded retries limit further pressure while the operator checks the specific quota and sustainable consumer rate."
        },
        {
          "label": "Increase retry frequency and add workers immediately, without checking the quota or buffering the burst.",
          "verdict": "avoid",
          "outcome": "The retry storm can deepen the backlog",
          "explain": "More workers or faster retries can send more requests into a quota that is already exhausted. The evidence calls for controlled intake and a quota check before increasing demand."
        }
      ]
    },
    "publish": {
      "prompt": "The backlog is draining after the quota response. The staged manifest still expects 120,000 rows, but reconciliation finds 119,960 rows. What should happen before the 07:00 finance table is published?",
      "choices": [
        {
          "label": "Publish at 07:00 because the backlog is draining and the shortfall is small.",
          "verdict": "avoid",
          "outcome": "The table would violate its completeness contract",
          "explain": "The contract requires reconciliation before publication, and the check found 40 missing rows. A small unexplained shortfall is still evidence that the required gate has not passed."
        },
        {
          "label": "Hold publication, investigate or recover the missing rows within the bounded window, then publish only after reconciliation passes; alert finance if the deadline will be missed.",
          "verdict": "best",
          "outcome": "Finance receives reconciled data or a clear delay signal",
          "explain": "The manifest and staged count disagree, so the quality gate is not satisfied. The contract provides the decision rule: recover and recheck, or hold the table and notify its consumer."
        }
      ]
    }
  }
}
```

:::predict A Pub/Sub consumer normally completes in 20 seconds. During a partner maintenance window, its oldest unacknowledged message age rises to 11 minutes, while incoming volume is 1.4 times the normal peak and worker errors show quota exhaustion. What is the first capacity response?
Treat quota exhaustion and the measured arrival burst as the leading explanation. Check the relevant quota and consumer concurrency, request an appropriate quota increase when justified, and apply bounded retries with backpressure while monitoring oldest-message age. Do not simply increase retry frequency: that can amplify load. Confirm data quality and downstream capacity before restoring the normal intake rate.
:::

:::warning Common pitfalls
- Retrying immediately without backoff or jitter, which recreates the collision.
- Retrying a non idempotent append and doubling the data.
- Publishing curated tables before count reconciliation runs.
- Discovering quota ceilings during the peak incident instead of during planning.
- Dropping exhausted records silently instead of routing them to a visible holding area.
:::

:::exam-lens Exam focus
- State freshness, volume, and completeness as a testable contract.
- Pair retries with backoff, jitter, a budget, and idempotent sinks.
- Use buffering and quota headroom to absorb bursts without cascading failure.
- Gate publication on checks that match the cost of wrong numbers.
:::

## Summary

- A data contract turns reliability hopes into testable conditions.
- Backoff with jitter and a retry budget make retries safe and bounded.
- Quotas need planning, and bursts need buffers, not hope.
- Idempotency decides whether a retry helps or harms.
- Publish only after checks sized to the consumer risk pass.
