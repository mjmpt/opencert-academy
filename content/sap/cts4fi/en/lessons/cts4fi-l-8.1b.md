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

### Trace a settlement across two receiving assets
A facilities project accumulated 150,000 in construction costs. The approved settlement schedule allocates 90,000 to a building improvement and 60,000 to equipment. The close team sees that the construction balance fell by 150,000. The equipment owner reports that the asset received only 45,000. The project balance alone cannot establish that the amounts reached the intended recipients.

Start with the approved allocation and list the two receiver identifiers. Compare each settlement line with the corresponding asset movement using the same company code, period and currency. In this example the building improvement received 105,000 and the equipment received 45,000. The total is correct, yet one receiver is overstated by 15,000 and the other understated by the same amount. A reconciliation that checks only the sum would pass.

Ask the project accountant for the allocation rule effective on the posting date. The working draft assigned 70 percent to the building and 30 percent to equipment. Those percentages reproduce the observed amounts. The approved version assigns 60 percent and 40 percent. Confirm which version was actually used before requesting a correction. The draft calculation is evidence for an explanation, not authority to change the books.

The team also needs to assess the timing of the correction. Different receivers may have different useful lives or dates when depreciation begins. Ask the asset accountant to compare the planned charges under the original and corrected distributions and identify any period already posted. Keep the settlement document, receiver movements and approval together.

After an authorized correction, verify the two receiving amounts independently and check the construction balance again. A successful adjustment on the equipment asset without a corresponding reduction elsewhere would create a new discrepancy. Record both changes so a reviewer can trace the complete allocation from the project to the final assets.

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
