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

Every record in ServiceNow lives in a relational database table defined in **`sys_db_object`**, and every column definition is stored in the **Data Dictionary (`sys_dictionary`)**. Because child tables such as `incident`, `problem`, and `change_request` inherit columns from parent tables such as `task`, looking only at a single form layout or list view hides inherited columns and invites duplicate schema debt like `u_status2`.

Before approving any schema change, inspect the complete column inventory in **System Definition > Tables** (opening the **Columns** embedded list and the **Schema Map**) or query `sys_dictionary` across both the child table and its parent chain. The **Schema Map** renders a visual dependency graph showing parent extensions, child extensions, and every table referencing or referenced by the target table. During troubleshooting, checking `sys_dictionary` first explains form locking, silent API rejections, and import truncation faster than guessing from one record. Note too that the dictionary entry with `Type = Collection` represents the table record itself (where properties such as table-level auditing `audit=true` live), whereas every other entry for that table represents a specific column.

The illustrative server script below demonstrates how an administrator inspects dictionary metadata for `state` across both `incident` and its parent `task` table:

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

Checking permissions matters just as much as checking columns. Roles such as `personalize_dictionary` or `admin` can create physical columns directly from **Form Designer** or **Form Layout**. Without change review around schema design, well-meaning form builders often drop extra fields onto `incident` instead of reusing or configuring existing `task` columns, permanently fragmenting reporting and SLA metrics.

## Column labels versus column names

Every field carries two distinct identifiers with very different blast radii when edited, alongside storage metadata split between `sys_dictionary` and `sys_documentation`:

| Field attribute | Audience | Stored in | Impact when renamed |
|---|---|---|---|
| **Column label** | Humans viewing forms, lists, and report headers | `sys_documentation` / `sys_dictionary` | Display text changes; scripts, filters, and APIs continue running |
| **Column name** (`element`) | Scripts, encoded queries, REST payloads, transform maps, reports | `sys_dictionary` | Breaks every script, condition, integration, and saved filter referencing the old name |
| **Internal type** | Database storage, sorting, reference joins, dot-walking | `sys_dictionary` | Changing type risks truncating or invalidating existing stored values |
| **Mandatory / Read-only** | Server-level dictionary constraints | `sys_dictionary` | Enforced across forms, list edits, imports, and API writes |

Treat a **Column label** as a user-facing phrase (localized per language in `sys_documentation`) and a **Column name** as an immutable API contract. Custom columns created in the Global scope automatically receive the **`u_`** prefix (for example `u_building_code`), whereas columns created inside a Scoped Application receive the scope prefix (`x_<vendor>_<app>_<name>`). That prefix isolation prevents customer customizations from colliding with new ServiceNow out-of-box fields introduced during future family upgrades.

Pay careful attention to **Dictionary-level constraints** versus UI-level rules. Marking a column **Mandatory** or **Read-only** directly on `sys_dictionary` enforces that rule at the **server data layer** across standard forms, list editing, Import Sets, and inbound REST calls. By contrast, a UI Policy enforces requirements only inside the user's browser session. Reserve dictionary-level mandatory flags for invariants that must hold across every entry channel, and rely on **Dictionary Overrides (`sys_dictionary_override`)** or **Data Policies** when conditional or child-table rules are required.

## Choosing field types for downstream consumers

Field types govern what values are legal, how indexes sort, and which platform features work reliably on that column:

- **Reference**: stores the 32-character `sys_id` of a record in a target table while displaying that target table's **Display value** (`display=true` in `sys_dictionary`, such as `name` on `sys_user` or `number` on `task`). Reference fields enable **dot-walking** (for example `caller_id.department.name`), automatic related lists on the referenced record, and referential integrity. Storing a user's name in a plain **String** field breaks dot-walking, corrupts reports when two users share a name, and becomes stale after a surname change. Whenever a Reference column should show only active or filtered options, configure a **Reference Qualifier** (Simple, Dynamic, or Advanced).
- **Integer / Decimal**: sorts numerically and supports arithmetic aggregates (`SUM`, `AVG`) in Performance Analytics and standard reports. Storing priority scores or server counts as **String** causes `"10"` to sort ahead of `"2"` alphabetically and disables math aggregation.
- **Choice (`sys_choice`)**: constrains input values to a governed dropdown list with separate human-friendly **Label** and machine-stable **Value** pairs. Choice fields can also be configured as **Dependent** on another field (just as `subcategory` depends on `category` on `incident`), keeping lists short and reports consistent.
- **Date / Date/Time**: stores normalized UTC timestamps rendered automatically in each user's configured time zone, powering SLA duration math, schedules, and trend charts. Never store dates in String fields.
- **True/False (Boolean)**: stores deterministic `true`/`false` flags ideal for conditions, ACL checks, and Flow branches.
- **String & Max Length**: check `max_length` before storing multi-sentence notes; increasing a String column past 255 or 4,000 characters changes underlying database storage sizing and form widget rendering.

Also verify which column on any new custom table carries **`Display = true`**. ServiceNow defaults to `number` or `name` if present, yet if a custom table has no Display field flagged, every Reference field pointing to that table falls back to showing `sys_created_on` timestamps inside lookup popups, confusing end users immediately.

## Platform-maintained system fields

Every ServiceNow table automatically carries system columns maintained by the platform engine. Treat them as read-only audit provenance rather than writable business fields:

| System field | Purpose | Operational rule |
|---|---|---|
| `sys_id` | Globally unique 32-character primary key for every record | Never overwrite during imports; references across the entire instance depend on it |
| `sys_created_on` / `sys_created_by` | Creation timestamp and creator username | Preserves audit provenance |
| `sys_updated_on` / `sys_updated_by` | Last modification timestamp and editor username | Used for incremental syncs and incident timelines |
| `sys_mod_count` | Count of updates applied to the record | Helps detect high-churn records and supports conflict tracking |
| `sys_class_name` | Actual child table name on extended hierarchies (such as `task` or `cmdb_ci`) | Proves which concrete class owns a row returned from a parent table query |

Understanding `sys_class_name` and `sys_id` helps avoid subtle administrative errors. When an admin queries `task` in a list or script, ServiceNow returns rows from `incident`, `problem`, and `change_request` simultaneously, and `sys_class_name` distinguishes each record's real child table. Meanwhile, `sys_mod_count` increments on every database save, making runaway Business Rule update loops easy to spot when a freshly created ticket suddenly shows `sys_mod_count = 14`.

:::warning Dictionary overrides versus parent edits
If you mark a `task` column mandatory, read-only, or change its default value or reference qualifier directly on the `task` table dictionary entry, every child table (`incident`, `problem`, `change_request`, `sc_task`) inherits that change immediately. When only `incident` needs a different mandatory flag, default value, attributes, or reference qualifier for an inherited field, create a **Dictionary Override (`sys_dictionary_override`)** for `incident` instead of modifying the parent `task` definition.
:::

:::predict Predict the blast radius: an administrator renames the `Column label` of `short_description` on `incident` from "Short description" to "Issue summary", without touching the `Column name`. Will existing GlideRecord scripts and REST integrations reading `short_description` break?
**No.** Scripts, encoded queries, and REST APIs bind to the **Column name** (`short_description`), not the human-readable **Column label**. Changing the label updates forms and list headers only, whereas altering a column name breaks every downstream consumer.
:::

:::exam-lens CSA objective snc-5.1 Data Schema checkpoints
- Inspect `sys_dictionary`, `sys_db_object`, and the **Schema Map** (including parent tables) before adding columns to avoid duplicate schema debt.
- Distinguish **Column label** (`sys_documentation`, safe UI text) from **Column name** (`sys_dictionary.element`, immutable machine contract used by scripts, queries, and APIs).
- Use **Dictionary Overrides (`sys_dictionary_override`)** to tailor an inherited column's default value, mandatory flag, read-only state, or reference qualifier for one child table without affecting sibling tables.
- Preserve platform-managed system fields (`sys_id`, `sys_mod_count`, `sys_class_name`) as read-only evidence and enforce `u_` or scoped prefixes on custom columns.
:::
