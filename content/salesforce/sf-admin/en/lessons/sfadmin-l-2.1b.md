---
id: sfadmin-l-2.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: en
title: Relationships, rollups, and junction objects
summary: "Choose lookup, master detail, and hierarchy relationships correctly and use rollup summaries without breaking sharing."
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

:::brief Data-modeling ticket: tracking certifications earned by many employees
An HR operations team wants to track which employees hold which technical certifications, including the issue date, expiration date, and renewal status for each earned credential. One employee can hold multiple certifications, and one certification can be held by hundreds of employees. Creating five lookup fields (`Cert_1__c` through `Cert_5__c`) fails as soon as someone earns a sixth certification and breaks reporting. You need to pick the right relationship types, build a **junction object**, and decide where roll-up summary fields belong.
:::

## Lookup versus Master-Detail relationships

Salesforce provides two core relationship field types for connecting records across objects: **Lookup** and **Master-Detail**. Every architectural consequence (sharing inheritance, cascade deletion, ownership, and roll-up summaries) flows directly from this choice.

| Capability | Lookup Relationship | Master-Detail Relationship |
|---|---|---|
| **Required on child?** | Optional by default (can be left blank) | **Always required** (child cannot exist without parent) |
| **Child Owner field** | Has its own `OwnerId` | **No Owner field** (inherits sharing/security from parent) |
| **Delete behavior** | Clears lookup, restricts delete, or cascades (optional) | **Cascade delete** (deleting parent deletes all children) |
| **Roll-Up Summary fields** | Not available natively (requires Flow or Apex) | **Supported natively** (`COUNT`, `SUM`, `MIN`, `MAX`) on master |
| **Reparenting allowed?** | Yes | Only if **Allow reparenting** is checked on the field |
| **OWD sharing** | Independent child OWD | **Controlled by Parent** (follows master record access) |

Choose **Lookup** when the two records are loosely coupled and the child has its own independent lifecycle and sharing requirements (for example, linking an optional `Partner_Account__c` on an Opportunity). Choose **Master-Detail** when the child cannot meaningfully exist without its parent, should always share the parent's access control, and benefits from native roll-up summaries (for example, `Invoice_Line__c` under `Invoice__c`).

Note one practical constraint when converting an existing Lookup field to Master-Detail: **every existing child record must already have the Lookup populated**. If even one child record holds a blank lookup value, Salesforce blocks the conversion until you backfill the missing parent reference.

## Build many-to-many models with a Junction Object

Whenever business requirements state "many A can relate to many B" (like Employees and Certifications, or Opportunities and Products), build a **junction object** holding **two Master-Detail relationships**, one to each parent object.

In the brief's scenario, create a custom object `Employee_Certification__c` containing:

- **Primary Master-Detail** to `Employee__c` (controls the junction record's primary sharing, look-and-feel, and ownership).
- **Secondary Master-Detail** to `Certification__c`.
- Custom fields for the relationship itself: `Earned_Date__c`, `Expiration_Date__c`, and `Status__c`.

```oca-walkthrough
{
  "id": "sfadmin-l-2-1b-relationship-model",
  "mode": "flow",
  "platform": "Salesforce Object Manager",
  "title": "Many-to-many junction object and roll-up summary flow",
  "caption": "How Employee_Certification__c connects Employee__c and Certification__c using two Master-Detail relationships.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Object Manager are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "emp", "label": "Employee__c", "sub": "Primary Master"},
    {"id": "junc", "label": "Employee_Certification__c", "sub": "Junction (2 Master-Detail)"},
    {"id": "cert", "label": "Certification__c", "sub": "Secondary Master"},
    {"id": "rollup", "label": "Roll-Up Summary", "sub": "COUNT / SUM / MIN / MAX"}
  ],
  "steps": [
    {"label": "1. Primary Master", "note": "The first Master-Detail created on the junction object defines its primary look-and-feel and sharing control.", "activeNodes": ["emp"]},
    {"label": "2. Create Junction", "note": "Employee_Certification__c stores attributes unique to each pairing: Earned Date, Expiration Date, and Status.", "activeNodes": ["junc"]},
    {"label": "3. Secondary Master", "note": "Adding the second Master-Detail to Certification__c completes the many-to-many model.", "activeNodes": ["cert"]},
    {"label": "4. Native Roll-Up", "note": "Both parent objects can now calculate native Roll-Up Summary fields, such as Active Cert Count on Employee__c.", "activeNodes": ["rollup"]}
  ]
}
```

Deleting an `Employee__c` deletes their earned junction records without deleting the `Certification__c` catalog definition. Likewise, retiring a `Certification__c` deletes its junction rows without harming any `Employee__c` records. And **both** parent objects can now host native Roll-Up Summary fields counting active certifications or finding the soonest expiration date.

## Master Roll-Up Summary rules and limits

A **Roll-Up Summary** field lives exclusively on the **master** side of a Master-Detail relationship (plus a few standard parent-child pairs like Account to Opportunity and Opportunity to Opportunity Product). It supports four aggregate functions:

- `COUNT`: total number of detail records (optionally filtered).
- `SUM`: adds values of a currency, number, or percent field on detail records.
- `MIN`: lowest number, currency, percent, date, or date/time value.
- `MAX`: highest number, currency, percent, date, or date/time value.

Pay attention to two common exam traps with Roll-Up Summaries. First, you **cannot** filter a Roll-Up Summary using a cross-object formula field or a field referencing volatile functions like `TODAY()` or `NOW()`. Second, each object supports a maximum number of Roll-Up Summary fields (default 25; can be increased by Salesforce Support in certain cases), and an object can have at most **two Master-Detail relationships**.

## Self-relationships and hierarchical relationships

Two specialized relationship variations round out Object Manager:

- **Self-relationship**: a Lookup field pointing an object back to itself (for example, `Parent Account` on `Account`), enabling account hierarchies and regional rollup reporting.
- **Hierarchical relationship**: available **only on the User object** (for example, `Manager`), letting you link one User to another while preventing circular references directly inside Salesforce.

:::warning Reparenting must be enabled explicitly if records move
By default, once a Master-Detail detail record is saved, users cannot change which parent it belongs to. If business workflows occasionally move an `Employee_Certification__c` record or `Invoice_Line__c` to a corrected parent record, check **Allow reparenting** on the Master-Detail field definition during design.
:::

:::predict An admin needs a `Total_Warranty_Value__c` field on `Account` that sums `Replacement_Cost__c` across related `Warranty__c` records. Right now, `Warranty__c` links to `Account` via a **Lookup** relationship where 12 old records have a blank `Account__c`. Why can the admin not create the Roll-Up Summary yet?
Two reasons: native Roll-Up Summary fields require a **Master-Detail** relationship, and Salesforce refuses to convert a Lookup to Master-Detail until every existing `Warranty__c` record has a non-blank `Account__c` populated. Backfill the 12 blank records first, then convert the field type (or use a Record-Triggered Flow if the relationship must remain a Lookup).
:::

## Choose reporting and automation implications of relationship types

Data-modeling decisions made in Object Manager ripple directly into reporting and automation complexity months later. With a **Master-Detail** relationship (and a **Junction Object** carrying two Master-Detail fields), standard **Report Types** automatically support inner joins and clean grouping, and **Roll-Up Summary** fields run natively with zero Flow maintenance or governor-limit risk.

By contrast, when business requirements force a **Lookup** relationship (for example, because child records must have their own independent `OwnerId` and `Private` OWD sharing, or because the parent is optional), you lose native Roll-Up Summary fields. In those scenarios, teams build **Record-Triggered Flows** (on Create, Update, Delete, and Undelete where supported) to keep summary counts or totals synchronized on the parent record. Document those Flows clearly in Object Manager descriptions so future admins understand why a numeric field updates automatically and do not overwrite it with manual imports.

Finally, remember sharing inheritance inside **Junction Objects**: if a user has `Read Only` access to the primary master record and `Read/Write` access to the secondary master record, Salesforce evaluates the **Sharing Setting** on the Master-Detail field definition itself (`Read Only` vs `Read/Write`) to decide whether the user can edit or delete the junction record.

## Plan sandbox-to-production deployment of junction objects

When promoting a new **Junction Object** (`Employee_Certification__c`) from sandbox to production via an Outbound Change Set, include the custom object itself, **both** Master-Detail fields, every custom attribute field (`Earned_Date__c`, `Expiration_Date__c`, `Status__c`), any **Roll-Up Summary** fields added to `Employee__c` and `Certification__c`, the supporting **Permission Set** granting object CRUD and FLS, and any updated **Lightning Record Pages** displaying the new related lists. Running **Validate Only** in production confirms both parent objects exist and every formula or rollup compiles cleanly before your scheduled deployment window. After deploying, create one test junction record as a standard HR user to verify sharing inheritance, required parent lookups, and rollup recalculation end to end.

:::exam-lens Spot junction object and cascade-delete clues
Whenever a question describes a **many-to-many** requirement, look immediately for a **junction object** with **two Master-Detail relationships**. Remember that the **first** Master-Detail created becomes the primary master for sharing/look-and-feel, a child deletes automatically when either master is deleted, and native Roll-Up Summary fields require Master-Detail (or specific standard pairs like Opportunity and Opportunity Product).
:::
