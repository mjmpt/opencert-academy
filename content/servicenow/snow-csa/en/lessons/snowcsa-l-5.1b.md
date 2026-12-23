---
id: snowcsa-l-5.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.1]
lang: en
title: "Relationships: extension, references, and many to many"
summary: "Choose between table extension, reference fields, glide lists, and many to many tables, and explain each with the task and CI families."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-extension-and-classes.html
    title: "Table extension and classes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Links the new table to the extending table"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture request: IT Operations needs two new data structures in the same release. First, a "Facilities Work Order" record that requires standard assignment group, priority, SLA, and activity stream behaviour plus two building-specific fields. Second, a way to link one major incident to dozens of affected configuration items while letting CMDB owners see all incidents impacting any given server. Your task is to pick the exact ServiceNow relationship mechanism for each requirement before a single table is created.
:::

## Comparing the four ServiceNow table relationship patterns

ServiceNow links tables through four core mechanisms: **table extension**, **reference fields**, **Glide lists**, and **many-to-many (M2M) tables** (plus read-only **Database Views** for reporting joins). Picking the right one up front prevents reporting dead ends and duplicate tables.

| Mechanism | Cardinality | How it is stored | Best fit | Built-in platform example |
|---|---|---|---|---|
| **Table Extension** | Parent to Child ("is-a") | Child table links to parent and inherits all parent columns and business logic | New work type or asset class needing shared parent queues and fields | `incident`, `problem`, and `change_request` extend `task`; `cmdb_ci_server` extends `cmdb_ci` |
| **Reference Field** | Many-to-One (N:1) | Single 32-char `sys_id` stored on the child/pointing record | Many records point to one parent record; enables dot-walking and related lists | `incident.caller_id` points to `sys_user` |
| **Glide List** | One-to-Many (small set) | Comma-separated list of `sys_id` values in one column | Lightweight multi-select when you do not need attributes on the link itself | `incident.watch_list` selects multiple `sys_user` records |
| **Many-to-Many (M2M) Table** | Many-to-Many (M:N) | Dedicated junction table (`sys_m2m`) storing one row per pair of parent `sys_id` keys | Bi-directional related lists, accurate counts from either side, or extra link metadata | `task_ci` linking `task` records to affected `cmdb_ci` records |

## Table extension: inheritance across `task` and `cmdb_ci`

When you create a child table by extending a parent table (marked **Extensible**), ServiceNow links the new table to the parent and copies down access to every parent column, system field, and parent-level business rule or workflow capability.

- **Task family**: `incident`, `problem`, `change_request`, and `sc_req_item` all extend `task`. Because they share `task`, a manager can open **My Groups Work** on `task` and see mixed work types in one queue, with `sys_class_name` identifying each row's exact child table.
- **CMDB family**: `cmdb_ci_computer`, `cmdb_ci_linux_server`, `cmdb_ci_appl`, and `cmdb_ci_database` extend the `cmdb_ci` hierarchy so every CI shares core ownership and lifecycle attributes while storing class-specific properties (such as RAM or database version) only where they apply.

For the Facilities Work Order request, **extending `task`** delivers assignment, SLAs, work notes, and shared queues immediately, leaving only the two building-specific columns to define on the child table.

```javascript
// Verify which child class owns a record queried through the parent table
var t = new GlideRecord('task');
t.addQuery('number', 'INC0010001');
t.query();
if (t.next()) {
  gs.info('Parent query returned concrete class: ' + t.getValue('sys_class_name'));
}
```

## Reference fields versus Glide lists versus M2M tables

- **Reference fields** are the daily workhorse when one record relates to a single target record. Because the column holds a `sys_id`, you gain automatic **related lists** on the target form (for example, all incidents on a User's form) and **dot-walking** across tables. Add a **Reference Qualifier** when users should only pick records matching a condition (such as active users in a specific company).
- **Glide lists** let users select multiple records directly inside a single field (such as `watch_list`). They are convenient for small sets, but storing comma-separated keys inside one string makes complex grouping, counting, and per-link status tracking awkward in reports.
- **Many-to-many tables** store each link as its own row referencing both tables. Both tables display the other side in a **Related List**, analysts can report and count cleanly from either direction, and you can even track attributes about the relationship itself. For linking incidents to many affected CIs, an **M2M table** (like the platform's built-in `task_ci` Affected CIs table) is the right model.

:::warning Parent queries only see parent columns
Querying the parent `task` table returns records from all child tables (`incident`, `problem`, `change_request`), but a report or filter built directly on `task` can only reference columns defined on `task` unless you enable extended-table field selection or query the specific child table directly. Also remember that M2M junction rows can become orphaned if parent deletion cleanup is ignored.
:::

:::predict Predict the design choice: a product owner asks to store multiple affected servers inside a single Glide list column on `incident` so the CMDB team can run monthly reports counting how many P1 incidents hit each Linux server. Should you approve the Glide list or recommend a Many-to-Many table?
**Recommend a Many-to-Many table (or use the existing `task_ci` Affected CIs M2M table).** Glide lists store comma-separated `sys_id` values in one field, which makes bi-directional related lists and accurate per-CI incident counts clumsy. An M2M table stores one row per Incident-to-CI pair, giving both forms a native related list and clean aggregate reporting.
:::

:::exam-lens CSA Relationship Design checkpoints
- Extend `task` or `cmdb_ci` whenever a new record type genuinely shares parent fields, queues, and lifecycle logic ("is-a" inheritance).
- Use **Reference fields** for N:1 links that need dot-walking and referential integrity; never store related names as free text.
- Use **Glide lists** for lightweight multi-select lists without per-link reporting requirements; use **M2M tables** when both sides need related lists and accurate counts.
- Remember **Database Views** exist for read-only reporting joins across tables without altering the underlying schema.
:::
