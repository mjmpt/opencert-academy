---
id: sfadmin-l-2.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: en
title: Objects and fields in Object Manager
summary: "Create custom objects and fields with correct types, labels, and help text so data lands cleanly the first time."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Build ticket: modeling custom Warranty records in Object Manager
The service operations team tracks hardware warranties in a spreadsheet because standard Cases only capture individual incidents, not the underlying coverage term, serial number, or product tier. You are asked to create a custom `Warranty__c` object in Object Manager, pick the right field data types (including an External ID for ERP sync and a global picklist for status), configure field-level security deliberately, and avoid adding fields that duplicate standard Account or Product data.
:::

## Standard objects versus custom objects

Salesforce provides **standard objects** such as `Account`, `Contact`, `Lead`, `Opportunity`, `Case`, `Campaign`, and `Product2` out of the box. Standard objects come pre-wired with Salesforce features such as Lead Conversion, Opportunity Stages, Case Assignment Rules, and Campaigns. Always use a standard object when your business process matches its core purpose; extending it with custom fields preserves all native automation and reporting.

Create a **custom object** (ending in `__c` in the API, such as `Warranty__c`) when your data represents a distinct business entity with its own lifecycle, owner, record count, or sharing requirement. In the brief, a single Account may hold dozens of separate hardware warranties, each expiring on a different date and linked to different Cases. Storing those fields on Account would overwrite old warranties or clutter the page with `Warranty_1__c`, `Warranty_2__c` anti-patterns.

When creating a custom object in Object Manager, make four deliberate configuration choices up front:

- **Record Name data type**: choose **Text** (for human-readable titles users type) or **Auto Number** (for guaranteed sequential IDs like `WRN-{0000}`).
- **Allow Reports**: check this so users can build reports and dashboards on the new object.
- **Allow Activities**: check this if users need Tasks, Events, and Email logs attached to warranties.
- **Allow Search**: check this so warranties appear in Global Search results (otherwise users will report missing data).

Also decide whether to create a **Custom Tab** immediately so users can access the object from an app navigation bar, and decide the object's initial **Organization-Wide Default** sharing model (typically `Private` or `Controlled by Parent` until business rules justify opening access).

## Choose field data types carefully before data arrives

Picking the wrong data type forces painful migrations later. While some field type conversions are allowed in Salesforce (for example, Text to Text Area), others risk data loss or are completely blocked once referenced by Apex, Flows, or Integrations.

| Field requirement | Recommended data type | Key admin consideration |
|---|---|---|
| Unique ERP warranty key for upsert | `Text` marked **External ID** + **Unique** | Enables Data Loader upsert without knowing Salesforce 18-char IDs |
| Standardized status list shared across objects | `Picklist` backed by **Global Value Set** | Single update keeps Warranty, Asset, and Case statuses aligned |
| Coverage term linked to product category | **Dependent Picklist** (controlling + dependent) | Guides agents to valid combinations without complex validation rules |
| Calculated days remaining until expiration | `Formula (Number)` | Read-only, always fresh, consumes zero storage, cannot trigger Flows directly |
| Currency amount for replacement value | `Currency` | Respects org/record currency formatting and multi-currency conversion |
| Long troubleshooting history notes | `Long Text Area` | Cannot be filtered in reports or referenced in most formula fields |

Avoid creating `Text` fields for structured dates, numbers, or enumerated choices. Typing `"Jan 5"`, `"01/05/26"`, or `"Active "` breaks sorting, range filters, and automation conditions.

## Understand Field-Level Security, Requiredness, and Page Layouts

Salesforce enforces field access and requiredness at multiple independent layers. Confusing them causes classic "I hid the field on the Page Layout, why can users still edit it via API?" tickets.

- **Page Layout Required**: enforces a value **only** when a user saves through that specific classic Page Layout (not via API, Data Loader, Flows, or another layout).
- **Universally Required** (checkbox on the field definition itself): enforced across **every** entry path including API, Data Loader, Apex, and Flows. Use this only for data that must truly exist on every single record forever.
- **Field-Level Security (FLS)**: set on Profiles and Permission Sets, controls whether a user can **Read** or **Edit** the field **everywhere** (UI, List Views, Reports, API, Search). Hiding a field on a Page Layout only removes it from that screen; it is **not** security.

## Track field history and plan Schema Builder reviews

Enable **Field History Tracking** on up to 20 high-value fields per object (such as `Status__c`, `Expiration_Date__c`, or `Coverage_Tier__c`) so auditors can inspect who changed a field, when, and the old versus new values. Note that Field History tracks changes from the moment you enable it forward, never retroactively.

Use **Schema Builder** (Setup > Objects and Fields > Schema Builder) to visualize relationships across Account, Warranty, Product, and Case during design reviews. Note one practical quirk: fields created directly inside Schema Builder do **not** prompt you for Page Layout placement or FLS automatically, so remember to verify both afterward in Object Manager.

:::warning Deleting a custom field sends it to the Recycle Bin for 15 days
Deleting a field from Object Manager moves it to **Deleted Fields** for 15 days before permanent purge (and blocks deletion if referenced by formulas, Flows, or Apex). Even more importantly, never hard-delete fields in production without first exporting backups and checking **Where is this used?** in Object Manager.
:::

:::predict An admin removes the `Internal_Cost__c` field from the Support Agent **Page Layout** to hide vendor pricing from support reps. A rep opens a Salesforce report and still adds `Internal_Cost__c` as a column. Why?
Page Layouts control visual screen placement only, not security. To prevent support reps from reading `Internal_Cost__c` in reports, list views, search, and API queries, the admin must remove **Read** access via **Field-Level Security (FLS)** on their Profile or Permission Sets.
:::

## Validate custom object readiness in a sandbox

Before packaging `Warranty__c` in a Change Set, confirm: the API name matches team conventions, the **Global Value Set** is included in the Change Set alongside the field, FLS is granted via a dedicated Permission Set rather than cloning Profiles, **Allow Search** and **Allow Reports** are checked, and **Where is this used?** is clean on any deprecated fields. Test creating a record as a standard user and verify the record appears in Global Search and a basic custom report.

## Manage picklists, Record Types, and dependency hygiene

When adding new values to an existing Picklist field that is already used across multiple **Record Types**, remember that Salesforce prompts you to choose **which Record Types** should receive the new value. Forgetting to check a Record Type leaves those users opening a ticket asking why the new option is missing from their dropdown.

Likewise, when configuring **Dependent Picklists**, keep the controlling field cleanly modeled and audit matrix mappings whenever you add or deactivate a value. Always **deactivate** obsolete picklist values rather than deleting them so historical records keep their reported values intact, or use **Replace** in Setup to map deprecated values cleanly onto an approved active value across all existing records in one pass.

Before creating any new custom field in production, ask three governance questions: does a standard field already exist for this purpose, will the field need to be indexed or used in Data Loader upserts (External ID), and which Permission Sets will receive `Read` and `Edit` FLS? Answering those three questions up front keeps Object Manager tidy for years.

:::exam-lens Know FLS vs Page Layouts and External IDs
Expect exam questions distinguishing **Page Layout** (UI convenience) from **FLS** (true security across UI, reports, and API). Remember that **External ID** fields power upserts and accelerate indexed queries, **Global Value Sets** share picklist values across objects, and **Schema Builder** skips automatic FLS/layout prompts when creating fields.
:::
