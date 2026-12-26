---
id: pde-l-5.1b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.1]
lang: en
title: "Controlling BigQuery and storage spend: slots, bytes scanned and lifecycle"
summary: "On demand spend follows bytes, edition spend follows slots. Job history ranks waste so fixes target the expensive few. Serving aggregates pay once instead of per viewer. Lifecycle and expiration stop storage accumulating silently. Size capacity after waste removal, never before."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/slots
    title: "Understand slots in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["slot"]
  - url: https://cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["cost"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The warehouse bill doubles in a quarter with no new data sources. Investigation shows a scheduled query scanning full history hourly, a dashboard extracting the same wide table daily, and a lake bucket holding intermediates at hot storage rates for a year. The platform lead must bring spend under control with slot management for capacity based editions, query fixes driven by job history, serving aggregates for repeat questions, and lifecycle rules that cool or delete storage on schedule.
:::

## What you need to know

### Slots buy capacity, bytes bill scanning

BigQuery pricing offers on demand charges per byte scanned and capacity based editions where slots provide compute measured over time. Slot reservations allocate capacity to projects and workloads, and commitments purchase capacity at discounts for terms. Optimisation differs by model. Under on demand pricing, bytes scanned per query is the lever, attacked with partitioning, clustering, and projection discipline. Under slot editions, reservation sizing, assignment to workloads, and utilisation during peaks decide efficiency, attacked with right sized commitments and workload management. Exam stems name the model indirectly through words such as reservation, commitment, or bytes billed. Read the model first, then apply its lever. Applying byte fixes to a slot problem, or buying slots for a byte problem, wastes the quarter twice.

### Job history finds the expensive few

INFORMATION_SCHEMA job history records bytes billed, slot milliseconds, user, and query text, which turns bill shock into a ranked fix list. The usual top offenders are scheduled queries without partition filters, star selects over wide tables, dashboards re-aggregating raw history per viewer, and test queries running against production tables. Each offender gets a targeted fix: partition bounds, explicit columns, serving aggregates, or moved test workloads. Before and after bytes per job prove the fix. Exam options that reorder by evidence beat options that buy capacity first. Capacity has a role after waste removal, sizing reservations for honest peak load. Buying slots to pay for full history scans institutionalises the waste.

### Serving aggregates retire repeat scans

Repeated questions deserve materialised answers. Daily dashboard tiles over hourly refreshes can read serving tables aggregated at viewing grain instead of rescanning order lines. Scheduled reports can read curated marts built once by the pipeline. BigQuery features such as materialized views maintain aggregates incrementally for suitable patterns, with refresh behaviour the engineer must understand before promising freshness. The cost logic is simple: pay once per refresh instead of per viewer per day. Exam stems combine repeat questions with volume growth to describe exactly this waste. The answer materialises the repeat, names its refresh cadence, and keeps drill paths to detail for investigators.

### Storage lifecycle stops silent accumulation

Storage spend hides in intermediates, old partitions, test data, and lake zones nobody expires. Lifecycle rules on Cloud Storage cool objects by prefix and age and delete at retention ends. BigQuery partition expiration removes history on schedule, and table expiration cleans scratch tables that outlived their debugging session. Long term analytical tables may move to colder storage classes where retrieval patterns allow, accepting retrieval cost for rare reads. The design pairs each dataset class with a retention and cooling rule at creation time. Exam bills that grow with no new sources usually trace to accumulation without lifecycle, which fixed rules reverse automatically. Storage you never delete is a subscription, not an asset.

### Commitment sizing after waste removal

Capacity commitments reward stable baselines and punish peak guessing. A team that buys term capacity against its worst historical hour pays for idle slots all quarter, while a team that sizes from measured post optimisation baselines captures discounts on demand that persists. The sequence matters: remove full scan waste, materialise repeat questions, then measure the honest peak profile across several weeks before committing. Reservation autoscale ranges absorb growth inside purchased envelopes. Exam stems that promise discounts for simply buying larger commitments are testing sequence discipline. Discounts amplify whatever sizing wisdom preceded them, including waste. Job history over a full business cycle, including close peaks, gives the baseline its credibility. Review commitments quarterly against measured utilisation per class, and let expired or downsized commitments follow evidence rather than sunk cost pride. Spend control is measurement, then mechanics, then purchasing, in that order.

Storage spend deserves the same ranking discipline as query spend. Reports group bucket and table storage by owner, class, age, and last access, exposing intermediates that cooled too late and archives read once a year at hot prices. Retrieval charges on cold classes need inclusion in move decisions, because a quarterly audit over cold data can erase a year of class savings if access patterns were guessed. Lifecycle proposals therefore state expected retrieval frequency with evidence from access logs. Partition expiration reviews similarly check that deleted history carries no regulatory or analytical constituency before schedules tighten. Exam bills growing without new sources trace half to queries and half to accumulation, and both halves need rankings before remedies. Warehouse bytes and storage gigabytes belong in one monthly spend review with owners present. Storage is a subscription the platform renews silently each month until lifecycle governance makes it deliberate.

## How it works in practice

The cost report ranks jobs by bytes billed, the hourly scheduled query gains a partition bound, and lifecycle rules cool the lake intermediates. The SQL below ranks recent jobs from INFORMATION_SCHEMA so the fix list comes from evidence.

```sql
SELECT
  user_email,
  COUNT(*) AS jobs,
  SUM(total_bytes_billed) AS bytes_billed,
  SUM(total_slot_ms) AS slot_ms
FROM `region-us`.INFORMATION_SCHEMA.JOBS_BY_PROJECT
WHERE creation_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
GROUP BY user_email
ORDER BY bytes_billed DESC
LIMIT 10
```

The ranking exposes one scheduled identity behind most bytes, and its query turns out to scan three years hourly for a trailing day report. A partition bound plus a serving aggregate cuts its bytes by over ninety percent, which the following week report verifies. Lake lifecycle rules cool intermediates after thirty days and delete scratch after seven, removing the storage side of the bill. Capacity purchases shrink afterwards because honest peaks are smaller than waste padded peaks.

After waste removal halves honest peak demand, the platform sizes its slot commitment from eight weeks of utilisation including one close cycle. The discount applies to a baseline the team actually consumes, and autoscale ranges absorb launch spikes within the envelope. The following quarter review trims twenty percent after a serving aggregate retires another repeat scan. Finance sees discounts and reductions in the same report, which is the credibility the sequence buys.

### Comparison

| Spend driver | Evidence source | Durable fix |
| --- | --- | --- |
| Full history scheduled scans | Jobs by bytes billed | Partition bounds and serving aggregates |
| Repeated dashboard aggregation | Per tile query repetition | Materialise at viewing grain |
| Oversized slot reservations | Utilisation during honest peaks | Right size commitments after waste removal |
| Accumulating intermediates | Storage by prefix and age | Lifecycle cooling and partition expiration |

Rank first, fix top offenders, then size capacity for what remains. Reversing that order locks waste into commitments.

:::predict BigQuery cost rose 41%, bytes per scheduled dashboard query doubled after a view change, slot utilization remains below 55%, and storage grew only 3%. Which investigation should come first?
Inspect the changed view and query plans for repeated scans. Bytes per query is stronger evidence than slot pressure or storage growth. Consider a serving aggregate after validating output equivalence, then measure bytes billed and freshness.
:::

```oca-lab
{
  "id": "pde51b-query-cost-investigation",
  "type": "branch",
  "title": "Investigate a query cost increase",
  "prompt": "BigQuery cost rose 41%. Bytes per scheduled dashboard query doubled after a view change, slot utilization is below 55%, and storage grew 3%.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "What should the platform engineer inspect first?",
      "choices": [
        {
          "label": "Compare the changed view and query plan for repeated or wider scans.",
          "verdict": "best",
          "outcome": "The investigation follows the strongest measured cost signal.",
          "explain": "Bytes per scheduled query doubled after the view change, while slot use and storage changed little.",
          "next": "remedy"
        },
        {
          "label": "Increase the slot reservation before inspecting query history.",
          "verdict": "avoid",
          "outcome": "Capacity spend may grow while the query continues wasting bytes.",
          "explain": "Slot utilization is below 55%, and the evidence points to bytes scanned rather than capacity pressure."
        }
      ]
    },
    "remedy": {
      "prompt": "The view scans repeated raw history for each dashboard refresh. What should the team evaluate next?",
      "choices": [
        {
          "label": "Delete older source partitions immediately to reduce scanned history.",
          "verdict": "avoid",
          "outcome": "Required historical data may be lost without resolving the view design.",
          "explain": "Retention changes need an approved data requirement. The observed query regression should be fixed and measured first."
        },
        {
          "label": "Test a serving aggregate, verify output equivalence and freshness, then measure bytes billed.",
          "verdict": "best",
          "outcome": "Repeated work can be reduced with measured impact and a freshness check.",
          "explain": "A serving aggregate can avoid repeated raw scans when its refresh behaviour meets the dashboard promise."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Buying larger reservations before removing full scan waste.
- Letting scheduled queries scan full history for trailing windows.
- Re-aggregating raw history per dashboard viewer daily.
- Keeping scratch tables and intermediates with no expiration.
- Reporting savings without before and after bytes per job.
:::

:::exam-lens Exam focus
- Identify the pricing model, then pull its matching lever.
- Rank jobs by bytes and slots from INFORMATION_SCHEMA.
- Materialise repeated questions into serving aggregates.
- Expire and cool storage by class with lifecycle rules.
:::

## Summary

- On demand spend follows bytes, edition spend follows slots.
- Job history ranks waste so fixes target the expensive few.
- Serving aggregates pay once instead of per viewer.
- Lifecycle and expiration stop storage accumulating silently.
- Size capacity after waste removal, never before.
