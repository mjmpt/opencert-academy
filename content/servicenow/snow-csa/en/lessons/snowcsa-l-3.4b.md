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

:::brief Executive Ops Request: One Live Duty Dashboard With Historical SLA Breach Trends
Leadership wants a single Platform Analytics dashboard displaying (1) live open P1 count, (2) weekly SLA breach trends over the past 6 months, and (3) backlog by assignment group. Standard point-in-time reports cannot tell you how big your backlog *was* six weeks ago, whereas **Platform Analytics Indicators** capture scheduled time-series snapshots with targets and breakdowns.
:::

## Dashboards vs Reports vs Platform Analytics Indicators

| Capability | Standard Report / Live Data Visualization | Platform Analytics Indicator (Performance Analytics) |
|---|---|---|
| **Primary question answered** | *"What is the state of these records **right now**?"* | *"How has this KPI **trended over time** vs our target?"* |
| **Data collection** | Queries live operational tables on page load | **Scheduled data-collection jobs** store periodic score snapshots from an **Indicator Source** |
| **Historical backlog accuracy** | Cannot reconstruct past open-backlog snapshots accurately | **Exact historical snapshots** preserved day by day / week by week |
| **Targets, Thresholds & Breakdowns** | Basic grouping | Native **Targets**, **Thresholds**, **Forecasts**, and **Breakdowns** (e.g., by Priority, Group) in **KPI Details** |
| **Real-Time Scores option** | Always live | Optional **Real-time scores** toggle for outage bridges (trades higher instance load for live freshness) |

## Governing dashboards, indicators, and audience visibility

1. **Dashboards are owned canvases**: a Dashboard organizes Data Visualizations, Indicator widgets, Interactive Filters, and tabs for a specific audience (`Duty Managers`). Assign a living owner and retire dead widgets promptly so stale charts do not erode leadership trust.
2. **Indicator definitions are historical contracts**: an Indicator reads a filtered **Indicator Source** (table + conditions) and applies an aggregation formula. Silently changing an Indicator Source filter mid-quarter shifts the baseline meaning of every future score against historical snapshots. Treat Indicator edits as versioned, announced change decisions.
3. **Two separate security gates**:
   - **Dashboard Sharing** controls *who can open the canvas* (and view/edit rights).
   - **Table / `report_view` ACLs** control *which underlying records* contribute to live widgets for that viewer.
   Always validate every dashboard by impersonating **each target audience role** (e.g., Duty Manager vs Tier-1 Agent), never solely as `admin`.
4. **Match freshness to the operational need**: enable **Real-time scores** selectively on live incident bridge widgets (`Open P1 right now`), while keeping scheduled collection on weekly/monthly executive trends so you do not hammer database load needlessly.

```text
Dashboard Governance Blueprint: Duty Management Overview
  Widget 1: Open P1 Count            -> Live Single Score visualization (real-time bridge metric)
  Widget 2: Weekly SLA Breaches      -> Automated Platform Analytics Indicator + Target line
  Widget 3: Open Backlog by Group    -> Bar visualization + Interactive Assignment Group filter
  Sharing:  Group "Duty Managers" (View); Platform Analytics Lead (Edit)
  Validation: Verified via impersonation as Duty Manager AND standard ITIL Analyst.
```

:::predict Decide before building: an IT VP asks for a chart showing "how many open incidents were in the backlog on the 1st of every month for the past 12 months." Should you build a standard Report or a Platform Analytics Indicator?
A **Platform Analytics Indicator**. A standard Report queries current live rows (which have since closed or changed state), whereas a Platform Analytics **Indicator** collects and stores historical point-in-time score snapshots on a schedule, enabling accurate backlog trend analysis with targets and breakdowns.
:::

:::warning Common dashboard and Platform Analytics pitfalls
- **Modifying an Indicator Source filter quietly mid-year**: creates misleading jumps or drops against prior collected snapshots; announce definition changes clearly.
- **Testing dashboards exclusively as `admin`**: hides broken widget permissions or ACL-filtered empty charts seen by managers and agents.
- **Turning on Real-Time Scores for every widget on a 20-widget executive dashboard**: adds unnecessary live query load for metrics only reviewed weekly or monthly.
- **Confusing Dashboard Sharing with underlying Table ACLs**: granting view access to a Dashboard does not grant read permission on restricted tables inside its widgets.
- **Leaving retired or broken widgets on a leadership canvas**: one broken chart makes executives distrust every accurate metric beside it.
:::

:::exam-lens ServiceNow CSA objective snc-3.4 dashboards & indicators checklist
- Explain **Dashboards** as owned visual canvases combining live Data Visualizations, **Platform Analytics Indicators**, and Interactive Filters.
- Contrast point-in-time **Reports** against scheduled **Platform Analytics Indicators** (**Indicator Sources**, **Breakdowns**, **Targets**, **KPI Details**, and **Real-time scores** trade-offs).
- Separate **Dashboard Sharing** from underlying **Table / `report_view` ACLs** and verify dashboards across every target audience role.
:::
