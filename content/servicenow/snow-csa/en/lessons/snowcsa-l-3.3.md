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

## Scenario

A change task and an incident both sit assigned to the same engineer, but the queue list shows one and hides the other because the filter targets a single table. The administrator explains the task family: incidents, changes, problems, and catalog tasks all extend the task table and share assignment fields. The ticket ends with a task based queue view and a rule that assignment group answers first, individual assignee second.

## What you need to know

### Task tables extend one shared parent

Incident, problem, change request, and catalog task tables extend the task table, so they inherit common fields such as number, state, assignment group, assigned to, opened by, and priority related fields. Inheritance is why a task list view can show several work types together and why common fields behave identically across them. Type specific fields live on the child table. An administrator searching for a missing common field on incident should first check whether it belongs to the task parent, because parent fields are present on every child record by design.

Common task fields come from the parent. Type fields live on the child table.

### Assignment answers group first, person second

Work routes to an assignment group, and a person inside that group becomes assigned to. Group assignment keeps work visible when one engineer is away, while direct personal assignment without a group hides ownership from queue views. Assignment rules can route by category or caller attributes, but manual tickets often bypass the logic that the queue expects. The support habit is to set group and assignee together, reassign through the group when someone leaves, and never leave assigned to filled with the group field empty.

Group first, person second. A person without a group is invisible to queues.

### States describe progress in a shared vocabulary

Task states move work through open, work in progress, on hold, resolved, and closed style values, with child tables adding their own meanings where needed. State changes drive notifications, service level timers, and dashboard counts, so casual state edits corrupt reporting far beyond one record. Resolving an incident with a resolution code and notes is a state transition with evidence, not a tidy up key. Administrators ask what the state should be according to the process before changing it to make a list look clean.

State is process evidence. Change it for process reasons, with required evidence attached.

### Watch lists and work notes carry collaboration

Watch list fields notify additional interested users when updates occur, while work notes record internal handling and comments record caller visible updates. The distinction matters in audits: work notes can contain operational detail that must not reach the caller, and comments are the accountable customer record. Adding a whole distribution list to a watch list spams unrelated people on every update. Collaboration fields are therefore audience decisions, reviewed like notification recipients.

Work notes stay internal. Comments face the caller. Watch lists are audiences, not archives.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the invisible queued task and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Build a mixed task queue view, fix a group only assignment, and move one incident through a proper resolution state.

1. Open the task list view across incident and change tables and note shared columns.
2. Find the record with an assignee but no assignment group and set the group.
3. Add the duty lead to the watch list of the test incident only.
4. Resolve the test incident with code and notes using the comments field for caller text.
5. Confirm queue counts and state filters agree after the resolution.

```javascript
var gr = new GlideRecord('task');
gr.addQuery('assignment_group', '');
gr.addQuery('assigned_to', '!=', '');
gr.query();
gs.info('Tasks assigned to a person without a group: ' + gr.getRowCount());
```

The script targets the parent task table, so it catches incidents, changes, and catalog tasks with the same defect in one pass. The empty group test plus a non empty assignee test isolates exactly the queue invisible pattern from the ticket.

| Field | Meaning | Queue effect |
|---|---|---|
| Assignment group | Team that owns the work | Visible in group queues |
| Assigned to | Person currently handling it | Personal lists and workload |
| State | Process progress | Filters, timers, and dashboards |
| Watch list | Extra people notified on updates | Audience for every update |

## Common pitfalls

- **Assigning to a person with no group.** Queues lose the work. Set the group first.
- **Changing state to tidy a list.** State drives timers and reports. Transition with evidence.
- **Putting internal detail in comments.** Callers read comments. Keep operations in work notes.
- **Watch listing whole distribution lists.** Every update notifies everyone. Curate the audience.
- **Filtering one child table when the queue is task based.** Mixed work needs the task view.

## Exam focus

- Explain task inheritance and shared fields.
- Assign group first and person second.
- Treat state changes as process transitions with evidence.
- Separate work notes, comments, and watch lists by audience.

## Summary

- The invisible queued task comes first: read the current state before changing anything.
- **Task tables extend one shared parent**: Incident, problem, change request, and catalog task tables extend the task table, so they inherit common fields such as number, state, assignment group, assigned to, opened by, and priority related fields.
- **Assignment answers group first, person second**: Work routes to an assignment group, and a person inside that group becomes assigned to.
- **States describe progress in a shared vocabulary**: Task states move work through open, work in progress, on hold, resolved, and closed style values, with child tables adding their own meanings where needed.
- **Watch lists and work notes carry collaboration**: Watch list fields notify additional interested users when updates occur, while work notes record internal handling and comments record caller visible updates.
- Prove the end state with a fresh check as the affected user where access is involved.
