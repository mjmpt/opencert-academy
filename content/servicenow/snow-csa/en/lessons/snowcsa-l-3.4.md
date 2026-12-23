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

:::brief Service Review Dispute: Why the Monthly P1 Report Missed Half of Last Month's Outages
Leadership asks how many Priority 1 incidents **opened last month** per Assignment Group. The chart presented in the meeting filters on `Active is true`, counting only P1s still open *today* and completely omitting every P1 already resolved last month. Writing the exact operational question first, choosing the right chart type, reconciling totals against a matching list, and respecting `report_view` ACLs prevents misleading executive reporting.
:::

## Designing a report around one exact operational question

Every ServiceNow report (or **Data Visualization** in Platform Analytics) rests on four explicit choices:
1. **Data Source / Table**: pick the exact table (`incident`, or parent `task` when spanning mixed work types, or a reusable **Report Source**).
2. **Filter Conditions**: match the **exact business question**:
   - *"P1s opened last month"* -> `Opened on Last month AND Priority is 1` (includes resolved and closed tickets!).
   - *"Current open P1 backlog"* -> `Active is true AND Priority is 1`.
3. **Aggregation & Grouping (including Dot-Walking)**: count/sum/average grouped by a local field (`Assignment group`) or a **dot-walked reference field** (`Caller.Company`, `Assignment group.Manager`).
4. **Visualization Type**: match chart family strictly to the analytical claim.

### Choosing the right visualization type for the message

| Analytical Question | Best Visualization Type | Anti-Pattern to Reject |
|---|---|---|
| **Compare discrete categories** (P1 count per Assignment Group) | **Bar / Horizontal Bar** | Pie chart with 15 tiny unreadable slices |
| **Track trend over time** (weekly incidents over a quarter) | **Line / Area / Trend** | Pie chart (cannot express chronological time order) |
| **Part-to-whole share** (3 to 5 categories summing to 100%) | **Pie / Donut** (few slices only) | Using Pie when categories overlap or exceed ~6 items |
| **One headline KPI right now** (currently open P1 count) | **Single Score** | Multi-column raw list widget |
| **Cross-tabulate two dimensions** (Priority x Assignment Group) | **Pivot / Multilevel Pivot** | Unsorted flat list |

## Access rules (`report_view`), sharing, and Interactive Filters

- **Row-level security still applies**: sharing a report (`Me`, `Groups and Users`, or `Everyone`) grants permission to *open the visualization*, yet ServiceNow still enforces table and **`report_view` ACLs** per viewer. An IT Director and a regional analyst opening the exact same report can legitimately see different totals because each only aggregates rows they are authorized to read.
- **Reconcile against a list**: before presenting any new report to leadership, run `incident.list` with the **identical Condition Builder filter** and verify the total row count matches 100%.
- **Interactive Filters on Dashboards**: allow viewers to slice multiple dashboard widgets dynamically (for example filtering by `Assignment group = Network`) without editing the saved report definitions. Always state active dashboard filter selections aloud during reviews so attendees do not argue over mismatched numbers.

```text
Documented Report Contract:
  Question:   How many P1 incidents opened last month, broken down by Assignment group?
  Table:      incident
  Conditions: Opened on Last month AND Priority is 1 (Critical)
  Type:       Horizontal Bar grouped by Assignment group
  Audit:      Matched exact row count against incident.list with identical filter.
```

:::predict Diagnose before checking: why does a shared report show `42` incidents for an `admin` and `18` incidents for a regional manager at the exact same second?
ServiceNow evaluates **read and `report_view` ACLs** dynamically for the viewing user. The regional manager only has access to their region's rows (18), whereas `admin` sees all 42 rows across every region. Always test shared reports by impersonating each target audience role.
:::

:::warning Common ServiceNow reporting pitfalls
- **Filtering on `Active is true` to answer a historical "opened last month" question**: silently excludes every ticket already resolved during that month.
- **Using a Pie chart for time-series trends or 20 assignment groups**: use **Line** for time trends and **Bar** for multi-category comparisons.
- **Publishing a report without checking `report_view` ACLs as a target user**: `admin` tests hide permission gaps where managers see zero or partial rows.
- **Sharing a dashboard without communicating Interactive Filter defaults**: viewers compare unfiltered vs filtered numbers in the same meeting.
- **Saving reports with generic names (`Incidents Report 2`) and blank descriptions**: teammates reuse the wrong selection for future reviews.
:::

:::exam-lens ServiceNow CSA objective snc-3.4 reporting checklist
- Define report Data Source/Table, exact Condition Builder filters (historical `Opened on` vs live `Active`), grouping (including dot-walking across Reference fields), and matching chart types (Bar, Line, Pie, Single Score, Pivot).
- Reconcile report totals against a matching list view and verify sharing visibility alongside row-level / `report_view` ACLs per audience.
- Explain how **Interactive Filters** modify dashboard widgets at runtime without altering underlying report definitions.
:::
