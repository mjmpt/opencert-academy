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
   Always validate every dashboard by impersonating **each target audience role** (e.g., Duty Manager vs Tier-1 Agent) in TEST, never solely as `admin`.
4. **Match freshness to the operational need**: enable **Real-time scores** selectively on live incident bridge widgets (`Open P1 right now`), while keeping scheduled collection on weekly/monthly executive trends so you do not hammer database load needlessly.

### Standard Reporting vs Platform Analytics (PA) architecture

Exam questions regularly ask why a standard report cannot answer a question that **Platform Analytics (formerly Performance Analytics)** handles natively:

- **Standard Reports query live transactional tables right now**: if you run a report asking "How many incidents were `In Progress` at midnight on each day of last quarter?", a live table query struggles because tickets keep changing state every hour. Standard reports excel at **current snapshots** (`Active = true` right now) and simple creation/resolution timestamps (`Opened on`).
- **Platform Analytics stores scheduled historical snapshots (`pa_scores`)**: an **Indicator Source** defines a clean base query (such as `Incident.Open`), **Automated Indicators** run via scheduled Data Collector jobs to store daily or hourly counts, and **Breakdowns** pre-aggregate slices (`Priority`, `Assignment group`) so executives see reliable historical trends over months without scanning millions of live rows at page load.
- **Platform Analytics Workspace Dashboards vs Legacy Homepages**: modern Next Experience Dashboards support cleaner sharing, inline tabs, Unified Filters, and responsive grids, replacing legacy Homepages that triggered heavy table-wide queries on every login.

### Failure modes and exam-option differentiation

Three dashboard traps test administrator judgment repeatedly:

- **Granting Dashboard `Can View` and expecting hidden table data to appear**: sharing a dashboard lets an analyst open the canvas, yet widgets powered by restricted HR or Security tables still render empty or display security notices unless the viewer holds the required `read` and `report_view` ACL roles.
- **Forgetting to wire Interactive / Unified Filters cleanly**: placing an Interactive Filter widget on a dashboard only slices widgets whose reports opt into **"Follow interactive filter"** and target the matching table (or configured `task` hierarchy). If one chart ignores the filter, check its widget settings before rebuilding the query.
- **Forgetting Data Collector job verification**: if a newly deployed PA Indicator displays "No data available" in TEST, verify that the **Data Collection Job** ran cleanly and that the Indicator Source condition matches non-zero rows rather than blaming dashboard sharing permissions.

### Worked migration and verification checklist (`DEV -> TEST -> PROD`)

When promoting a new Executive Service Dashboard across instances, never recreate widgets by hand in Production. Follow a repeatable four-step workflow:

1. **Capture all artifacts in an Update Set**: move the Dashboard (`pa_dashboards`), tabs, layout, Report definitions, Interactive Filters, and PA Indicator definitions together from DEV into TEST (using **Unload Dashboard** when needed for classic dashboard metadata).
2. **Run initial PA historical collection in TEST**: verify that the Indicator Source collects non-zero scores across `Targets` and `Breakdowns` (`Priority`, `Assignment group`) and that **KPI Details** renders trend lines accurately.
3. **Check `Follow interactive filter` on every report widget**: slice the TEST dashboard by `Assignment group = Network Operations` and confirm every intended chart updates together.
4. **Impersonate both Duty Manager and Tier-1 Agent in TEST**: confirm canvas sharing (`Can View`), Interactive Filter interaction, and `report_view` ACL enforcement work cleanly without admin privileges.

### Additional exam-option check: Dashboard Tabs, Thresholds, and KPI Signals

When reviewing Platform Analytics indicators on an executive dashboard, keep **Targets**, **Thresholds**, and **KPI Signals** clear: a **Target** defines the desired goal line (such as `95% SLA met`), a **Threshold** triggers alerts when scores cross personal or global limits (`< 90%`), and **KPI Signals** spot statistically unusual spikes or drops across collected snapshots so operations leads investigate real anomalies instead of noisy daily fluctuations.

```text
Dashboard Governance Blueprint: Duty Management Overview
  Widget 1: Open P1 Count            -> Live Single Score visualization (real-time bridge metric)
  Widget 2: Weekly SLA Breaches      -> Automated Platform Analytics Indicator + Target line
  Widget 3: Open Backlog by Group    -> Bar visualization + Interactive Assignment Group filter
  Sharing:  Group "Duty Managers" (View); Platform Analytics Lead (Edit)
  Validation: Verified via impersonation as Duty Manager AND standard ITIL Analyst in TEST, confirming Interactive Filter widgets slice matching reports and table ACLs hide restricted rows cleanly.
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
