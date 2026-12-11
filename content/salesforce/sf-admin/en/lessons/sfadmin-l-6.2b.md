---
id: sfadmin-l-6.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.2]
lang: en
title: Dashboards, running users, and refresh discipline
summary: "Build dashboards with correct running users, dynamic views, and refresh habits so metrics match viewer access."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/reports-dashboards-quick-look/learn-about-reports-and-dashboards
    title: "Learn About Reports and Dashboards (Trailhead)"
    checked: 2026-12-11
    expect: ["Learn About Reports and Dashboards", "running user"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A dashboard shows the company total to every regional manager who opens it, then shows stale numbers after refresh complaints pile up. The administrator investigates the running user, rebuilds the dashboard with dynamic visibility where needed, and documents refresh timing, so each viewer sees correct data at a known freshness.

## What you need to know

### Dashboards visualise underlying reports

Dashboard components read reports and display charts, metrics, and tables around a theme. Component filters can narrow a shared report per viewer context. A dashboard is only as correct as its source reports, populations, and freshness. The scandal total traced to a source report without territory filters displayed under an admin running user, not to a chart fault. Fix the reports first, then the dashboard tells the truth in colour.

Dashboard faults usually live in source reports. Reconcile components to queries before styling.

### Running user decides visible rows

Each dashboard runs as a running user whose access determines data shown to all viewers. An admin running user shows the whole org to every viewer, which leaked totals between regions. Dynamic dashboards instead run as the logged in user, so each viewer sees only permitted rows. Choosing dynamic costs refresh control and edition considerations, while a fixed running user needs deliberate trust in every viewer. The choice is a security decision with a performance price tag.

Running user is a security choice. Admin running users leak by design to all viewers.

### Refresh timing decides freshness trust

Dashboards hold a last refreshed timestamp and update when refreshed by entitled users or on schedules where available. stale dashboards drive confident wrong decisions in monday meetings. The rebuild added visible refresh guidance on the dashboard description and a morning refresh habit for the leadership copy. Component level freshness notes beat hoping viewers guess that last weeks chart still rules the quarter.

Publish freshness with the dashboard. Stale numbers users trust are worse than missing numbers.

### Subscriptions deliver dashboards to inboxes

Dashboard subscriptions email snapshots to chosen recipients on schedules. Subscription recipients see the running user data regardless of their own access in some configurations, which needs the same security review as running user choice. The administrator audited subscription lists against regional boundaries and removed cross region subscribers. Delivery convenience never outranks row visibility rules.

Audit subscription recipients like running users. Mail leaks exactly like screen leaks.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the dashboard running user fix and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Rebuild the leadership dashboard with secure running user choice and published freshness rules. Two regional managers open the same dashboard side by side at the end, because row separation proof needs both sessions visible together for the sign off.

1. Reconcile each dashboard source report against its query before touching charts.
2. Replace the admin running user with dynamic dashboards per region where appropriate.
3. Audit subscription recipients against territory visibility rules.
4. Publish refresh timing and owner guidance on the dashboard description.
5. Verify the same dashboard as two regional managers and confirm row separation.

```sql
SELECT OwnerId, COUNT(Id) deals, SUM(Amount) pipeline FROM Opportunity WHERE IsClosed = false GROUP BY OwnerId ORDER BY pipeline DESC LIMIT 10
SELECT StageName, SUM(Amount) pipe_by_stage FROM Opportunity WHERE IsClosed = false GROUP BY StageName LIMIT 10
```

The queries are the dashboard truth test. Pipeline by owner shows what a dynamic dashboard should show each manager for their territory. Pipeline by stage without owner filtering shows what the old admin running user leaked to everyone. Comparing the two result sets explains the scandal total in one screen. Chart building follows only after running user and source report questions close.

| Dashboard choice | Viewer sees | Use when |
|---|---|---|
| Fixed running user | That users permitted rows | Trusted leadership audience |
| Dynamic dashboard | Own permitted rows only | Regional managers self serve |
| Admin as running user | Org wide rows for everyone | Almost never publicly |
| Subscription mail | Running user snapshot | Recipients audited like viewers |

## Common pitfalls

- **Trusting charts over source reports.** Components inherit report faults. Reconcile sources first.
- **Running dashboards as admin for convenience.** Totals leak to every viewer. Choose dynamic or trusted fixed users.
- **Hiding refresh timing.** Stale dashboards mislead confidently. Publish freshness and ownership.
- **Subscribing cross region managers casually.** Mail leaks like screens. Audit recipients by territory.
- **Troubleshooting viewers instead of running users.** Row mismatches follow running user choice. Check it first.

## Exam focus

- Reconcile dashboard components to underlying report queries first.
- Choose running users as security decisions, dynamic where rows must separate.
- Publish refresh timing, freshness, and dashboard ownership.
- Audit subscription recipients against visibility rules.

## Summary

- **Dashboards visualise underlying reports**: Dashboard components read reports and display charts, metrics, and tables around a theme.
- **Running user decides visible rows**: Each dashboard runs as a running user whose access determines data shown to all viewers.
- **Refresh timing decides freshness trust**: Dashboards hold a last refreshed timestamp and update when refreshed by entitled users or on schedules where available.
- **Subscriptions deliver dashboards to inboxes**: Dashboard subscriptions email snapshots to chosen recipients on schedules.
- Prove the end state as an affected user and record before and after values in the ticket.
