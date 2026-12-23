---
id: snowcsa-l-3.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.1]
lang: en
title: "Saved filters, shared views, and tags on lists"
summary: "Save filters for yourself or a group, share the right owned views, and use personal tags to mark records for later work."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_SavingFilters.html
    title: "Save and use filters in a list view (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["apply saved filters and edit or delete them"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_CreatingFilters.html
    title: "Create a filter in List (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create a filter to restrict what records appear in a list"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Shift-Handover Request: One Shared Duty Queue Filter vs One Agent's Personal Watchlist
A network team lead wants a single reusable duty-queue filter visible to all six engineers in `Network Operations`, while one analyst also wants a quick private marker on three tricky incidents she is watching across shifts. Choosing correctly among **personal saved filters**, **group-visible saved filters**, **shared list views**, and **Tags** prevents leaking private work queues to the team or accidentally hiding team tickets.
:::

## Comparing saved filters, shared views, personal columns, and tags

| Platform Object | What It Stores | Visibility / Audience | Governance & Operational Limits |
|---|---|---|---|
| **Saved Filter (Me)** | Reusable query conditions (`sys_filter`) | **Creator only** | Private convenience; safe for personal triage |
| **Saved Filter (Group / Everyone)** | Reusable query conditions (`sys_filter`) | Selected **Group** or **Everyone** (requires filter-admin / role rights) | Needs descriptive name + active owner; stale group IDs silently empty queues |
| **List View (`sys_ui_view`)** | Shared column layout & form section arrangement | Users opening that named View | Controlled by administrators; affects layout, **not** filter conditions |
| **Personal List Columns (Gear icon)** | Column order/selection (`sys_user_preference`) | **Signed-in user only** | Never edit shared List Layout to fix one user's column preference |
| **Tags (`label` / `label_entry`)** | Lightweight text labels attached to individual records across tables | **Viewable by Me** (default), or optionally shared with specific users/groups | **Does NOT modify record fields, trigger notifications, or enforce ACL security** |

## Choosing the right object for each team requirement

### 1. Saved Filters: visibility is a publishing decision

After building and verifying a row count in the Condition Builder, clicking **Save...** asks for two critical fields:
- **Save as (Name)**: name it for exactly what it selects (`Duty Queue: Network Open Unassigned`), never `My Test Filter`.
- **Visible to**: **`Me`**, **`Group`** (pick `Network Operations`), or **`Everyone`**.

Treat every Group or Global saved filter as an **owned operational asset**: assign a clear team owner and review after reorganizations so a retired group reference never silently hides incoming tickets.

### 2. Tags: flexible bookmarks, never a replacement for team queues

**Tags** let a user label individual records across multiple tables (for instance tagging an Incident, a Problem, and a Change with `shift-handover-follow`) and retrieve them via **My Tagged Documents**. Key exam facts about Tags:
- Tags are **metadata labels**, not fields on the underlying table.
- Adding a tag **never grants read access** (if a shared tag is applied to a restricted HR or security record, users without ACL permission still cannot see that record).
- Tags do **not** send email notifications or enforce SLA/assignment workflows; use a **Group Saved Filter** (or Assignment Group queue) for operational shift queues.

## Step-by-step team setup & handover verification

```text
1. Build & count-check condition: Assignment group is Network Operations AND Active is true.
2. Click Save -> Name: "Duty Queue: Network Open" -> Visible to: Group -> Network Operations.
3. Have the individual analyst add a private Tag ("watch-shift") to her three followed records.
4. Impersonate a second Network Operations member in TEST:
   - Confirm "Duty Queue: Network Open" appears under List Context Menu > Filters and returns exact rows.
   - Confirm the analyst's private "watch-shift" tag is NOT visible to teammates.
5. Document the filter owner in the team handover runbook.
```

:::predict Predict before answering: if an analyst applies a shared tag called `network-review` to an HR case, can teammates in `Network Operations` open that HR case from the tag list?
**No.** Tags **never override Access Control Lists (ACLs)**. Even when a tag itself is shared with a group, ServiceNow evaluates table and record ACLs on every read, so teammates without HR roles will not see the restricted record.
:::

:::warning Common saved filter, view, and tag pitfalls
- **Saving a personal filter with `Visible to: Everyone` by mistake**: clutters every user's filter dropdown with ad-hoc conditions; verify the audience radio button before saving.
- **Using personal Tags as a shared shift queue**: teammates cannot see private tags, and tags do not route work or trigger SLA tracking.
- **Orphaning shared filters when a team lead leaves**: assign ownership cleanly and audit shared filters whenever groups are renamed or retired.
- **Confusing List Views with Saved Filters**: a **View** controls *which columns/form sections display*; a **Filter** controls *which rows match*.
- **Assuming sharing a Tag grants access to tagged records**: ACLs always govern record visibility underneath.
:::

:::exam-lens ServiceNow CSA objective snc-3.1 saved filters & tags checklist
- Configure Saved Filters with accurate visibility (`Me`, `Group`, `Everyone`), clear naming, and owner governance.
- Distinguish **Saved Filters** (reusable row queries), **List Views / List Layout** (shared column arrangement), **Personalize List** (per-user columns), and **Tags** (cross-table labels that never alter data or bypass ACLs).
- Verify shared filter visibility and tag privacy by impersonating another group member in a test instance.
:::
