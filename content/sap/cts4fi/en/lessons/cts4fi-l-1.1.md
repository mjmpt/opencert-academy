---
id: cts4fi-l-1.1
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-1.1]
lang: en
title: "Establishing a company code: the legal accounting unit"
summary: "Create a company code as the legally independent accounting unit with its chart of accounts and fiscal year settings."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/customizing-core-settings-in-financial-accounting-in-sap-s4hana/common-practices-for-implementing-sap-s-4hana
    title: "Common Practices for Implementing SAP S/4HANA (SAP Learning)"
    checked: 2026-12-11
    expect: ["legally independent company becomes a company code"]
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
A group with subsidiaries in three countries must post legally separate financial statements per subsidiary. The FI consultant creates a company code for the new German subsidiary, assigns the group chart of accounts, defines its fiscal year variant, and confirms the company code is self-contained for balance sheet reporting. Company code establishment opens the C_TS4FI outline because every later posting inherits these structural decisions.
:::

## What you need to know

### Every legally independent company becomes a company code

SAP implementation practice treats each legally independent company as its own company code, because company codes produce balance sheets and are units of external accounting. A company code can only belong to one company in the legal sense, and scarce exceptions split one legal company across company codes for presentation reasons only. The German subsidiary therefore receives its own code rather than postings inside the holding code. This structural rule drives consolidation design, tax reporting, and audit trails across the whole FI configuration. Candidates who treat company codes as departments misread every downstream setting.

Legal independence defines the boundary. Departments live inside company codes.

### The chart of accounts is assigned at company code level

Posting requires a chart of accounts holding the G/L accounts used by the company code. The group typically maintains one operating chart of accounts shared across company codes for consolidation comparability, with country specific charts linked where local law demands. Assigning the chart during company code creation wires account creation and financial statement structures to the unit. The consultant assigns the group chart and verifies sample G/L accounts exist before any posting attempts. Wrong chart assignment surfaces later as missing accounts during first postings, an expensive structural fix.

Chart assignment is structural. Fix it during creation, not after postings.

### Fiscal year variant shapes period processing

The fiscal year variant defines year start, period count, and special periods used for closing adjustments. Standard calendar variants cover most subsidiaries, while retail or fiscal calendars shifted to a different year end need custom variants. Posting periods derive from the variant, and period settings govern which dates accept postings. The consultant assigns the calendar variant and confirms the first open period matches go-live timing. Fiscal structure mistakes block year end closing months later, long after creation errors should have been caught.

Fiscal variant decides permitted posting dates for the life of the company.

### Company code global settings capture local requirements

Company code global parameters collect essentials: local currency, language, address, and parameters for payment and posting behaviour maintained in company code settings. These values appear across Fiori apps and reports as defaults. The consultant completes currency and address data carefully because downstream documents inherit them silently. Completeness now prevents master data cleanup projects later. C_TS4FI system tasks check company code creation through exactly these fields: code, company name, chart assignment, fiscal variant, and currency evidence in displays.

Global settings are defaults everywhere. Incomplete setup poisons later documents.

:::predict A company code proposal fails its first posting. The setup display shows company code F210, local currency EUR, chart INT1, and fiscal year variant K4, while the ticket requests local calendar year periods and chart INT1. Which evidence should you compare first, and what finding would distinguish a wrong fiscal year variant from a posting authorization failure?

Compare the requested period calendar with the assigned fiscal year variant and inspect the posting error text. A mismatch in period derivation supports the variant explanation; an authorization denial with a correctly derived open period supports the role explanation. Confirm the company code assignment display before changing either.
:::

## How it works in practice

Create the German subsidiary company code with chart, fiscal year, and currency settings.

1. Create the company code with code, legal name, and address data.
2. Assign the group operating chart of accounts.
3. Assign the calendar fiscal year variant and verify open periods.
4. Maintain local currency and global company code parameters.
5. Display the company code record and confirm all assignments landed.

```bash
SPRO: Enterprise Structure > Definition > Financial Accounting > Edit, Copy, Delete, and Check Company Code
IMG path: Financial Accounting (New) > Financial Accounting Global Settings > Company Code
Display: FS00 G/L account search within the new company code returns accounts
```

The IMG path creates the structural unit before any account or posting exists. Chart assignment enables account displays in the new code. Fiscal variant assignment appears through open posting periods. Verification reads the created record back through display transactions, proving structural intent instead of trusting the creation form.

| Structure | Decides | Failure if wrong |
|---|---|---|
| Company code | Legal balance sheet unit | Statements merge unlawfully |
| Chart of accounts | Available G/L accounts | Postings miss accounts |
| Fiscal year variant | Periods and closing dates | Postings blocked at period ends |
| Local currency | Document default currency | Silent currency errors |

### Worked example: validate a separate legal unit

A Swiss subsidiary plans a first quarter close under company code F260. The approved design names CHF as local currency, INT1 as the group operating chart, and K4 as its fiscal year variant. The consultant checks those values against the legal entity request and group accounting template before opening the creation transaction. A related German code is not copied blindly because its local currency and year-end requirements may differ. After creation, the company code display is compared field by field with the request. The G/L account search confirms expected INT1 accounts are available in F260, and the period display shows the opening period that the close team expects. The consultant also checks that the name and address are complete because those defaults appear in documents and reports. Evidence includes the saved record, chart assignment, fiscal variant, currency, and display date. If a mismatch appears, the team corrects the structural setup before posting balances rather than compensating with duplicate accounts or manual date workarounds. The test record includes the approver for any exception, so later staff can distinguish an intentional local variation from an unnoticed setup error. This example demonstrates how a legal entity request becomes an auditable FI unit before transactional data is introduced.
:::warning Common pitfalls
- **One company code per department.** Legal units fragment wrongly. Map codes to legal entities.
- **Chart assigned after postings.** Accounts missing at first entry. Assign structurally first.
- **Fiscal variant copied blindly.** Year ends mismatch local law. Verify variant against requirements.
- **Incomplete global settings.** Defaults poison documents. Complete currency and address data.
- **Skipping display verification.** Creation forms hide assignment losses. Read records back.
:::

:::exam-lens Exam focus
- Establish company codes for legal entities.
- Assign charts of accounts and fiscal year variants.
- Maintain global company code parameters.
- Verify structural records through displays.
:::

## Summary

- The german subsidiary go-live comes first: read current cluster state before changing anything.
- **Every legally independent company becomes a company code**: SAP implementation practice treats each legally independent company as its own company code, because company codes produce balance sheets and are units of external accounting.
- **The chart of accounts is assigned at company code level**: Posting requires a chart of accounts holding the G/L accounts used by the company code.
- **Fiscal year variant shapes period processing**: The fiscal year variant defines year start, period count, and special periods used for closing adjustments.
- **Company code global settings capture local requirements**: Company code global parameters collect essentials: local currency, language, address, and parameters for payment and posting behaviour maintained in company code settings.
- Prove posted state with displayed documents and balances, not entry success alone.
