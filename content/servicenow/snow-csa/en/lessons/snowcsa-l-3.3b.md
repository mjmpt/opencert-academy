---
id: snowcsa-l-3.3b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.3]
lang: en
title: "Visual Task Boards for team work management"
summary: "Use data driven and freeform task boards correctly, configure lanes and cards, and explain when a board helps and when a list is better."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/r_TaskCards.html
    title: "Working with VTB cards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Visual Task Board task cards can represent a personal task"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/configuring-vis-task-boards.html
    title: "Customizing and configuring Visual Task Boards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["customize individual Visual Task Boards to display your tasks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Morning Standup Modernization: Replacing Stale CSV Exports With a Live Visual Task Board
The operations team runs its 09:00 standup from a spreadsheet exported at 08:30 that is already outdated before the call starts. Building a **Data-Driven Visual Task Board (VTB)** directly on the `incident` table turns lanes into live `State` columns so dragging a card during standup immediately writes the updated `State` back to the real database record.
:::

## Comparing the three Visual Task Board (VTB) types

ServiceNow supports **Freeform** boards and two **Data-Driven** board modes (**Flexible** and **Guided**) for any table extending `task`:

| VTB Type | Source of Cards & Lanes | Effect of Dragging a Card Across Lanes | Best Fit |
|---|---|---|---|
| **Freeform Board** | Personal board-only cards (`vtb_card` / private tasks) and custom lane names | Updates the board layout **only**; **never modifies real Incident/Task records** | Personal scratchpads, ad-hoc project checklists |
| **Data-Driven: Guided Board** | Live records from a `task`-extended table; lanes mapped strictly to a **choice/reference field** (e.g., `State`) | **Writes the new lane's field value directly onto the underlying record** (subject to ACLs/UI Policies/Business Rules) | Daily team standups where moving cards updates ticket state live |
| **Data-Driven: Flexible Board** | Live records from a `task`-extended table; custom lane names independent of a single field | Moves cards across custom visual lanes **without changing the underlying record's State field** | Visual grouping of live tickets without altering process states |

**Fast creation shortcut**: open any filtered list on a `task`-extended table (such as `incident.list`), right-click any choice/reference column header (like `State` or `Assigned to`), and select **Show Visual Task Board** to launch a live Data-Driven board immediately.

### Guided vs Flexible vs Freeform: operational trade-offs on CSA

Choosing the right VTB mode determines whether board actions mutate real enterprise tickets or stay purely local:

- **Data-Driven: Guided** is ideal for live operational triage because lanes map straight to a field such as `State` or `Assigned to`. Dragging a card updates the real ticket column immediately, fires Business Rules, updates SLAs, and triggers Notifications if configured.
- **Data-Driven: Flexible** keeps cards linked to live `task` records so opening a card displays current ticket fields and updates, yet lanes are private visual groupings (`Today`, `Waiting on Vendor`, `Follow-up`) rather than database fields. Dragging cards across Flexible lanes never alters `State` or `Assignment group` in the underlying table.
- **Freeform** creates standalone `vtb_card` records that do **not** exist in `incident`, `problem`, or `task.list`. Freeform boards work well for sprint retrospectives or temporary admin checklists, yet they must never replace auditable Incident or Change records because they lack ITIL SLAs, catalog workflows, and standard operational reporting.

## Swimlanes, labels, WIP limits, and Card View customization

- **Swimlanes**: add horizontal rows grouped by a second field (such as `Priority` or `Assignment group`) to spot P1 bottlenecks at a glance.
- **Labels**: colored visual tags on the board for fast standup scanning (e.g., `Waiting on Vendor`, `Change Window`).
- **Lane WIP (Work-in-Progress) limits**: highlight overloaded lanes visually when card counts exceed the team threshold (a process signal for the standup lead, not a database lock).
- **Card View layout**: configure which concise decision fields render on each card (`Priority`, `Assignment group`, `Opened`, `Short description`) via the VTB **Card View** form layout. Keep cards lean (4 to 5 fields); cramming 12 fields onto every card slows standup down, and remember Card View is strictly a display view (missing fields on a card never mean missing table data).

## Standup setup & boundary verification

```text
Board: Operations Daily Incident Standup
Type: Data-Driven (Guided) on table: incident
Lanes (Vertical): State (New, In Progress, On Hold, Resolved)
Swimlanes (Horizontal): Priority
Card View fields: Number, Priority, Assignment group, Short description, Opened
Verification:
  1. Drag test INC card from "In Progress" -> "On Hold" -> open INC form -> confirm State updated to On Hold.
  2. Create a private card on a separate Freeform board -> confirm it does NOT appear in incident.list.
```

Also note: if an agent drags a card to `Resolved` on a Guided VTB and a **Data Policy or Business Rule** requires `Resolution code` and `Resolution notes`, the server enforces those mandatory fields rather than letting the VTB bypass governance.

### Card access, ACL visibility, and Data-Driven board limits

Adding someone as a **board member** on a Visual Task Board lets them view the board layout, yet **table and field ACLs still control every ticket card**. If a board tracks Incidents across multiple departments and an analyst lacks `read` permission on restricted security incidents, those cards are hidden on the board just as they are in `incident.list`. Similarly, if a user lacks `write` permission on `incident.state`, dragging a card on a Guided VTB fails with an access error instead of forcing an unauthorized state transition.

### Failure modes and exam-option differentiation

Three VTB exam traps appear regularly:

- **Assuming Flexible VTB moves alter ticket `State`**: only **Guided** Data-Driven boards update the lane's underlying field (`State`, `Priority`, or `Assigned to`) when you drag cards between columns.
- **Using a Freeform board for live incident queuing**: Freeform cards live in `vtb_card` rather than `task`, so managers filtering `incident.list` or SLA reports will never see Freeform work items.
- **Deleting a card vs closing a ticket**: removing a private card on a Freeform board only removes the card, whereas archiving or removing cards from a Guided Data-Driven board follows underlying filter and record rules rather than erasing production incidents. Always validate board behavior with a non-admin team member in TEST before rolling out a shared triage board.

### Quick VTB governance checklist for team leads

Before sharing a new Visual Task Board with an operational queue, verify four items: confirm the board uses **Guided** mode if drags must update `State` or `Assigned to`, configure **WIP limits** on high-volume columns so bottlenecks stand out visually, customize **Card View** to show `Priority` and `SLA due` without clutter, and verify via non-admin impersonation in TEST that restricted tickets remain filtered by ACLs.

:::predict Predict before answering: an engineer drags an Incident card from `In Progress` to `On Hold` on a **Flexible** Data-Driven VTB, then checks `incident.list` and sees the Incident is still `In Progress`. Why?
A **Flexible** VTB pulls live records yet uses freeform custom lane names that are **not bound to a table field**. To make lane drags automatically update the underlying record's `State` (or `Assigned to`), create a **Guided** Data-Driven board bound to that field.
:::

:::warning Common Visual Task Board pitfalls on ServiceNow CSA
- **Expecting Freeform board cards to show up in `incident.list` or update tickets**: Freeform cards live only on that board.
- **Confusing Guided vs Flexible Data-Driven boards**: **Guided** writes lane changes back to the bound field on the database record; **Flexible** moves cards visually without changing field values.
- **Assuming dragging a card bypasses ACLs or Data Policies**: VTB actions honor server-side ACLs, Business Rules, and Data Policies.
- **Overcrowding Card View with every form field**: display only standup decision fields; agents can click any card to open the full record modal.
- **Treating WIP lane limits as hard blocks**: WIP limits visually flag overload to trigger team rebalancing during standup.
:::

:::exam-lens ServiceNow CSA objective snc-3.3 Visual Task Board checklist
- Distinguish **Freeform**, **Data-Driven Flexible**, and **Data-Driven Guided** Visual Task Boards and state exactly when dragging a card writes to the underlying database record.
- Launch a Data-Driven VTB directly from a list column header (`Show Visual Task Board`) and configure **lanes**, **swimlanes**, **labels**, **WIP limits**, and **Card View**.
- Explain why live Data-Driven boards beat static exports and how ACLs/Data Policies still apply to card moves.
:::
