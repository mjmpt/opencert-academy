---
id: snowcsa-l-5.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.1]
lang: en
title: "Explain the data schema: tables, fields, and the dictionary"
summary: "Read the schema through tables and the data dictionary, create fields responsibly, and use system fields correctly."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-extension-and-classes.html
    title: "Table extension and classes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Links the new table to the extending table"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A developer adds a field named status2 to the incident table because status already exists, and reports break for a month. The administrator reviews the dictionary, shows the existing fields and their types, and replaces the duplicate with a properly named field chosen from the extension table family. The ticket becomes a short schema lesson: tables, fields, types, and the dictionary that proves what exists.

## What you need to know

### Tables are the schema units administrators design

ServiceNow data lives in tables where each record holds values in named fields. Viewing all tables and the data dictionary shows label, name, type, and relationships for every field. Administrators read the dictionary before creating anything new, because duplicate fields with similar names are the commonest schema injury. The dictionary is also the audit source during incidents: field type, length, and mandatory flags explain import failures and form behaviour better than guessing from one record.

Read the dictionary before creating fields. Duplicates are self inflicted schema debt.

### Field types decide what values are legal

Reference fields store a sys_id pointing at another record, display fields show readable values, string fields store text, integer and boolean fields store typed values, and date fields store timestamps. Type choice cascades into filters, reports, imports, and APIs. A reference field built as free text defeats dot walking and breaks assignment rules that expect keys. An integer built as text sorts alphabetically and fails numeric conditions. Schema review means approving types with the same care as approving the field name.

Types are downstream contracts. Choose them for filters, reports, and rules, not for looks.

### System fields are maintained by the platform

Every record carries platform maintained fields such as sys_id, sys_created_on, sys_updated_on, and sys_mod_count, plus class fields on extended tables that record which child table a row belongs to. Scripts and integrations that fight these fields lose: overwriting sys_id values on import corrupts references everywhere the record is linked. The mod count supports optimistic handling of conflicting updates. Administrators treat system fields as read only evidence about record origin and change history.

System fields are platform evidence. Read them, never forge them.

### Labels serve humans while names serve machines

Each field has a label shown in forms and lists and a name used in filters, scripts, and APIs. Renaming a label changes reading experience only, while renaming the underlying name breaks every condition and script that references it. That asymmetry explains many breakages after innocent looking renames. Change records therefore state label and name separately, and field renames are treated as API changes with consumer inventories, not as cosmetic edits.

Labels are cosmetic. Names are contracts. Rename names like public APIs.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the duplicate status field and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Audit the duplicated incident field, replace it with the correct typed field, and prove dependent reports recover.

1. Open the data dictionary for the incident table and list existing status related fields.
2. Identify the type and consumers of the duplicate field, including reports and filters.
3. Create or restore the correctly named field with the type downstream tools require.
4. Backfill values in the test instance and rerun the broken report.
5. Record label, name, and type decisions in the change ticket.

```javascript
var gr = new GlideRecord('sys_dictionary');
gr.addQuery('name', 'incident');
gr.addQuery('element', 'status');
gr.query();
if (gr.next()) { gs.info(gr.getValue('internal_type') + ' mandatory=' + gr.getValue('mandatory')); }
```

The dictionary query proves the field definition the platform holds, independently of any form that displays it. Internal type and mandatory flags from sys_dictionary explain downstream behaviour that screenshots cannot.

| Field aspect | Governs | Breaks when confused |
|---|---|---|
| Name | Filters, scripts, APIs | Stored references and integrations |
| Label | Form and list wording | User confusion only |
| Type | Legal values and joins | Reports, rules, and imports |
| Mandatory flag | Server side requirement | Imports and API submissions |

## Common pitfalls

- **Creating near duplicate fields by name guesswork.** Read the dictionary first.
- **Text fields where references belong.** Dot walking and rules need keys, not strings.
- **Renaming field names as cosmetic edits.** Names are API contracts. Inventory consumers.
- **Overwriting sys_id values on imports.** Links break everywhere. Let the platform assign keys.
- **Judging fields from one form.** The dictionary is the schema truth. Query it.

## Exam focus

- Read tables and fields through the data dictionary.
- Choose field types for downstream consumers.
- Respect platform maintained system fields.
- Treat field names as contracts and labels as cosmetics.

## Summary

- The duplicate status field comes first: read the current state before changing anything.
- **Tables are the schema units administrators design**: ServiceNow data lives in tables where each record holds values in named fields.
- **Field types decide what values are legal**: Reference fields store a sys_id pointing at another record, display fields show readable values, string fields store text, integer and boolean fields store typed values, and date fields store timestamps.
- **System fields are maintained by the platform**: Every record carries platform maintained fields such as sys_id, sys_created_on, sys_updated_on, and sys_mod_count, plus class fields on extended tables that record which child table a row belongs to.
- **Labels serve humans while names serve machines**: Each field has a label shown in forms and lists and a name used in filters, scripts, and APIs.
- Prove the end state with a fresh check as the affected user where access is involved.
