---
id: cts4fi-l-7.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-7.1]
lang: en
title: "Depreciation postings and the periodic depreciation run"
summary: "Execute depreciation runs posting periodic depreciation to the general ledger and analyse results."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/defining-how-depreciation-areas-post-to-the-general-ledger
    title: "Defining How Depreciation Areas Post to the GL (SAP Learning)"
    checked: 2026-12-11
    expect: ["does not post any values to FI", "Depreciation is always posted on a periodic basis"]
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/defining-depreciation-areas-keys-calculation-and-posting
    title: "Defining Depreciation Areas, Keys, Calculation, and Posting (SAP Learning)"
    checked: 2026-12-11
    expect: ["two-character numeric key", "Ordinary depreciation is the planned reduction"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Month end requires depreciation for hundreds of assets without posting each asset manually. The accountant prepares and executes the depreciation run, reviews planned versus posted values, and confirms documents reach the general ledger periodically. Periodic depreciation posting is scheduled asset operations, not daily entry work.
:::

## What you need to know

### Depreciation posts periodically in batch

Depreciation is always posted on a periodic basis. The program FAA_DEPRECIATION_POST is used for this posting scheduled per period. Batch execution calculates planned depreciation from depreciation keys, areas, useful lives, and capitalisation dates across selected assets. The consultant rehearses the run for a test period and reviews log outputs before final posting. Periodic discipline matches accounting calendars instead of forcing daily micro postings for value consumption.

Periodic runs post consumption. Keys and dates drive amounts.

### Run preparation separates planning from posting

Depreciation runs progress through planned phases where calculations can be reviewed and repeated without ledger effects, then posting phases creating documents. Test runs expose missing areas, unrealistic lives, and retirement leftovers before amounts hit accounts. The consultant examines the run log for assets excluded unexpectedly. Preparation quality determines whether month end closes smoothly or becomes asset archaeology under deadline. Run logs are evidence, retained with close files.

Test runs reveal calculation faults safely. Read logs before posting.

### Posting options map areas to FI differently

Depreciation areas post to FI under defined options: area does not post, posts values online in real time with periodic depreciation, posts depreciation only, or posts APC immediately with periodic depreciation. Parallel valuation assigns areas to ledgers so separate documents post per accounting principle. The consultant verifies posting options match group valuation policy for book, tax, and IFRS areas. Wrong options double count or omit values in financial statements across whole periods.

Posting options decide which areas reach which ledgers.

### Analysing run results protects account integrity

After posting, depreciation expense and accumulated depreciation accounts reconcile to asset subledger values per area. Unexpected spikes trace to capitalisation date errors, life changes, or retirements missed in the period. The consultant compares run totals against prior period expectations with variance commentary. Analysis converts batch output into trusted numbers finance accepts. Depreciation runs end with reconciliation, not just posted documents.

Run totals must reconcile expectations before close proceeds.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the month end depreciation run, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the month end depreciation run as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

:::predict A depreciation run shows an amount in the asset display but no corresponding general ledger document. What evidence separates a reporting area from an unsuccessful posting run?
The asset display proves a calculated value, not a transfer to FI. Check the area posting indicator and the run log for the relevant posting area. A reporting-only area can hold a valid calculated amount without generating an FI document. If the area is configured to post, investigate the run status and its messages before repeating it. Do not treat the absence of a document as proof that depreciation was not calculated.
:::

## How it works in practice

Execute a depreciation run and reconcile its postings to the asset subledger.

1. Prepare the period run in planned or test mode.
2. Review run log exclusions and calculate anomalies.
3. Execute posting for the period with date correctness.
4. Display depreciation documents in FI per ledger.
5. Reconcile expense and accumulated depreciation to subledger values.

```bash
Depreciation run transactions: prepare, planned run, posting run sequence
FAA_DEPRECIATION_POST posts periodic depreciation amounts
Run log lists calculated, posted, and excluded assets with reasons
FI document display shows depreciation postings per accounting principle
```

Planned runs calculate without posting, protecting review before commitment. Posting execution uses FAA_DEPRECIATION_POST logic periodically per design. Logs itemise calculated and excluded assets for accountant review. FI documents prove amounts reached ledgers per principle. Reconciliation to subledger values completes accounting integrity after batch mechanics.

| Phase | Ledger effect | Review artifact |
|---|---|---|
| Preparation | None | Selection criteria |
| Planned run | None, calculations only | Run log with values |
| Posting run | Depreciation documents post | FI documents per ledger |
| Reconciliation | Proof of agreement | Variance explanations |

:::warning Common pitfalls
- **Posting untested runs.** Calculation faults become ledger faults. Plan first.
- **Ignoring run log exclusions.** Assets silently skip depreciation. Read every line.
- **Area posting options misunderstood.** Ledgers double count or omit. Verify policy mapping.
- **No variance analysis.** Spikes close unexplained. Compare run expectations.
- **Reconciliation skipped.** Subledger drift hides. Tie out after every run.
:::

:::exam-lens Exam focus
- Prepare and test depreciation runs.
- Execute periodic depreciation posting with FAA_DEPRECIATION_POST.
- Configure area posting options to ledgers correctly.
- Reconcile depreciation postings to asset subledger values.
:::

## Summary

- The month end depreciation run comes first: read current cluster state before changing anything.
- **Depreciation posts periodically in batch**: Depreciation is always posted on a periodic basis.
- **Run preparation separates planning from posting**: Depreciation runs progress through planned phases where calculations can be reviewed and repeated without ledger effects, then posting phases creating documents.
- **Posting options map areas to FI differently**: Depreciation areas post to FI under defined options: area does not post, posts values online in real time with periodic depreciation, posts depreciation only, or posts APC immediately with periodic depreciation.
- **Analysing run results protects account integrity**: After posting, depreciation expense and accumulated depreciation accounts reconcile to asset subledger values per area.
- Prove posted state with displayed documents and balances, not entry success alone.
