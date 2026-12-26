---
id: cts4fi-l-9.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-9.1]
lang: en
title: "General ledger foundations: accounts, documents, and posting logic"
summary: "Work with G/L accounts, posting types, document principle in the general ledger, and account displays."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/configuring-the-header-and-line-items-of-financial-accounting-fi-documents
    title: "Configuring Header and Line Items of FI Documents (SAP Learning)"
    checked: 2026-12-11
    expect: ["Document type controls the document header", "maximum of 999 line items"]
  - url: https://learning.sap.com/certifications/sap-certified-associate-sap-s-4hana-for-financial-accounting
    title: "C_TS4FI certification (SAP Learning)"
    checked: 2026-12-11
    expect: ["Accounts Payable", "Create a House Bank"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
New FI accountants confuse subledger postings with manual G/L postings and wonder why some accounts refuse direct entries. The consultant explains G/L account types, reconciliation account protections, document structure in ledger terms, and balance displays. General ledger foundations anchor every other FI topic in the course.
:::

## What you need to know

### G/L accounts structure financial statements

Maintaining general ledger accounts covers account creation in charts, financial statement assignments, field status, and partner company or cost related attributes. Balance sheet and profit and loss accounts separate by account type guiding statement runs. The consultant creates an expense account with proper statement assignment in the practice system. Account structure decisions made casually corrupt financial statement mapping for years across every report using the chart.

Account type and statement assignment decide reporting destiny.

### Document principle governs ledger truth

SAP S/4HANA is based on the document principle: a document saved for every business transaction posting, remaining complete until archived. The general ledger in S/4HANA stores journal entries universally, with subledger documents flowing into the same journal through reconciliation accounts. Every balance traces to documents with header and lines. The consultant traces a subledger invoice into G/L journal lines demonstrating unified truth. Journal based accounting is the S/4HANA architectural fact candidates must internalise.

One journal. Every balance traces to documents.

### Posting types and entry transactions differ by channel

Manual G/L postings through general posting transactions serve adjustments and non subledger events, respecting field status and period controls. Subledger transactions post reconciliation accounts indirectly through vendor, customer, and asset flows. The consultant posts a manual adjustment to a regular G/L account and contrasts refused direct reconciliation postings. Channel discipline keeps subledgers authoritative for partner balances while the G/L handles direct events.

Direct postings for direct events. Subledger postings for partners.

### Account displays prove ledger state instantly

G/L account balance and line item displays show period balances and document drilldown within seconds. Display transactions are the read only verification layer every lesson in this course uses. The consultant verifies account balances against subledger expectations after scenario postings. Displays convert configuration debates into observed balances. FI competence is largely knowing which display answers which question fastest.

Displays answer balance questions immediately. Learn the fast ones.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the refused reconciliation posting, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the refused reconciliation posting as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

:::predict A journal entry reports success, but the expected balance is unchanged. What read-back evidence identifies the cause?
Display the posted document and the account balance for the same company code, ledger context, account, and posting period. A successful entry message can coexist with a wrong account, period, or document context. If the document is absent, review the posting result and messages. If it exists but the balance view differs, verify that the display uses the same ledger and period. Resolve the mismatch at the source and preserve the document trail.
:::

## How it works in practice

Create a G/L account and prove manual versus subledger posting behaviour.

1. Create a G/L expense account with statement assignment.
2. Post a manual adjustment document to the new account.
3. Attempt direct posting to a reconciliation account and observe refusal.
4. Display account balances and line items with document drilldown.
5. Trace a vendor invoice journal entry into G/L lines.

```bash
FS00 G/L account creation with account type and financial statement assignment
FB50 general posting to regular G/L account in open period
Reconciliation account direct posting attempt refused by system
FS10N balance display and FBL3N style line item drilldown
```

Account creation stores type and statement assignment governing decades of reporting. Manual posting demonstrates direct G/L channel behaviour under period control. Refused reconciliation postings prove protective configuration. Balance and line item displays verify ledger state and trace subledger documents into journal lines, completing foundation proof.

| Account kind | Direct posting | Content source |
|---|---|---|
| Regular G/L | Allowed | Manual and interface documents |
| Reconciliation | Refused | Subledger partner documents |
| Expense account | Allowed with cost objects | Operational costs |
| Balance sheet account | Allowed per type | Assets and liabilities direct events |

:::warning Common pitfalls
- **Reconciliation accounts treated as regular.** System refuses correctly. Use subledgers.
- **Statement assignment guessed.** Reports misclassify for years. Assign deliberately.
- **Manual postings for partner events.** Subledger integrity breaks. Post via partners.
- **Balances without drilldown.** Questions remain unanswered. Trace documents.
- **Chart accounts created casually.** Clutter defeats reporting. Govern creation rights.
:::

:::exam-lens Exam focus
- Create and classify G/L accounts correctly.
- Explain the document principle in S/4HANA journal terms.
- Distinguish manual G/L from subledger posting channels.
- Verify ledger state through balance displays.
:::

## Summary

- The refused reconciliation posting comes first: read current cluster state before changing anything.
- **G/L accounts structure financial statements**: Maintaining general ledger accounts covers account creation in charts, financial statement assignments, field status, and partner company or cost related attributes.
- **Document principle governs ledger truth**: SAP S/4HANA is based on the document principle: a document saved for every business transaction posting, remaining complete until archived.
- **Posting types and entry transactions differ by channel**: Manual G/L postings through general posting transactions serve adjustments and non subledger events, respecting field status and period controls.
- **Account displays prove ledger state instantly**: G/L account balance and line item displays show period balances and document drilldown within seconds.
- Prove posted state with displayed documents and balances, not entry success alone.
