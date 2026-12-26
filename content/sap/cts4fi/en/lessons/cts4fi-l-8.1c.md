---
id: cts4fi-l-8.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-8.1]
lang: en
title: "Asset reporting, retirements, and legacy data transfer"
summary: "Report asset values with SAP List Viewer, retire assets correctly, and transfer legacy assets into FI-AA."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/defining-depreciation-areas-keys-calculation-and-posting
    title: "Defining Depreciation Areas, Keys, Calculation, and Posting (SAP Learning)"
    checked: 2026-12-11
    expect: ["two-character numeric key", "Ordinary depreciation is the planned reduction"]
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
Auditors request asset listings by class with acquisition and depreciation values, a forklift retires mid year, and hundreds of legacy assets need migration values. The consultant produces List Viewer reports, posts the retirement, and transfers legacy data with prior year values intact. Reporting and migration complete asset accounting operations.
:::

## What you need to know

### List Viewer reports asset values flexibly

Executing various asset accounting reports using SAP List Viewer and sort variants produces class and location listings auditors accept. Reports display APC, accumulated depreciation, and net book values per area with drilldown to assets and documents. The consultant saves sort variants for recurring auditor requests. Report literacy turns subledger questions into same day answers. Missing variants waste close hours recreating selections analysts already built once.

Saved variants turn audit requests into minutes of work.

### Retirements clear assets through disposal logic

Posting retirements from fixed assets settles disposal proceeds, clears APC and accumulated depreciation, and determines gain or loss accounts through determination. Sales retirements reference customer invoices, scrapping references internal decisions. The consultant posts the forklift scrapping with zero proceeds and verifies clearance. Retirement completeness keeps registers honest for insurance schedules and tax depreciation claims. Assets lingering after disposal corrupt every ratio finance publishes.

Retirements close asset lives with gain or loss clarity.

### Legacy transfer preserves history at migration

Entering legacy data transfers existing assets with acquisition values, accumulated depreciation, and remaining lives into FI-AA at go live. Manual legacy transfer loads opening balances per asset and area carefully. The consultant transfers migrated machines with prior depreciation intact so current year calculations continue without interruption. Opening value errors distort depreciation for years, making migration the highest stakes data load in asset projects.

Legacy values are opening truths. Load them reverently.

### Analysing and correcting capitalised assets closes loops

Analyzing and correcting capitalized assets handles acquisition errors discovered after posting through structured correction options preserving audit trails. Wrong capitalisation dates, assets, or amounts correct via reversal and reposting patterns rather than master edits hiding history. The consultant corrects a test asset capitalisation error demonstratively. Correction mechanisms keep asset history trustworthy even when entry humans err.

Corrections post auditable documents. Masters never silently rewrite history.

### Explain a disposal in the asset movement report
A service company sells an entire machine for 18,000. The original acquisition cost was 80,000. Accumulated depreciation through the agreed disposal date is 65,000. Assume that the company has no other adjustments, disposal costs or taxes in this example. The carrying amount immediately before the sale is 15,000, so a sale for 18,000 produces a gain of 3,000.

A reviewer sees the 18,000 customer receivable and expects the asset report to show the same amount as the reduction in carrying value. Prepare a bridge between the two reports. Removing the asset takes 80,000 out of acquisition cost and removes the associated 65,000 of accumulated depreciation. Together those movements reduce the net carrying amount by 15,000. The receivable measures what the customer owes. The difference between the two amounts is the gain.

Check the date used for the depreciation figure. A report ending one month earlier might show only 64,000 of accumulated depreciation. That earlier balance would suggest a carrying amount of 16,000 and a gain of 2,000. The discrepancy would be exactly the missing month’s charge. Determine whether the report cutoffs explain it before questioning the sales price.

Now inspect the asset identifiers in the transaction history. The business might have sold a single component recorded separately from a larger installation. In that case the retirement evidence should identify the component and the remaining installation should still appear in the report. Compare the sale agreement with the asset and subnumber before concluding that an active line is an error.

Keep the movement report, sale record and calculation together. A reviewer should be able to reproduce the gain from the reported carrying amount and proceeds without inferring the sale price from a change in asset cost.

:::predict A disposal report shows proceeds, but the asset still appears active with a remaining value. What should the administrator inspect first?
Inspect the retirement posting and asset value display for the relevant asset and date. A proceeds line alone does not prove that the asset retirement was fully recorded. The remaining value may reflect a partial retirement, a different valuation area, or an incomplete posting. Compare the retirement document with the asset values and transaction scope. Correct the missing or mismatched accounting event through the approved correction path, then rerun the report.
:::

## How it works in practice

Report, retire, and migrate assets with audit ready evidence.

1. Execute an asset List Viewer report by class with saved variant.
2. Post the forklift retirement and verify gain or loss accounts.
3. Transfer legacy assets with opening APC and depreciation values.
4. Run depreciation and confirm migrated assets calculate correctly.
5. Correct a capitalisation error through reversal and reposting.

```bash
Asset reports: SAP List Viewer with sort variants by class and location
Retirement posting: APC cleared, accumulated depreciation reversed, gain loss posted
Legacy transfer: opening values loaded per asset and depreciation area
Correction: reversal document plus corrected acquisition posting
```

List Viewer execution produces auditor grade asset listings by class with area values. Retirement documents clear acquisition and depreciation values while posting gain or loss outcomes through determination. Legacy transfer loads opening values preserving prior depreciation history. Correction documents demonstrate auditable repair instead of silent master manipulation.

| Task | Evidence produced | Close relevance |
|---|---|---|
| List Viewer report | Class valued listings | Audit sampling support |
| Retirement | Clearance and gain loss documents | Register honesty |
| Legacy transfer | Opening asset values | Migration continuity |
| Correction posting | Reversal audit trail | Trustworthy history |

:::warning Common pitfalls
- **Registers with disposed assets lingering.** Insurance and tax values corrupt. Retire promptly.
- **Legacy loads without prior depreciation.** Current charges distort. Transfer accumulated values.
- **Report variants rebuilt monthly.** Saved selections exist. Maintain them.
- **Master edits hiding errors.** Audit trails break. Correct through documents.
- **Migration without depreciation proof.** Errors compound for years. Test calculate after load.
:::

:::exam-lens Exam focus
- Report asset values with List Viewer variants.
- Post retirements with gain and loss determination.
- Transfer legacy asset data with opening values.
- Correct capitalised assets through auditable postings.
:::

```oca-lab
{
  "id": "cts4fi-81c-retirement",
  "title": "Trace an asset retirement",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A disposal report lists proceeds, but the asset remains active. Choose the first check.",
      "choices": [
        {
          "label": "Run the report again with a wider date range and assume the asset is retired.",
          "outcome": "The retirement status is still uncertain.",
          "verdict": "avoid",
          "explain": "A broader report cannot establish the posting state of this asset."
        },
        {
          "label": "Display the retirement document and asset values for the same asset and date.",
          "outcome": "The asset history shows what actually posted.",
          "verdict": "best",
          "explain": "The document and asset view establish whether the retirement posted and its scope.",
          "next": "retire"
        }
      ]
    },
    "retire": {
      "prompt": "The document exists, but only part of the asset value cleared. What should you inspect next?",
      "choices": [
        {
          "label": "Review the retirement scope and valuation area before correcting the remaining value.",
          "outcome": "The remaining value can be traced to its valuation area.",
          "verdict": "best",
          "explain": "Scope and area explain a partial result before any controlled correction."
        },
        {
          "label": "Post another full retirement immediately.",
          "outcome": "A second posting could duplicate the retirement.",
          "verdict": "avoid",
          "explain": "A second full retirement risks duplicating the disposal while the first document remains active."
        }
      ]
    }
  }
}
```

## Summary

- The forklift retirement and migration comes first: read current cluster state before changing anything.
- **List Viewer reports asset values flexibly**: Executing various asset accounting reports using SAP List Viewer and sort variants produces class and location listings auditors accept.
- **Retirements clear assets through disposal logic**: Posting retirements from fixed assets settles disposal proceeds, clears APC and accumulated depreciation, and determines gain or loss accounts through determination.
- **Legacy transfer preserves history at migration**: Entering legacy data transfers existing assets with acquisition values, accumulated depreciation, and remaining lives into FI-AA at go live.
- **Analysing and correcting capitalised assets closes loops**: Analyzing and correcting capitalized assets handles acquisition errors discovered after posting through structured correction options preserving audit trails.
- Prove posted state with displayed documents and balances, not entry success alone.
