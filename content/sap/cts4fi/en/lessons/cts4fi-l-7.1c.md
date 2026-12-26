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

### Reconcile the depreciation run by asset group
A controller expects 9,600 in monthly depreciation across two groups of equipment. The asset team lists 40 identical machines at 180 each and 12 vehicles at 200 each. The expense report shows 7,200. Before opening a correction, calculate the two subtotals. The machines account for 7,200 and the vehicles for 2,400. The exact match gives the reviewer a useful starting point, although a total alone cannot identify the assets that contributed to it.

Ask for the approved asset list, the posting period and the run log. Compare the selected company code and the assets covered by the run with the population in the controller’s schedule. In this example the run covers both groups. The controller used a report filtered to the machine expense account. The vehicle expense account appears in a separate section of the approved account mapping. Expanding the selection brings the total to 9,600.

Check one machine and one vehicle against the underlying posting details. For each, reconcile the amount charged to expense with the corresponding movement in accumulated depreciation. Use current-period movement for this comparison. The cumulative balance also includes charges from earlier months. A vehicle with eight previous charges of 200 may show 1,800 after this month’s posting even though only 200 belongs in the current expense comparison.

If the broader selection still showed 7,200, the next question would be whether the vehicle group had an exception in the run log. A second posting would be premature while the first run remains unexplained. Send the controller the corrected selection and the two account subtotals. Keep the original report with the close evidence so next month’s reviewer can see why the selection changed.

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
