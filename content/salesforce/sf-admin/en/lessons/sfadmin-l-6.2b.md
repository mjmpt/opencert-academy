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
  - url: https://help.salesforce.com/s/articleView?id=sf.rd_folders_share_enhanced.htm&language=en_US&type=5
    title: "Share a Lightning Report or Dashboard Folder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Share a Lightning Report or Dashboard Folder", "Open the folders list", "folder access level"]
  - url: https://help.salesforce.com/s/articleView?id=sf.analytics_folder_access_chart.htm&language=en_US&type=5
    title: "Compare Access Levels for Report and Dashboard Folders"
    checked: 2026-12-23
    expect: ["Compare Access Levels", "View reports or dashboards in the folder", "Share a folder"]
  - url: https://help.salesforce.com/s/articleView?id=000331273&language=en_US&type=1
    title: "Resolve common errors for Dashboard Components"
    checked: 2026-12-23
    expect: ["Data Not Available", "Common with Dynamic Dashboards"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Analytics ticket: executive dashboard shows different numbers to two regional directors
Two regional VPs open the exact same **Sales Executive Dashboard** at 09:00 Monday. The US VP sees `$4.2M` in Open Pipeline, while the EMEA VP sees `$1.8M`, or an error saying "You don't have access to the source report." Meanwhile, leadership asks for the dashboard to refresh automatically every Monday morning and land in their inbox. You need to explain **Dynamic Dashboards vs Running Users**, configure **Dashboard Filters**, set up **Dashboard Subscriptions**, and verify source **Report Folder** access.
:::

## Running User decides whose data the Dashboard displays

Every Salesforce Dashboard pulls its data from underlying **source reports** and executes those reports under a single security context called **View Dashboard As** (the **Running User**). This choice is the single biggest driver of dashboard behavior and security:

| "View Dashboard As" mode | Security context used | Who sees the same numbers? | Platform limit note |
|---|---|---|---|
| **Me** (fixed user) | Dashboard creator's access | Everyone with folder access sees the **creator's** view | Unlimited standard dashboards |
| **Another person** (fixed user) | Named executive/service user | Everyone with folder access sees **that named user's** view | Breaks if that user is **deactivated** |
| **The dashboard viewer** (**Dynamic Dashboard**) | Each **logged-in viewer's** own access | Each user sees **only rows they have access to** | Edition-capped (for example, 5 Enterprise / 10 Unlimited) |

Think carefully about the security impact before choosing a **System Administrator** as a fixed Running User on a widely shared dashboard. Even if OWD on Opportunities is `Private`, **a fixed Admin Running User shows aggregated data from every deal in the org** to anyone who can view that Dashboard Folder (though clicking into a source report still enforces the viewer's own record sharing).

When executives explicitly ask "show me global totals for the board, no drill-down leakage," use a fixed Running User with an appropriate role. When regional managers need "only my region's pipeline inside one shared dashboard," use a **Dynamic Dashboard** (`View Dashboard As: The dashboard viewer`) so one dashboard serves every region securely without cloning five copies.

## Add Dashboard Filters instead of cloning dashboards

Rather than maintaining separate `US Pipeline`, `EMEA Pipeline`, and `APAC Pipeline` dashboards, add up to **3 Dashboard Filters** (for example, `Billing Country`, `Segment`, or `Fiscal Quarter`) onto a single master dashboard. Users pick a filter value at runtime and every compatible chart recalculates immediately.

Remember one practical quirk with **Dashboard Filters**: you cannot combine **Dynamic Dashboards** with **Scheduled Refreshes / Email Subscriptions** for other users in the same straightforward way, because a Dynamic Dashboard has no single Running User to compute a shared cached snapshot. Each viewer gets fresh data computed for their own security context when they open it.

## Subscriptions, Refreshes, and Folder separation

Users subscribe themselves (or admins subscribe recipients with the right permissions) to **Report Subscriptions** and **Dashboard Subscriptions** to receive scheduled email snapshots (for example, every Monday at 07:00). Note that To share either folder in Lightning Experience, open the Reports or Dashboards tab, select the folder view in the left panel, find the folder, open its actions menu, and choose **Share**. Salesforce stores **Dashboard Folders** separately from **Report Folders**:

- A fixed Running User’s permissions determine dashboard data. A viewer with access to the Dashboard Folder may see a chart but receive **Data Not Available** when opening it if they lack access to the source report folder.
- However, if that user clicks **"View Report"** to drill down into underlying rows, Salesforce checks **Report Folder** access and blocks them if the source report lives in a private or unshared folder.
- On a **Dynamic Dashboard**, the viewer **must** have access to **both** the Dashboard Folder and the underlying source Report Folders, or widgets render access errors. In the folder share dialog, use **Can view**, **Can edit**, or **Can manage**. These correspond to Viewer, Editor, and Manager access. Also confirm the user has permission to run or edit the report. Folder access controls the folder and works with those user permissions.

:::warning Deactivating a fixed Running User breaks scheduled dashboards immediately
As noted in User Lifecycle governance, never deactivate a senior leader or departed admin without first running a quick check for dashboards using them as the **Running User**. A dashboard whose Running User is inactive cannot refresh until reassigned to an active user.
:::

:::predict An admin builds a dashboard with **View Dashboard As** set to `The dashboard viewer` (Dynamic Dashboard) and saves it inside the shared `Sales Leadership` Dashboard Folder. When regional reps open it, two charts fail to load with an insufficient access error. Why?
On a **Dynamic Dashboard**, each viewer runs the underlying source reports under their own permissions. Those reps either lack `Viewer` access to the **Report Folder** holding those two source reports, or lack Read access to the underlying custom object/fields queried by those reports.
:::

## Audit dashboards quarterly for freshness and limits

Once per quarter, review your active **Dynamic Dashboard** count against your edition limit (retiring unused drafts so teams stay under the cap), verify every fixed Running User is an active account (or dedicated reporting persona), and confirm stale dashboards that have not been viewed in 6 months are archived into a `Z_Archive` folder.

## Design dashboards executives actually read

Technical correctness gets you halfway; clear visual layout ensures leaders actually use the dashboard during forecast meetings. Follow three simple layout rules when building Lightning Dashboards:

- **Answer one question per row**: place top-level KPI **Metric** and **Gauge** tiles across Row 1 (`Open Pipeline`, `Win Rate %`, `Closed Won YTD`), trend **Line/Column** charts across Row 2, and operational drill-down **Lightning Tables** on Row 3.
- **Limit components thoughtfully**: a clean dashboard with **6 to 9 components** loads quickly and tells one cohesive story. If leaders ask for 20 charts covering both Sales and Support, split them into two focused dashboards.
- **Show consistent units and reference dates**: add a concise **Component Subtitle** (for example, `Converted USD | Current Fiscal Quarter`) so no regional director compares EUR against USD or QTD against YTD by mistake.

Note also how **Joined Reports** behave on dashboards: a Joined Report can feed a single dashboard chart component (displaying up to one combined metric/grouping view), though it cannot feed every widget type such as complex Lightning Tables with mixed unrelated columns. Keep dashboards backed primarily by **Summary** and **Matrix** source reports for maximum flexibility.

## Troubleshoot stale numbers and missing dashboard widgets

When an executive opens a dashboard and pings the admin channel saying "this number is wrong," diagnose in four quick steps before editing any chart:

1. **Check the "As of" refresh timestamp**: fixed-user dashboards display cached snapshots from the last refresh until someone clicks **Refresh** or the next scheduled run completes.
2. **Check the "View Dashboard As" Running User**: confirm whether the dashboard uses a fixed Running User or **Dynamic Dashboard** (`The dashboard viewer`), and check if any Dashboard Filter is currently selected.
3. **Click "View Report" on the questionable chart**: compare the chart's grouped total directly against the underlying source report's **Show Me** scope, **Date** range, and **Filters**.
4. **Verify Folder Sharing and Object FLS**: if a Dynamic Dashboard shows an access error on one tile only, check that viewer's access to that specific source **Report Folder** and the fields displayed in that report.

Documenting your fix and verifying as the affected executive closes reporting escalations with zero guesswork.

:::exam-lens Master Running User vs Dynamic Dashboard rules
Exam scenarios almost always test three facts: **Fixed Running User** lets everyone see that user's data on the dashboard (watch out for Admin oversharing); **Dynamic Dashboard** (`The dashboard viewer`) enforces each viewer's own sharing and has strict **edition limits**; and **Dynamic Dashboards cannot be scheduled** for shared email snapshots to others.
:::
