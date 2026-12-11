---
id: sfadmin-l-3.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: en
title: Lead conversion, campaign hierarchy, and attribution
summary: "Handle lead conversion edge cases, campaign hierarchies, and influenced pipeline reporting without losing history."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At quarter end marketing claims influenced pipeline that finance cannot find, converted leads arrive with blank campaign history, and a programme campaign double counts its children. The administrator untangles conversion mapping, parent campaign rollup, and member status rules, then produces one attribution report both teams sign. The work is careful definitions backed by queries, not new campaign objects.

## What you need to know

### Conversion choices shape the created records

Sales users may create a new account and contact on conversion or link existing ones. Each choice changes deduplication risk and reporting. Linking to existing records preserves customer history. Creating new records risks splitting one customer across two accounts. The runbook now forces a duplicate search before conversion during the quarter end push, with merge governance for the inevitable misses. Exam scenarios test recognising when linking beats creating.

Search before you convert. Linking preserves history. Creating risks split customers.

### Campaign hierarchies roll results upward

Child campaigns roll members, responses, and budget actuals into parent campaigns according to campaign settings. Double counting appears when parents and children both attach to the same opportunity attribution. The fix reported at child level for tactics and at parent level for programmes, never summing both levels into one grand total. Documenting which level each report reads ended the finance dispute without changing a single campaign record.

Never sum parent and child levels together. Report each level for its own question.

### Member statuses carry the attribution story

A lead or contact who responded to a child campaign carries that status into conversion history when mapping preserves it. Blank or default statuses erase the story at the moment it matters. The quarter end push audited converted leads for missing member status and repaired the capture defaults that left responses unrecorded. Attribution reports then read member history instead of guessing from opportunity dates.

Blank member status at conversion means lost attribution. Audit converted records for blanks.

### Influenced pipeline needs a written definition

Finance and marketing argued past each other because influenced meant different windows and touch rules per team. The administrator wrote one definition with window days, required member status, and campaign level, then built the report to that definition. Numbers stopped moving between meetings because the definition stopped moving. Most attribution disputes are definition disputes wearing report clothing.

Write the attribution definition first. Reports built on moving definitions never agree twice.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the attribution definition fix and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Define attribution once, fix conversion mapping, and report at the agreed campaign level.

1. Write the influenced pipeline definition with window, status, and level rules.
2. Audit recently converted leads for blank source and campaign history.
3. Repair conversion mapping and capture defaults that dropped member status.
4. Split programme reports by parent level and tactic reports by child level.
5. Reconcile the signed report against finance opportunity totals.

```sql
SELECT Id, Name, LeadSource, ConvertedAccountId, ConvertedOpportunityId FROM Lead WHERE IsConverted = true AND ConvertedDate = THIS_QUARTER LIMIT 15
SELECT CampaignId, COUNT(Id) members, SUM(IsResponded) responses FROM CampaignMember GROUP BY CampaignId LIMIT 15
SELECT Id, Name, ParentId, Type FROM Campaign WHERE IsActive = true LIMIT 15
```

The queries verify the attribution chain. Converted leads show whether account and opportunity links landed. Campaign member groupings show responded counts per effort. Campaign rows with ParentId show the hierarchy finance double counted. The signed definition then tells reviewers which rows each report may sum. Attribution becomes arithmetic instead of argument when these three views agree.

| Attribution part | Rule | Trap |
|---|---|---|
| Conversion link | Search then link existing | Split customers from blind creates |
| Hierarchy rollup | Report one level at a time | Summing parent plus children |
| Member status | Recorded at capture | Blank history at conversion |
| Definition | Written before reporting | Numbers moving between meetings |

## Common pitfalls

- **Converting without duplicate search.** Split customers follow. Search first, link deliberately.
- **Summing parent and child campaigns.** Double counting looks like growth. Report levels separately.
- **Leaving member status blank at capture.** Attribution dies quietly. Default and audit the field.
- **Debating reports before definitions.** Write window and touch rules first, then build.
- **Fixing attribution in opportunity fields alone.** Member and campaign history carry the story. Keep both.

## Exam focus

- Search for duplicates before lead conversion and prefer linking.
- Report campaign hierarchy at one level per question, never summed together.
- Preserve member status and source history through conversion mapping.
- Publish one written attribution definition that reports implement.

## Summary

- **Conversion choices shape the created records**: Sales users may create a new account and contact on conversion or link existing ones.
- **Campaign hierarchies roll results upward**: Child campaigns roll members, responses, and budget actuals into parent campaigns according to campaign settings.
- **Member statuses carry the attribution story**: A lead or contact who responded to a child campaign carries that status into conversion history when mapping preserves it.
- **Influenced pipeline needs a written definition**: Finance and marketing argued past each other because influenced meant different windows and touch rules per team.
- Prove the end state as an affected user and record before and after values in the ticket.
