---
id: sfadmin-l-2.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: en
title: Relationships, rollups, and junction objects
summary: "Choose lookup, master detail, and hierarchy relationships correctly and use rollup summaries without breaking sharing."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Finance asks why opportunity totals on accounts drift from the sum of their opportunities, and support wants cases linked to contracts without losing the link when a contract owner changes. The administrator reviews three relationships on live objects, finds a lookup where a master detail was intended, and explains the sharing and rollup consequences before anyone rebuilds a field that reports already depend on.

## What you need to know

### Lookup keeps records independent

A lookup field links one record to another while both sides keep independent owners, sharing, and lifecycles. Deleting the parent does not delete the child, and the child can be reparented by editing the field. Lookups suit optional links such as a case optionally raised against a contract. The cost is discipline: nothing rolls up automatically, and reports must join through the relationship to aggregate child values.

Optional independent links are lookups. If deletion or totals must follow the parent, look again.

### Master detail binds child lifecycle and sharing

In a master detail relationship the detail record belongs to one master, inherits sharing from the master, and is deleted with it. Roll up summary fields on the master can count or sum detail children automatically. That power is exactly why the choice matters: turning a lookup into a master detail later is a rebuild, and sharing surprises appear when child records suddenly follow the master owner. The account opportunity totals needed a careful review for this reason.

Master detail is a sharing and lifecycle decision first, a field type second. Approve it as such.

### Hierarchy relationships link records of the same object

A hierarchy field lets a record reference another record of the same object, building trees such as account hierarchies or category trees. Self joins in reports and rollups behave differently from cross object links. Using a plain lookup to the same object loses the hierarchy semantics that tools expect. Choose hierarchy where the tree itself is the business structure, and document the root record rules so inline editing cannot orphan branches.

Trees need hierarchy fields. Flat same object lookups lose the structure tools rely on.

### Rollup summaries follow master detail rules only

Roll up summary fields exist only on the master side of a master detail relationship. They count, sum, minimum, or maximum detail children and recalculate as children change. Where a lookup exists, a flow or trigger does the aggregation instead, with different timing and failure behaviour. Exam scenarios hinge on this single rule: no rollup without master detail. The finance drift traced to a lookup plus a manual spreadsheet total, not to a broken rollup at all.

No master detail, no roll up summary field. Aggregation then belongs to automation with known timing.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the relationship and totals audit and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Audit the live relationships and fix the totals design with the sharing consequences stated.

1. List the relationship fields on Account, Opportunity, Case, and Contract with their types.
2. Confirm which links are lookup, master detail, or hierarchy and record deletion behaviour per link.
3. Rebuild the account totals as a roll up summary only after finance approves master detail sharing.
4. Add a lookup from Case to Contract for optional linkage and verify reparenting works.
5. Reconcile account totals against a report sum and attach both numbers to the ticket.

```sql
SELECT Id, Name, Opportunity_Count__c, Total_Won_Amount__c FROM Account WHERE Opportunity_Count__c > 0 LIMIT 10
SELECT Id, Name, Amount, AccountId FROM Opportunity WHERE IsClosed = false LIMIT 10
```

The queries expose the design fault numerically. Account roll up fields show stored totals. The Opportunity sample shows child amounts and their AccountId link. Reconciling the two row sets proves whether totals followed the children or drifted in a spreadsheet. In the fixed design the roll up fields recalculate from the master detail children, and this pair of queries becomes the monthly reconciliation habit.

| Relationship | Sharing | Deletion | Rollup |
|---|---|---|---|
| Lookup | Independent per record | Child survives parent loss | None built in |
| Master detail | Follows the master | Detail deleted with master | Summary fields supported |
| Hierarchy | Same object tree rules | Tree rules per design | Same object only |

## Common pitfalls

- **Choosing master detail for convenience totals.** Sharing and deletion change with it. Approve consequences first.
- **Expecting rollups on lookup children.** They cannot exist there. Automation aggregates instead with different timing.
- **Using plain lookups for trees.** Hierarchy semantics are lost. Match the field to the structure.
- **Rebuilding fields that reports use without checking.** Report definitions break. Inventory references first.
- **Trusting stored totals without reconciling.** Query children and masters together and compare numbers.

## Exam focus

- Distinguish lookup, master detail, and hierarchy by sharing and deletion behaviour.
- Allow roll up summaries only on master detail parents.
- Approve relationship changes as sharing decisions with finance and support owners.
- Reconcile stored totals against child sums after any rebuild.

## Summary

- **Lookup keeps records independent**: A lookup field links one record to another while both sides keep independent owners, sharing, and lifecycles.
- **Master detail binds child lifecycle and sharing**: In a master detail relationship the detail record belongs to one master, inherits sharing from the master, and is deleted with it.
- **Hierarchy relationships link records of the same object**: A hierarchy field lets a record reference another record of the same object, building trees such as account hierarchies or category trees.
- **Rollup summaries follow master detail rules only**: Roll up summary fields exist only on the master side of a master detail relationship.
- Prove the end state as an affected user and record before and after values in the ticket.
