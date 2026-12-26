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
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/r_ImportantTaskTableFields.html
    title: "Important fields (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["Watch list", "watch_list"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/access-control-rules.html
    title: "Access Control Lists (ACLs) (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["restrict access to data by requiring users to pass a set of requirements"]
  - url: https://www.servicenow.com/docs/r/api-reference/server-api-reference/c_GlideRecordAPI.html
    title: "GlideRecord (Global, ServiceNow Docs)"
    checked: 2026-12-26
    expect: ["setLimit", "addEncodedQuery"]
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
      "note": "Use Work notes for internal diagnostics and Additional comments for customer updates. Preview the notification to check its recipients before adding a distribution list."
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
| **`Work notes`** | Internal technical troubleshooting notes | Restrict access to authorized support staff through record and field ACLs |
| **`Additional comments`** | Customer-facing status updates | Callers can see the update. Notification rules determine whether the system sends it by email. |
| **`Watch list` / `Work notes list`** | Additional notification recipients | Check which notifications use each list for customer comments and internal notes. |

### Table inheritance, Dictionary Overrides, and parent vs child behavior

Understanding the `task` inheritance tree prevents subtle cross-table mistakes on the CSA exam:

- **Changes on `task` cascade downward**: adding a field directly to `task` or modifying a `task`-level Business Rule, ACL, or Dictionary Label affects `incident`, `problem`, `change_request`, `sc_req_item`, and every other child table automatically.
- **Dictionary Overrides (`sys_dictionary_override`) customize per child**: when `incident` needs a different default `State`, reference qualifier, or read-only attribute for `Assigned to` without breaking `change_request` or `problem`, administrators create a **Dictionary Override** on the child table rather than cloning the field.
- **Parent queries vs child fields**: a report or list on `task.list` can display every shared `task` column (`Number`, `Short description`, `Assignment group`, `State`, `Priority`), whereas child-only fields (such as `Incident state` or `Change risk`) only exist cleanly on that child table unless explicitly exposed via extended table configuration.

### Why field-level security and work notes separation protect audit integrity

Check two permissions separately. Can the caller read this Incident record? Can the caller read the `incident.work_notes` field? A record-level rule on `incident` and a field-level rule on `incident.work_notes` protect different objects. A wildcard such as `incident.*` applies to fields. In a test instance, verify that a caller can read the public update without seeing the internal investigation. Then preview the notification separately. A list of recipients is not an access rule.

## Sample tasks with an assignee but no group

An authorized administrator can review this server-side example in a training instance. It reads up to 10 active tasks that have an assignee and no assignment group. In a synthetic sample with one matching Incident, one inactive Change and one Catalog Task already assigned to a group, only the Incident qualifies. Expect `Sampled tasks without a group: 1`. A full sample of 10 would leave the total unknown.

```javascript
var gr = new GlideRecord('task');
gr.addQuery('active', true);
gr.addNullQuery('assignment_group');
gr.addNotNullQuery('assigned_to');
gr.setLimit(10);
gr.query();
gs.info('Sampled tasks without a group: ' + gr.getRowCount());
```

Opening `task.list` (filtered by `Assigned to is (dynamic) Me` or `Assignment group is (dynamic) One of My Groups`) gives engineers and team leads a single unified queue spanning Incidents, Changes, Problems, and Catalog Tasks.

### Failure modes and exam-option differentiation

Keep these three operational traps clear when routing work across `task` tables:

- **Selecting `Assigned to` before `Assignment group`**: `Assigned to` uses a dependent reference qualifier tied to `Assignment group`. Picking a person first clears or restricts choices inconsistently if the analyst changes the group afterward; set `Assignment group` first so only valid members appear.
- **Posting diagnostics in `Additional comments`**: a saved comment can reach customers by email as well as through the portal. Put the technical handoff in **`Work notes`** and write a separate customer update with the next action and expected follow-up time.
- **Choosing `sc_request` vs `sc_req_item` vs `sc_task` during fulfillment**: `sc_request` (`REQ`) is the parent shopping-cart wrapper, `sc_req_item` (`RITM`) tracks the requested catalog item, and `sc_task` (`SCTASK`) is the actionable fulfillment ticket worked by technicians. Closing an `SCTASK` advances the item flow rather than prematurely closing the entire `REQ`.

### Worked SLA, Assignment Rule, and Child Task governance scenario

Consider a laptop hardware failure incident (`INC0021044`) that turns out to affect 40 workstations on the same floor switch. Watch how `task` fields and extended tables coordinate across teams without duplicating data:

1. **Assignment Rules route the initial queue cleanly**: when `Category = Network`, an Assignment Rule sets **`Assignment group = Network Operations`** automatically on insert while leaving `Assigned to` blank until an on-duty engineer takes ownership.
2. **State changes drive SLA timers**: moving `State` from `New` to `In Progress` keeps the active **Resolution SLA** clock running; moving to `On Hold` (`Awaiting Caller`) pauses the SLA timer according to the SLA Condition Rules, and moving to `Resolved` stops the Resolution SLA clock while requiring `Resolution code` and `Resolution notes`.
3. **Escalating into `problem` and `change_request` preserves audit links**: instead of keeping a recurring switch failure open as an Incident for weeks, the engineer links `INC0021044` to a parent **`Problem` (`PRB`)** for root-cause investigation and raises a **`Change Request` (`CHG`)** with child **`Change Tasks` (`CTASK`)** for the weekend switch replacement window.
4. **Unified oversight through `task.list`**: during Monday morning standup, the Infrastructure Lead opens `task.list` filtered by `Assignment group = Network Operations` and `Active = true`. Incidents, Problem Tasks, Change Tasks, and Catalog Tasks appear in one sorted priority view because every child table shares `task.number`, `task.short_description`, `task.state`, `task.priority`, and `task.assignment_group`.

:::predict Predict before hitting Post: an engineer pastes a database root-cause hypothesis and internal IP table into **Additional comments** instead of **Work notes** on an Incident. Who sees it?
Treat the saved comment as visible to the **Caller**. A notification may also send it to **Watch list** recipients, depending on the notification conditions, recipient settings and message template. Check **Preview Notification** for the selected incident. Move the internal analysis to **Work notes** before posting and give the caller a progress update without the internal addresses.
:::

:::warning Common ServiceNow task management pitfalls
- **Assigning a ticket to an individual while leaving `Assignment group` empty**: hides the work from team queues and breaks group SLA/backlog reports.
- **Querying `incident.list` when a manager asks for "all open work assigned to our group"**: misses Change Tasks, Problem Tasks, and Catalog Tasks; query the parent **`task`** table instead.
- **Changing `State` casually to tidy a queue**: state values drive SLA clocks, automatic closure jobs, and executive KPIs.
- **Adding a company-wide distribution list to the `Watch list`**: a matching notification can distribute incident details far beyond the support team.
- **Confusing `Work notes` with `Additional comments`**: `Work notes` = internal fulfillers; `Additional comments` = Caller-visible.
:::

:::exam-lens ServiceNow CSA objective snc-3.3 task management checklist
- Explain `task` table inheritance (`incident`, `problem`, `change_request`, `sc_task`) and why `task.list` surfaces mixed work types together.
- Enforce group-first assignment (`Assignment group` -> `Assigned to`), explain Assignment Rules, and treat `State` transitions as SLA-driving process milestones.
- Distinguish **Work notes** (internal), **Additional comments** (caller-facing), **Watch list**, and **Work notes list** accurately.
:::
