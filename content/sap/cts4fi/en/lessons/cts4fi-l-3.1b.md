---
id: cts4fi-l-3.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-3.1]
lang: en
title: "Payment terms, cash discounts, and due dates in AP"
summary: "Configure payment terms with cash discount scales, tolerance days, and due date determination for payables."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-payment-terms-and-cash-discounts
    title: "Configuring Payment Terms and Cash Discounts (SAP Learning)"
    checked: 2026-12-11
    expect: ["Terms of payment are conditions agreed upon by business partners", "Cash discount offered for payment of the invoice within a certain period"]
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/configuring-the-payment-program
    title: "Configuring the Payment Program (SAP Learning)"
    checked: 2026-12-11
    expect: ["Sending company codes", "tolerance days"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A vendor grants two percent discount for payment within ten days, net thirty otherwise. AP pays on day twenty routinely and finance wonders where discounts went. The consultant reviews payment terms configuration, due date calculation, discount scales, and tolerance days so payment runs exploit windows deliberately. Terms discipline converts AP from paying invoices to managing liquidity.
:::

:::predict The baseline date is 2 April with a ten-day discount window. A proposal dated 15 April offers no discount. Which posted term, date, and proposal fields establish whether this is correct?

Compare the posted invoice term and baseline date with the approved supplier term, then inspect the proposal date and calculated discount window.
:::

## What you need to know

### Terms of payment condition invoice settlement

Terms of payment are conditions agreed upon by business partners for the payment of invoices. They define due date rules and cash discount offered for payment within a certain period. Terms stamp onto invoices from vendor master data or entry override, then drive due dates shown on open items. The consultant inspects terms on newly posted invoices against purchase agreements. Stale master data terms silently misstate due dates across hundreds of invoices until somebody audits vendor records.

Terms on the invoice govern due dates and discount windows.

### Discount scales reward early payment precisely

Terms contain baseline payment days and discount days with percentages forming scales: two percent in ten days, one percent in twenty, net thirty is typical shorthand. Clearing computes taken discounts against payment date, posting differences when payment misses windows. The consultant models the scenario invoice under each scale outcome before value date choices in payments. Discount leakage analysis often funds AP process improvements because missed windows repeat at volume.

Scales make discount windows arithmetic, not courtesy.

### Tolerance days respect partner grace conventions

Company code payment parameters include tolerance days allowing due date and discount period overruns by defined grace days. Payment programs postpone items within tolerance to next runs instead of breaking terms pedantically. The consultant sets tolerance days matching vendor conventions negotiated commercially. Tolerance design balances partner goodwill against discount capture discipline. Mis-set tolerances either pay late beyond agreements or forfeit discounts over trivial delays.

Tolerance days encode negotiated grace into payment logic.

### Due dates flow into payment and liquidity views

Baseline dates, terms days, and value dates produce due dates driving payment proposals, cash forecasts, and overdue analyses. Changing terms on posted items generally requires credit memo mechanics rather than silent edits. The consultant traces one invoice from terms stamp to due date display on the open item list. Due date integrity is liquidity reporting integrity. AR lessons mirror this logic from the customer side, with dunning consequences replacing discounts.

Due dates are liquidity data. Guard their inputs.

A payment terms review starts with a supplier invoice that was posted on 2 April with a baseline date of 2 April, ten discount days, and a 30-day net period. The payment proposal dated 15 April includes the invoice at its gross amount and reports no discount. The AP analyst does not change the proposal first. The analyst displays the posted vendor item and confirms the baseline date, terms key, discount percentage, and net days copied to the document. Then the analyst checks the proposal date and payment run parameters. If the proposal date falls outside the discount window because the baseline date was entered as the document date rather than the approved receipt date, the term calculation can be internally consistent while still being wrong for policy. If the posted document contains the expected dates and percentages but the proposal omits a discount, inspect the run's selection and payment method details. A controlled test uses a supplier account with the same terms and a date inside the window, then compares the proposal amount and exception log. Keep the approved baseline rule in the vendor process documentation. This case is distinct from changing a terms key: the visible item fields and proposal date establish whether the defect is in master data, document entry, or selection timing. Any correction should be tested on a new document or an authorized adjustment, with the original payment record retained for audit review.

A second control invoice uses the same supplier terms but a proposal date of 10 April. The analyst compares its calculated discount with the 15 April case while holding the vendor setup constant. If the earlier run applies the expected percentage, the terms configuration is functioning and the first case likely depends on date or run selection. If neither run calculates a discount, inspect the terms key and discount scale. This comparison changes the proposal date while retaining the same supplier setup. It avoids editing a posted invoice merely to make a proposal look correct. The AP lead approves any correction and records whether it affects only new invoices or requires an authorized adjustment for existing items. The proposal and item display are retained with the terms key, baseline date, and run parameters so the outcome can be reproduced.

## How it works in practice

Fix discount leakage by correcting terms and tolerance behaviour.

1. Inspect payment terms stamped on open vendor invoices.
2. Model discount outcomes for payment at day ten, twenty, and thirty.
3. Set tolerance days in company code payment parameters.
4. Update vendor master terms where agreements changed.
5. Repost test behaviour through payment proposal due date displays.

```bash
Vendor master payment terms field proposes terms on FB60 entry
Terms configuration: baseline days, discount days and percents, net days
Open item display: due date and discount due fields per invoice
Company code payment parameters: tolerance days for payables
```

Terms stamp verification starts in master data and lands on invoice open items. Scale arithmetic predicts discount outcomes before payment value dates are chosen. Tolerance days in payment parameters govern grace handling inside runs. Due date displays on open items prove the configured logic reached live documents.

| Element | Sets | Wrong value symptom |
|---|---|---|
| Payment terms key | Due and discount rules | Wrong due dates at scale |
| Discount scale | Percent by day window | Leakage or overpayment |
| Tolerance days | Grace overrun handling | Late or premature payments |
| Baseline date | Count start point | Systematic date shift |

:::warning Common pitfalls
- **Master data terms left stale.** Every invoice inherits errors. Audit vendor terms periodically.
- **Ignoring discount windows.** Percentage leakage compounds at volume. Model outcomes.
- **Zero tolerance pedantry.** Partner relations and disputes follow. Set negotiated grace.
- **Editing posted terms casually.** Corrections need proper documents. Respect posting integrity.
- **Due dates never traced.** Liquidity reports inherit garbage. Display open item dates.
:::

:::exam-lens Exam focus
- Configure payment terms and discount scales.
- Apply tolerance days for payment grace.
- Trace due dates onto open items.
- Audit vendor master terms for accuracy.
:::

## Summary

- The vanishing cash discounts comes first: read current cluster state before changing anything.
- **Terms of payment condition invoice settlement**: Terms of payment are conditions agreed upon by business partners for the payment of invoices.
- **Discount scales reward early payment precisely**: Terms contain baseline payment days and discount days with percentages forming scales: two percent in ten days, one percent in twenty, net thirty is typical shorthand.
- **Tolerance days respect partner grace conventions**: Company code payment parameters include tolerance days allowing due date and discount period overruns by defined grace days.
- **Due dates flow into payment and liquidity views**: Baseline dates, terms days, and value dates produce due dates driving payment proposals, cash forecasts, and overdue analyses.
- Prove posted state with displayed documents and balances, not entry success alone.
