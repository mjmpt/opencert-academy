---
id: cts4fi-l-6.1c
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-6.1]
lang: en
title: "Executing the payment run: proposal, exceptions, and payment documents"
summary: "Run proposals, handle exceptions and blocks, execute payment posting, and verify clearing documents."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/executing-a-payment-run
    title: "Executing a Payment Run (SAP Learning)"
    checked: 2026-12-11
    expect: ["payment documents are created", "open items are cleared"]
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/running-the-payment-program
    title: "Running the Payment Program (SAP Learning)"
    checked: 2026-12-11
    expect: ["proposal run", "Payment Blocks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Payment day arrives with exceptions for missing bank data and blocked invoices mixed into a valid proposal. The accountant reviews exceptions, fixes what is fixable, excludes the rest knowingly, then executes the run posting payment documents and clearing items. Execution discipline separates controlled disbursement from hopeful button pressing.
:::

## What you need to know

### Proposal runs select and group payable items

In the proposal run, invoices or open items to be paid are selected based on payment run parameters and grouped into payments with methods and bank details assigned. Items failing method or bank criteria land on the exception list instead. The consultant reviews proposal list totals and exception reasons before any posting occurs. Proposal stage posts nothing yet, making it the safe review sandbox. Executing without proposal review converts selection errors into posted payments.

Proposals are reviewable drafts. Execution is the commitment.

### Exceptions and blocks require deliberate handling

The exception list displays documents matching parameters that cannot be paid for some reason, with additional logs explaining causes. Payment blocks from invoice verification or master records exclude items until released. The consultant fixes vendor bank data for fixable exceptions and leaves blocked duplications excluded with notes. Edit capabilities in proposals change blocks, discounts, methods, and house banks per item. Exception handling is the accountant judgement payment automation deliberately preserves.

Exceptions are questions automation asks accountants. Answer them.

### Execution posts payment documents and clears items

After editing and saving the payment proposal, schedule the payment run to process payments in the proposal list. Payment documents are created, paid open items are cleared, and postings hit general and subledgers including taxes, discounts, and exchange differences. Documents included are locked against manual payment during execution. The consultant verifies clearing documents per vendor after execution completes. Execution transforms reviewed intentions into cleared balances.

Execution posts and clears atomically from the reviewed proposal.

### Bank subaccounts and value dating complete the flow

Separate bank subaccounts post incoming and outgoing payments, containing flows until bank statement value dates settle them. Payment document value dates calculate from posting date plus days depending on method, bank, currency, and limits. The consultant reconciles subaccount movements to bank statements after value dates pass. Subaccount discipline makes bank reconciliation arithmetic instead of archaeology. Payment run lessons end where bank reconciliation begins.

Subaccounts wait for bank truth at value date. Reconcile thereafter.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the payment day exceptions, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the payment day exceptions as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Execute a reviewed payment run with exceptions handled knowingly.

1. Run the proposal and review grouped payments and totals.
2. Investigate exceptions and fix vendor bank master data.
3. Edit proposal items for blocks, discounts, and banks as needed.
4. Execute the run and verify payment documents cleared items.
5. Reconcile outgoing payments to bank subaccounts.

```bash
F110 payment run: parameters, proposal, exceptions list, payment execution steps
Proposal list shows grouped payments with methods and house banks
Execution posts payment documents and clears paid open items
Display payment document: clearing references and bank subaccount posting
```

Proposal execution selects items by parameters and groups them into payments with assigned methods and banks. Exception lists surface items that cannot pay with reasons in additional logs. Proposal editing corrects blocks and bank choices at item level before execution. Execution posts payment documents, clears items, and lands flows in bank subaccounts. Display verification proves each vendor cleared correctly.

| Stage | Ledger effect | Review point |
|---|---|---|
| Proposal | None, items locked for run | Totals and exceptions |
| Proposal edit | Still none | Blocks, discounts, banks |
| Execution | Payment documents post, items clear | Vendor clearing verification |
| Bank settlement | Subaccount clears at value date | Statement reconciliation |

:::warning Common pitfalls
- **Executing unreviewed proposals.** Selection errors become payments. Read lists first.
- **Ignoring exception reasons.** Fixable items stall silently. Work the list.
- **Overriding blocks casually.** Verification protections bypassed. Investigate causes.
- **Skipping post execution verification.** Clearing faults hide in balances. Display documents.
- **Subaccounts never reconciled.** Bank truth drifts from books. Match statements.
:::

:::exam-lens Exam focus
- Generate and review payment proposals.
- Resolve exceptions and payment blocks deliberately.
- Execute runs posting payment documents and clearings.
- Reconcile bank subaccount movements to statements.
:::


Proposal review must distinguish selection from execution. The parameter set defines which due items are considered; proposal processing then assigns methods and bank details and records exceptions. An exception can arise from a payment block, missing bank data, an invalid method, or an account determination gap. Read the item log rather than treating every exception as a date problem. A proposed payment is not yet a posted payment document, and editing proposal contents does not prove that the payment run completed. After scheduling execution, capture the run status and payment document reference, then inspect the vendor item to confirm clearing. For bank reconciliation, understand whether outgoing postings use a bank subaccount pending statement value date. That balance can remain open after payment execution without meaning the vendor invoice is still payable. Separate vendor clearing evidence from bank settlement evidence.

:::predict A payment proposal contains a vendor invoice with a payment block and a second eligible invoice; the run log shows one exception and one proposed payment, so what is the safe next action?
Open the exception detail for the blocked invoice, confirm the business reason and authorized release path, and leave the block in place until its owner resolves it. Review the separate eligible payment and its bank details, then execute only the approved proposal content. Verify the posted payment document and that the blocked invoice remains open.
:::

## Summary

- The payment day exceptions comes first: read current cluster state before changing anything.
- **Proposal runs select and group payable items**: In the proposal run, invoices or open items to be paid are selected based on payment run parameters and grouped into payments with methods and bank details assigned.
- **Exceptions and blocks require deliberate handling**: The exception list displays documents matching parameters that cannot be paid for some reason, with additional logs explaining causes.
- **Execution posts payment documents and clears items**: After editing and saving the payment proposal, schedule the payment run to process payments in the proposal list.
- **Bank subaccounts and value dating complete the flow**: Separate bank subaccounts post incoming and outgoing payments, containing flows until bank statement value dates settle them.
- Prove posted state with displayed documents and balances, not entry success alone.
