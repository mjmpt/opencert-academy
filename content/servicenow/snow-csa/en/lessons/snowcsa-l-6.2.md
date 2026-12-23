---
id: snowcsa-l-6.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.2]
lang: en
title: "Move customizations safely with update sets"
summary: "Capture changes in a named update set, preview and test before committing, and recover cleanly from collisions and partial commits."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/application-development/system-update-sets/system-update-sets.html
    title: "System update sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["group of configuration changes that can be moved from one instance to another"]
  - url: https://www.servicenow.com/docs/r/xanadu/application-development/business-rules-classic/c_BusinessRules.html
    title: "Classic Business rules (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Release incident: two administrators modified the Incident form layout in DEV during the same sprint using two separate Update Sets. During promotion to TEST, the second Update Set showed a collision warning, an engineer clicked "Accept remote update" without comparing versions, and the first team's mandatory field vanished from the form. Your job is to follow the disciplined Update Set promotion lifecycle: capture cleanly, retrieve, preview every collision, commit, test, and recover via forward correction.
:::

## The Update Set promotion lifecycle

An **Update Set** (`sys_update_set`) is a group of tracked configuration changes captured in one instance (typically **DEV**) and moved to another instance (**TEST**, then **PROD**). Always work inside a clearly named, scoped Update Set rather than leaving changes in the `Default` set.

```oca-walkthrough
{
  "id": "snowcsa-l-6-2-updateset-flow",
  "mode": "flow",
  "title": "Update Set Promotion and Collision Resolution Lifecycle",
  "caption": "Moving tracked configuration changes safely from DEV through Retrieve, Preview, Commit, Post-Commit Test, and forward corrective recovery.",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Update Set documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "dev", "label": "1. Capture in DEV", "sub": "Named set (In Progress -> Complete)" },
    { "id": "ret", "label": "2. Retrieve on TEST", "sub": "Update Source / XML import" },
    { "id": "prev", "label": "3. Preview & Compare", "sub": "Resolve collisions (Skip vs Accept)" },
    { "id": "comm", "label": "4. Commit in Window", "sub": "Apply records to target" },
    { "id": "test", "label": "5. Post-Commit Test", "sub": "Verify form & logic behaviour" },
    { "id": "fix", "label": "6. Forward Fix", "sub": "New corrective set if defect found" }
  ],
  "edges": [
    { "from": "dev", "to": "ret" },
    { "from": "ret", "to": "prev" },
    { "from": "prev", "to": "comm" },
    { "from": "comm", "to": "test" },
    { "from": "test", "to": "fix" }
  ],
  "steps": [
    {
      "active": ["dev"],
      "label": "Capture cohesive changes in a named Update Set",
      "note": "Create one Update Set per feature or ticket (never develop in Default). When work and unit tests finish in DEV, change State from In Progress to Complete."
    },
    {
      "active": ["dev", "ret"],
      "label": "Retrieve completed sets into the target instance",
      "note": "On TEST, pull completed sets via Update Sources (Retrieve Completed Update Sets) or import exported XML. Retrieved sets sit safely in Loaded state without changing TEST yet."
    },
    {
      "active": ["ret", "prev"],
      "label": "Preview and resolve every collision deliberately",
      "note": "Preview compares incoming records against TEST. For every collision, inspect the diff before choosing Skip remote update or Accept remote update, or rebuild the merged layout in DEV."
    },
    {
      "active": ["prev", "comm", "test"],
      "label": "Commit in the change window and verify behaviour",
      "note": "Commit applies the resolved set. Immediately test both teams' workflows on TEST, because a clean commit can still expose runtime interaction bugs."
    },
    {
      "active": ["test", "fix"],
      "label": "Recover forward with a corrective Update Set",
      "note": "If a committed set overwrote needed work, rebuild the combined correct state in DEV and promote a new corrective Update Set rather than relying on fragile target-side backouts."
    }
  ]
}
```

## What Update Sets capture (and what they skip)

One of the most frequently tested CSA facts is the boundary between **configuration** (tracked) and **transactional data** (not tracked):

| Captured in Update Sets (`update_synch=true`) | NOT captured in Update Sets by default |
|---|---|
| Tables, Dictionary entries, Form & List layouts | Transactional records (`incident`, `problem`, `change_request`, `task`) |
| Business Rules, Client Scripts, UI Policies, Script Includes | Users (`sys_user`), Groups (`sys_user_group`), Group Memberships |
| ACLs, Roles, Notifications, Workflows, Flows, Reports | CMDB CIs (`cmdb_ci`), Knowledge Articles (`kb_knowledge`) |
| Service Catalog Items, Variables, Variable Sets | Scheduled job execution logs, Homepages (unless explicitly added) |

To move non-tracked records (such as reference data or specific test users/groups), use **Export/Import XML** or **Import Sets** alongside the release plan.

## Resolving collisions and handling recovery

- **Never blind-click Accept**: a Preview collision means the target instance already has a newer or different version of that exact record (for example, `sys_ui_section` for the Incident form). Open **Compare with Local** to read both versions. When two teams modified the same form independently, neither `Accept` nor `Skip` preserves both changes; rebuild the combined form in DEV and promote a fresh merged Update Set.
- **Avoid reopening Complete sets**: once an Update Set is marked **Complete** and retrieved downstream, do not switch it back to **In Progress** to add fixes. Create a new named Update Set (or group related sets using **Update Set Batching** with a Parent Update Set) so release history stays clean and deterministic.
- **Forward recovery beats emergency backout**: while a Back Out button exists for certain record types, committed schema or multi-dependency changes rarely undo cleanly on a live target. Treat recovery as a **forward corrective Update Set** built in DEV and promoted through the exact same Preview -> Commit -> Test pipeline.

:::warning Never develop inside the Default Update Set
The `Default` Update Set is a system catch-all that cannot be safely promoted as a single cohesive release because it collects unrelated experiments and platform background edits. Before touching any configuration record, confirm the **Update Set picker** in the banner shows your ticket's named Update Set and the correct Application Scope.
:::

:::predict Predict what moves to TEST: an administrator creates a new Business Rule on `incident`, creates a new Assignment Group named `Cloud Operations`, and creates three test incidents while working inside their named Update Set `CHG0042-Cloud-Routing`. After marking the set Complete and committing it to TEST, which items arrive in TEST?
**Only the Business Rule arrives via the Update Set.** Assignment Groups (`sys_user_group`) and Incident records (`incident`) are data tables, not configuration tables, so Update Sets do not capture them by default. The admin must move or recreate the group separately (for example via XML export or group administration).
:::

:::exam-lens CSA Update Sets checkpoints
- An **Update Set** captures **configuration changes** (tables, forms, rules, scripts, ACLs, catalog items) and excludes **data records** (incidents, users, groups, CIs, KB articles).
- Follow the mandatory sequence: **Create/Capture in DEV -> Mark Complete -> Retrieve on Target -> Preview & Resolve Collisions -> Commit -> Test**.
- Never develop in the **Default** Update Set and avoid reopening a **Complete** Update Set after retrieval; use **Update Set Batching** (parent/child hierarchy) to preserve commit order across multiple sets.
- Resolve Preview collisions by comparing diffs and, when work conflicts, rebuilding the combined state in DEV for forward promotion.
:::
