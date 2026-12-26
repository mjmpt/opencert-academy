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

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the forklift retirement and migration, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the forklift retirement and migration as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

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
          "outcome": "retire",
          "verdict": "avoid",
          "explain": "A broader report cannot establish the posting state of this asset."
        },
        {
          "label": "Display the retirement document and asset values for the same asset and date.",
          "outcome": "retire",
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
          "outcome": "done",
          "verdict": "best",
          "explain": "Scope and area explain a partial result before any controlled correction."
        },
        {
          "label": "Post another full retirement immediately.",
          "outcome": "done",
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
