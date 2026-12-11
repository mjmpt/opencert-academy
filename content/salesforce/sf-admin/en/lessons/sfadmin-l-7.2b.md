---
id: sfadmin-l-7.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: en
title: Approval processes and date formulas for governed work
summary: "Route approvals with criteria, approvers, and field updates, and compute dates that survive calendars and time zones."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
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

Discount approvals arrive at the wrong manager, approved deals keep draft pricing until someone retypes it, and a days open formula turns negative overnight for another region. The administrator rebuilds approval routing from amount criteria, adds final approval field updates, and rewrites the date formula with explicit day handling tested across regions.

## What you need to know

### Approval processes route by criteria

An approval process defines entry criteria, approval steps with approvers, and final or recall actions. Amount thresholds route large discounts to finance while small ones stop at managers. Selection method and approver assignment decide whether one approver or any approver suffices. The wrong manager fault traced to criteria reading the owner manager field after a reorg, not to step design. Criteria fields need the same lifecycle reviews as roles.

Criteria fields rot with reorganisations. Review routing fields whenever managers move.

### Final approval actions close the loop

Approval steps can update fields on approve, reject, or final approval, locking the approved values into the record. Without final actions, humans retype approved pricing and drift returns. The rebuild stamped approved discount and price book on final approval, and the quote flow read stamped values only. Approval behaviour users can verify on the record beats email folklore about what finance agreed in a thread.

Stamp approved values on final approval. Downstream steps must read stamps, not memory.

### Date formulas handle days deliberately

Date and datetime formulas differ around time zones and partial days. TODAY minus a date field counts whole days between dates. Datetime differences need care with NOW and regional offsets. The negative days fault came from comparing a datetime in one zone to a date in another. Rewriting with explicit date extraction and testing records across regions fixed the ageing report that support staffing depends on.

Dates and datetimes are different instruments. Test ageing formulas across representative regions.

### Approvals and flows share governance

Modern orgs route some approvals through flows while legacy processes still run others. Mixed estates confuse owners about which tool owns a decision. The administrator inventoried active processes and flows by object action, named one owner per decision, and documented escalation paths. Governance prevents double approvals where a flow and a process both stamp the same field with different values during the same save.

One decision, one owning tool. Inventory flows and processes by object action together.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the approval routing rebuild and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Rebuild discount approval routing with final stamps and region tested date formulas.

1. Inventory active approval processes and flows per object with owning tools named.
2. Repoint criteria to current manager fields and test routing at threshold boundaries.
3. Add final approval field updates stamping discount and price book values.
4. Rewrite the days open formula with explicit date handling and regional tests.
5. Run one approval from submission to quote and verify stamps and ageing values.

```text
Approval entry: Amount > 100000 AND DiscountPct__c > 0.15
Steps: direct manager, then finance approver queue
Final action: stamp ApprovedDiscount__c and ApprovedPriceBook__c, lock pricing fields by validation
Date formula: TODAY()-DATEVALUE(CreatedDate) with regional test records
```

The entry criteria show threshold routing in testable form. Steps name manager then finance queue, matching the business escalation. Final actions stamp approved values so quotes read decisions instead of threads. The date formula extracts a date value before subtracting from today, avoiding datetime zone surprises. Boundary tests at exactly 100000 and across regions prove the expressions behave as the tickets require.

| Approval part | Decision | Fault it prevents |
|---|---|---|
| Entry criteria | Amount and discount thresholds | Wrong manager routing |
| Approver steps | Sequence and selection method | Approvals lost in queues |
| Final actions | Stamp approved values | Retyped pricing drift |
| Date formula | Explicit date extraction | Negative ageing by region |

## Common pitfalls

- **Letting criteria fields rot after reorgs.** Routing follows stale managers. Review criteria in lifecycle batches.
- **Approving by email folklore.** Stamps on records are the decision. Update fields on final approval.
- **Mixing dates and datetimes casually.** Zones create negative ageing. Extract dates deliberately.
- **Running flows and processes on one decision.** Double stamps conflict. Name one owner tool per action.
- **Testing thresholds from the middle.** Boundaries reveal off by errors. Test just above and below limits.

## Exam focus

- Route approvals by maintained criteria fields with named approver steps.
- Stamp approved values with final approval actions for downstream use.
- Handle date and datetime formulas with explicit regional tests.
- Govern flows and approval processes as one inventory per object action.

## Summary

- **Approval processes route by criteria**: An approval process defines entry criteria, approval steps with approvers, and final or recall actions.
- **Final approval actions close the loop**: Approval steps can update fields on approve, reject, or final approval, locking the approved values into the record.
- **Date formulas handle days deliberately**: Date and datetime formulas differ around time zones and partial days.
- **Approvals and flows share governance**: Modern orgs route some approvals through flows while legacy processes still run others.
- Prove the end state as an affected user and record before and after values in the ticket.
