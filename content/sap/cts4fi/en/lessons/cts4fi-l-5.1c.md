---
id: cts4fi-l-5.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-5.1]
lang: en
title: "Dunning for overdue receivables: reminders and escalation"
summary: "Run dunning programmes that issue escalating payment reminders from clean overdue open items."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/performing-open-item-clearing
    title: "Performing Open Item Clearing (SAP Learning)"
    checked: 2026-12-11
    expect: ["A transaction is cleared when a clearing posting is carried out", "Execute account clearing"]
  - url: https://learning.sap.com/courses/configuring-the-financial-closing-in-sap-s-4hana/managing-value-adjustments
    title: "Managing Value Adjustments (SAP Learning)"
    checked: 2026-12-11
    expect: ["flat-rate individual value adjustments for overdue receivables", "valuation run produces a valuation proposal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A customer sits ninety days overdue with clean undisputed items while reminder letters never arrive because dunning parameters were never maintained. The consultant reviews dunning data on the customer record, programme parameters, and charge rules, then runs a dunning cycle producing escalating reminders. Dunning converts ageing reports into collection communication.
:::

## What you need to know

### Dunning reads overdue items by due date

Dunning programmes select overdue customer items by days overdue relative to due dates and group them per dunning level. Levels escalate communication from friendly reminder to firm final notice across runs spaced by minimum intervals. The consultant checks which items qualify after clearing disputes and partial payments from the incoming payments lesson. Clean inputs produce credible reminders, dirty inputs produce embarrassing letters for settled amounts. Dunning output quality equals open item hygiene quality.

Due date ageing feeds levels. Clean items only.

### Customer dunning data controls communication

Customer master records carry dunning procedures, levels, addressees, and charge settings per company code. Legal dunning form requirements and language preferences sit in master data too. The consultant completes dunning data for key customers so programmes address the right people correctly. Missing data silently skips customers in runs, hiding exposure finance believes is being chased. Master data completeness audits precede programme reliance.

Procedures and levels live on customer records. Complete them.

### Dunning charges and costs follow programme rules

Interest and dunning charges can accrue per programme rules on overdue balances where commercially agreed. Charges post as receivables increasing customer exposure with income recognition discipline. The consultant verifies charge configurations against customer contracts before enabling fees. Unauthorised charges on disputed items escalate conflicts legal teams inherit. Charge governance mirrors credit governance in needing contractual grounding.

Charges need contract grounding before programme automation.

### Dunning and valuation run parallel conversations

Customers escalating through dunning levels simultaneously appear in value adjustment proposals as overdue exposure grows. Collections pressure and accounting prudence advance together as amounts age. The consultant aligns dunning escalation insights with valuation reviews each period. A customer paying after final notice exits both processes through clearing effects. Parallel process awareness prevents accounting and collections contradicting each other publicly.

Escalating dunning and rising allowances should tell one story.

For the silent ninety-day overdue, distinguish an item that was never selected from a reminder that was generated but not delivered. Start with the customer line items: confirm the invoice is open, its due date is ninety days past, and no payment or clearing document changed its status. Then inspect the customer's company-code dunning procedure, current level, recipient details, and any block or exception. A complete procedure on one company code does not prove that the correct company-code segment was maintained for this customer. Keep the invoice and master-data evidence together so the collection owner can reproduce the selection.

Next examine the programme parameters and the run result. Confirm the run date, company code selection, dunning procedure, and minimum interval since the last run. The proposal should show whether the overdue item qualifies and why another item was excluded. If it is selected but has no valid addressee, correct the customer communication data through the approved master-data process before producing a letter. If the run reports an interval or block, resolve that cause rather than repeatedly rerunning with broader parameters. Charges should be checked against the customer's agreement and configured programme rules before they are included; do not infer consent from the age of the balance.

After the approved correction, review the proposal before creating communications. Compare the level and proposed text or recipient with the customer's actual overdue items. Then verify the generated dunning record and any output status through a second view. A valuation proposal for the same receivable is a separate accounting process; it does not substitute for a dunning notice and should not be treated as evidence that collections communication occurred. If the customer pays after a reminder, follow the payment clearing process and confirm the open item and dunning status are updated. The case record should preserve run identity, selected item, exception reason, correction owner, and the next review date. This creates a trail from overdue balance through authorized communication without sending an incorrect or duplicate reminder.

## How it works in practice

Prepare and run a dunning cycle for genuinely overdue customers.

1. Verify overdue items are undisputed and correctly aged.
2. Maintain dunning procedure and levels on customer records.
3. Set programme minimum intervals and charge rules per contract.
4. Run the dunning programme and inspect reminder output by level.
5. Confirm paid items exit subsequent cycles after clearing.

```bash
Dunning data display: procedure, highest level, addressee on customer record
Programme parameters: level intervals, item selection by days overdue
Dunning run proposal: customers grouped by level with items and charges
Payment clearing after notice: customer exits next cycle selections
```

Customer dunning data proves procedure assignment before programmes select participants. Parameter review confirms level intervals and selection criteria match collection policy. Proposal output groups overdue customers by escalation level with charges governed by contract rules. Post payment clearing removes settled customers from subsequent cycles, proving feedback into selection cleanliness.

| Programme element | Decides | Neglect symptom |
|---|---|---|
| Dunning procedure | Levels and forms per customer | Customers skipped silently |
| Minimum interval | Time between escalations | Harassing same-day reminders |
| Selection criteria | Which items qualify | Settled amounts reminded |
| Charges | Fees on overdue balances | Unauthorised fee disputes |

:::warning Common pitfalls
- **Dunning on dirty ageing.** Wrong reminders destroy credibility. Clarify items first.
- **Customer dunning data empty.** Programmes skip exposures. Complete masters.
- **Intervals too tight.** Customers field complaint storms. Space escalations properly.
- **Charges without contract basis.** Legal inherits disputes. Verify agreements.
- **Dunning isolated from valuation.** Collections and accounting contradict. Review jointly.
:::

:::exam-lens Exam focus
- Maintain customer dunning data and procedures.
- Select overdue items by level criteria correctly.
- Apply dunning charges only where contracted.
- Align dunning escalation with valuation reviews.
:::


A dunning run is a selection and communication process, so its proposal is a control point rather than proof that a letter should go out. For each unexpected customer, read the item level detail and compare baseline due date, payment terms, clearing status, dispute indicator, and the customer procedure. One competing explanation is that the interval threshold has not elapsed; another is that a cleared or disputed item was included because the proposal predates a clearing update. The run timestamp and item status resolve that difference. Check addressee and language data separately from eligibility, because a valid overdue item can still produce a misleading notice when contact details are stale. Charge settings deserve a contract check before release. Keep a reproducible record of the run parameters and excluded or included items so collections can explain why a customer moved between levels.

:::predict A dunning proposal lists a customer at level two, but the only listed invoice was cleared yesterday and the customer master has a valid procedure; should the reminder be issued, and what evidence settles the discrepancy?
Do not issue the reminder. Compare the proposal item with the clearing document and its posting date, then refresh or rerun selection after confirming the item is no longer open. The valid procedure explains eligibility rules, but it does not override the cleared-item status. Preserve the proposal and clearing references in the collection ticket.
:::

```oca-lab
{
  "id": "cts4fi-dunning-stale-clearing-branch",
  "type": "branch",
  "title": "Resolve an unexpected dunning item",
  "prompt": "Trace the item state and customer data before releasing a reminder.",
  "start": "inspect-item",
  "nodes": {
    "inspect-item": {
      "prompt": "The proposal lists invoice 4711, but its clearing document posted before the dunning run. What should the administrator do?",
      "choices": [
        {
          "label": "Issue the reminder because the customer has a valid dunning procedure.",
          "verdict": "avoid",
          "outcome": "A settled invoice may be included in customer communication",
          "explain": "A valid procedure does not make a cleared item overdue. The item and run timestamps must be reconciled before a notice is released."
        },
        {
          "label": "Inspect the proposal timestamp and item clearing status, then refresh selection after confirming the item is cleared.",
          "next": "check-recipient",
          "verdict": "best",
          "outcome": "Eligibility is resolved from current item evidence",
          "explain": "The earlier clearing document explains why a stale proposal may still show the invoice. Confirm the item-level status and rerun selection so a settled balance is not communicated as overdue."
        }
      ]
    },
    "check-recipient": {
      "prompt": "A genuinely overdue invoice remains, but the proposal uses an outdated billing contact. What is the next control?",
      "choices": [
        {
          "label": "Verify the authorized addressee and language in customer dunning data, correct stale data through the approved owner, and inspect the regenerated notice.",
          "verdict": "best",
          "outcome": "The notice reflects current customer communication instructions",
          "explain": "Eligibility and recipient accuracy are separate checks. Master-data review prevents a valid reminder from going to an obsolete contact or in the wrong language."
        },
        {
          "label": "Update the authorized customer contact through the master-data process and review the regenerated notice before release.",
          "verdict": "avoid",
          "outcome": "Contact data is corrected with an auditable owner",
          "explain": "Changing customer communication data requires the approved master-data process. Validate the new addressee and notice content before sending collection communication."
        }
      ]
    }
  }
}
```

## Summary

- The silent ninety day overdue comes first: read current cluster state before changing anything.
- **Dunning reads overdue items by due date**: Dunning programmes select overdue customer items by days overdue relative to due dates and group them per dunning level.
- **Customer dunning data controls communication**: Customer master records carry dunning procedures, levels, addressees, and charge settings per company code.
- **Dunning charges and costs follow programme rules**: Interest and dunning charges can accrue per programme rules on overdue balances where commercially agreed.
- **Dunning and valuation run parallel conversations**: Customers escalating through dunning levels simultaneously appear in value adjustment proposals as overdue exposure grows.
- Prove posted state with displayed documents and balances, not entry success alone.
