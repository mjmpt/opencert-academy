---
id: ghf-l-025
exam: github-foundations
objective_ids:
- ghf-5.4
lang: en
title: Read project insights as operational evidence
summary: Build and interpret current and historical charts to track project progress and locate bottlenecks.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/viewing-insights-from-your-project/about-insights-for-projects
  title: About insights for Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can view and customize charts that are built from your project's data.
  - Insights does not track items you have archived or deleted.
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/viewing-insights-from-your-project/configuring-charts
  title: Configuring charts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - To change the type of chart, select the Layout dropdown
  - To change the type of chart, select the Layout dropdown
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
A regional software team has missed two release targets, and its director asks whether the cause is growing scope or slow review. The team tracks issues and pull requests in a GitHub Project, but its board view shows only the current queue. You will configure useful charts, explain what their data can establish, and identify what still requires a conversation with the team.
:::

## What you need to know

### Project insights summarize project items

GitHub Projects insights let project viewers build charts from the items in that project. A chart can make a field such as assignee, status, iteration, label, or a numeric estimate easier to compare. The project still contains the underlying work records. A chart is a view over those records, not a separate source of truth and not a measurement of every activity in the engineering organization.

Start with a question. “How many open items are assigned to each team?” suggests a current chart grouped by assignee or team field, with a filter for open status. “Is completed work keeping pace with incoming work?” calls for a historical view over time. Choosing a chart before defining the question often produces attractive but irrelevant output.

### Current and historical charts answer different questions

Current charts show the project’s present item data. They can group current items by fields and apply filters. For example, a chart can show issues by iteration and stack them by label. The chart reflects the current values of those items. If an issue moves to another iteration, the current chart changes with it. This is useful for capacity and allocation discussions, but it does not preserve the earlier assignment as a time series.

Historical charts show changes in item state over time. GitHub documents states including open, completed, closed pull requests, and not planned. A burn up chart can show completed work and remaining work over a period. Historical charts help answer whether completion is rising or whether open work is accumulating. A trend is evidence for investigation, not proof of why the trend occurred.

### Fields determine what a chart can say

The project’s fields shape the analysis. A status field needs consistent values if the team wants a useful status chart. Iteration fields make work periods visible. Labels can group work by category, provided the team applies them consistently. Numeric fields can be aggregated using operations such as sum, average, minimum, or maximum when the chart configuration supports them. These operations have different meanings. Summing estimates can describe total estimated work, while an average may hide a small number of unusually large items.

Filters narrow the chart’s data. A label filter might isolate security work; an assignee filter might focus on a support rotation. Filters also narrow the claim. A chart filtered to one iteration cannot support a conclusion about the whole roadmap. Record the filter conditions when sharing a chart in a review so the audience understands its scope.

### Visibility and data limits matter

Saved charts are available to people who can view the project. Treat a chart as project information, and check the project’s visibility before sharing it outside its intended audience. Insights do not track archived or deleted items. If a team archives completed work aggressively, the current project may no longer contain the records needed for a historical or completion analysis. Decide how the project lifecycle should preserve the evidence before relying on charts for a long-term metric.

Charts also inherit the quality of their inputs. Missing estimates, inconsistent labels, stale status values, and items kept outside the project can distort a conclusion. A chart cannot show work that was never added to the project. Before comparing teams, confirm they use the same project fields and workflow conventions.

### Comparison

| Chart approach | Best question | Main limitation |
|---|---|---|
| Current chart by assignee | Who owns the current queue? | Does not show prior ownership |
| Current chart by iteration | What work is assigned to each period? | Depends on consistent iteration assignment |
| Historical burn up | How are open and completed items changing over time? | Shows trend, not the reason for the trend |
| Filtered label chart | How much visible work has a chosen label? | Misses items without the label |

## How it works in practice

The release team wants a weekly review with two questions: how much work is assigned to the next iteration, and whether completion is keeping up with incoming work. First, confirm that all release issues and pull requests are included in the project. Check that the project uses a maintained status field and that iteration values have a clear time boundary. Ask the team to apply the `release-blocker` label consistently, since a chart cannot infer that meaning from an issue title.

Open the project and choose Insights in the upper-right project controls. Select an existing chart or create a chart for the current queue. In the chart configuration, choose a layout appropriate to the comparison. Set the X-axis to Iteration, and group by Status if the team needs to distinguish planned, active, and completed work. Add a filter for the release label only if the question is specifically about release-labeled work. Save the chart with a title that states its scope, such as “Release items by iteration and status.”

For the second question, configure a historical chart. Set the X-axis to Time and select a historical chart layout, such as the burn up view. Review the project’s time range and the state categories shown. The team can compare how open and completed work changed during the release period. If the trend changes after a review policy change, that timing may justify a closer look, but it does not establish that the policy caused the change.

At the review, the director sees that completed items increased while the open queue also grew. The chart supports a precise follow-up: compare incoming work volume, review wait time, and team capacity for the same period. Those measures may require additional fields, saved views, or a separate operational system. Do not label the chart “review bottleneck” unless it measures review delay directly.

Keep the chart configuration reproducible. Note the project, time window, filters, axis, grouping, and aggregation. When a chart changes after the team updates its workflow, record that change. If an item is archived or deleted, remember that insights do not track it. Retain the project records according to the team’s reporting needs rather than assuming a chart preserves every past item.

### Worked diagnostic: avoid turning a trend into a cause

The director sees completed work increase while the open queue also grows. That chart describes changes in project items over the selected time range; it does not directly measure review wait time or identify why the queue grew. Check the chart layout, time range, filters, and status categories before comparing periods. Then investigate incoming work, review delay, and team capacity with measures that actually represent those questions.

Keep the chart title aligned with what it measures. A title such as “Items by status over time” is safer than “Review bottleneck” unless the data includes review duration. Save the project, filters, axes, grouping, and aggregation with the analysis notes so another person can reproduce it. Archived or deleted items may not be represented, so describe the limits of the underlying project data.

:::predict Evidence: a historical chart shows more completed items and a larger open queue during the same release period. The project has no field for review wait time. Can the director conclude that code review caused the growing queue?
No. The chart shows item trends but does not measure review delay or establish cause. Check the time range and filters, then compare incoming work, review wait time, and capacity using appropriate evidence. Label the chart according to the measures it actually displays.
:::

:::warning Common pitfalls
- **Treating a current chart as history.** Current charts reflect current fields; use a historical chart for change over time.
- **Reading correlation as cause.** A trend suggests a question to investigate, not an explanation.
- **Ignoring filters when presenting results.** State the filter and time period so reviewers can assess scope.
- **Comparing inconsistent teams.** Align field values, labels, and item inclusion before comparing results.
- **Assuming archived items remain in insights.** Plan retention and archiving around the evidence the project needs.
:::

:::exam-lens Exam focus
- Distinguish current charts from historical charts by the question each answers.
- Choose fields, filters, and chart layouts that match the project question.
- Explain why chart results depend on complete and consistent project data.
- Interpret a trend as evidence for investigation rather than proof of a cause.
:::

## Summary

- Project insights visualize items already added to a project.
- Current charts describe present item values; historical charts show state changes over time.
- Filters and field quality limit the scope and reliability of a chart.
- Archived and deleted items are not tracked by insights.
- A chart helps direct investigation, but it does not explain the cause by itself.
