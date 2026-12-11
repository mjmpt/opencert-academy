---
id: sfadmin-l-6.3
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: en
title: Sharing settings and the organisation wide defaults model
summary: "Set organisation wide defaults, role hierarchy, and sharing rules so record access matches the business structure."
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

A security review finds account records visible to the whole org, support cases locked from the account owners who must see them, and a departed managers team still inheriting access. The administrator maps the sharing model from defaults through roles to rules and grants, then opens and closes access deliberately with before and after tests per role.

## What you need to know

### Organisation wide defaults set the baseline

Each object has a default sharing level: private, public read only, public read write, or controlled by parent. Private starts locked. Public starts open. The review found lead and account defaults wider than the business intended, inherited from an early setup nobody revisited. Defaults apply org wide instantly, so the administrator changed them in a window with role tests ready, not as a casual weekday click.

Defaults are org wide baselines. Review them like production code, with tests ready.

### Roles create the hierarchy grant path

The role hierarchy grants users access to records owned by subordinates in the tree. Managers see team work without owning it. A stale hierarchy after reorganisations grants yesterday teams to today managers. The departed managers access traced to role assignment lagging the org chart. Role maintenance therefore belongs in joiner, mover, and leaver batches, with quarterly hierarchy reviews against the current chart.

Role hierarchy is living structure. Reorgs without role updates grant stale access.

### Sharing rules open precisely where defaults close

Sharing rules grant additional view or edit access by owner criteria or record criteria, scoped to users, roles, groups, or territories. They widen access beyond defaults without changing the baseline for everyone else. The support case visibility fix used a rule by account owner team instead of flipping cases public. Criteria based rules need testing with criteria records at the boundary, not samples from the middle.

Rules widen surgically. Test boundary records, not easy samples, before trusting criteria.

### Manual sharing handles the exceptions

Users with share rights can grant specific records to specific people or groups for a defined need. Manual shares solve named exceptions without bending org wide rules. They need expiry discipline, because exception shares become permanent access by forgetting. The administrator inventoried manual shares on sensitive objects and removed shares whose ticket justification had closed. Exceptions without reviews become the next audit finding.

Manual shares are named exceptions needing expiry reviews. Unreviewed exceptions become findings.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the sharing model review and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Map defaults, hierarchy, rules, and manual shares, then fix access with role based proof.

1. Export current organisation wide defaults per object with the business expectation beside each.
2. Review role assignments against the current org chart and correct stale hierarchy grants.
3. Replace over wide defaults or public settings with private plus targeted sharing rules.
4. Inventory manual shares on sensitive objects and remove expired justifications.
5. Test access as each affected role with owned, subordinate, and unrelated records.

```sql
SELECT Id, Name, OwnerId FROM Account WHERE OwnerId IN (SELECT Id FROM User WHERE UserRoleId != null) LIMIT 10
SELECT Id, CaseNumber, OwnerId, AccountId FROM Case WHERE IsClosed = false LIMIT 10
SELECT Id, Name, UserRoleId, ManagerId FROM User WHERE IsActive = true LIMIT 10
```

The queries sample the sharing inputs. Accounts and cases show owners whose records hierarchy and rules act upon. Users with roles and managers show the tree the grants follow. Testing access questions means opening sessions as owners, managers, and unrelated users against these record sets. Sharing design is proven in sessions, while Setup screens only state intentions.

| Sharing layer | Grants | Review habit |
|---|---|---|
| Org wide default | Baseline for all records | Windowed changes with role tests |
| Role hierarchy | Downward visibility | Quarterly chart alignment |
| Sharing rule | Criteria based widening | Boundary record tests |
| Manual share | Named exception | Expiry review per share |

## Common pitfalls

- **Flipping defaults public to fix one team.** Everyone gains access. Use rules for surgical widening.
- **Letting roles lag reorganisations.** Stale managers keep access. Align hierarchy in lifecycle batches.
- **Testing rules on middle samples.** Boundaries break criteria. Test edge records deliberately.
- **Forgetting manual shares.** Exceptions harden into findings. Review expiry per share.
- **Proving sharing from Setup screens.** Sessions as roles are evidence. Test owned and unrelated records.

## Exam focus

- Set organisation wide defaults deliberately per object sensitivity.
- Maintain role hierarchy alongside the org chart in lifecycle batches.
- Widen access with criteria based sharing rules tested at boundaries.
- Govern manual shares with expiry reviews and removal of stale exceptions.

## Summary

- **Organisation wide defaults set the baseline**: Each object has a default sharing level: private, public read only, public read write, or controlled by parent.
- **Roles create the hierarchy grant path**: The role hierarchy grants users access to records owned by subordinates in the tree.
- **Sharing rules open precisely where defaults close**: Sharing rules grant additional view or edit access by owner criteria or record criteria, scoped to users, roles, groups, or territories.
- **Manual sharing handles the exceptions**: Users with share rights can grant specific records to specific people or groups for a defined need.
- Prove the end state as an affected user and record before and after values in the ticket.
