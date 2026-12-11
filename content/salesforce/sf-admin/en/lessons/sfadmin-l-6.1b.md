---
id: sfadmin-l-6.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.1]
lang: en
title: Duplicates, matching rules, and data quality governance
summary: "Run duplicate rules, matching criteria, and merge governance so customer records stay single and trustworthy."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After the merger load, sales sees two accounts for flagship customers, contacts split across both, and reports double count revenue. The administrator tunes matching rules, merges the worst duplicates under governance, and blocks casual re-creation at entry. The cleanup protects opportunities attached to losing records by reparenting them before any merge completes.

## What you need to know

### Matching rules define sameness

Duplicate matching rules compare fields such as name, email, phone, and website with fuzzy settings for spelling variation. Exact rules miss typos. Loose rules flag distinct customers who share generic names. The tuned set matched on normalised email for contacts and normalised account name plus website for accounts, with fuzzy thresholds reviewed against known duplicate pairs from the merger file.

Matching criteria encode what sameness means. Tune them against known pairs, not wishes.

### Duplicate rules act at entry and on demand

Rules can block saves that create duplicates or warn and allow with logging. Blocking suits customer objects where splits corrupt revenue. Warning suits early adoption while teams learn. Running rules on demand over existing records finds the backlog the merger created. The backlog report sized the cleanup at 340 account pairs, which set the merge marathon schedule realistically.

On demand runs size the backlog. Entry rules stop the backlog regrowing.

### Merges need child record governance

Merging accounts reparent related opportunities, contacts, notes, and activities to the winning record and deletes the loser. Attachments and custom children follow rules per object. Merging without checking open opportunities strands ownership conversations. The administrator merged in revenue order with owners notified, verifying child counts on the winner after each batch and keeping a pre merge export for reversal questions.

Merges move children. Verify counts on winners and warn owners before batches.

### External IDs prevent duplicate regrowth

Upsert keys and unique fields stop the same customer reappearing from the next import. Entry duplicate rules catch human creates. Together they close both doors the merger opened. Reporting then joins on single customer records, and revenue stops double counting. Data quality is a maintained state, and the exam tests the pair of controls together rather than either one alone.

External ID upserts plus entry rules close both duplicate doors. One alone leaks.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the duplicate cleanup programme and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Tune matching, merge the backlog under governance, and block regrowth at entry and import. Owners verify their flagship pairs before each batch, because a wrong merge discovered after reparenting costs far more than a delayed batch ever would.

1. Run matching rules on demand and size duplicate pairs per object.
2. Tune criteria against known merger pairs and review false positive samples.
3. Merge backlog in revenue order with child counts verified per winner.
4. Enable entry duplicate rules with block or warn settings per object risk.
5. Confirm flagship accounts are single and revenue reports no longer double count.

```sql
SELECT Name, COUNT(Id) dup_count FROM Account GROUP BY Name HAVING COUNT(Id) > 1 ORDER BY dup_count DESC LIMIT 15
SELECT Email, COUNT(Id) dup_count FROM Contact WHERE Email != null GROUP BY Email HAVING COUNT(Id) > 1 LIMIT 15
SELECT Id, Name, AnnualRevenue FROM Account WHERE Name LIKE '%Northwind%' LIMIT 10
```

The queries find duplication numerically. Account name groupings with counts above one list the split customers. Contact email groupings find people duplicated across surviving accounts. The Northwind sample proves the flagship now resolves to one account with one revenue figure. Merge governance then works from these lists, and owners verify their flagship pairs before batches run.

| Control | Acts when | Best setting |
|---|---|---|
| Matching rule | Comparison definition | Tuned on known pairs |
| Duplicate rule block | Entry of new duplicates | Customer revenue objects |
| Merge | Backlog cleanup | Revenue order with owner notice |
| External ID upsert | Import loads | Stable governed key |

## Common pitfalls

- **Setting fuzzy matching loose without review.** Distinct customers merge wrongly. Sample pairs before enabling.
- **Merging without child checks.** Opportunities strand on losers. Verify reparenting counts per winner.
- **Blocking entry before users learn.** Warnings teach first. Tighten to block once habits form.
- **Cleaning duplicates without upsert keys.** Imports regrow the backlog. Pair cleanup with keys.
- **Merging silently.** Owners lose records without warning. Notify and export before batches.

## Exam focus

- Define sameness with matching rules tuned on known duplicate pairs.
- Run rules on demand to size backlogs before merging.
- Merge under governance with child record verification per winner.
- Block regrowth with entry rules and external ID upserts together.

## Summary

- **Matching rules define sameness**: Duplicate matching rules compare fields such as name, email, phone, and website with fuzzy settings for spelling variation.
- **Duplicate rules act at entry and on demand**: Rules can block saves that create duplicates or warn and allow with logging.
- **Merges need child record governance**: Merging accounts reparent related opportunities, contacts, notes, and activities to the winning record and deletes the loser.
- **External IDs prevent duplicate regrowth**: Upsert keys and unique fields stop the same customer reappearing from the next import.
- Prove the end state as an affected user and record before and after values in the ticket.
