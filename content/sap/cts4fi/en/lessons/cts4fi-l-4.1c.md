---
id: cts4fi-l-4.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-4.1]
lang: en
title: "Doubtful receivables in closing: write-offs and reversals"
summary: "Distinguish value adjustments from write-offs, handle irrecoverable receivables, and reverse adjustments when paid."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-the-financial-closing-in-sap-s-4hana/managing-value-adjustments
    title: "Managing Value Adjustments (SAP Learning)"
    checked: 2026-12-11
    expect: ["flat-rate individual value adjustments for overdue receivables", "valuation run produces a valuation proposal"]
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A customer enters insolvency proceedings and a previously adjusted receivable ends up irrecoverable, while another adjusted customer pays in full. The consultant reverses the paid adjustment through normal clearing effects and processes the irrecoverable amount as write-off with expense recognition. Adjustment versus write-off outcomes are closing judgements finance signs.
:::

:::predict One adjusted customer is insolvent and another appears paid, but the bank item is unmatched. What evidence supports each next action?

Verify legal evidence and write-off authority for the insolvent account. Confirm bank posting and clearing reference before treating the apparent recovery as settled.
:::

## What you need to know

### Value adjustment estimates loss without removing the claim

A value adjustment recognises expected credit loss through expense and allowance while the receivable legally remains outstanding. The customer still owes the amount, and payment remains possible. Allowances therefore sit beside receivables in reporting as valuation corrections, not settlements. The consultant explains this distinction to auditors sampling doubtful accounts. Confusing allowance with forgiveness understates assets and misstates collection rights the business still holds.

Adjustments estimate loss. Claims stay alive until write-off.

### Write-offs recognise irrecoverable amounts finally

When debt proves irrecoverable, write-off clears the receivable against bad debt expense or the allowance built previously, with tax adjustments per jurisdiction. Partial write-offs waive portions while pursuing remainders. The consultant processes the insolvent customer write-off with legal evidence attached to the close file. Write-off authority thresholds govern who may approve finally recognising losses. Premature write-offs destroy collection leverage and audit confidence simultaneously.

Write-offs are final loss recognition requiring evidence and authority.

### Payment after adjustment reverses valuation effects

Customers who pay adjusted receivables restore value through payment clearing, and related adjustments reverse through the valuation cycle or direct reversal handling. The scenario paid customer returns to performing status and next valuation excludes cleared items automatically. The consultant traces payment document to cleared item to proposal omission. Adjustment lifecycles therefore track customer reality dynamically rather than freezing pessimism permanently into accounts.

Paid items leave proposals and allowances release naturally.

### Closing documentation binds judgements to evidence

Aging reports, valuation proposals, legal notices, and payment histories form the evidence pack for doubtful receivable judgements at close. Auditors sample from allowances to source evidence quickly when packs are disciplined. The consultant assembles adjustment documentation per key customer with rates applied and exceptions explained. Closing quality is evidence quality. C_TS4FI tasks grade posted outcomes, while professional practice grades the reasoning trail behind them.

Evidence packs turn judgements into audit ready conclusions.

At month-end, one customer is insolvent and another appears to have paid, but the bank statement item has not been matched. For the insolvent account, the credit team supplies a written assessment and collection history. The accountant evaluates whether a specific value adjustment is supported, records the evidence and amount, and keeps the receivable open unless a separate write-off decision is approved. A valuation recognizes expected loss while preserving the claim. For the second account, the analyst checks the bank statement, payment reference, amount, and value date against the open item. An unmatched bank item is not proof of settlement. The analyst follows the cash application process and avoids removing the receivable until the clearing document links the payment. If the payment is matched after an earlier valuation, the next valuation review checks whether the adjustment should be reversed or reduced based on the changed exposure. The closing file keeps the insolvency memo, bank matching evidence, valuation proposal, approval, and resulting documents together. These two cases require different actions even though both affect the customer balance: one is a documented estimate of loss, and one is an unresolved cash application. The analyst records the accountable reviewer and date for each judgment. This prevents a valuation estimate from being used to conceal a missing payment match, and it prevents an unmatched bank line from being treated as an approved write-off.

A later bank match provides new evidence but does not automatically settle the accounting decision. The cash application clerk matches the statement reference to the customer open item and completes clearing through the approved process. The accountant then recalculates exposure for the next key date and compares the new balance with the prior valuation. A reversal or reduction follows updated exposure and policy, not the mere appearance of a bank line. For the insolvent account, collection notes and credit review remain attached to its specific adjustment decision. The closing reviewer checks that any write-off approval is separate from valuation evidence and that the receivable is removed only through the appropriate document. Keeping those records distinct makes the judgment auditable and avoids overstating cash certainty.

 The closing checklist also names the person who confirmed the bank match and the person who approved any adjustment. That separation preserves accountability when new evidence arrives after the initial valuation decision.

## How it works in practice

Process one irrecoverable write-off and one paid-after-adjustment recovery.

1. Identify the insolvent customer receivable with legal evidence.
2. Write off the irrecoverable amount against expense and allowance accounts.
3. Clear the paying customer receivable through incoming payment.
4. Run the next valuation proposal and confirm paid items drop out.
5. Assemble aging, proposal, and legal evidence for the close file.

```bash
Write-off posting: clear receivable to bad debt expense with tax handling
Incoming payment clearing: settled item closes and adjustment need ends
Next valuation run: paid customer absent from proposal lines
Close file: aging report plus proposal plus insolvency notice saved
```

Write-off documents clear irrecoverable items finally through expense recognition. Incoming payment clearing closes the recovered customer item through normal flow. Fresh valuation runs naturally exclude cleared items, releasing allowance need without manual edits. Evidence assembly binds each judgement to aging and legal sources auditors sample.

| Outcome | Receivable state | Accounting effect |
|---|---|---|
| Value adjustment | Still outstanding | Expense and allowance recognised |
| Write-off | Cleared as loss | Final expense, claim ended |
| Payment received | Cleared by cash | Adjustment need releases |
| Partial recovery | Remainder outstanding | Residual adjusted by age |

:::warning Common pitfalls
- **Writing off doubtful but payable debts.** Collection rights surrender early. Adjust until evidence final.
- **Allowances without legal review.** Insolvency signals need specific judgement. Escalate fast.
- **Paid items lingering in proposals.** Clearing hygiene drives accuracy. Clear before runs.
- **Write-offs without authority.** Loss recognition needs approval thresholds. Govern signatures.
- **Thin close evidence.** Auditors expand samples on weak packs. Document judgements.
:::

:::exam-lens Exam focus
- Distinguish adjustments from write-offs.
- Process irrecoverable receivables through write-off posting.
- Release adjustments when customers pay.
- Document doubtful receivable judgements for audit.
:::

```oca-lab
{
  "id": "sapcts4fi-4-1c-branch",
  "type": "branch",
  "title": "Separate insolvency from an unmatched receipt",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "One adjusted customer is insolvent and another appears paid, but the bank item is unmatched. What evidence supports each next action?",
      "choices": [
        {
          "label": "Verify insolvency authority and bank clearing independently.",
          "verdict": "best",
          "outcome": "Each receivable has its own evidence requirement.",
          "explain": "Legal evidence supports loss recognition; matched payment evidence supports recovery.",
          "next": "resolve"
        },
        {
          "label": "Write off both balances because each has an allowance.",
          "verdict": "avoid",
          "outcome": "The existing adjustments do not resolve either balance.",
          "explain": "An allowance proves neither irrecoverability nor settlement."
        }
      ]
    },
    "resolve": {
      "prompt": "The insolvency file now includes an approved write-off. A second customer still has an unmatched bank receipt. What can proceed?",
      "choices": [
        {
          "label": "Clear both accounts because the total movement matches the expected reduction.",
          "verdict": "avoid",
          "outcome": "A customer balance may be removed in error.",
          "explain": "An aggregate change cannot identify which invoice the bank receipt settles."
        },
        {
          "label": "Follow the approved write-off process for the first account and investigate the second receipt before clearing.",
          "verdict": "best",
          "outcome": "Only the documented loss moves forward.",
          "explain": "The approval covers one account. The bank reference still needs to be matched to the other receivable."
        }
      ]
    }
  }
}
```

## Summary

- The insolvency and the recovery comes first: read current cluster state before changing anything.
- **Value adjustment estimates loss without removing the claim**: A value adjustment recognises expected credit loss through expense and allowance while the receivable legally remains outstanding.
- **Write-offs recognise irrecoverable amounts finally**: When debt proves irrecoverable, write-off clears the receivable against bad debt expense or the allowance built previously, with tax adjustments per jurisdiction.
- **Payment after adjustment reverses valuation effects**: Customers who pay adjusted receivables restore value through payment clearing, and related adjustments reverse through the valuation cycle or direct reversal handling.
- **Closing documentation binds judgements to evidence**: Aging reports, valuation proposals, legal notices, and payment histories form the evidence pack for doubtful receivable judgements at close.
- Prove posted state with displayed documents and balances, not entry success alone.
