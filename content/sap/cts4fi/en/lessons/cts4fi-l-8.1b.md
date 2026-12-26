---
id: cts4fi-l-8.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-8.1]
lang: en
title: "Periodic asset processing, settlement, and year-end valuation"
summary: "Handle periodic asset processing including assets under construction settlement and year-end closing effects."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/defining-how-depreciation-areas-post-to-the-general-ledger
    title: "Defining How Depreciation Areas Post to the GL (SAP Learning)"
    checked: 2026-12-11
    expect: ["does not post any values to FI", "Depreciation is always posted on a periodic basis"]
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/processing-acquisitions
    title: "Processing Acquisitions (SAP Learning)"
    checked: 2026-12-11
    expect: ["Acquisition from in-house production is the capitalization", "derived from the asset value date"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A production hall built over eight months sits in assets under construction while finance needs it capitalised as a completed building before year end. The consultant settles the AuC investment order into a final asset, runs depreciation from correct dates, and prepares year end asset closing tasks. Periodic processing converts accumulated investment into operating assets.
:::

## What you need to know

### Assets under construction accumulate investment first

AuC processes collect costs for self constructed or long acquisition projects before capitalisation into final assets. Settlement transfers accumulated costs from investment orders or WBS elements into asset records upon completion. Partial and full settlement variants match construction milestones. The consultant settles the hall project costs into the building asset at completion readiness. Settlement timing decides depreciation commencement and balance sheet classification accuracy.

AuC waits in investment form until settlement capitalises.

### Settlement distributes costs to final assets

Maintaining periodic settlement of investment WBS elements distributes accumulated project costs incrementally, while full settlement transfers complete projects at once. Allocation rules decide receiving assets and values. The consultant verifies settlement results against project cost reports before executing. Misdirected settlement capitalises wrong assets with wrong amounts that depreciation then perpetuates. Settlement review is capitalisation review at project scale.

Settlement documents deserve the same review as acquisitions.

### Year end processing retires, transfers, and balances

Periodic processing comprises tasks at periodic intervals including depreciation runs, retirements, transfers between assets or company codes, and year end closing supporting balance carryforward. Retirements from sales or scrapping clear APC and accumulated depreciation coherently. The consultant processes a machine retirement before year end close. Year end asset integrity requires transactions complete and areas balanced before FI closing proceeds.

Year end asset work precedes FI close, never follows it.

### Parallel valuation persists through periodic processing

Areas assigned to ledgers post parallel values in real time with separate documents per accounting principle, and mappings to financial statement versions shape reports. Periodic postings therefore respect ledger approach or accounts approach consistently. The consultant checks parallel documents after settlement and depreciation runs. Valuation consistency across periodic tasks prevents ledger divergence accumulating silently through the year.

Parallel principles must agree in every periodic document.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the hall completion settlement, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the hall completion settlement as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

:::predict A completed project remains in construction while the project owner says it is ready for use. What evidence should determine whether settlement is due?
Use the approved completion and capitalization evidence for the project, then inspect the asset under construction balance and its settlement status. A high balance alone does not prove that the project is ready for settlement. The competing explanation may be that costs remain legitimately in progress or that the settlement rule does not direct them to the intended final asset. Resolve readiness and destination separately, then verify the resulting asset values and documents.
:::

## How it works in practice

Settle an asset under construction into a completed building asset.

1. Display AuC investment costs accumulated in the project.
2. Execute settlement distributing costs to the building asset.
3. Verify capitalisation and depreciation start dates post settlement.
4. Run depreciation for the completed asset period.
5. Process one retirement and display cleared APC and depreciation.

```bash
AuC asset display: accumulated acquisition costs awaiting settlement
Settlement execution: investment order distributes to final asset records
Depreciation run after settlement posts from capitalisation date
Retirement posting clears asset values with gain or loss determination
```

AuC displays prove investment accumulation before capitalisation decisions. Settlement execution transfers costs into final assets through settlement documents reviewed against project reports. Depreciation commencement follows capitalisation dates resulting from settlement. Retirement postings clear values coherently, completing lifecycle periodic processing within the year.

| Process | Input | Asset effect |
|---|---|---|
| AuC accumulation | Project costs | Investment balance grows |
| Settlement | Completed project | Final asset capitalised |
| Depreciation run | Capitalised asset areas | Periodic value consumption |
| Retirement | Disposal event | APC and depreciation cleared |

:::warning Common pitfalls
- **Settling before completion readiness.** Depreciation starts prematurely. Confirm milestone evidence.
- **Settlement allocations unreviewed.** Wrong assets capitalise. Trace distribution rules.
- **Retirements left unposted at year end.** Balances overstate assets. Process disposals promptly.
- **Parallel documents unchecked.** Ledger divergence accumulates. Display per principle.
- **AuC ageing ignored.** Stalled projects hide costs. Report AuC balances periodically.
:::

:::exam-lens Exam focus
- Accumulate and settle assets under construction.
- Distribute project costs into final asset records.
- Process periodic retirements and transfers correctly.
- Maintain parallel valuation through periodic tasks.
:::

## Summary

- The hall completion settlement comes first: read current cluster state before changing anything.
- **Assets under construction accumulate investment first**: AuC processes collect costs for self constructed or long acquisition projects before capitalisation into final assets.
- **Settlement distributes costs to final assets**: Maintaining periodic settlement of investment WBS elements distributes accumulated project costs incrementally, while full settlement transfers complete projects at once.
- **Year end processing retires, transfers, and balances**: Periodic processing comprises tasks at periodic intervals including depreciation runs, retirements, transfers between assets or company codes, and year end closing supporting balance carryforward.
- **Parallel valuation persists through periodic processing**: Areas assigned to ledgers post parallel values in real time with separate documents per accounting principle, and mappings to financial statement versions shape reports.
- Prove posted state with displayed documents and balances, not entry success alone.
