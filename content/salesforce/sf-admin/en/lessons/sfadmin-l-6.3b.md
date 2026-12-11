---
id: sfadmin-l-6.3b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: en
title: Troubleshooting record access and sharing failures
summary: "Diagnose why users can or cannot see records by walking defaults, hierarchy, rules, and field access in order."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/reports-dashboards-quick-look/learn-about-reports-and-dashboards
    title: "Learn About Reports and Dashboards (Trailhead)"
    checked: 2026-12-11
    expect: ["Learn About Reports and Dashboards", "running user"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a launch week, half the sales team cannot see launch accounts they must call, while a test user sees accounts from a territory they left last month. The administrator walks the access stack in order for a named record and user pair, finds separate faults per symptom, and fixes each at its own layer instead of opening one broad setting that trades a launch blocker for a security finding.

## What you need to know

### Walk the stack in fixed order

Record access resolves through ownership, organisation wide defaults, role hierarchy, sharing rules, manual shares, and team or territory grants, with parent controlled detail records following masters. Object and field permissions then decide capability on visible records. Walking in that order for one user and one record pair turns arguments into findings. The launch fault was a role move that removed hierarchy access, while the stray access was a manual share nobody expired.

Fixed order diagnosis beats setting roulette. User record pair first, layers second, change last.

### Cannot see and cannot edit are different faults

Visibility comes from sharing. Capability comes from object and field permissions plus page layouts. A user who sees a record but cannot edit the phone field needs field level fixes. A user who cannot find the record needs sharing fixes. Launch week tickets mixed both, and opening edit permissions for invisible records changed nothing except audit risk. Naming which fault each reporter has halves the fix list instantly.

Seeing records and acting on fields are separate layers. Diagnose the layer the ticket actually reports.

### Parent controlled records obey masters

Detail records in master detail relationships inherit sharing from their master record. Opportunity products and custom detail children follow the parent opportunity or account access. Users surprised that they cannot see a detail line while seeing its sibling usually met a different relationship type, a lookup child with independent sharing. Relationship type therefore belongs in the access walk before any rule edits.

Detail access follows masters by design. Lookup children stand alone. Know the relationship first.

### Territories and teams add targeted grants

Territory assignment and account teams grant named groups record access aligned to selling structures. Stale territory membership grants yesterday territories to moved reps. The stray access user belonged to a territory assignment the reorg should have removed. Territory reviews join lifecycle batches for the same reason role reviews do: structures move faster than grants unless someone owns the alignment habit.

Territory grants need lifecycle reviews. Moved reps otherwise keep selling access to old ground.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the record access troubleshooting and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Walk the access stack for two user and record pairs and fix each fault at its layer.

1. Pick one cannot see pair and one should not see pair with exact user and record ids.
2. Walk defaults, hierarchy, rules, manual shares, and relationship type for the first pair.
3. Check object and field permissions separately for the cannot edit symptoms in the queue.
4. Remove the expired manual share and stale territory grant behind the stray access.
5. Retest both pairs as the named users and attach session evidence to the tickets.

```sql
SELECT Id, Name, OwnerId FROM Account WHERE Id = '001000000000001'
SELECT Id, Name, UserRoleId FROM User WHERE Id IN ('005000000000001', '005000000000002')
SELECT Id, OpportunityId, Product2Id FROM OpportunityLineItem WHERE OpportunityId IN (SELECT Id FROM Opportunity WHERE AccountId = '001000000000001') LIMIT 10
```

The queries anchor the walk. The account row names the record and owner. User rows name roles for the affected pair. Line items show detail records whose access follows the parent opportunity by master detail design. With owners and roles fixed in evidence, each sharing layer can be confirmed or cleared in order. Guessing stops when the pair and the stack are written down.

| Fault layer | Symptom | Fix at layer |
|---|---|---|
| Defaults and hierarchy | Record invisible to team | Role moves or default review |
| Sharing rules | Group misses criteria records | Boundary criteria test and fix |
| Manual share | Stale person sees record | Expire or remove share |
| Field permissions | Sees record, cannot edit field | Permission and layout fix |

## Common pitfalls

- **Opening public access for visibility tickets.** Launch speed trades for findings. Walk the stack first.
- **Mixing cannot see with cannot edit.** Layers differ. Name the fault per reporter before changing settings.
- **Ignoring relationship type for detail records.** Masters govern detail sharing. Verify before adding rules.
- **Leaving manual shares and territories stale.** Moved users keep access. Review in lifecycle batches.
- **Changing settings without pair evidence.** Record user and record ids first, then walk layers.

## Exam focus

- Walk ownership, defaults, hierarchy, rules, shares, and relationships in fixed order.
- Separate record visibility faults from object and field permission faults.
- Account for master detail inheritance in detail record access questions.
- Review manual shares and territory grants in lifecycle batches.

## Summary

- **Walk the stack in fixed order**: Record access resolves through ownership, organisation wide defaults, role hierarchy, sharing rules, manual shares, and team or territory grants, with parent controlled detail records following masters.
- **Cannot see and cannot edit are different faults**: Visibility comes from sharing.
- **Parent controlled records obey masters**: Detail records in master detail relationships inherit sharing from their master record.
- **Territories and teams add targeted grants**: Territory assignment and account teams grant named groups record access aligned to selling structures.
- Prove the end state as an affected user and record before and after values in the ticket.
