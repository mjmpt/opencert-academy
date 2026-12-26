---
id: cts4fi-l-7.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-7.1]
lang: en
title: "Acquisitions and capitalisation postings for fixed assets"
summary: "Post asset acquisitions from vendors, in-house production, and non-integrated sources with capitalisation dates."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-asset-accounting-in-sap-s4hana/processing-acquisitions
    title: "Processing Acquisitions (SAP Learning)"
    checked: 2026-12-11
    expect: ["Acquisition from in-house production is the capitalization", "derived from the asset value date"]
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
Machines arrive from a vendor, a production line builds a custom rig in-house, and a second-hand vehicle is bought externally without purchasing integration. Each capitalisation route posts differently while converging on asset master records with correct capitalisation dates. Acquisition posting variety is core asset accounting operations.
:::

## What you need to know

### Integrated acquisitions propose from purchasing

Acquisitions from vendors integrate with purchasing and invoice verification flows in many landscapes, proposing asset lines from orders and receipts. The accountant reviews asset number, capitalisation date, and quantity data before posting. Integrated discipline keeps procurement and capitalisation aligned. Non-integrated acquisitions post directly in asset accounting for external purchases handled outside MM flows. The consultant posts one of each route in the practice system comparing proposal quality and review duties.

Integration proposes. Accountants still review capitalisation data.

### In-house production capitalises own constructed assets

Acquisition from in-house production is the capitalization of goods or services partially or completely produced by the enterprise. Costs accumulate through production orders and settle into assets under construction or directly into completed assets. The consultant traces a self built rig from order settlement to capitalised asset. Own production capitalisation rules affect which costs may activate versus expense. Production accounting and asset accounting meet at settlement documents.

Built assets capitalise through production settlement paths.

### Capitalisation date drives depreciation start

At first acquisition posting, date of asset capitalization is automatically set in the master record derived from the asset value date. Depreciation start follows capitalisation logic from this date. The consultant verifies capitalisation dates against delivery and commissioning reality before saving. Wrong dates shift depreciation periods and distort first year charges. Date discipline is the highest leverage field in acquisition posting.

Capitalisation date derived from value date starts depreciation.

### Quantity and partial acquisitions need care

Assets acquired in quantity post with quantity splits across individual asset records where management requires per unit tracking. Partial acquisitions and subsequent additions increase existing asset values with their own capitalisation logic. The consultant posts a quantity acquisition of laptops as individual assets for inventory control. Granularity choices at acquisition determine retirement handling years later. Retirements lessons assume acquisition granularity decisions made here.

Unit tracking choices now decide retirement ease later.

For the vendor machines, the purchasing-integrated path can propose asset lines from the order and receipt, but the accountant still checks the asset number, quantity, and capitalization date before posting. Compare the proposed asset values with the receipt and invoice documents. A successful invoice verification does not by itself confirm that the asset master received the correct date or quantity. If the proposal lacks an asset line, determine whether the purchase order or asset assignment is incomplete rather than forcing an unrelated direct acquisition.

The custom rig follows an in-house production path. Trace the relevant production costs through the order and settlement document into the asset under construction or completed asset, according to the configured process. Confirm which costs are eligible for capitalization and which remain expense under the company's policy. The settlement record, asset master, and posted document should agree on amount and receiving asset. Avoid treating the total production order value as automatically capitalizable without checking its components and settlement destination.

The second-hand vehicle is a non-integrated external acquisition. Verify that the direct asset posting references the intended asset and company code, and that value date and capitalization date reflect the delivery and commissioning facts. The asset value date can drive the capitalization date and depreciation start, so compare the posted date with delivery and commissioning evidence before saving. For any quantity acquisition, confirm whether the organization requires individual asset records; the decision affects later inventory and retirement tracking. After posting, inspect each asset master, depreciation area, acquisition value, capitalization date, and accounting document. A wrong date should be corrected through the supported reversal or adjustment path, not silently edited after depreciation has begun. Keep the three routes distinct in the record so purchasing integration, production settlement, and direct acquisition can each be reviewed against their own source documents.

## How it works in practice

Post three acquisition routes and verify capitalisation data.

1. Post an integrated vendor acquisition and review proposals.
2. Post a non-integrated external purchase directly in FI-AA.
3. Capitalise an in-house production asset through settlement.
4. Verify capitalisation dates derived from value dates in masters.
5. Display acquisition documents per asset with APC values.

```bash
Integrated acquisition: purchasing proposal reviewed in asset posting
Non-integrated: direct acquisition posting against asset class
In-house production: settlement capitalises asset from production order
Master display: capitalization date derived from asset value date
```

Integrated routes arrive with purchasing proposals requiring accountant review of asset and date data. Direct postings handle external purchases outside MM flows exercise. In-house capitalisation settles production costs into assets through defined paths. Master record displays prove capitalisation dates and APC values landed from value dates correctly.

| Route | Source data | Review focus |
|---|---|---|
| Integrated vendor | PO and receipt proposals | Asset assignment and dates |
| Non-integrated | Manual asset posting | All fields accountant owned |
| In-house production | Production settlement | Capitalisable cost scope |
| Quantity acquisition | Multiple unit records | Per asset tracking needs |

:::warning Common pitfalls
- **Value dates copied without thought.** Depreciation starts wrongly. Verify commissioning reality.
- **Integrated proposals accepted blindly.** Wrong assets capitalise. Review assignments.
- **Production costs expensed wrongly or capitalised broadly.** Rules govern scope. Follow policy.
- **Quantity assets lumped.** Retirement tracking suffers. Split per management needs.
- **Master dates never displayed.** Errors persist silently. Check after posting.
:::

:::exam-lens Exam focus
- Post integrated and non-integrated acquisitions.
- Capitalise in-house production assets correctly.
- Verify capitalisation dates from value dates.
- Choose acquisition granularity for tracking needs.
:::


Acquisition routes provide different evidence. An integrated vendor acquisition can be traced through purchase order, receipt, invoice, and asset posting. A direct acquisition relies more heavily on manually supplied asset, amount, and date data. In-house production requires a settlement trail that identifies the costs transferred to the asset. Do not assume the invoice date, order date, receipt date, and value date mean the same thing. Compare those source records with commissioning evidence and the accounting policy for the asset. If depreciation appears early, inspect the value date before blaming the depreciation key; if the asset value itself is wrong, inspect the integrated assignment or settlement amount. For quantity purchases, reconcile the number of created asset records with the units actually controlled by the business. Capture asset numbers and document links so later additions or retirements can be traced without merging unrelated units.

:::predict A vendor asset invoice posts successfully with an acquisition value, but the asset master shows a capitalization date one month earlier than commissioning; what evidence should decide whether to correct the value date?
Compare the invoice and receipt evidence with the documented date the asset was available for its intended use, then inspect the asset value date and derived capitalization date. If the value date was entered from an earlier order date rather than the supported commissioning event, follow the approved correction process and verify depreciation timing after reposting. A successful FI document alone does not establish a correct depreciation start.
:::

## Summary

- The three machine arrivals comes first: read current cluster state before changing anything.
- **Integrated acquisitions propose from purchasing**: Acquisitions from vendors integrate with purchasing and invoice verification flows in many landscapes, proposing asset lines from orders and receipts.
- **In-house production capitalises own constructed assets**: Acquisition from in-house production is the capitalization of goods or services partially or completely produced by the enterprise.
- **Capitalisation date drives depreciation start**: At first acquisition posting, date of asset capitalization is automatically set in the master record derived from the asset value date.
- **Quantity and partial acquisitions need care**: Assets acquired in quantity post with quantity splits across individual asset records where management requires per unit tracking.
- Prove posted state with displayed documents and balances, not entry success alone.
