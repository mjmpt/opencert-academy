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

## Scenario

The operations team runs its morning standup from a list export that is stale by the time coffee arrives. The administrator builds a data driven board from the incident table with lanes by state, cards showing priority and assignment group, and a work in progress limit for the team lane. Standup now moves real records between lanes, and the same move updates the underlying incident state.

## What you need to know

### Data driven boards mirror table records

You can create a flexible or guided data driven Visual Task Board for any table that extends Task, such as Incident or Change. Cards on a data driven board are the actual records, so dragging a card between lanes writes the lane field value to the record. Lanes come from a chosen field such as state, and the board updates as records change. That live link is the value over exports: the board and the list can never disagree because they read the same rows.

On a data driven board, moving a card moves the record.

### Freeform boards hold personal cards only

Visual Task Board task cards can represent a personal task or a record on a table. Freeform boards hold personal cards that exist only on the board, useful for scratch planning and personal follow ups. Personal cards never appear in table lists and never update incident records. Confusing the two board types produces the classic complaint that a card moved on the board did not change the ticket. Administrators state the board type in the team working agreement before standup depends on it.

Personal cards live on the board only. Record cards are the records.

### Lanes, labels, and limits shape team behaviour

You can customize individual boards to add labels and swimlanes and set lane limits. Swimlanes group cards by a second field such as assignment group, labels mark subsets for quick scanning, and lane limits make overload visible instead of silent. A work in progress limit does not block updates by magic in every configuration, so the team treats limit breaches as conversation triggers. Board design is team process design expressed in configuration, and it needs the team lead in the room.

Lane limits start conversations. They are process signals, not locks.

### Card view decides what standup can see

Configure card view chooses the fields that appear on a card, under Form Layout with the board card view. Priority, assignment group, opened age, and short description usually earn their place, while long description text does not. Cramming twelve fields onto a card makes standup slower than the list it replaced. The card view is a view like any other: it changes display only and leaves record data untouched, which is why board complaints about missing information are view edits, not data repairs.

Card fields are a view choice. Missing on the card rarely means missing on the record.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the standup board build and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Build a data driven incident board with state lanes, set a team limit, and move one card through the real record.

1. Create a data driven board from the incident table with state lanes.
2. Choose card fields for priority, group, age, and short description.
3. Set a work in progress limit on the in progress lane with the team lead.
4. Drag one test incident card to on hold and confirm the record state changed.
5. Add one personal card and confirm it appears in no incident list.

```text
Board type: Data driven (Incident table)
Lanes: State field (Open, In Progress, On Hold, Resolved)
Card view fields: Priority, Assignment group, Opened, Short description
Lane limit: In Progress maximum agreed with team lead
```

The board definition names its source table and lane field, which is what makes card moves write back to records. The personal card check in the last step proves the boundary from the other side: board only items stay board only.

| Board type | Cards are | Card move effect |
|---|---|---|
| Data driven | Table records | Updates the lane field on the record |
| Guided | Records following guided steps | Updates record through the guided flow |
| Freeform | Personal board cards | Changes the board only |

## Common pitfalls

- **Expecting personal cards to update tickets.** Freeform cards are board only. Use data driven boards for records.
- **Building boards from exports.** Exports go stale instantly. Data driven boards read live records.
- **Cramming card views with every field.** Standup slows down. Show decision fields only.
- **Treating lane limits as hard security.** Limits signal overload. Enforcement is process and configuration specific.
- **Designing boards without the team lead.** Board layout is team process. Agree lanes before building.

## Exam focus

- Distinguish data driven, guided, and freeform boards.
- Explain lane moves as field writes on real records.
- Use swimlanes, labels, and limits to make team state visible.
- Configure card views for standup decisions, not completeness.

## Summary

- The standup board build comes first: read the current state before changing anything.
- **Data driven boards mirror table records**: You can create a flexible or guided data driven Visual Task Board for any table that extends Task, such as Incident or Change.
- **Freeform boards hold personal cards only**: Visual Task Board task cards can represent a personal task or a record on a table.
- **Lanes, labels, and limits shape team behaviour**: You can customize individual boards to add labels and swimlanes and set lane limits.
- **Card view decides what standup can see**: Configure card view chooses the fields that appear on a card, under Form Layout with the board card view.
- Prove the end state with a fresh check as the affected user where access is involved.
