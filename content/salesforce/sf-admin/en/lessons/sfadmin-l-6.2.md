---
id: sfadmin-l-6.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.2]
lang: en
title: Reports, report types, and filters that answer cleanly
summary: "Build report types, filters, groupings, and summaries so business questions get one trusted answer."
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
  - url: https://help.salesforce.com/s/articleView?id=reports_defining_report_types.htm&language=en_US&type=0
    title: "Create a Custom Report Type in the Legacy Custom Report Type Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Create a Custom Report Type", "Quick Find", "related object"]
  - url: https://help.salesforce.com/s/articleView?id=reports_enhanced_defining_report_types.htm&language=en_US&type=5
    title: "Create a Custom Report Type in the Enhanced Custom Report Type Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Enhanced Custom Report Type Builder", "Quick Find", "Click to relate another object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Reporting ticket: building executive pipeline reports that executives actually trust
The VP of Sales asks for one monthly report showing Open Pipeline by Region and Stage, Deals with zero Activity in the past 30 days, and Win Rate percentage per Account Executive. Today, three managers export CSVs into spreadsheets because they get slightly different numbers from Salesforce reports built on mismatched **Report Types** and conflicting date filters. You need to pick the right **Report Format**, build a clean **Custom Report Type** (with or without related records), add **Cross Filters** and **Summary Formulas**, and organize reports in governed **Report Folders**.
:::

## Choose the right Report Format for the question

Every Salesforce report uses one of four structural formats:

| Report format | Structure | Supports Charts & Dashboards? | Best suited for |
|---|---|---|---|
| **Tabular** | Flat list of rows (like a spreadsheet) | Only if a Row Limit is set | Exporting CSVs, mailing lists, simple audit checklists |
| **Summary** | Rows grouped by 1 to 3 fields + subtotals | **Yes** (Bar, Line, Donut, Funnel) | Pipeline by Stage, Open Cases by Priority, Owner totals |
| **Matrix** | Rows AND columns grouped (2D pivot grid) | **Yes** | Revenue by Region (rows) × Fiscal Quarter (columns) |
| **Joined** | Up to 5 report blocks sharing a common object | **Yes** | Comparing `Open Opportunities` side by side with `Open Cases` per Account |

Start with **Summary** for most operational reporting. Reach for **Matrix** when comparing values across two dimensions (such as Quarter versus Product Family), and reserve **Joined** reports for side-by-side multi-object views on a single screen.

## Standard versus Custom Report Types (inner vs outer joins)

A **Report Type** defines which objects and fields are available in the Report Builder. Standard Report Types cover common pairs automatically (such as `Opportunities`, `Accounts with Contacts`, or `Cases`).

Build a **Custom Report Type** from Setup by entering `Report Types` in Quick Find and selecting **Report Types** when you need:

- Objects linked with **with or without** relationships (a **left outer join**, such as `Accounts with or without Opportunities` to spot inactive customers that have zero pipeline).
- Control over which fields appear (or custom lookup fields via **Add fields related via lookup**). In the enhanced builder, open the saved report type and select **Edit Layout**; in the legacy builder, select **Edit Layout** on the detail page.
- Three- or four-object chains (up to **4 objects** deep in one Custom Report Type).

In the brief's scenario, answering "Which Accounts have zero Activity in 30 days?" fails if you use a standard `Accounts with Activities` report (inner join), because inactive Accounts drop out completely. Use either a **Cross Filter** (`Accounts WITHOUT Activities`) or a Custom Report Type configured as `Accounts with or without Activities`.

## Sharpen answers with Cross Filters, Buckets, and Summary Formulas

Three built-in Report Builder features replace fragile spreadsheet exports:

- **Cross Filters**: filter a parent object by the presence or absence of child records (`Opportunities WITHOUT Opportunity Contact Roles`, or `Accounts WITH Open Cases`). Cross Filters run cleanly without creating custom rollup fields.
- **Bucket Columns**: group field values into temporary reporting categories right inside the report (for example, grouping `Amount` into `Small < 10k`, `Mid 10k-50k`, `Enterprise > 50k`) without adding a formula field on the object.
- **Row-Level Formulas vs Summary Formulas**: a **Row-Level Formula** calculates one value per record (limit 1 per report), such as `CloseDate-CreatedDate`. A **Summary Formula** calculates across grouped subtotals (such as `Win Rate % = WON:SUM / RowCount`), supporting `PARENTGROUPVAL` and `PREVGROUPVAL` for period-over-period comparisons.

## Govern access through Report Folders

Salesforce controls who can see and edit reports via **Report Folders**, never individual report-level permissions:

- **Viewer**: can run and read reports inside the folder.
- **Editor**: can view, edit, and add reports inside the folder.
- **Manager**: full control including renaming, deleting, and managing folder sharing.

Share folders with **Roles**, **Roles and Subordinates**, or **Public Groups** instead of naming dozens of individual users. Remember one fundamental rule: **folder sharing controls who can open the report definition; record sharing (OWD/Role Hierarchy/Sharing Rules) always controls which rows that user actually sees inside the report.**

:::warning Check the Scope filter ("My" vs "All") before calling a report broken
A classic support ticket reads "My Opportunity report shows 4 deals instead of 400." Almost always, the report's built-in **Show Me** filter is set to `My opportunities` instead of `All opportunities` (or the Close Date range is locked to `Current FQ`). Check standard report filters first before debugging sharing rules.
:::

:::predict A sales ops manager wants a single report listing every Account that has **no** open Opportunities right now so SDRs can start outbound prospecting. Which reporting technique delivers the exact list with zero schema changes?
Create an **Accounts** report and add a **Cross Filter** specifying `Accounts without Opportunities`, then add a sub-filter `Status equals Open` (or `Closed equals False`). Cross Filters support `with` and `without` logic natively without needing a Custom Report Type or custom field.
:::

## Validate numbers against a known baseline

Before delivering any executive report, reconcile three sanity checks: verify the **Show Me** scope and **Date** filter (`All Time` vs `Current FY`), confirm currency conversion settings in multi-currency orgs, and spot-check two individual Opportunities against the summary subtotal. Save official reports inside clearly named, shared team folders and restrict `Create and Customize Reports` carefully if governance matters.

## Optimize report performance and Lightning Report Builder habits

As org data grows into millions of rows, poorly filtered reports slow down browsers and hit Salesforce query timeouts. Teach report authors four simple speed habits:

1. **Always narrow the Date range**: filter on `Current FQ`, `Last 90 Days`, or `Last 365 Days` instead of leaving every operational report set to `All Time`.
2. **Filter on indexed fields first**: fields such as `Id`, `Name`, `OwnerId`, `CreatedDate`, `LastModifiedDate`, Lookup/Master-Detail IDs, and **External ID** fields execute far faster than `Contains` filters on unindexed long text fields.
3. **Avoid excessive Formula fields inside filters**: filtering on complex cross-object formulas forces Salesforce to scan far more rows.
4. **Use Report Subscriptions thoughtfully**: replace five executives manually refreshing the same heavy matrix report every Monday at 09:00 with a single **Report Subscription** scheduled at 06:30 off-peak.

When managing **Custom Report Types**, remember that adding a **new custom field** to an object does **not** automatically appear inside existing Custom Report Types. Open the Custom Report Type layout editor in Setup and drag the newly created field into the layout section (a frequent reason users ask "I created `Renewal_Tier__c` yesterday, why is it missing in my report builder?").

## Keep Report Folders organized across departments

Without lightweight folder governance, orgs accumulate hundreds of abandoned reports named `Copy of Pipeline v3` within a year. Adopt a clear top-level folder structure:

- **`Executive Official`** (Manager: Admins/Ops; Viewer: Leadership): audited, board-ready reports that feed official dashboards.
- **`Sales Operations` / `Service Operations`** (Editor: Team Leads; Viewer: Team): shared operational trackers updated cleanly each quarter.
- **`Admin Audit & Data Quality`** (Admins only): hygiene checks such as `Contacts Missing Email`, `Frozen Users`, and `Open Duplicate Record Sets`.
- **`Archive`** (restricted): retired reports kept temporarily for reference before permanent deletion.

Review active reports once every six months to remove unused duplicates, confirm **Report Subscriptions** point only to active recipients, and document any **Summary Formulas** or **Row-Level Formulas** directly inside the report description so future analysts understand every calculation without guessing.

:::exam-lens Know Cross Filters, Bucket Columns, and Folder permissions
Exam questions frequently test: **Tabular** (needs row limit for dashboard), **Summary** (grouped rows), **Matrix** (row + column groups), **Joined** (up to 5 blocks); **Custom Report Types** for `with or without` (left outer join) up to 4 objects; **Cross Filters** (`WITHOUT` child records); **Bucket Columns** (no schema change); and **Report Folder** sharing (**Viewer / Editor / Manager**).
:::
