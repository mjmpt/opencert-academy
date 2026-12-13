---
id: ghf-l-022
exam: github-foundations
objective_ids:
- ghf-5.1
lang: en
title: Choose a Projects layout for the decision at hand
summary: Match table, board, and roadmap views to the planning question while keeping one shared set of work items.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
  title: About Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - adaptable table, board, and roadmap
  - high-density table layout
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/customizing-views-in-your-project
  title: Customizing views in your project (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - kanban board
  - timeline-style roadmap
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

## Scenario

A regional health software team is preparing a quarterly release. Engineers need a compact queue of issues, the delivery lead wants to see work move through review, and directors need a date-oriented view of the release. The team has one project with the same issues and pull requests, but each group needs a different way to inspect them.

## What you need to know

### A project is a shared planning surface

GitHub Projects is a flexible tool for planning and tracking work. A project can contain references to issues and pull requests from GitHub repositories, along with draft issues created directly in the project. Its views present that work in different ways. A view changes how the team sees and groups items. It does not create a separate copy of each issue for each audience.

Project data can include built-in issue metadata and custom fields. Teams might track status, priority, target date, iteration, or a short operational note. A project can save multiple views, each with its own layout and filtering. This makes it possible to give a triage group a backlog view while maintaining a separate release view for planning. Changes to linked issue information can synchronize with the project, and edits made through a project can be reflected on the issue.

This shared model matters during handoffs. If an engineer updates the status of an issue, a view that groups by status can show the new position. A board is not a second workflow database. Treat the item and its fields as the work record, and treat views as useful windows onto that record.

### Table, board, and roadmap answer different questions

A table is a high-density grid. It is useful when someone needs to scan many items and compare fields such as status, assignee, label, priority, and date. It resembles a spreadsheet, but its rows are project items connected to GitHub work. It works well for triage, filtering a backlog, or checking whether an issue has an owner.

A board arranges items in columns. A team commonly groups columns by a status field such as Backlog, Ready, In progress, and Done. This gives a quick picture of flow and makes blocked or overloaded stages easier to spot. A board emphasizes movement between groups. It is less suitable than a table when a reviewer must compare many independent fields across a large list.

A roadmap presents items on a timeline. It is useful when the question is how planned work relates to target dates or release windows. It can help reveal overlaps and sequencing concerns, but a target date is a planning value, not proof that the work is complete or that a dependency is satisfied. Keep the underlying issue and status current.

| Layout | Strongest use | Typical review question |
|---|---|---|
| Table | Dense inspection and filtering | Which urgent issues have no assignee? |
| Board | Workflow and stage visibility | Where is work accumulating? |
| Roadmap | Date-oriented planning | Which work is planned for each release window? |

### Views can be tailored without splitting the work

Project views can filter, sort, group, and display selected fields. A team may save a release view that filters to a milestone or target quarter, while keeping a general backlog view for daily triage. The saved view can be named for its purpose so that teammates know what question it answers. Avoid creating a new project for every meeting if one shared project and carefully named views are enough.

The view should expose the information needed for a decision. A board grouped by status is useful only if statuses have clear meanings and the team updates them. A roadmap with dates that nobody owns can create false confidence. A table with too many custom fields can be hard to scan. Choose a small set of fields and a clear filter, then adjust when users cannot answer the intended question.

Projects can also show charts through insights. Charts use items in the project as their source data and can be filtered and customized. They can summarize the current plan, but they inherit the quality of the item data. If teams leave stale issues in the project or use inconsistent statuses, a polished chart will still report misleading progress.

## How it works in practice

The release lead starts with a project containing repository issues and pull requests for a quarterly release. First, the lead creates or opens a table view and checks that the relevant item fields are visible. A filter limits the view to the release work. Sorting by priority brings urgent work to the top, while the assignee field exposes ownership gaps. This is the best view for a triage meeting where participants need to scan and compare records.

Next, the delivery lead creates a board view for the same project and groups items by Status. The team reviews the columns and agrees what each status means. An issue in Ready means its acceptance details are clear and someone can begin. In progress means work is active. Review means a change awaits review. Done is reserved for completed work. Those meanings are local working agreements, so the project description or team documentation should explain them.

Finally, the lead adds a roadmap view for the release planning conversation. Items with dates appear against the timeline. The team looks for several large work items assigned to the same window and asks whether the schedule is plausible. A date on the roadmap is a forecast. The lead records uncertainty explicitly in a field or status update instead of presenting the date as a commitment that the system guarantees.

The lead can navigate to the project, open the view menu, choose a layout, and configure the view’s fields and grouping. The exact menu labels can change as GitHub evolves, so focus on the operation: create a view, select the layout, choose the fields, and apply useful filters. Save the view with a name such as “Release triage” or “Quarterly roadmap.” Share it with the team so other members return to the same configured perspective.

For example, the table might expose this operational snapshot:

| Item | Status | Priority | Assignee | Target date |
|---|---|---|---|---|
| Rotate signing key | Ready | High | Unassigned | 2026-12-18 |
| Upgrade API client | In progress | Medium | A. Chen | 2026-12-22 |
| Update runbook | Review | Low | R. Singh | 2026-12-20 |

The first row reveals a handoff problem: high-priority work has no owner. The board helps the team discuss stage capacity. The roadmap helps the lead question whether the key rotation and API upgrade can safely share a change window. Each view supports a distinct decision using the same linked items.

## Common pitfalls

- **Treating a view as a separate task list.** Views display project items. Keep the source issue or pull request current so all perspectives agree.
- **Choosing a board for every question.** A board is strong for flow, while a table is better for scanning many fields and a roadmap for dates.
- **Reading a roadmap date as a guarantee.** Dates express a plan. Confirm dependencies, owners, and risk separately.
- **Building views with no stated audience.** Name each saved view for its purpose and remove fields that do not help that audience decide.
- **Trusting a chart built from stale records.** Review item scope and field consistency before presenting project insights.

## Exam focus

- Select a table when the task is dense review, sorting, or comparing item fields.
- Select a board when the team needs a visual view of workflow stages.
- Select a roadmap when the planning question centers on dates and sequencing.
- Explain that multiple views can present shared project work from different angles.

## Summary

- GitHub Projects connects planning views to issues, pull requests, and project fields.
- Table, board, and roadmap layouts support different decisions.
- Saved views can filter and organize shared work without duplicating it.
- Dates and charts are useful only when the underlying records remain accurate.
- Match the layout to the audience’s immediate planning question.
