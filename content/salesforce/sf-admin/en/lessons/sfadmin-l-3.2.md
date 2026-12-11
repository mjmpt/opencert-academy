---
id: sfadmin-l-3.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: en
title: Campaigns and lead management for marketing
summary: "Configure campaigns, lead capture, assignment, and conversion so marketing sourced pipeline is measurable."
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

Marketing reports strong campaign results while sales disputes the numbers, leads sit unworked for weeks, and converted leads lose their source history. The administrator fixes campaign member rules, lead assignment speed, and conversion mapping together, because each leak alone understates the same pipeline marketing is asked to defend at the quarterly review.

## What you need to know

### Campaigns group people around an effort

A campaign represents a marketing effort with budgets, dates, and member statuses. Contacts and leads join as members with responses tracked per person. Campaign hierarchy rolls child results into parents for programme reporting. Member status discipline matters: sent, responded, and converted mean different things in different orgs, and sloppy status use makes response rates fiction. The audit standardised three statuses and mapped old values before touching counts.

Campaign numbers are only as honest as member statuses. Standardise statuses before reporting rates.

### Leads enter through capture points that must agree

Web forms, imports, and integrations create leads with source fields that decide routing and reporting. Inconsistent source values such as three spellings of the same channel split attribution beyond recognition. Required fields at capture, picklist discipline on source, and duplicate checks at entry protect the top of the funnel. The worst leak was a web form writing free text sources while reports grouped by picklist values nobody filled.

Capture discipline decides attribution honesty. Free text sources fragment every report.

### Assignment speed decides lead survival

Round robin and rules based assignment distribute new leads to owners with notification. Slow or manual assignment lets leads cool while competitors answer. The administrator timed the path from web submission to owner notification and found a nightly batch step nobody remembered adding. Moving assignment to real time routing with alerting cut first response from days to minutes, which sales felt before marketing saw the report improve.

Measure submission to owner notification. Batch delays hide inside otherwise correct routing.

### Conversion maps lead truth into customer records

Converting a lead creates or links account, contact, and opportunity records and maps custom lead fields across. Poor mapping loses source and campaign history at the exact moment revenue attaches. The fix mapped source and campaign identifiers onto the opportunity and tested conversion on copies before permitting production conversions. Post conversion reports then attribute revenue to the efforts that actually sourced it.

Conversion mapping is attribution plumbing. Test the copies before the pipeline depends on them.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the marketing funnel repair and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Fix campaign statuses, lead capture, assignment timing, and conversion mapping as one funnel.

1. Standardise campaign member statuses and map legacy values with marketing sign off.
2. Constrain lead source to a governed picklist and fix the web capture form.
3. Move assignment from nightly batch to immediate routing with owner alerts.
4. Map source and campaign fields through conversion and test on lead copies.
5. Reconcile campaign influenced pipeline before and after for the quarterly review.

```sql
SELECT LeadSource, COUNT(Id) lead_count FROM Lead GROUP BY LeadSource ORDER BY lead_count DESC LIMIT 15
SELECT Id, Name, Status, OwnerId, CreatedDate FROM Lead WHERE IsConverted = false ORDER BY CreatedDate ASC LIMIT 10
SELECT CampaignId, CampaignMemberStatus, COUNT(Id) members FROM CampaignMember GROUP BY CampaignId, CampaignMemberStatus LIMIT 15
```

The queries expose each funnel leak separately. Lead source groupings show fragmentation from free text entries. Unconverted leads ordered by age show the assignment backlog marketing and sales argued about. Campaign member groupings show status discipline per effort. Together they let the administrator fix capture, routing, and statuses with counts attached instead of opinions exchanged in meetings.

| Funnel stage | Admin control | Failure symptom |
|---|---|---|
| Capture | Forms and source picklists | Fragmented attribution |
| Assignment | Routing rules and alerts | Old unworked leads |
| Campaign members | Status definitions | Inflated response rates |
| Conversion | Field mapping | Revenue loses its source |

## Common pitfalls

- **Reporting response rates on mixed statuses.** Standardise member statuses first or rates are fiction.
- **Accepting free text lead sources.** Attribution fragments instantly. Govern the picklist at capture.
- **Leaving assignment in nightly batches.** Leads cool while waiting. Route immediately and alert owners.
- **Converting without mapping checks.** Source history dies at revenue creation. Test copies first.
- **Fixing one leak and reporting victory.** Funnel leaks compound. Measure capture to conversion together.

## Exam focus

- Standardise campaign member statuses before trusting response rates.
- Govern lead capture fields and sources at every entry point.
- Route leads immediately with owner alerts and age monitoring.
- Map attribution fields through conversion and test on copies.

## Summary

- **Campaigns group people around an effort**: A campaign represents a marketing effort with budgets, dates, and member statuses.
- **Leads enter through capture points that must agree**: Web forms, imports, and integrations create leads with source fields that decide routing and reporting.
- **Assignment speed decides lead survival**: Round robin and rules based assignment distribute new leads to owners with notification.
- **Conversion maps lead truth into customer records**: Converting a lead creates or links account, contact, and opportunity records and maps custom lead fields across.
- Prove the end state as an affected user and record before and after values in the ticket.
