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

An **Update Set** (`sys_update_set`) is a tracked collection of configuration snapshots (**Customer Updates** stored in `sys_update_xml`) captured inside a development instance (**DEV**) and promoted cleanly through testing (**TEST**) into production (**PROD**). Always create and select a named, ticket-scoped Update Set in the instance header picker before editing any configuration record, and verify that your **Application Scope** matches the artifact you are editing. An Update Set belongs strictly to a single Application Scope; if you edit a Global Business Rule while your picker points to a custom scoped Update Set, ServiceNow silently routes that Global edit into the Global `Default` set instead of your feature set.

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

Promotion always pulls **upward** from the target environment using an **Update Source** (`sys_update_source`): you sign into **TEST** and click **Retrieve Completed Update Sets** from **DEV** (and later sign into **PROD** to retrieve from **TEST** or **DEV**), rather than pushing files out from lower environments. Only Update Sets whose **State** equals **Complete** are pulled by Update Sources; sets still in **In Progress** remain invisible. Once pulled into the target instance's **Retrieved Update Sets (`sys_remote_update_set`)** list, the set waits safely in **Loaded** state with zero live database modifications applied until an administrator runs **Preview Update Set**, resolves every **Preview Problem**, and explicitly clicks **Commit Update Set**.

When coordinating multi-sprint releases or cross-scope changes (for instance a Global ACL update alongside a scoped Integration Hub spoke), organize dependent sets under a Parent Update Set using **Update Set Batching**. Batching retrieves, previews, and commits the entire hierarchy as a single ordered unit while keeping each child set's audit history intact, whereas legacy **Merge Update Sets** collapses multiple local sets into one combined set in DEV and marks the originals *Ignore*. Also protect in-flight work ahead of system clones: before cloning **PROD over DEV or TEST**, export unfinished or unpromoted Update Sets to XML (or ensure clone preservation runs cleanly) so the clone does not overwrite weeks of pending DEV configuration.

## What Update Sets capture (and what they skip)

One of the highest-yield CSA exam topics is knowing the exact line between **tracked configuration tables** (`update_synch=true` on the dictionary collection) and **untracked data/operational tables**:

| Captured in Update Sets (`update_synch=true`) | NOT captured in Update Sets by default |
|---|---|
| Tables, Dictionary entries, Form & List layouts | Transactional records (`incident`, `problem`, `change_request`, `task`) |
| Business Rules, Client Scripts, UI Policies, Script Includes | Users (`sys_user`), Groups (`sys_user_group`), Group Memberships |
| ACLs, Roles, Notifications, Workflows, Flows, Reports | CMDB CIs (`cmdb_ci`), Knowledge Articles (`kb_knowledge`) |
| Service Catalog Items, Variables, Variable Sets | Scheduled job execution logs, Homepages (unless explicitly added) |

Understanding what is skipped saves hours of post-release debugging. If your new Assignment Rule or Flow points to a brand-new `Cloud Operations` Assignment Group (`sys_user_group`) or a new CI location (`cmn_location`), the rule moves inside your Update Set while the group record stays behind in DEV. Move small reference/foundation records using **Export XML / Import XML** (preserving identical `sys_id` primary keys so Flow Data Pills and Reference conditions resolve reliably on TEST and PROD), or load bulk data through **Import Sets**. Similarly, classic Homepages and Performance Analytics dashboards often require explicit unload UI actions (such as *Unload Portal Page* or *Unload Dashboard*) to record into an Update Set.

### Tracking Application Files cleanly and avoiding orphaned snapshots

Whenever an administrator updates a tracked artifact in DEV, ServiceNow records the XML snapshot inside **`sys_update_xml` (Customer Updates)** linked to the active local Update Set (`sys_update_set`). If two different developers modify the same rule inside the same local Update Set, only the latest XML snapshot remains in that set, whereas modifying the same rule across **two separate local sets** creates independent snapshots that later trigger a Preview collision on TEST. Inspect the **Customer Updates** related list before marking any set **Complete** to verify that accidental test edits or wrong-table deletions did not slip into the release package. Where an unwanted edit entered a feature set during debugging, delete only that specific `sys_update_xml` entry (or move it back to a scratch set) before finalizing the release.

## Resolving collisions and handling recovery

- **Never blind-click Accept remote update**: during **Preview**, ServiceNow compares each incoming XML payload against the target record's current version and timestamp. A collision (`Remote update is older` or `Found a local update that is newer`) flags that someone already changed that exact artifact in TEST or PROD. Click **Compare with Local** to inspect side-by-side XML differences before deciding between **Skip remote update** (keep target as-is) and **Accept remote update** (overwrite target with incoming XML). Remember that composite UI records like Form Sections (`sys_ui_section`) store every field placement in one snapshot: neither *Accept* nor *Skip* merges two teams' separate form additions automatically. Whenever two teams edited the same form layout, rebuild the combined form layout cleanly inside **DEV** and promote the unified snapshot.
- **Resolve missing-reference Preview Problems upstream**: if Preview reports *"Could not find a record in sys_user_group referenced by..."*, either import that missing parent dependency into TEST (via XML or dependent Update Set) and re-run Preview rather than blindly skipping the error, which leaves broken references behind.
- **Never reopen a Complete Update Set**: once an Update Set is marked **Complete** and retrieved into TEST, changing it back to **In Progress** to append quick bug fixes breaks release determinism because TEST already holds an earlier snapshot. Leave the Complete set closed and capture fixes in a fresh named Update Set (for example `CHG0042-Cloud-Routing-v2`), batching them if needed before PROD promotion.
- **Prefer forward corrective recovery over emergency Back Out**: although a **Back Out** button appears on committed Retrieved Update Sets, backing out changes that altered dictionary columns, deleted fields, or touched records modified later by another release often fails partially or strips data unexpectedly. When a committed change causes a defect, build and test a **forward corrective Update Set** in DEV and promote it through the exact same Retrieve -> Preview -> Commit -> Verify pipeline.

:::warning Never develop inside the Default Update Set
The `Default` Update Set is a system catch-all that cannot be safely promoted as a single cohesive release because it collects unrelated experiments and platform background edits. Before touching any configuration record, confirm the **Update Set picker** in the banner shows your ticket's named Update Set and the correct Application Scope.
:::

:::predict Predict what moves to TEST: an administrator creates a new Business Rule on `incident`, creates a new Assignment Group named `Cloud Operations`, and creates three test incidents while working inside their named Update Set `CHG0042-Cloud-Routing`. After marking the set Complete and committing it to TEST, which items arrive in TEST?
**Only the Business Rule arrives via the Update Set.** Assignment Groups (`sys_user_group`) and Incident records (`incident`) are data tables, not configuration tables, so Update Sets do not capture them by default. The admin must move or recreate the group separately (for example via XML export or group administration).
:::

:::exam-lens CSA Update Sets checkpoints
- An **Update Set** captures **configuration changes** (`update_synch=true`: tables, forms, rules, scripts, ACLs, catalog items, Flows) and excludes **data records** (incidents, users, groups, group memberships, CIs, KB articles).
- Follow the mandatory sequence: **Create/Capture in DEV (verify Scope + Set picker) -> Mark Complete -> Retrieve on Target via Update Source -> Preview & Compare Collisions -> Commit -> Post-Commit Test**.
- Never develop in the **Default** Update Set and never reopen a **Complete** Update Set after retrieval; use **Update Set Batching** (parent/child hierarchy) to preserve commit order across multiple sets and export XML ahead of instance clones.
- Resolve Preview collisions via **Compare with Local**; for conflicting form layouts or committed defects, rebuild cleanly in DEV and promote a **forward corrective Update Set**.
:::
