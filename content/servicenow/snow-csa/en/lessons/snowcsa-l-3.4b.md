---
id: snowcsa-l-3.4b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.4]
lang: en
title: "Dashboards and Platform Analytics indicators"
summary: "Assemble dashboards from visualizations and indicators, govern who sees them, and keep indicator definitions honest over time."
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

Leadership wants one page showing open P1s, breaches this week, and backlog by group, refreshed without manual exports. The administrator builds a dashboard from saved visualizations, adds indicator based scores for the breach measure, sets visibility for the duty management group, and proves the numbers against lists. Two months later the team changes the breach definition, and the dashboard history shows exactly when the line moved.

## What you need to know

### Dashboards organise visualizations for an audience

Dashboards are canvasses for organizing and sharing data visually. They contain data visualizations, filters, and other visual elements arranged for one audience and one set of questions. A dashboard is not a report with decorations: its widgets keep their own definitions, and the canvas adds arrangement, audience, and optional filters. Owners curate widgets ruthlessly, because a dashboard carrying retired measures trains leadership to distrust every number on the page, including the sound ones.

A dashboard is an owned canvas. Curate widgets like configuration, with an owner.

### Indicators turn definitions into tracked scores

Indicator scores can be viewed or analyzed in Platform Analytics data visualizations and KPI Details. An indicator source is a filtered record set from one table or view, and the indicator computes a score such as a count over time with targets and breakdowns. That structure suits service level style measures where the definition must stay stable while scores accumulate. Changing the source filter rewrites history meaning, so definition changes are versioned decisions announced to dashboard consumers, not quiet edits by an analyst under deadline pressure.

Indicator definitions are contracts over time. Change them announced, never quietly.

### Visibility follows roles and access rules

Dashboard visibility decides who may open the canvas, while table access rules decide which rows each viewer contributes to counts. A leadership dashboard can therefore show different totals to different viewers without any error. Report_view style access controls exist for exactly this sensitivity in some deployments. Administrators prove dashboards with ordinary accounts from each audience, not only with an administrator account that sees everything and flatters the design.

Prove dashboards per audience account. Admin views hide access differences.

### Real time scores trade freshness for load

You can view some Platform Analytics scores in real time when real time scores are enabled, visible in KPI Details and some visualizations. Real time answers now questions during an outage, while scheduled collection answers trend questions at lower load. Choosing real time for every widget on a leadership page wastes capacity and still goes stale between page loads. The administrator matches freshness to the decision: outage bridges get live views, monthly reviews get collected history.

Match freshness to the decision. Live scores for incidents, collected history for trends.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the duty management dashboard and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Build the duty management dashboard with one indicator score and prove it as two different audience users.

1. List the three leadership questions and map each to a saved visualization or indicator.
2. Create the breach indicator from its filtered source with a stated target.
3. Assemble the dashboard canvas and set group visibility for duty managers.
4. Open the dashboard as a duty manager test account and reconcile widget counts with lists.
5. Open it as an ordinary agent account and record which widgets disappear or change.

```text
Dashboard: Duty management overview
Widget 1: Open P1 single score (live list definition)
Widget 2: SLA breaches this week (indicator score)
Widget 3: Backlog by assignment group (bar visualization)
Visibility: duty managers group; rows filtered per viewer access
```

The canvas entry separates live definitions from collected indicator history. That separation tells the next administrator which widget to rebuild after an outage and which widget must never be redefined quietly because its history is the audit trail.

| Element | Definition lives in | Change risk |
|---|---|---|
| Visualization | Report definition | Changes current view only |
| Indicator | Source filter plus formula | Rewrites meaning of history |
| Dashboard | Canvas arrangement and visibility | Audience trust in all widgets |
| Interactive filter | Viewer session state | Meeting arguments over different numbers |

## Common pitfalls

- **Redefining an indicator quietly.** History changes meaning. Announce definition changes to consumers.
- **Proving dashboards only as administrator.** Access rules differ per viewer. Test each audience.
- **Stuffing retired widgets onto canvases.** Dead measures poison trust in live ones. Curate ruthlessly.
- **Demanding real time for monthly reviews.** Freshness costs load. Match it to the decision.
- **Confusing canvas sharing with row access.** Dashboard visibility and table ACLs are separate gates.

## Exam focus

- Build dashboards as owned canvases for a named audience.
- Use indicators for stable measures with history and targets.
- Prove visibility and row counts per audience account.
- Announce indicator definition changes like policy changes.

## Summary

- The duty management dashboard comes first: read the current state before changing anything.
- **Dashboards organise visualizations for an audience**: Dashboards are canvasses for organizing and sharing data visually.
- **Indicators turn definitions into tracked scores**: Indicator scores can be viewed or analyzed in Platform Analytics data visualizations and KPI Details.
- **Visibility follows roles and access rules**: Dashboard visibility decides who may open the canvas, while table access rules decide which rows each viewer contributes to counts.
- **Real time scores trade freshness for load**: You can view some Platform Analytics scores in real time when real time scores are enabled, visible in KPI Details and some visualizations.
- Prove the end state with a fresh check as the affected user where access is involved.
