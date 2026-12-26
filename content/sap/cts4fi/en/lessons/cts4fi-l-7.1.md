---
id: cts4fi-l-7.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-7.1]
lang: en
title: "Asset accounting customizing: chart of depreciation and asset classes"
summary: "Assign charts of depreciation, define asset classes, and configure account determination for asset postings."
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
A new company code needs assets, but no chart of depreciation is assigned and asset classes do not exist. The consultant assigns the depreciation chart, creates asset classes for machinery and vehicles with default accounts and depreciation keys, and prepares master data creation. Asset customizing is structure before transactions, the seventh exam topic foundation.
:::

## What you need to know

### Charts of depreciation organise asset valuation

Assigning a chart of accounts and a chart of depreciation to a company code enables asset accounting in that code. The chart of depreciation contains depreciation areas used by all assets in the code. Company codes share a chart only when ledger and parallel currency settings align. The consultant assigns the group chart to the new code before creating classes. Chart assignment is the structural gate without which asset master records cannot exist meaningfully.

No chart assignment, no assets. Structure precedes master data.

### Asset classes carry defaults for master records

Creating an asset master record by asset class pulls important default values from the class. Classes group assets for reporting, define screen layouts, depreciation default keys, and account determination relevance. The consultant creates machinery and vehicle classes inheriting group defaults. Reference creation from existing assets offers better defaults sometimes, provided fields such as capitalization date are not copied blindly. Class design quality determines thousands of future master records quality.

Classes are templates with judgement. Defaults propagate at scale.

### Depreciation areas sit inside asset records

Default values in the depreciation data section of asset masters come from the class and can be adjusted per asset in different depreciation areas. Areas differentiate book, tax, and group valuation approaches per asset. The consultant reviews area defaults per class against tax requirements. Area misconfiguration depreciates assets wrongly from the first posting run. Master data by area is where customizing meets individual asset truth.

Area defaults per asset decide valuation lives.

### Account determination wires assets to the general ledger

Account determination assigns balance sheet, depreciation, and gain or loss accounts per asset class and transaction. Acquisitions, depreciation postings, and retirements land on configured G/L accounts automatically. The consultant verifies determination entries exist for new classes before transactions begin. Missing determination fails first postings entirely. FI-AA as a subledger posts into FI through these assignments, preserving subledger to GL integrity.

Determination accounts make subledger postings land correctly.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the assetless company code, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the assetless company code as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Assign the depreciation chart and build asset classes with defaults.

1. Assign chart of depreciation to the company code.
2. Create machinery and vehicle asset classes with screen layouts.
3. Set depreciation key defaults and area defaults per class.
4. Maintain account determination for class transactions.
5. Create a test asset master and verify defaults inherit correctly.

```bash
Organizational structures: assign chart of accounts and chart of depreciation to company code
Asset class creation: defaults for depreciation areas, screen layout, number ranges
Account determination: balance sheet and depreciation accounts per class
Test master: defaults from class appear in depreciation data section
```

Chart assignment enables asset accounting structure for the company code. Class creation stores defaults master records inherit at creation. Depreciation area defaults inside classes shape per asset valuation until overridden knowingly. Account determination completes posting paths into FI accounts. The test asset proves inheritance behaviour before volume creation begins.

| Customizing object | Feeds | Failure when missing |
|---|---|---|
| Chart of depreciation | Asset areas in code | No asset masters possible |
| Asset class | Master defaults | Inconsistent asset records |
| Area defaults | Valuation by asset | Wrong depreciation start |
| Account determination | GL posting accounts | Transactions fail to post |

:::warning Common pitfalls
- **Assets before chart assignment.** Structure refuses. Assign charts first.
- **Copying reference assets blindly.** Capitalization dates cloned wrongly. Review inherited fields.
- **Class defaults unexamined.** Errors replicate at scale. Govern class design.
- **Determination after transactions.** First postings fail. Configure accounts first.
- **Area defaults ignored.** Tax depreciation diverges silently. Review per class.
:::

:::exam-lens Exam focus
- Assign charts of depreciation to company codes.
- Create asset classes with master defaults.
- Configure depreciation area default values.
- Maintain account determination for asset transactions.
:::


Use a controlled test asset to validate the chain from organizational assignment to ledger posting. Confirm the company code has the intended chart of depreciation and that the chart supplies the required depreciation areas. Inspect the class defaults for screen layout, number range, depreciation key, and area values. Then inspect transaction account determination independently. These are competing sources of an incorrect result: a class may supply an unexpected value, or a correct class may feed a faulty G/L mapping. Compare the asset master before posting and the accounting document after posting to locate the first divergence. Do not infer correctness from successful master creation, since a missing account can fail only when a transaction is posted. Restrict changes to the responsible configuration object, document the affected class and transaction, and repeat the test to show that both subledger values and G/L accounts agree.

:::predict A test asset inherits the correct machinery class and depreciation key, but its book area points to an unexpected balance sheet account; which checks distinguish a class default issue from account determination?
Compare the test asset class and area defaults with the account determination mapping for the relevant acquisition transaction. If the class and area are correct but the transaction maps to the unexpected G/L account, repair the determination entry and retest with a controlled asset. If the inherited area or class is wrong, correct the default source before creating further masters. Verify the posted account in the FI document.
:::

```oca-lab
{
  "id": "cts4fi-asset-defaults-determination-branch",
  "type": "branch",
  "title": "Trace an unexpected asset account",
  "prompt": "Separate inherited asset defaults from transaction account determination.",
  "start": "inspect-master",
  "nodes": {
    "inspect-master": {
      "prompt": "A test machinery asset inherits the wrong depreciation area value before any acquisition is posted. Where should you investigate first?",
      "choices": [
        {
          "label": "Review the asset class and depreciation area defaults, correct the authorized source, and create a fresh controlled test asset.",
          "verdict": "avoid",
          "outcome": "The inherited value is traced to its master-data source",
          "explain": "The discrepancy exists before posting, so the class or area defaults are the relevant source. Account determination controls G/L mapping and does not correct an inherited depreciation area value."
        },
        {
          "label": "Compare the company code chart assignment, asset class defaults, and area settings, then correct the source that supplies the test asset value.",
          "next": "inspect-posting",
          "verdict": "best",
          "outcome": "The default chain is verified before transaction testing",
          "explain": "Chart assignment provides the depreciation structure and class settings supply master defaults. A fresh test confirms the change affects new masters as intended."
        }
      ]
    },
    "inspect-posting": {
      "prompt": "The new test asset now has the intended area values, but its acquisition posts to an unexpected G/L account. Which check distinguishes the remaining fault?",
      "choices": [
        {
          "label": "Change the test asset's area values again until the acquisition lands on the expected account.",
          "verdict": "avoid",
          "outcome": "An unrelated master default would be altered",
          "explain": "Depreciation area values do not replace account determination. Preserve the valid asset defaults and trace the acquisition transaction mapping instead."
        },
        {
          "label": "Compare the transaction account determination entry with the FI document account and correct the relevant mapping under change control.",
          "verdict": "best",
          "outcome": "The posting path is checked independently of asset defaults",
          "explain": "Correct master values with an incorrect FI account indicate a transaction mapping problem. The posted document confirms which account determination result was used."
        }
      ]
    }
  }
}
```

## Summary

- The assetless company code comes first: read current cluster state before changing anything.
- **Charts of depreciation organise asset valuation**: Assigning a chart of accounts and a chart of depreciation to a company code enables asset accounting in that code.
- **Asset classes carry defaults for master records**: Creating an asset master record by asset class pulls important default values from the class.
- **Depreciation areas sit inside asset records**: Default values in the depreciation data section of asset masters come from the class and can be adjusted per asset in different depreciation areas.
- **Account determination wires assets to the general ledger**: Account determination assigns balance sheet, depreciation, and gain or loss accounts per asset class and transaction.
- Prove posted state with displayed documents and balances, not entry success alone.
