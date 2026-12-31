---
id: cisa-l-4A5
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A5]
title: "Assess shadow IT and end-user computing risk"
summary: "A sales team uses a cloud spreadsheet and personal automation account to calculate customer discounts, with no assigned owner and an import into billing."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Shadow IT and End-User Computing", "Evaluate risk associated with shadow IT and end-user computing (EUC)"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Information Integrity", "Access Control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A sales team uses a cloud spreadsheet and personal automation account to calculate discounts. Nobody owns the tool, yet its output is imported into billing.
:::

## Informal tools can become critical systems

Shadow IT refers to technology acquired or used without the organization's normal oversight. End-user computing (EUC) includes spreadsheets, databases, scripts, and other tools created or maintained by business staff. These tools can solve real needs quickly. They can also handle important data or decisions without reliable controls.

The sales team's spreadsheet calculates customer discounts and feeds billing. A formula error could affect revenue or customer charges. A broad sharing link could expose customer information. A personal automation account could stop working when an employee leaves. The audit should assess the tool's purpose, data, users, dependencies, and effect on business decisions.

:::brief A formula changes before month-end
An employee adds a new discount tier to the spreadsheet shortly before billing closes. The change is not independently reviewed, and the import file has no version identifier. The auditor should determine who authorized the rule, whether it was tested, how errors are detected, and whether billing can trace the source calculation.
:::

## Discover tools through more than inventories

Unapproved technology may be absent from the application catalog. Identify it through procurement and expense records, cloud account lists, network discovery, identity logs, data flows, interviews, and reports of business workarounds. The goal is to locate technology that can materially affect operations or information, not to ban every local tool.

Ask where staff store data, automate tasks, create reports, and exchange files. Follow an important business output back to its source. If billing imports a discount file, determine which process created it, what tool was used, and who can change the logic. A downstream control may depend on a spreadsheet nobody knows about.

Discovery should respect privacy and authorization. Use approved monitoring and access methods. Avoid collecting personal information unrelated to the audit. Document the source and reliability of discovery data, since a cloud billing record or network log may not show the business purpose.

## Evaluate business significance and risk

Assess the effect of an EUC tool on financial reporting, customer decisions, operations, privacy, security, and compliance. Consider data sensitivity, transaction volume, complexity, number of users, degree of automation, and ability to reconstruct results. A small spreadsheet can be high risk if it determines a critical payment or regulatory report.

Determine whether the tool is a supporting convenience or a system of record. Check who relies on it and what happens if it is unavailable or wrong. If a spreadsheet is used to calculate discounts, inspect whether the source terms are current and whether the output is reconciled to approved customer agreements.

Look for key-person dependence. A user-built database may have one maintainer and undocumented formulas. If the person is absent, staff may not know how to correct errors or recover data. The organization should identify a responsible owner and preserve sufficient documentation.

| Risk area | Audit question | Evidence |
| --- | --- | --- |
| Ownership | Who approves use and accepts risk? | Owner assignment, business approval |
| Logic | Are formulas and scripts accurate and controlled? | Version history, independent review, test cases |
| Data | Is information classified and protected? | Sharing settings, access list, retention |
| Output | Does a downstream system validate the result? | Reconciliation, import checks, exception records |
| Continuity | Can the tool be supported and recovered? | Documentation, backups, alternate owner |
| Change | Are important updates reviewed before use? | Change log, approval, validation evidence |

## Design compensating controls

Replacing a local tool with an enterprise application may be expensive or slow. Management can reduce risk with compensating controls while it evaluates a longer-term solution. Controls should be proportionate to impact and testable.

For a critical spreadsheet, safeguards may include access restrictions, locked calculation cells, independent formula review, version control, input validation, documented ownership, and reconciliation of outputs. The design should make it difficult to change logic without detection. A password alone does not establish accuracy or prevent an authorized user from making an error.

For automated imports, validate file structure, source, totals, and duplicate handling. Restrict who can submit files and who can approve exceptions. Retain the source calculation and import result so a reviewer can trace billing decisions. If a control is manual, define reviewer authority, timing, evidence, and follow-up.

## Evaluate access and data handling

Review who can access the tool, data, formulas, scripts, and output. A cloud sharing setting can grant access beyond the intended team. Personal accounts can prevent the organization from revoking access or retaining business records. Determine whether authentication, sharing, and storage comply with organization requirements.

Check whether the tool contains personal, financial, or confidential information. Determine how it is backed up, retained, and deleted. If data is copied into a personal account or consumer service, assess whether the organization knows where it is processed and who can access it.

## Test logic and downstream controls

Select representative calculations, including normal, boundary, and exception cases. Reperform the calculation from approved source terms. Compare the output with expected results and inspect changes in formulas or scripts. For an automated tool, review the workflow, error paths, and account permissions.

Then trace outputs into the billing system. Confirm that the receiving process validates fields, totals, source identity, and approval. If billing accepts any uploaded file, a control gap exists even if the spreadsheet is accurate today. Test whether changes are detectable and whether exceptions are investigated.

Do not treat every spreadsheet as unreliable. The objective is to understand risk and controls. A controlled, documented tool with independent review may be suitable for limited use. The conclusion should reflect evidence, materiality, and business purpose.

## Work through the discount calculation

The auditor obtains the current discount policy and selects customers from the billing import. It traces customer terms to source agreements, recalculates discounts, and compares results with the spreadsheet output. It inspects who changed formulas, whether updates were reviewed, and how the billing import validates file totals.

The tool has no owner and includes a personal automation account. The team checks whether the organization can revoke access, recover the file, and identify the automation's actions. It assesses whether a temporary compensating review can reduce risk while a supported solution is planned. The report should state the specific exposure and evidence rather than label all EUC as unacceptable.

## What this objective tests

Look for discovery, business impact, ownership, logic control, data protection, continuity, and downstream validation. The strongest response assesses how an informal tool affects a real business result and whether compensating safeguards are effective.

:::exam-lens Follow the tool's output into the business process
Choose the response that identifies the tool, evaluates its logic and data, and tests the control that relies on its output. Unapproved technology matters when it creates material risk or bypasses required oversight.
:::
