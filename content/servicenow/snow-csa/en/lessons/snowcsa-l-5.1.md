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

:::brief Change review: a developer created a custom column named `u_status2` on the `incident` table because a state field already existed on the parent `task` table. Monthly SLA and backlog reports split across two fields for four weeks. Your job is to inspect the Data Dictionary (`sys_dictionary`), prove what columns already exist across the table hierarchy, and establish clean naming and typing discipline before anyone adds another column.
:::

## Reading the Data Dictionary before creating columns

Every record in ServiceNow lives in a relational table, and every column definition is stored in the **Data Dictionary (`sys_dictionary`)**. Because child tables such as `incident` inherit columns from parent tables such as `task`, looking only at a single form layout hides inherited fields and invites duplicate columns.

Before approving any schema change, inspect the full column inventory in **System Definition > Tables** or query `sys_dictionary` for both the child table and its parent chain. The dictionary is the authoritative source during troubleshooting too: column internal type, max length, read-only flag, and mandatory flag explain form behaviour and import rejections far faster than guessing from one record.

```javascript
// Inspect column metadata on incident (or its parent task table)
var dict = new GlideRecord('sys_dictionary');
dict.addQuery('name', 'IN', 'incident,task');
dict.addQuery('element', 'state');
dict.query();
while (dict.next()) {
  gs.info(dict.getValue('name') + '.' + dict.getValue('element') +
    ' type=' + dict.getValue('internal_type') +
    ' mandatory=' + dict.getValue('mandatory'));
}
```

## Column labels versus column names

Every field carries two distinct identifiers with very different blast radii when edited:

| Field attribute | Audience | Stored in | Impact when renamed |
|---|---|---|---|
| **Column label** | Humans viewing forms, lists, and report headers | `sys_documentation` / `sys_dictionary` | Display text changes; scripts, filters, and APIs continue running |
| **Column name** (`element`) | Scripts, encoded queries, REST payloads, transform maps, reports | `sys_dictionary` | Breaks every script, condition, integration, and saved filter referencing the old name |
| **Internal type** | Database storage, sorting, reference joins, dot-walking | `sys_dictionary` | Changing type risks truncating or invalidating existing stored values |
| **Mandatory / Read-only** | Server-level dictionary constraints | `sys_dictionary` | Enforced across forms, list edits, imports, and API writes |

Treat a column label as a user-facing word and a column name as a public API contract. Custom fields created in the global scope receive the `u_` prefix (or the application scope prefix in scoped apps) so platform upgrades never collide with customer columns.

## Choosing field types for downstream consumers

Field types govern what values are legal and which platform features work on that column:

- **Reference**: stores the 32-character `sys_id` of a record in another table while displaying its Display value. Enables dot-walking (for example `caller_id.department.name`), related lists, and referential integrity. Storing a user's name in a plain **String** field instead breaks dot-walking and reporting by person.
- **Integer / Decimal**: sorts numerically and supports math aggregates (`SUM`, `AVG`) in reports. Storing numbers as **String** causes `"10"` to sort before `"2"`.
- **Choice**: constrains values to governed options stored in `sys_choice`, keeping reporting groupings clean.
- **Date / Date/Time**: stores normalized timestamps for SLA calculations, schedules, and trend charts.
- **True/False (Boolean)**: stores deterministic binary flags for conditions and workflow branches.

## Platform-maintained system fields

Every table automatically carries system fields maintained by the platform engine. Treat them as read-only audit evidence rather than writable business data:

| System field | Purpose | Operational rule |
|---|---|---|
| `sys_id` | Globally unique 32-character primary key for every record | Never overwrite during imports; references across the entire instance depend on it |
| `sys_created_on` / `sys_created_by` | Creation timestamp and creator username | Preserves audit provenance |
| `sys_updated_on` / `sys_updated_by` | Last modification timestamp and editor username | Used for incremental syncs and incident timelines |
| `sys_mod_count` | Count of updates applied to the record | Helps detect high-churn records and supports conflict tracking |
| `sys_class_name` | Actual child table name on extended hierarchies (such as `task` or `cmdb_ci`) | Proves which concrete class owns a row returned from a parent table query |

:::warning Dictionary overrides versus parent edits
If you mark a `task` column mandatory directly on the `task` table dictionary entry, every child table (`incident`, `problem`, `change_request`, `sc_task`) inherits that requirement immediately. When only `incident` needs a different mandatory flag, default value, or reference qualifier for an inherited field, create a **Dictionary Override (`sys_dictionary_override`)** instead of editing the parent definition.
:::

:::predict Predict the blast radius: an administrator renames the `Column label` of `short_description` on `incident` from "Short description" to "Issue summary", without touching the `Column name`. Will existing GlideRecord scripts and REST integrations reading `short_description` break?
**No.** Scripts, encoded queries, and REST APIs bind to the **Column name** (`short_description`), not the human-readable **Column label**. Changing the label updates forms and list headers only, whereas altering a column name breaks every downstream consumer.
:::

:::exam-lens CSA Domain 3 / Data Schema checkpoints
- Inspect `sys_dictionary` (including parent tables) before adding columns to avoid duplicate schema debt.
- Distinguish **Column label** (cosmetic UI text) from **Column name** (machine contract used by scripts, queries, and APIs).
- Use **Dictionary Overrides** to tailor an inherited column's default value, mandatory flag, or reference qualifier for one child table without affecting sibling tables.
- Preserve platform-managed system fields (`sys_id`, `sys_mod_count`, `sys_class_name`) as read-only evidence.
:::
