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

## Scenario

A team lead wants the duty queue filter available to six agents, while one agent wants a private mark on records she is following across shifts. The administrator saves a group visible filter for the queue, keeps the personal follow list personal, and explains tags as private labels rather than shared filters. The ticket avoids the common error of broadcasting a personal view to a whole group by accident.

## What you need to know

### Saved filters persist conditions beyond one session

You can apply saved filters and edit or delete them after saving. A saved filter stores its conditions under a name so the list can be restored exactly, instead of rebuilding conditions each shift. Saving is a visibility decision as well as a convenience decision. The author chooses whether the filter is private, available to a group, or shared more widely, and that choice decides who inherits the conditions. Filters saved in haste with leftover conditions become folklore that nobody dares to delete.

Saving a filter publishes its conditions to its audience. Name it for what it selects.

### Shared views are owned objects with an owner

A shared filter or list view has an owner who can edit or delete it, and a visibility scope that limits who sees it. Handover matters: when the owner leaves, the team needs a new owner or a replacement view, or the duty queue loses its way. Administrators audit shared views during incidents, because a stale shared filter with a retired group value silently empties a queue. The safe pattern is one named owner per shared view, a name that states the selection, and a review date in the team backlog.

Every shared view needs a living owner and a name that states its selection.

### Tags label records for personal retrieval

Tags are personal labels attached to records so the owning user can gather related items across tables and return to them later. A tag answers my list questions, while a shared filter answers our queue questions. Tags do not change the tagged record, do not notify anyone, and do not restrict access. Confusing a personal tag with a shared filter causes two failures: teammates cannot see the tagged set, and the owner expects a queue behaviour that a label never promised.

Tags are private bookmarks with names. Filters are queries. Never substitute one for the other.

### Personal list settings follow the user, views follow the owner

Column choices and personal list preferences attach to the signed in user, while saved filters attach to their visibility scope. Supporting a colleague therefore starts by asking which object carries the symptom. Reproducing the list as that user separates the layers in minutes. Administrators who edit shared views to fix one persons columns have changed configuration for a whole team to solve a private preference, and the audit row for that mistake sits in the change log for months.

Ask which object owns the symptom: user preference, saved filter, or shared view.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the duty queue view handover and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Publish the duty filter to the group, keep a personal tag list private, and hand over view ownership.

1. Build the duty queue filter and check the matched row count.
2. Save it with group visibility and a name that states the selection.
3. Tag three followed records for one agent and confirm teammates cannot see the tag list.
4. Transfer or confirm the owner of the shared view in the ticket.
5. Sign in as a group member and apply the shared filter to prove visibility.

```text
Filter name: Duty queue: Network, unassigned or claimed
Visibility: Group (Network Operations)
Personal tag example: records followed by one agent across shifts
Owner: duty lead role account, reviewed monthly
```

The saved view entry states selection, audience, and owner in one place. The tag sits beside it as a contrasting personal object. That contrast is the whole lesson: shared selection belongs to a filter with an owner, private following belongs to a tag.

| Object | Answers | Visible to |
|---|---|---|
| Saved personal filter | My usual selection | The saving user |
| Shared group filter | Our queue selection | Group members in scope |
| Tag | Items I am following | The tagging user only |
| List personalisation | Columns and display choices | The signed in user |

## Common pitfalls

- **Broadcasting a personal filter by accident.** Visibility is part of saving. Read it before confirming.
- **Using tags as team queues.** Tags are private. Teammates will not see your followed set.
- **Orphaning shared views when owners leave.** Name a successor owner during handover.
- **Editing shared views for one persons columns.** Preferences belong to the user account.
- **Keeping stale filters with retired group names.** Audit shared views after every reorganisation.

## Exam focus

- Save filters with deliberate visibility and descriptive names.
- Give every shared view a living owner.
- Use tags for personal follow lists, never as shared queues.
- Separate personal list settings from saved views in support tickets.

## Summary

- The duty queue view handover comes first: read the current state before changing anything.
- **Saved filters persist conditions beyond one session**: You can apply saved filters and edit or delete them after saving.
- **Shared views are owned objects with an owner**: A shared filter or list view has an owner who can edit or delete it, and a visibility scope that limits who sees it.
- **Tags label records for personal retrieval**: Tags are personal labels attached to records so the owning user can gather related items across tables and return to them later.
- **Personal list settings follow the user, views follow the owner**: Column choices and personal list preferences attach to the signed in user, while saved filters attach to their visibility scope.
- Prove the end state with a fresh check as the affected user where access is involved.
