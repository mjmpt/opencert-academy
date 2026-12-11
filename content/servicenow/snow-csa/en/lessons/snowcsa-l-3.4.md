---
id: snowcsa-l-3.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.4]
lang: en
title: "Reports and visualizations for operational questions"
summary: "Build reports that answer a stated question, choose chart types by message, and avoid the traps that make numbers lie."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/now-intelligence/analytics-center-dashboards.html
    title: "Dashboards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Dashboards are canvasses for organizing and sharing data visually"]
  - url: https://www.servicenow.com/docs/r/now-intelligence/performance-analytics/c_Indicators.html
    title: "Indicators (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Indicator scores can be viewed or analyzed in Platform Analytics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A service review asks how many P1 incidents opened last month per assignment group. The first report counts currently open P1s, which answers a different question and understates the month. The administrator rebuilds the report over opened date with group breakdown, checks the count against a list with the same conditions, and documents the question beside the chart so the next review does not reuse the wrong report.

## What you need to know

### A report answers one question over one selection

A report selects records from a table or view by conditions, then aggregates them by chosen fields. The question decides the selection: incidents opened last month is not incidents currently open, and the two reports differ even with identical colours. Administrators write the question, the table, the conditions, and the grouping into the report description. Without that contract, charts get quoted in meetings for purposes they never measured, and nobody can reconstruct the selection after filters, groups, or fields change.

Write the question into the report. A chart without its selection is an anecdote.

### Chart type carries the message

Bar charts compare categories such as groups or priorities. Line charts show movement over time. Pie style charts show share of a whole and mislead when categories multiply. Single score displays one number for dashboards. Choosing the chart is choosing the claim: trend claims need time axes, comparison claims need categories, and share claims need a defensible whole. The exam expects the administrator to reject a pie chart for monthly trend data and a table listing where a comparison chart was asked for, on message grounds rather than taste.

Match chart type to claim: compare, trend, share, or single value.

### Dot walking reaches fields on related records

Reports can include fields from tables that extend the task table by starting with the parent table, and dot walking builds chains of field names to reach related record fields. An incident report grouped by the caller company uses a chained path from incident to user to company. Role requirements apply: report building needs the reporting roles the instance grants. Access rules still filter what the viewer may see, so a manager report and an agent report over the same table can legitimately differ in rows.

Chained field paths reach related data. Access rules still decide visible rows.

### Filters on dashboards change every widget that accepts them

Interactive filters on dashboards let viewers filter reports dynamically without modifying the original reports. That power creates the review meeting classic: two people look at the same dashboard with different filter states and argue over different numbers. Dashboard owners document the default filter state and train presenters to state it aloud. Report builders separate the stored report definition from the viewer filter state when counts disagree.

State the dashboard filter aloud before quoting numbers from it.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the monthly P1 report and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Build the monthly P1 by group report, prove the count with a matching list, and document the question.

1. Write the review question and selection conditions into the ticket first.
2. Build a bar report of incidents by assignment group for opened last month, priority 1.
3. Run a list with identical conditions and compare the totals.
4. Add the report to a test dashboard and apply an interactive filter to observe the change.
5. Document question, conditions, and grouping beside the saved report.

```text
Question: P1 incidents opened last month, by assignment group
Table: Incident
Conditions: Opened during last month AND Priority is 1
Grouping: Assignment group (bar chart)
Proof: list with same conditions returns the same total
```

The report contract block is the deliverable the meeting actually needs. Question, table, conditions, and grouping travel with the chart, so a later reader can rebuild the selection or reject the chart for a different question without guessing.

| Question type | Chart family | Example |
|---|---|---|
| Trend over time | Line | Incidents per week this quarter |
| Compare categories | Bar | P1 count by assignment group |
| Share of a whole | Pie only with few categories | Resolved by category for one month |
| One headline number | Single score | Open P1 count right now |

## Common pitfalls

- **Answering a monthly question with current open records.** Opened date and current state are different selections.
- **Pie charts for trends or many categories.** Slice overload hides the message. Choose bar or line.
- **Quoting dashboards without filter state.** Interactive filters change numbers silently. State them aloud.
- **Assuming every viewer sees the same rows.** Access rules filter per user. Prove counts per audience.
- **Saving reports without their question.** Undocumented charts get reused for the wrong decision.

## Exam focus

- State the question, table, conditions, and grouping for every report.
- Choose chart type by claim: trend, comparison, share, or value.
- Use dot walking to group by related record fields.
- Reconcile report totals with a list using identical conditions.

## Summary

- The monthly p1 report comes first: read the current state before changing anything.
- **A report answers one question over one selection**: A report selects records from a table or view by conditions, then aggregates them by chosen fields.
- **Chart type carries the message**: Bar charts compare categories such as groups or priorities.
- **Dot walking reaches fields on related records**: Reports can include fields from tables that extend the task table by starting with the parent table, and dot walking builds chains of field names to reach related record fields.
- **Filters on dashboards change every widget that accepts them**: Interactive filters on dashboards let viewers filter reports dynamically without modifying the original reports.
- Prove the end state with a fresh check as the affected user where access is involved.
