---
id: snowcsa-l-1.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.1]
lang: en
title: "Platform overview, capabilities, and the instance"
summary: "Explain what the ServiceNow platform provides, how applications and data sit inside an instance, and how an administrator tells instances apart during support work."
origin: ai-draft
sources:
  - url: https://learning.servicenow.com/lxp/en/certified-system-administrator-mainline-exam-blueprint?id=kb_article_view&sysparm_article=KB0011554
    title: "CSA Mainline Exam Blueprint KB0011554 (ServiceNow Learning)"
    checked: 2026-12-11
    expect: ["Certified System Administrator", "Mainline Exam Blueprint"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/capabilities-bundle-landingpage.html
    title: "Extend ServiceNow AI Platform capabilities (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Extend the ServiceNow AI Platform with additional applications and features", "Manage the Configuration Management Database (CMDB)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Service Desk Onboarding Ticket
A new administrator joins the service desk and opens three browser tabs: development, test, and production. All three show the same menus and similar seeded records at first glance. The team lead asks for an environment guide that explains what an instance is, how platform services differ from applications and tables, and why a fix must never be typed into all three tabs by hand.
:::

## How an instance isolates data and configuration

An instance is a single ServiceNow deployment with its own database, tables, user accounts, and configuration. Development, test, and production are separate instances that share the same platform code base but hold independent data and configuration changes. A record created in development never appears automatically in production.

Because the screens look nearly identical, confirming the browser host name is the first step in every support ticket. When a caller reports that an incident form is broken in production only, checking the URL prevents you from investigating or editing the wrong environment. Record the exact instance host name in your ticket work notes so any colleague who picks up the ticket verifies the same system.

## Platform layer, applications, and system identifiers

ServiceNow organizes capabilities in distinct layers. Understanding where a requirement belongs prevents duplicate custom tables and upgrade headaches.

### Shared platform services vs delivered applications

The base platform supplies shared services used everywhere: tables, lists, forms, users, groups, roles, notifications, access controls, and search. Applications built on top of those services add domain capabilities such as Incident Management, Change Management, Knowledge Management, Service Catalog, and the Configuration Management Database (CMDB). Activating an application installs its tables, navigation menus, and security roles, and some applications require prerequisite plugins to be active first.

Before designing a custom table for a stakeholder request, check what a delivered application already provides. Extending or configuring a delivered application keeps reporting, security, and upgrades aligned with the platform.

### Core platform mechanics and `sys_id` identity

Every record in every ServiceNow table carries a globally unique 32-character hexadecimal `sys_id`. Even when two groups temporarily share a human-readable display name or an incident number changes prefix during a merger, references, update sets, and REST integrations track the underlying `sys_id` rather than the display label. When configuring lists, notifications, or Access Control Lists (ACLs), understanding whether a step evaluates table identity (`incident.write`), record scope, or field level (`incident.priority`) keeps permissions predictable across upgrades.

Administrators also separate **data** from **configuration** before touching any instance. Configuration records (forms, UI policies, business rules, system properties, and ACLs) belong inside an Update Set captured in Development. Operational data records (incidents, users, CMDB configuration items, and knowledge articles) are generally excluded from Update Sets and move either through import sets, XML export/import when strictly controlled, or full instance cloning downward from Production.

### Tables, records, and why `sys_id` matters

All operational data lives in tables. Incident records sit in the `incident` table, and user accounts sit in `sys_user`. Each row is a record with fields such as Short description, State, and Assignment group.

Every record carries system-maintained fields including creation timestamps, update timestamps, and a globally unique 32-character `sys_id`. Humans read and speak the display number (such as `INC0012345`), while URLs, REST APIs, and server-side scripts identify the exact row by `sys_id`.

:::predict Before moving on: what breaks if a script looks up a record by display number instead of sys_id?
Display numbers can be renumbered, prefixed differently across tables, or duplicated after an import, and direct platform URLs and reference fields resolve records by `sys_id`. Always pass `sys_id` in API calls, URLs, and reference fields, and keep the display number for human communication.
:::

## Three-instance promotion flow and cloning direction

Watch how configuration moves **upward** from Development to Test to Production via **Update Sets**, while **Cloning** copies realistic data **downward** from Production into sub-production instances (overwriting uncommitted work unless preserved):

```oca-walkthrough
{
  "id": "snowcsa-l-1-1-promotion-flow",
  "mode": "flow",
  "title": "ServiceNow Three-Instance Architecture: Update Set Promotion vs Sub-Prod Cloning",
  "caption": "How separate databases isolate DEV, TEST, and PROD, how Update Sets promote configuration upward with preserved sys_id records, and how Cloning refreshes data downward.",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Platform documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "dev", "label": "DEV Instance", "sub": "dev12345 | Build in Update Set" },
    { "id": "test", "label": "TEST Instance", "sub": "test12345 | Preview & Role UAT" },
    { "id": "prod", "label": "PROD Instance", "sub": "prod12345 | Live Change Window" },
    { "id": "clone", "label": "Clone Downward", "sub": "PROD -> TEST/DEV (Overwrites!)" }
  ],
  "edges": [
    { "from": "dev", "to": "test" },
    { "from": "test", "to": "prod" },
    { "from": "prod", "to": "clone" },
    { "from": "clone", "to": "dev" }
  ],
  "steps": [
    {
      "active": ["dev"],
      "label": "Step 1: Verify URL host name and build in DEV inside an Update Set",
      "note": "Each instance has its own isolated database. Confirm dev12345.service-now.com in the browser bar and capture all form, rule, and table changes inside a named Update Set."
    },
    {
      "active": ["dev", "test"],
      "label": "Step 2: Retrieve, Preview, and Commit in TEST",
      "note": "Mark the Update Set Complete, retrieve it into test12345, run Preview to resolve collisions, Commit, and validate behavior by impersonating non-admin roles."
    },
    {
      "active": ["test", "prod"],
      "label": "Step 3: Promote the exact tested Update Set to PROD",
      "note": "Never hand-type changes across environments (which creates mismatched sys_id values and drift). Commit the verified Update Set into PROD inside an approved change window."
    },
    {
      "active": ["prod", "clone", "dev"],
      "label": "Step 4: Cloning refreshes PROD data downward (export active work first)",
      "note": "Cloning copies production data and configuration down to TEST or DEV before upgrades, overwriting target records. Back up or export any in-progress DEV Update Sets beforehand."
    }
  ]
}
```

## Proving instance isolation with a read-only script

You can verify that two instances hold separate data without modifying any record by counting active incidents in a read-only background script on development and comparing the count against test:

```javascript
var gr = new GlideRecord('incident');
gr.addQuery('active', true);
gr.query();
gs.info('Active incidents on this instance: ' + gr.getRowCount());
```

Because `GlideRecord` queries only the database belonging to the current instance, running the exact same script on development and production returns completely different row counts. Notice that `getRowCount()` reports the rows matched by the active filter after `query()` executes.

| Architectural layer | Concrete examples | Where changes belong |
|---|---|---|
| Base platform | Tables, lists, forms, roles, ACLs, notifications | Global capabilities shared across every application |
| Delivered application | Incident Management, Change, Knowledge, CMDB | Activated module with its own tables, menus, and roles |
| Instance data | Incident rows, user records, CIs | Records scoped strictly to one instance database |
| Environment lifecycle | Development, test, production | Build low, verify in test, promote by update set |

## Promotion lifecycle and cloning behavior

The standard three-instance pipeline separates building, testing, and live operations:

1. **Development**: administrators create or modify forms, business rules, and workflows inside an update set.
2. **Test**: the team previews and commits the update set against production-like data and validates behavior under non-admin roles.
3. **Production**: only approved, tested update sets are committed during an authorized change window.

Cloning copies a snapshot from production down into a lower environment (such as test or development) to refresh realistic data before upgrade testing. Cloning overwrites data in the target instance, so any uncommitted work sitting only in the target environment is lost unless preserved or exported first.

### Failure modes and exam-option differentiation

Three promotion traps show up repeatedly on CSA scenarios:

- **Editing directly in Production**: bypassing DEV and TEST skips preview collision detection and makes rollback slow during an outage. Even a small UI Policy change belongs in a DEV Update Set.
- **Confusing Update Sets with Cloning**: an Update Set promotes **configuration forward** (DEV -> TEST -> PROD), whereas Cloning copies an **entire database snapshot downward** (PROD -> TEST/DEV) and wipes unexported work in the target unless excluded or preserved.
- **Testing only as `admin`**: an administrator bypasses many role checks and sees extra modules. A change is not verified until an impersonated non-admin user in TEST confirms the form, list, and ACL behavior end to end.

```oca-lab
{
  "id": "snowcsa-l-1-1-env-policy",
  "type": "policy",
  "title": "Environment change-control guardrails",
  "prompt": "Toggle the rules below to enforce safe three-instance promotion: allow building in development, allow preview/commit in test, and block direct unapproved edits in production.",
  "trademark": "Illustrative governance exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with ServiceNow, Inc.",
  "rules": [
    { "id": "R1-dev-build", "effect": "ALLOW", "subject": "admin", "action": "edit_config", "resource": "dev_instance", "enabled": true },
    { "id": "R2-test-promote", "effect": "ALLOW", "subject": "admin", "action": "commit_update_set", "resource": "test_instance", "enabled": true },
    { "id": "R3-prod-direct", "effect": "ALLOW", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "enabled": true },
    { "id": "R4-prod-block", "effect": "DENY", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "enabled": false }
  ],
  "requests": [
    { "label": "Build form change in DEV", "subject": "admin", "action": "edit_config", "resource": "dev_instance", "expect": "ALLOW", "explain": "Configuration work starts in development." },
    { "label": "Promote update set to TEST", "subject": "admin", "action": "commit_update_set", "resource": "test_instance", "expect": "ALLOW", "explain": "Test verifies packaged changes before production." },
    { "label": "Hand-edit form directly in PROD", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "expect": "DENY", "explain": "Enable R4-prod-block (or disable R3-prod-direct): explicit deny blocks direct production edits." }
  ]
}
```

:::warning Operational mistakes that cause environment drift
- **Assuming open browser tabs share records**: each instance has its own database. Always verify the host name before acting.
- **Retyping the same fix across dev, test, and prod**: manual copies drift silently and create distinct `sys_id` values across environments. Promote through update sets instead.
- **Passing display numbers where `sys_id` is required**: integrations and direct links fail or match the wrong row when given `INC0012345` instead of its `sys_id`.
- **Cloning over active development work**: cloning production down to a lower instance overwrites target records; back up or export in-progress update sets first.
- **Creating custom tables for delivered features**: verify whether Incident, Catalog, or CMDB already provides the table before building a custom one.
:::

:::exam-lens What CSA objective snc-1.1 tests
- Define an instance and explain why data and configuration stay isolated between development, test, and production.
- Classify capabilities accurately across base platform services, delivered applications, and instance data.
- Distinguish human-readable record numbers (`INC0012345`) from system `sys_id` identifiers used in URLs, scripts, and APIs.
- Select the right environment and promotion mechanism (build in dev, verify in test, promote via update set; understand cloning impact).
:::
