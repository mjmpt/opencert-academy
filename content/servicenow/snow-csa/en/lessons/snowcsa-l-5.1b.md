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

ServiceNow connects records across tables through four primary structural mechanisms: **table extension**, **reference fields**, **Glide lists**, and **many-to-many (M2M) tables**, supplemented by read-only **Database Views** (`sys_db_view`) when reporting requires cross-table joins. Selecting the exact pattern before creating a single table prevents reporting dead ends, redundant fields, and orphaned records during later releases.

| Mechanism | Cardinality | How it is stored | Best fit | Built-in platform example |
|---|---|---|---|---|
| **Table Extension** | Parent to Child ("is-a") | Child table links to parent and inherits all parent columns and business logic | New work type or asset class needing shared parent queues and fields | `incident`, `problem`, and `change_request` extend `task`; `cmdb_ci_server` extends `cmdb_ci` |
| **Reference Field** | Many-to-One (N:1) | Single 32-char `sys_id` stored on the child/pointing record | Many records point to one parent record; enables dot-walking and related lists | `incident.caller_id` points to `sys_user` |
| **Glide List** | One-to-Many (small set) | Comma-separated list of `sys_id` values in one column | Lightweight multi-select when you do not need attributes on the link itself | `incident.watch_list` selects multiple `sys_user` records |
| **Many-to-Many (M2M) Table** | Many-to-Many (M:N) | Dedicated junction table (`sys_m2m`) storing one row per pair of parent `sys_id` keys | Bi-directional related lists, accurate counts from either side, or extra link metadata | `task_ci` linking `task` records to affected `cmdb_ci` records |

Before deciding among these patterns, inspect the **Schema Map** from **System Definition > Tables** on the candidate tables. The Schema Map shows which existing Reference links, child extensions, and M2M tables already connect `task`, `incident`, and `cmdb_ci` so you never build a custom relationship where ServiceNow already ships one out of the box.

## Table extension: inheritance across `task` and `cmdb_ci`

You can extend only tables whose **Extensible** checkbox is selected on their `sys_db_object` definition (for example `task` or `cmdb_ci`). When you create a child table by extending an extensible parent table, ServiceNow links the new table to the parent and grants the child every parent column, system field, ACL inheritance behavior, UI action, SLA engine support, and parent-level business rule.

- **Task family**: `incident`, `problem`, `change_request`, and `sc_req_item` all extend `task`. Because they share `task`, a service desk supervisor can open **My Groups Work** on `task` and manage mixed ticket queues in one list, while `sys_class_name` identifies each row's exact child table. All `task` extensions automatically inherit Assignment Rules, Approvals, Activity Stream work notes, and Task SLAs without re-engineering any workflow engine.
- **CMDB family**: `cmdb_ci_computer`, `cmdb_ci_linux_server`, `cmdb_ci_appl`, and `cmdb_ci_database` extend the `cmdb_ci` hierarchy so every Configuration Item shares core ownership, support group, and lifecycle attributes while keeping class-specific attributes (such as CPU count, kernel version, or database port) strictly on the subclass where they apply.

For the Facilities Work Order request, **extending `task`** delivers assignment routing, priority matrices, SLAs, work notes, and unified queues on day one, leaving only the two building-specific columns (`u_building_wing` and `u_badge_escort_required`, or scoped prefixes in a scoped app) to define on the child table itself. By contrast, creating a completely standalone table with no parent would force you to rebuild assignment, state tracking, and SLA linkage manually, while also triggering custom-table licensing considerations unnecessarily if an out-of-box extensible process already exists.

The illustrative server snippet below shows how querying a parent table (`task`) retrieves child rows while `sys_class_name` reveals the concrete child table:

```javascript
// Verify which child class owns a record queried through the parent table
var t = new GlideRecord('task');
t.addQuery('number', 'INC0010001');
t.query();
if (t.next()) {
  gs.info('Parent query returned concrete class: ' + t.getValue('sys_class_name'));
}
```

Note that child tables can also refine inherited column behavior safely using **Dictionary Overrides** (`sys_dictionary_override`). For example, if Facilities Work Orders require `assigned_to` mandatory on closure while Incidents do not, override that dictionary attribute specifically on the Facilities table rather than editing the shared `task` parent.

## Reference fields versus Glide lists versus M2M tables

- **Reference fields (N:1)** are the everyday relational backbone when one record points to a single parent target record. Because the column stores a `sys_id`, ServiceNow automatically generates an **inbound Related List** on the referenced parent form (for example, pointing `incident.caller_id` to `sys_user` automatically lets you add the *Incidents by Caller* Related List on User forms without creating any junction table). Reference fields also power **dot-walking** across server scripts, condition builders, form layouts, list columns, and notifications (such as `caller_id.manager.email` or `cmdb_ci.support_group.manager`). Always pair Reference fields with an appropriate **Reference Qualifier** (**Simple**, **Dynamic** such as *Is one of my groups*, or **Advanced** encoded query) so users pick only valid active records.
- **Glide lists** let users select multiple records directly inside a single compact field (such as `watch_list` or `work_notes_list` on `task`). They work nicely for small notification sets where you simply store recipients, because comma-separated `sys_id` values render in one form slot. However, storing multiple keys inside one flat string column means you cannot add relationship attributes (such as *Primary Root Cause* vs *Secondary Symptom*), cannot easily group or count cleanly per linked record in standard reports, and do not get symmetric out-of-box related lists on the target table.
- **Many-to-many (M2M) tables (`sys_m2m`)** create a dedicated junction table storing one row per pair of linked `sys_id` keys via **System Definition > Many to Many Definitions** (or via existing platform M2M tables such as `task_ci` Affected CIs and `sys_user_grmember` Group Membership). Both sides display clean **Related Lists**, analysts can group and count accurately from either direction (for example, *Incidents per Server* or *Servers per Incident*), and administrators can add extra columns directly onto the junction table itself. For the major incident requirement linking dozens of affected CIs with bidirectional visibility, the built-in **`task_ci`** M2M pattern is the exact right architecture.

### When read-only Database Views solve reporting without schema edits

When stakeholders simply need a cross-table report joining columns from two related tables (for instance joining `incident` and `task_sla` via `incident_sla` to compare caller department against SLA breach percentage), do not duplicate columns across tables or invent redundant M2M tables. Use a **Database View (`sys_db_view`)**, defining table aliases, a `Where clause` join expression (matching `sys_id` or a Reference column), and optional **Left join** settings. Remember the CSA exam rule: **Database Views are strictly read-only virtual joins** for lists and reports; users cannot edit or save records through a Database View.

:::warning Parent queries only see parent columns
Querying the parent `task` table returns records from all child tables (`incident`, `problem`, `change_request`), but a report or filter built directly on `task` can only reference columns defined on `task` unless you enable extended-table field selection (`glide.ui.list.allow_extended_fields`) or query the specific child table directly. Also remember that custom M2M junction rows can become orphaned if parent deletion cleanup or cascading delete rules are ignored, and remember that client-side scripts cannot dot-walk across Reference fields synchronously the way server-side Business Rules can without triggering `GlideAjax` or `g_form.getReference()` callbacks.
:::

:::predict Predict the design choice: a product owner asks to store multiple affected servers inside a single Glide list column on `incident` so the CMDB team can run monthly reports counting how many P1 incidents hit each Linux server. Should you approve the Glide list or recommend a Many-to-Many table?
**Recommend a Many-to-Many table (or use the existing `task_ci` Affected CIs M2M table).** Glide lists store comma-separated `sys_id` values in one field, which makes bi-directional related lists and accurate per-CI incident counts clumsy. An M2M table stores one row per Incident-to-CI pair, giving both forms a native related list and clean aggregate reporting.
:::

:::exam-lens CSA Relationship Design checkpoints
- Extend `task` or `cmdb_ci` (when **Extensible** is checked on `sys_db_object`) whenever a new record type genuinely shares parent fields, queues, SLAs, and lifecycle logic ("is-a" inheritance).
- Use **Reference fields** (with **Reference Qualifiers**) for N:1 links that need dot-walking, inbound related lists, and referential integrity; never store related names as free text.
- Use **Glide lists** for lightweight multi-select lists without per-link reporting requirements; use **M2M tables (`sys_m2m` / `task_ci`)** when both sides need related lists, accurate counts, or link-level metadata.
- Remember **Database Views (`sys_db_view`)** exist for read-only reporting joins across tables without altering the underlying schema.
:::
