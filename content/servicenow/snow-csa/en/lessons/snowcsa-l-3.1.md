---
id: snowcsa-l-3.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.1]
lang: en
title: "Configure lists with filters, columns, and conditions"
summary: "Build list filters with the condition builder, choose columns, and explain why a list shows fewer or more records than expected."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_CreatingFilters.html
    title: "Create a filter in List (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create a filter to restrict what records appear in a list"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_SavingFilters.html
    title: "Save and use filters in a list view (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["apply saved filters and edit or delete them"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The incident manager opens the incidents list and sees no P1 incidents, while the dashboard says four are open. The administrator rebuilds the filter step by step: the list had a saved personal filter plus a dot walked condition the manager did not notice. The ticket closes with a rebuilt filter, a saved shared view for the duty team, and a note naming every condition that limits the rows.

## What you need to know

### A filter restricts rows by field conditions

You can create a filter to restrict what records appear in a list by providing a set of conditions. Each condition names a field, an operator, and a value, for example state is On hold or assignment group is Network. Conditions combine with AND and OR, and grouping decides which combination wins when both appear. The filter runs against stored values, so a condition on a reference field tests the linked record, and an empty value test behaves differently from a change to a value. Most missing record reports resolve here, in condition logic that nobody read aloud.

Read the built filter back as sentences. Logic errors become obvious when spoken.

### Operators decide what counts as a match

Operators such as is, is not, greater than, contains, starts with, and is empty define the test each condition applies. Contains matches substrings and can pull in records the author never intended, while is demands an exact value. Date conditions use relative or absolute values depending on the operator chosen. Reference fields display readable names but store sys_id values, so conditions built on display text can fail after a rename. Choosing the operator is choosing the business meaning, and the exam expects that precision rather than a vague filter that looks right.

Exact values take is. Partial text takes contains, with eyes open about extra matches.

### Columns and sorting shape the same filtered rows

Column settings choose which fields the list shows and in what order, and sorting chooses the row sequence. Neither changes which records match the filter, yet both change what a tired reader concludes. A list sorted by opened date hides the oldest severe incident below the fold, and a missing priority column makes a correct filter look broken. Administrators separate the row question from the display question in diagnosis: first prove the matched set with a count, then fix columns and sort for readability.

Count rows before blaming columns. Display choices never change the matched set.

### Encoded queries record the same conditions as text

List filters can be expressed as encoded query strings where caret characters separate conditions and field operator value triples state each test. Administrators meet encoded queries in URLs, bookmarked links, and API parameters. Reading an encoded query is the fastest way to audit a mysterious list, because every condition appears without menu archaeology. Writing one by hand demands exact field names and operators, and a single wrong separator silently changes AND logic into something else.

Encoded query text is the audit trail of a filter. Learn to read caret separated conditions.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the incident list filter repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Rebuild the duty manager filter, prove the row count, then save a shared view for the team.

1. Open the incidents list and read the current filter conditions aloud.
2. Remove conditions one at a time until the missing P1 records appear.
3. Rebuild the filter with state and priority conditions using exact operators.
4. Compare the list count with the dashboard count for the same moment.
5. Save the rebuilt filter as a shared view for the duty team and note its visibility.

```text
Encoded form of the rebuilt filter (conditions separated by ^):
priority=1^state!=6^state!=7
Read as: priority is 1 AND state is not Resolved AND state is not Closed
```

The encoded string states the same logic the condition builder built. Each caret starts a new condition joined by AND, and the inequality operator excludes closed states. Reading the string aloud in the ticket proves exactly which rows the shared view will show.

| Filter part | Controls | Does not control |
|---|---|---|
| Conditions | Which records match | Column display or sort order |
| Operators | Exactness of each test | Values stored on records |
| Columns | Fields shown per row | Row count |
| Sort | Row sequence | Row count |

## Common pitfalls

- **Judging a filter by its first screen.** Count the matched rows. The fold hides the rest.
- **Using contains where exact match was meant.** Extra rows appear and trust in the list dies.
- **Ignoring OR grouping.** One ungrouped OR condition can admit every record the AND conditions excluded.
- **Testing reference conditions on display text.** The stored key is sys_id. Build conditions on the field properly.
- **Saving a personal fix as a shared view without checking visibility.** Teammates inherit your conditions blindly.

## Exam focus

- Build filters from explicit field, operator, and value conditions.
- Read AND and OR grouping aloud before trusting a list.
- Separate row matching from columns and sorting when diagnosing.
- Read and write encoded query strings for list URLs and APIs.

## Summary

- The incident list filter repair comes first: read the current state before changing anything.
- **A filter restricts rows by field conditions**: You can create a filter to restrict what records appear in a list by providing a set of conditions.
- **Operators decide what counts as a match**: Operators such as is, is not, greater than, contains, starts with, and is empty define the test each condition applies.
- **Columns and sorting shape the same filtered rows**: Column settings choose which fields the list shows and in what order, and sorting chooses the row sequence.
- **Encoded queries record the same conditions as text**: List filters can be expressed as encoded query strings where caret characters separate conditions and field operator value triples state each test.
- Prove the end state with a fresh check as the affected user where access is involved.
