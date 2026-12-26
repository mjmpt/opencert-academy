---
id: pde-l-1.4b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.4]
lang: en
title: "Migration cutover and rollback: rehearsals, reconciliation and dual run"
summary: "Rehearsals surface boring blockers while they are still cheap. Reconciliation proves agreement with counts, sums, and samples. Dual run compares systems under real load before readers move. Rollback criteria keep the source authoritative until checks pass. No new writes on the target until the switch decision is made."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage-transfer-service/docs/overview
    title: "Storage Transfer Service overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["transfer"]
  - url: https://cloud.google.com/datastream/docs/overview
    title: "Datastream overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Datastream"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The manufacturer migration is ready for its weekend window. Replication lag is near zero, yet the team argues about readiness: one engineer trusts the job metrics, another wants row counts, and operations asks what happens if application tests fail at 02:00 on Sunday with stores opening Monday. The lead engineer schedules a full rehearsal a week ahead, defines reconciliation checks with pass thresholds, runs the old and new systems side by side, and writes rollback criteria before anyone is tired enough to improvise them.
:::

## What you need to know

### Rehearse the whole weekend in miniature

A rehearsal runs the cutover steps against a copy, in order, with the clock running. It proves that credentials work, that the replication profile applies the same schema rules, that the application connection strings change cleanly, and that the steps fit the window with margin. Teams that rehearse discover the boring blockers early: an application server still pointing at the old endpoint, a report scheduled from the old dataset, a service account missing a permission that only the cutover job needs. The rehearsal output is a timed runbook with named owners per step, not a vague sense of confidence. Exam stems that mention a first attempt planned for production night are testing whether the team rehearsed on a copy first. Any answer that skips rehearsal and promises care on the night is the distractor.

### Reconcile with counts, sums, and samples

Reconciliation proves the target matches the source within agreed tolerances. Row counts per table catch missing batches. Sum checks on amount columns catch partial loads that counts alone might miss when rows were updated rather than added. Sampled record comparison catches encoding and precision problems that aggregates hide, such as truncated text or rounded decimals. Checks run at defined moments: after the bulk load, during replication steady state, and immediately before reader switch. Each check needs a threshold and an action, because a check without a decision rule becomes decoration. Tolerances are not laziness. A replica mid replication legitimately lags by seconds, so the pre switch check waits for lag to drain, then demands exact agreement. The exam phrase to look for is prove the data matches. The answer that reconciles counts and totals before switching beats the answer that trusts a green job icon.

### Dual run removes the guesswork

Dual run keeps old and new systems both alive while writes or reads are compared. For reporting migrations, both systems produce the morning numbers and differences are investigated before readers move. For operational migrations, writes may dual publish through the replication stream while reads stay on the source, so the target proves it can absorb the live flow. Dual run costs effort and occasionally double licensing, and it buys the one thing a rehearsal cannot: evidence under real load with real users. The pattern ends with a defined switch moment and a short parallel period for the most sensitive reports. Stems that fear silent divergence between old and new numbers are pointing at dual run with comparison, not at a faster copy. Big bang switches without a comparison period fail exactly when stores open on Monday.

### Rollback criteria written before cutover

Rollback is a planned path, not an admission of failure. Criteria might read: if reconciliation differences exceed tolerance after the drain wait, if application smoke tests fail, or if replication lag does not fall below the threshold by the decision time, then readers stay on the source and the window closes with the old system authoritative. Reverse replication or a delta replay plan decides whether writes made on the new system during a failed attempt can return to the old system, or whether the attempt is discarded before any new writes are accepted. The cleanest cutovers accept no new writes on the target until checks pass, which keeps rollback trivial. Writing criteria while rested prevents the 02:00 negotiation. Exam options that mention rollback triggers, a decision deadline inside the window, and keeping the source authoritative until checks pass describe a mature migration design.

### Rollback rehearsals and decision rights

Rollback capability decays if it is only described. Mature migration teams rehearse the rollback path itself, timing the reader switch back, the replication reversal or discard decision, and the consumer communication steps. Decision rights need names before the window: who can call rollback, who can extend the window, and who informs stores or finance tenants that the old system remains authoritative. Timeboxing matters because a window that silently overruns consumes the next business day. If checks remain ambiguous near the deadline, the predefined criteria decide, which protects the team from optimism bias at 04:00. Data written on the target during a failed attempt needs a stated fate, usually discard before new writes open, or reverse replay where the pattern supports it. Exam options that improvise rollback authority during the incident miss the human system being tested. Rehearsed mechanics plus named decision rights turn rollback from a rescue fantasy into an ordinary operational branch.

## How it works in practice

The rehearsal compares table counts and amount sums between source replica and target, and the runbook stores the results per table. The SQL below reconciles one critical table for rehearsal evidence, using placeholder replica and target names.

```sql
SELECT
  (SELECT COUNT(*) FROM `data-prod-01.orders_replica.orders`) AS replica_rows,
  (SELECT COUNT(*) FROM `data-prod-01.orders_prod.orders`) AS target_rows,
  (SELECT SUM(order_total) FROM `data-prod-01.orders_replica.orders`) AS replica_total,
  (SELECT SUM(order_total) FROM `data-prod-01.orders_prod.orders`) AS target_total
```

In rehearsal the counts matched and the totals matched after the lag drain wait, while one reference table differed because its bulk file was a week old. The runbook gained a refresh step for that table and a fresh owner. On cutover night the same query ran before the reader switch, the decision deadline passed with checks green, and rollback criteria stayed unused but ready. Monday opening covered the cost of the rehearsal week many times over.

The rehearsal includes switching readers back to the source copy and replaying the smoke test suite against it, timed at forty minutes. Named decision owners sign the runbook, and the store operations lead joins the cutover bridge with authority to hold Monday opening communications. On the real night, a reference table mismatch consumes part of the buffer, the criteria review at the decision deadline passes after the refresh step, and the switch proceeds without negotiation. Rollback stays unused, yet its rehearsal is what let the team proceed calmly when the buffer tightened.

### Comparison

| Cutover safeguard | Evidence it produces | Failure it catches early |
| --- | --- | --- |
| Full rehearsal | Timed runbook with owners | Credential and connection surprises |
| Reconciliation checks | Counts and sums agreed per table | Partial loads and stale bulk files |
| Dual run period | Old and new outputs compared live | Silent divergence under real load |
| Rollback criteria | A dated decision rule in the window | Tired improvisation at 02:00 |

A migration plan without rehearsal evidence and rollback criteria is a hope with a schedule attached.

```oca-lab
{
  "id": "pde14b-invoice-reconciliation",
  "type": "branch",
  "title": "Resolve the invoice mismatch before cutover",
  "prompt": "The rehearsed migration has zero replica lag and matching row counts, but target invoice totals are 2.8 percent lower than source. The agreed tolerance is zero and target writes remain closed. Choose the cutover decision and then decide what evidence permits a switch.",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "The rehearsed migration has zero replica lag and matching row counts, but target invoice totals are 2.8 percent lower than source. The agreed tolerance is zero and target writes remain closed. Choose the cutover decision and then decide what evidence permits a switch.",
      "choices": [
        {
          "label": "Hold the switch, keep the source authoritative, and investigate the amount difference before rerunning reconciliation.",
          "next": "proof",
          "verdict": "best",
          "outcome": "The failed value check blocks cutover",
          "explain": "Equal counts cannot establish equal values. With a zero tolerance, the mismatch fails the stated gate, and closed target writes keep rollback straightforward."
        },
        {
          "label": "Switch readers because zero lag and matching counts show the replica is complete.",
          "verdict": "avoid",
          "outcome": "Completeness is confused with value agreement",
          "explain": "The invoice total is direct evidence of a mismatch. The agreed gate requires exact reconciliation, so switching would knowingly accept unresolved divergence."
        }
      ]
    },
    "proof": {
      "prompt": "After repair, counts match and invoice totals agree exactly. Which final step supports a controlled switch?",
      "choices": [
        {
          "label": "Allow new target writes while the team finishes documenting the earlier mismatch.",
          "verdict": "avoid",
          "outcome": "Opening writes weakens the rollback path before approval",
          "explain": "The plan keeps the source authoritative until checks pass. New target writes create additional state that may not be recoverable on rollback."
        },
        {
          "label": "Record the repeated reconciliation results, run the agreed application smoke tests, and have the named decision owner authorize the reader switch before the deadline.",
          "verdict": "best",
          "outcome": "Data and application gates are documented",
          "explain": "The repair must be demonstrated by fresh results. Smoke tests cover application behavior, and named authorization follows the rehearsed decision process."
        }
      ]
    }
  }
}
```

:::predict During a rehearsed cutover, replica lag reaches zero and table counts match, but the total of the target invoice amounts is 2.8 percent lower than the source. The agreed tolerance is zero, and no new target writes have opened. What is the decision?
Do not switch readers. Investigate the amount discrepancy, reconcile affected records, and repeat the checks before the decision deadline. Matching row counts do not prove values match. Since target writes remain closed, the source can remain authoritative and rollback is simple. Record the discrepancy and the resolution evidence in the cutover log.
:::

:::warning Common pitfalls
- Treating green job metrics as proof the data matches.
- Switching readers before replication lag drains and checks pass.
- Accepting new writes on the target before rollback is ruled out.
- Rehearsing once without timing the steps or naming step owners.
- Comparing only row counts when updated amounts also need agreement.
:::

:::exam-lens Exam focus
- Rehearse the full cutover on a copy with a timed runbook.
- Reconcile counts, sums, and samples against thresholds before switching.
- Use dual run to compare old and new outputs under real conditions.
- Write rollback triggers and a decision deadline before the window.
:::

## Summary

- Rehearsals surface boring blockers while they are still cheap.
- Reconciliation proves agreement with counts, sums, and samples.
- Dual run compares systems under real load before readers move.
- Rollback criteria keep the source authoritative until checks pass.
- No new writes on the target until the switch decision is made.
