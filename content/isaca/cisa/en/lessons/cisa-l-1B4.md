---
id: cisa-l-1B4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B4]
title: "Use audit analytics without trusting the output blindly"
summary: "An audit team receives a large transaction export and wants to find duplicate vendor payments and unusual administrator actions. The data came from two systems with different identifiers."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Audit Data Analytics", "Utilize data analytics tools to enhance audit processes"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment procedures", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An audit team receives a large transaction export and wants to find duplicate vendor payments and unusual administrator actions. The data came from two systems with different identifiers.
:::


## Analytics expands what an auditor can inspect

Audit analytics uses data to identify patterns, relationships, exceptions, and changes that may guide audit work. A script can compare many records faster than manual inspection. This does not make the result self-validating. The auditor must understand the source, population, fields, transformation, and logic before relying on an output.

The audit team wants to find duplicate vendor payments. The finance system stores invoices under vendor IDs. A procurement system stores supplier IDs. If the identifiers do not map consistently, a join may omit legitimate matches or combine unrelated vendors. Before analyzing duplicates, the team needs a reliable crosswalk, a defined duplicate condition, and a completeness check on both source populations.

Analytics can support planning, control testing, substantive procedures, continuous monitoring, and follow-up. It can identify where deeper work may be useful. It does not automatically prove fraud, control failure, or business impact. An outlier is a signal for investigation. The auditor has to determine what the signal means.

:::brief Duplicate-looking payments
The query finds two payments with the same amount and invoice date. One belongs to a supplier with a different legal entity and invoice number. Another appears to be a split payment entered by two business units. The output is useful because it directs attention, but the auditor must inspect source records and understand the business process before calling either item a duplicate.
:::

## Frame the analysis around an audit objective

Start with the question. “Find unusual activity” is too broad. “Identify vendor invoices with the same supplier, invoice reference, currency, and amount that were paid more than once in the quarter” defines a testable pattern. The auditor should determine whether credits, reversals, foreign exchange, and split invoices affect the logic.

For administrator activity, define which actions and accounts matter. A service account may make thousands of routine changes. A human administrator may use an emergency account only twice. A query that ranks by volume could surface routine automation and miss a rare high-risk action. The objective, threat scenario, and business process should guide which attributes are analyzed.

An analysis plan should identify source systems, data owner, date range, fields, extraction method, logic, expected output, and validation procedure. It should also specify what the team will do with exceptions. This prevents a one-off query from becoming an opaque result that no reviewer can reproduce.

## Validate source data before transformation

Check that data is complete for the scope. Compare row counts, date boundaries, record identifiers, and totals with a trusted source or report. Inspect extraction filters and access permissions. Determine whether records can be changed or deleted and whether the export includes relevant history. If the source system retains only current state, it may not support a test about prior activity.

Assess field meaning and quality. A date field may use local time in one system and UTC in another. A blank user ID may mean an automated action, an omitted value, or a failed join. A status code can have a different meaning after a software release. Review data dictionaries and confirm interpretations with knowledgeable owners. Corroborate important fields against individual source records.

Data preparation must be documented. Record normalization, deduplication, joins, exclusions, null handling, currency conversion, and time-zone adjustments. Preserve the source data and the transformation steps. If a spreadsheet changes a date format or strips leading zeros from an identifier, the result may silently group different records together.

## Design and test the analytic logic

Translate the audit question into explicit rules. A duplicate payment test may group by normalized supplier, invoice number, currency, amount, and payment status. A near-duplicate test may use a similarity threshold for invoice references. The team should review the logic with a domain specialist and test known examples before applying it to the full population.

Test for both false positives and false negatives. A known legitimate split payment can show whether the query is too broad. A known duplicate from prior records can check whether it detects the pattern. Review records that fall just outside a threshold. A query that returns no exceptions may be correct, or it may use the wrong field, date range, join, or filter.

Use independent recalculation or a second method for high-impact analyses. If the script calculates payment totals, compare a sample with source-system values. If a join depends on a mapping table, test unmatched records and duplicated mappings. If an algorithm produces a risk score, examine the features, weights, and limitations. A polished dashboard can obscure faulty inputs.

| Analytics step | Control question | Evidence to retain |
| --- | --- | --- |
| Extract | Did the query cover the intended period and sources? | Query, parameters, counts, source owner |
| Prepare | Were records normalized or excluded? | Transformation script and change log |
| Analyze | Does logic express the audit objective? | Rule definition, test cases, version |
| Validate | Did known records produce expected results? | Reperformance, reconciliation, reviewed examples |
| Investigate | What do exceptions mean in business context? | Source records, owner response, disposition |
| Conclude | What population and risk does the output support? | Limitations and evidence-linked conclusion |

## Interpret results with professional skepticism

An exception list is a set of leads. Investigate whether each item meets the test condition and whether the condition violates the applicable criterion. A duplicate amount may represent a recurring payment. An unusual administrator action may be an approved maintenance event. A normal-looking event may still be unauthorized if the account was compromised.

Group results by relevant attributes such as business unit, actor, time, service, and exception type. Patterns can reveal a control weakness that individual items do not show. However, aggregation can hide outliers. Review summary measures and selected underlying records. Do not rely on average values alone when a small number of severe events drive risk.

Consider whether the analysis covers the correct unit. A daily total may conceal duplicate transactions within a day. A user-level count may combine separate identities. A vendor-level aggregation may mask a specific subsidiary. The unit should match the criterion and risk. If it does not, refine the analysis or narrow the conclusion.

## Protect data and manage tool risk

Audit data can include personal details, account identifiers, financial values, or sensitive system behavior. Use approved tools and repositories. Limit access, avoid unnecessary fields, and apply retention rules. A cloud analytics service may introduce a new provider and data location. Assess whether its use is authorized and whether the data can be shared under organizational requirements.

Scripts and query tools also need control. Keep the version used for the audit, restrict modifications, and review material changes. A query written by the process owner may be useful, but the auditor should understand and validate its logic. A script downloaded from an external source should be inspected before use. Store credentials securely and avoid embedding secrets in code or workpapers.

Automation can increase scale and consistency while amplifying an error. A wrong join applied to every record produces a large, consistent mistake. The reviewer should inspect logic and samples, not infer correctness from record volume or visual polish. Document the responsible analyst and the review performed.

## Worked review of the payment query

The team first reconciles the finance export to period totals and checks that cancelled and reversed payments are represented. It validates the supplier crosswalk against procurement records. The query groups invoices using supplier, invoice reference, currency, amount, and payment status. It separately flags similar invoice references to catch likely transcription differences.

The auditor tests the query with known legitimate split payments and prior duplicate records. The output is then reviewed item by item against invoice images, approval records, bank confirmation, and credit memos. One item is confirmed as a duplicate. Another is a valid installment. A third remains unresolved because the supplier identifier does not map to a legal entity. The auditor reports the confirmed condition and the limitation, not every query result as a finding.

For administrator events, a separate analysis groups actions by account and operation. The team checks the system's time zone, excludes scheduled service activity only after validating the service-account register, and inspects privileged actions around the release window. Unusual volume can guide follow-up but does not establish intent.

## Keep the analysis reproducible

Another reviewer should be able to rerun or inspect the analysis. Retain the query, input files or source references, field definitions, parameters, transformation history, output, validation work, and exception dispositions. Label exploratory analyses as such until logic and data are validated. Record the version and date when source data was extracted.

If the organization changes the query after the audit, preserve the version used for the conclusion. If a new control or system release changes data semantics, reassess whether the analysis remains valid. Analytics can be reused, but only when the population, definitions, and risk assumptions still apply.

## What this objective tests

The exam scenario may present a large data set and ask how analytics should support audit work. First define the objective and population. Validate inputs and transformation logic. Test the method on known cases. Investigate exceptions with source evidence. Keep the final conclusion within what the analysis actually establishes.

:::exam-lens Treat output as a lead until validated
Prefer a response that validates source data and analytic logic, then corroborates exceptions with independent evidence. A query result alone is not proof of misconduct or a failed control.
:::
