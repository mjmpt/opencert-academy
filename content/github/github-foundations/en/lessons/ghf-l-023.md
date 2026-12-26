---
id: ghf-l-023
exam: github-foundations
objective_ids:
- ghf-5.2
lang: en
title: Configure project fields, milestones, and workflows
summary: Use consistent metadata and narrowly scoped built-in workflows to keep a project useful as work changes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
  title: About Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - custom fields to track metadata
  - You can use up to 50 fields
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/automating-your-project/using-the-built-in-automations
  title: Using the built-in automations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - automatically set the status to Todo
  - When issues or pull requests in your project are closed
- url: https://docs.github.com/en/issues/using-labels-and-milestones-to-track-work/about-milestones
  title: About milestones (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - track progress on groups of issues or pull requests
  - milestone's completion percentage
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

:::brief Scenario
A municipal IT department tracks a multi-team identity upgrade in GitHub. Its project has inconsistent status names, duplicate labels, and issues that remain in progress after their pull requests merge. The change coordinator needs reliable metadata for reviews and a small set of automations that reduces routine cleanup without hiding meaningful decisions.
:::

## What you need to know

### Fields describe work in a consistent way

GitHub Projects can use built-in metadata and custom fields. Built-in data includes information associated with linked issues and pull requests, such as assignees, labels, and milestones. Custom fields add team-specific metadata, for example a target date, a priority selection, a numeric estimate, or a short text note. A well-chosen field helps people filter, group, sort, or compare the work.

Before adding a field, define what decision it supports and who maintains its value. A single-select priority field works only if the team agrees what each option means. A target date is valuable when someone reviews it as circumstances change. A free-text field may help capture context, but inconsistent prose is harder to group than a small controlled set of values. Projects currently allow up to 50 fields, including built-in metadata and custom fields, so use that capacity deliberately rather than treating it as a target.

Labels are repository issue metadata used to categorize and filter issues and pull requests. A team might use labels for area, severity, or contribution status. Labels are useful when that classification belongs on the issue and should be searchable in repository issue lists. A project field is useful when a planning value belongs to the project’s view of work, such as a delivery date or a project-specific priority. Avoid maintaining the same concept in both a label and a project field unless there is a clear reason and an owner for synchronization.

### Milestones group repository work toward a target

A milestone groups issues and pull requests in a repository around a goal, such as a maintenance release or an identity migration stage. Its page summarizes open and closed work, a due date, and completion percentage. Milestones can therefore answer questions about a repository’s grouped work. They are distinct from a project view: the project is a flexible planning surface that can span work items, while a milestone is an issue-tracking grouping within a repository.

Milestones do not automatically prove that a release is ready. A completion percentage counts associated work according to its open or closed state. If the team has failed to create issues for important operational tasks, the percentage can look healthy while the release remains unsafe. Keep scope explicit, include the appropriate issues and pull requests, and treat due dates as planning information that needs review.

### Built-in workflows automate specific transitions

Projects includes built-in workflows that can set an item’s Status based on events. Examples include setting newly added items to Todo and setting an item to Done when its issue is closed or its pull request is merged. Two workflows are enabled by default when a project initializes: closing an issue or pull request sets its status to Done, and merging a pull request sets its status to Done.

Other built-in workflows can automatically add repository items that match a filter or archive items that meet configured criteria. These automations address repetitive project maintenance. They do not replace a team’s review of the work itself. Before enabling automatic addition, test the filter conceptually against the intended repository and labels. A broad filter can bring unrelated issues into a project and distort reporting.

Issue status synchronization is a separate setting. When enabled, issue status and a project’s Status field can affect each other as items change. It is off by default for projects without a saved setting. Turning it on does not immediately rewrite every item; synchronization begins when an issue or item changes, or a workflow sets Status. Understand this relationship before using project movement to change issue status, especially when several teams rely on issue state for notifications or triage.

| Tool | Scope | Example use |
|---|---|---|
| Label | Repository issue or pull request | Find identity-related work |
| Milestone | Group of repository issues and pull requests | Track a migration stage and its due date |
| Project field | Project item metadata | Sort project work by target date |
| Built-in workflow | Project event or configured condition | Mark a merged pull request Done |

## How it works in practice

The coordinator first writes down the minimum questions the project must answer: what stage is each item in, which team owns it, and which migration window it targets. Status is already available, so the coordinator standardizes its options rather than adding a second status field. A project custom field captures the migration window using a date or single-select value, depending on how the team plans. Repository labels distinguish identity work from unrelated work, so engineers can find the same category outside the project.

Next, the coordinator creates a repository milestone named for the migration stage and adds its issues and pull requests. The milestone description explains the intended outcome and includes the responsible teams. The due date is set only after the change window is agreed. The milestone page gives reviewers a direct view of the associated open and closed items and the completion percentage. The project still provides a cross-team planning view, while the milestone organizes repository work.

The coordinator opens the project menu and selects Workflows. The default close and merge workflows are reviewed first. If the team wants newly added items to start in Todo, the coordinator enables or configures that workflow. For an issue closed outside the project, status should become Done under the corresponding workflow. The team tests representative changes with a noncritical issue before depending on the behavior in a release review.

Suppose the repository already has hundreds of issues and the team wants relevant new identity issues added automatically. The coordinator builds a narrow filter using a dedicated label, checks that the label is applied consistently, and enables the auto-add workflow. The team then checks project membership after a small number of matching issues arrive. If unrelated work appears, pause the workflow and tighten the filter. Automatic archiving is similarly tied to explicit criteria; confirm the intended retention and visibility behavior before enabling it.

Issue status sync deserves its own decision. If the team wants moving an item between project statuses to update the issue’s status, it can enable synchronization in the Workflows area. The coordinator explains that changes propagate as future events occur and validates the expected mapping. If project Status is only an internal planning field, keep synchronization off so moving an item does not unexpectedly alter the issue status used by other repository processes.

The configuration is ready when a new item enters the correct view, receives a meaningful status, and can be found through the expected label or milestone. Review automation results during ordinary triage. A workflow is part of operations, so its owner should know how to edit or disable it when the team’s process changes.

### Worked diagnostic: verify the project automation's exact transition

The identity-upgrade team reports that an issue stays In progress after its pull request merges. Do not start by adding another status name. Inspect the project's status field values, the workflow trigger and condition, and the item or pull request relationship the automation evaluates. A rule can only apply the intended status if the event reaches it and its condition matches the correct project item. Compare one merged example with one still-open example to identify which step differs.

Keep metadata conventions small and explicit. Duplicate labels or near-identical status names make filters and reports harder to interpret. Define the intended state transitions with the teams that use them, then test the automation with representative items before applying it broadly. A workflow changing project metadata is not proof that the underlying issue is complete; preserve the team's distinction between merged code, remaining follow-up, and finished work.

:::predict Evidence: one issue remains In progress after its pull request merges. The project has a status field, but the coordinator has not checked whether the workflow trigger ran or whether its condition matched that linked issue. What should be inspected first?
Check the workflow run or automation history, its trigger and condition, and the linked issue's current status value. Compare the merged example with a representative item where the transition worked. Only then change the rule; adding another status label without finding the missed transition may preserve the defect.
:::

:::warning Common pitfalls
- **Creating fields without a decision in mind.** Every field needs a purpose and a clear owner for updates.
- **Using labels and custom fields interchangeably.** Choose repository metadata or project planning metadata based on where the value should be used.
- **Assuming a milestone means release readiness.** It summarizes associated issues and pull requests, not unrecorded work or operational risk.
- **Auto-adding with a broad filter.** Narrow the criteria and verify which items qualify before relying on project reporting.
- **Enabling status sync without checking the mapping.** Project movement can affect issue status after synchronization is enabled.
- **Treating a default workflow as an approval gate.** Status updates automate tracking; they do not authorize deployment or validate a change.
:::

:::exam-lens Exam focus
- Distinguish labels, milestones, project fields, and workflows by their purpose.
- Explain how built-in workflows update Status in response to events.
- Recognize the default Done behavior for closed issues and merged pull requests.
- Identify when issue status synchronization can make project changes affect issue state.
:::

## Summary

- Use a small, defined field set that supports real planning decisions.
- Labels classify repository work, while milestones group it toward a goal.
- Project workflows can automate status changes, item addition, and archiving.
- Issue status synchronization is separate and should match the team’s process.
- Check the resulting items and status behavior before depending on automation.
