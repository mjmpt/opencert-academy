---
id: snowcsa-l-3.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.3]
lang: en
title: "Manage tasks: assignment, states, and the task table"
summary: "Explain how task based records share fields and states, assign work correctly, and read task lists without confusing types."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/r_TaskCards.html
    title: "Working with VTB cards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Visual Task Board task cards can represent a personal task"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Queue Visibility Ticket: Engineer Assigned an Incident and a Change Task, Yet the Team Queue Only Shows One
A senior engineer holds both an open Incident and a Change Task, yet the shift lead's queue shows only the Incident because the filter queries the `incident` table alone, and a third ticket assigned directly to an individual with an empty `Assignment group` vanished from every team queue. Mastering the **`task` table hierarchy**, **group-first assignment**, **state transitions**, and **Work notes vs Additional comments** resolves all three operational gaps.
:::

## How the `task` table hierarchy unifies IT work

ServiceNow stores all assignable IT work inside tables that **extend the base `task` table** (`incident`, `problem`, `change_request`, `change_task`, `sc_request`, `sc_req_item`, `sc_task`):

```oca-walkthrough
{
  "id": "snowcsa-l-3-3-task-hierarchy-flow",
  "mode": "flow",
  "title": "Task Table Inheritance, Group-First Routing, and Collaboration Audiences",
  "caption": "How Incident, Problem, Change, and Catalog Task tables inherit shared fields from task, how Assignment Group + Assigned To route work, and how Work Notes vs Comments separate audiences.",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Task table documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "task", "label": "Parent: task Table", "sub": "Number, State, Priority, Group, Assigned to" },
    { "id": "child", "label": "Extended Child Tables", "sub": "incident | problem | change_request | sc_task" },
    { "id": "assign", "label": "Assignment Routing", "sub": "Assignment Group FIRST -> Assigned To" },
    { "id": "collab", "label": "Activity Stream", "sub": "Work Notes (Internal) vs Comments (Caller)" }
  ],
  "edges": [
    { "from": "task", "to": "child" },
    { "from": "child", "to": "assign" },
    { "from": "assign", "to": "collab" }
  ],
  "steps": [
    {
      "active": ["task"],
      "label": "Step 1: Base task table owns shared work-management fields",
      "note": "Common fields (Number, Active, State, Priority, Short description, Assignment group, Assigned to, Work notes, Additional comments, Watch list) live on the parent task table."
    },
    {
      "active": ["task", "child"],
      "label": "Step 2: Child tables inherit parent fields and add domain fields",
      "note": "Incident adds Caller and Resolution code; Change adds Risk and Planned start/end. Querying task.list displays ALL extended work types together in one unified queue."
    },
    {
      "active": ["assign"],
      "label": "Step 3: Always populate Assignment Group first, then Assigned To",
      "note": "Setting Assignment group keeps work visible in the team queue and drives SLA/reporting; setting Assigned to filters to members of that group. Never assign to a person with an empty group."
    },
    {
      "active": ["collab"],
      "label": "Step 4: Separate internal Work Notes from caller-facing Additional Comments",
      "note": "Work notes stay internal to fulfillers; Additional comments are visible to the Caller and trigger customer notifications. Curate Watch list carefully so updates do not spam distribution lists."
    }
  ]
}
```

## Assignment rules, state transitions, and collaboration discipline

| Task Field | Operational Purpose | Operational & Exam Rule |
|---|---|---|
| **`Assignment group`** | Owning fulfillment team | **Set first** (manually or via **Assignment Rules** / Data Lookup); guarantees queue visibility if an individual is out |
| **`Assigned to`** | Individual accountable fulfiller | Filtered to members of the selected `Assignment group`; never leave populated while `Assignment group` is blank |
| **`State`** | Process lifecycle stage (`New`, `In Progress`, `On Hold`, `Resolved`, `Closed`) | Controls **SLA timers** (start/pause/stop), notifications, and KPI metrics; transitions require process evidence (e.g., Resolution code + notes) |
| **`Work notes`** | Internal technical troubleshooting notes | **Internal fulfillers only** (never visible to end-user Caller) |
| **`Additional comments`** | Customer-facing status updates | **Visible to the Caller** and Watch list; normally triggers outbound email notifications |
| **`Watch list` / `Work notes list`** | Extra subscribed users | `Watch list` receives customer-facing comment notifications; `Work notes list` receives internal work-note notifications |

## Auditing orphaned tasks across every child table in one query

Because every child table extends `task`, a single read-only query against `'task'` catches Incidents, Changes, Problems, and Catalog Tasks missing an `Assignment group` in one pass:

```javascript
var gr = new GlideRecord('task');
gr.addQuery('active', true);
gr.addNullQuery('assignment_group');
gr.addNotNullQuery('assigned_to');
gr.query();
gs.info('Active tasks with an assignee but NO assignment group: ' + gr.getRowCount());
```

Opening `task.list` (filtered by `Assigned to is (dynamic) Me` or `Assignment group is (dynamic) One of My Groups`) gives engineers and team leads a single unified queue spanning Incidents, Changes, Problems, and Catalog Tasks.

:::predict Predict before hitting Post: an engineer pastes a database root-cause hypothesis and internal IP table into **Additional comments** instead of **Work notes** on an Incident. Who sees it?
The **Caller (end user)** and everyone on the **Watch list** see it immediately (and typically receive an email notification containing the text). Internal technical diagnostics must always go into **Work notes** (yellow/internal stream), never **Additional comments**.
:::

:::warning Common ServiceNow task management pitfalls
- **Assigning a ticket to an individual while leaving `Assignment group` empty**: hides the work from team queues and breaks group SLA/backlog reports.
- **Querying `incident.list` when a manager asks for "all open work assigned to our group"**: misses Change Tasks, Problem Tasks, and Catalog Tasks; query the parent **`task`** table instead.
- **Changing `State` casually to tidy a queue**: state values drive SLA clocks, automatic closure jobs, and executive KPIs.
- **Adding an entire company distribution list to a ticket's `Watch list`**: spams every subscriber on every comment update.
- **Confusing `Work notes` with `Additional comments`**: `Work notes` = internal fulfillers; `Additional comments` = Caller-visible.
:::

:::exam-lens ServiceNow CSA objective snc-3.3 task management checklist
- Explain `task` table inheritance (`incident`, `problem`, `change_request`, `sc_task`) and why `task.list` surfaces mixed work types together.
- Enforce group-first assignment (`Assignment group` -> `Assigned to`), explain Assignment Rules, and treat `State` transitions as SLA-driving process milestones.
- Distinguish **Work notes** (internal), **Additional comments** (caller-facing), **Watch list**, and **Work notes list** accurately.
:::
