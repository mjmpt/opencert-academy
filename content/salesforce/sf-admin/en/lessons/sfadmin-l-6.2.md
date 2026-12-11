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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The executive team receives three pipeline reports with three different totals on the same morning, each saved by a different manager. The administrator rebuilds one governed report from a clear report type, agreed filters, and visible grouping, then documents what each count includes so the next meeting argues about business instead of arithmetic.

## What you need to know

### Report types decide which records can join

A report type defines the primary object and optional related objects your report can include, with cross object filters optionally excluding records missing related rows. Picking a type without the needed child object makes the question unanswerable no matter how clever the filters look. The pipeline dispute traced to a type lacking opportunity products, so revenue detail could not appear beside headers. Report type selection is architecture, not decoration.

Report type first. Missing objects in the type make questions unanswerable by filters alone.

### Filters define the population honestly

Row filters and cross filters select the record set before grouping and summaries run. Date ranges, stage values, and owner filters must match the business definition in the ticket. Including closed lost deals in pipeline inflates totals invisibly. The governed report named its population in plain language on the description: open opportunities for the quarter by fiscal close date. Named populations end total disputes faster than formatting work.

Name the population in words. Filters nobody can state produce totals nobody trusts.

### Grouping and summaries present the answer

Grouping rows by stage, owner, or month with summary formulas for counts, sums, and averages presents the picture managers scan. Denominator choices matter: win rate over closed deals differs from win rate over all deals. The rebuilt report grouped by stage with amounts summed and a separate win rate summary over closed stages only, each labelled. Formatting never fixes a wrong denominator, and the exam tests that distinction.

Label denominators explicitly. Win rate summaries differ by population, not by chart colour.

### Folders share reports without sharing data blindly

Reports live in folders with view, edit, and manage access. Folder access grants the report definition. Record visibility still follows sharing and permissions for the viewer. A manager with folder access to the pipeline report still saw only their territory rows through sharing, which is correct behaviour users misread as a broken report. Folder governance plus sharing awareness resolves that class of ticket in one explanation.

Folder access shares definitions. Sharing settings still govern rows each viewer sees.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the governed pipeline report and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Rebuild one governed pipeline report with named population, type, filters, and labelled summaries.

1. Write the business question and population definition with the report owner.
2. Choose or build the report type including opportunity products as needed.
3. Set row filters for stages, dates, and owners matching the written definition.
4. Group by stage with labelled amount sums and closed only win rate summary.
5. Place the report in a governed folder and verify totals as two different managers.

```sql
SELECT StageName, COUNT(Id) deals, SUM(Amount) pipeline FROM Opportunity WHERE IsClosed = false AND CloseDate = THIS_QUARTER GROUP BY StageName ORDER BY StageName
SELECT COUNT(Id) closed_deals, SUM(CASE WHEN IsWon THEN 1 ELSE 0 END) won_deals FROM Opportunity WHERE CloseDate = THIS_QUARTER AND IsClosed = true
```

The queries mirror the report logic the builder screens perform. The first groups open quarter pipeline by stage. The second isolates closed deals for the win rate denominator, with won deals counted separately. Reconciling report totals to these query results proves filters and summaries implement the written definition. Managers sign reports they watched reconcile to plain queries first.

| Report part | Decision | Dispute it prevents |
|---|---|---|
| Report type | Objects allowed to join | Missing detail blamed on filters |
| Population filters | Rows included | Three totals same morning |
| Grouping summaries | Presentation and denominators | Win rate arguments |
| Folder sharing | Who opens the definition | Broken report misreads |

## Common pitfalls

- **Building from the wrong report type.** Needed objects cannot join. Architecture first, filters second.
- **Leaving populations unstated.** Totals diverge by hidden filters. Name inclusions in the description.
- **Mixing denominators quietly.** Win rates movement is definitional. Label closed only summaries.
- **Expecting folder access to grant rows.** Sharing still governs visibility. Explain both layers.
- **Formatting before reconciling.** Colours do not fix arithmetic. Query verify, then format.

## Exam focus

- Select report types that include every object the question needs.
- Define populations in words and implement them as explicit filters.
- Group and summarise with labelled denominators per summary.
- Share through folders while respecting record sharing per viewer.

## Summary

- **Report types decide which records can join**: A report type defines the primary object and optional related objects your report can include, with cross object filters optionally excluding records missing related rows.
- **Filters define the population honestly**: Row filters and cross filters select the record set before grouping and summaries run.
- **Grouping and summaries present the answer**: Grouping rows by stage, owner, or month with summary formulas for counts, sums, and averages presents the picture managers scan.
- **Folders share reports without sharing data blindly**: Reports live in folders with view, edit, and manage access.
- Prove the end state as an affected user and record before and after values in the ticket.
