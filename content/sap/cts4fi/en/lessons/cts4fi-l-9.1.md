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

### Follow a balanced entry through two account views
An office receives an invoice for 4,800 covering repairs at two locations. The approved allocation gives 3,000 to the central office and 1,800 to the warehouse. Ignore taxes in this exercise. The journal includes two debit lines for repairs and a vendor credit of 4,800. The total debit equals the total credit, but a manager says the warehouse report shows no charge.

Read the two expense lines separately. The account number is the same on both lines, so the general ledger total of 4,800 is consistent with the invoice. The cost assignment on both lines points to the central office. That explains why the warehouse view is empty and the central office appears to have spent 1,800 too much. A balanced entry can still allocate costs incorrectly.

Before requesting a correction, verify the approved location split and the report selection. A manager using the wrong period or a report excluding the warehouse cost center could see a similar symptom. In this example the posted line itself contains the central office assignment. Keep that evidence with the allocation approval and identify the specific line that needs attention.

After the accounting team applies the approved correction, compare the cost reports with the original invoice. The central office should show 3,000 and the warehouse 1,800. The combined expense should remain 4,800. Check the vendor balance independently because the business obligation has not changed. A second invoice would increase the payable and introduce a different error.

Use the document references to show how the corrected result was reached. Someone who sees only the final cost center totals may otherwise mistake the reallocation for an additional purchase. Include the period and currency in the reconciliation so the check can be repeated after later invoices arrive.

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
