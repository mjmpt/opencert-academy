---
id: sfadmin-l-1.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: en
title: Users, list views, and homepage layouts that hold up
summary: "Manage user records, shared list views, and homepage layouts so teams land on useful work instead of blank pages."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A sales team logs in to an empty homepage, their shared pipeline list view vanished after a cleanup, and three new starters cannot find the accounts they own. The administrator traces each complaint to a different layer: homepage component assignment, list view ownership and sharing, and user record setup including role and profile. The ticket closes only when a standard user session shows the homepage, the list, and owned records together.

## What you need to know

### User records carry identity, role, and profile together

A user record combines login identity, manager and role hierarchy position, profile permissions, and license type. Missing role assignment breaks territory and sharing expectations. Wrong profile grants too much or too little. License mismatch blocks logins entirely for the affected features. New starter tickets therefore start with a field by field read of the user record against the provisioning checklist, not with password resets. The role often hides the real fault behind a login problem headline.

Read identity, role, profile, and license as one row. Provisioning faults usually sit in that row.

### List views are shared objects with owners

A list view belongs to an owner, carries filters and visible columns, and is shared according to its settings. Deleting or transferring the owning user can strand a shared view. Filters that reference renamed fields silently return fewer rows, which users report as vanished data. The pipeline list view looked deleted while its filters pointed at a stage value nobody used any more. Checking owner, sharing scope, and filter values in that order resolves most vanished view tickets.

Vanished list views are usually filter, owner, or sharing faults. Check those three before assuming deletion.

### Homepage layouts assign components by app and profile

Lightning homepages show components such as dashboards, tasks, and reports, assigned per app and profile combination. A blank homepage for one profile beside a rich page for another is an assignment fault, not a data fault. The administrator verifies the active homepage for the exact app and profile the user opens, then tests in that users session. Component visibility settings inside the page add a second layer, so a correct assignment can still hide the chart the team expects.

Blank for one profile and busy for another means assignment. Test with the affected profile active.

### Delegation and ownership keep work moving

Approval delegation, task ownership, and record ownership rules decide who acts when someone is away. A user record deactivated without transferring owned list views and records creates the outage pattern in this scenario. Freezing a user stops logins while preserving assignments for investigation. Deactivation belongs after ownership transfer. The order matters because frozen users still own records that reports count, while deactivated users surprise owners who never received their work.

Transfer ownership before deactivating. Freeze first when investigation needs logins stopped today.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the sales team landing restore and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Restore the sales team landing experience layer by layer and prove it as the affected user.

1. Read the three new starter records field by field against the provisioning checklist.
2. Check the pipeline list view owner, sharing scope, and filter values, then fix the stale stage filter.
3. Verify the active homepage assignment for the sales app and the sales profile.
4. Confirm component visibility for the pipeline chart inside that homepage.
5. Log in as a sales user and verify homepage content, list view rows, and owned accounts together.

```sql
SELECT Id, Name, ProfileId, UserRoleId, IsActive FROM User WHERE Id IN ('005000000000001', '005000000000002')
SELECT Id, DeveloperName, SobjectType, IsManaged FROM ListView WHERE DeveloperName = 'My_Pipeline'
SELECT Id, Name, OwnerId FROM Account WHERE OwnerId IN ('005000000000001', '005000000000002') LIMIT 10
```

The queries read the three layers in ticket order. User rows expose profile and role for the new starters. ListView rows confirm the shared view still exists for the pipeline object. Account rows prove owned records followed the starters. Together they separate an identity fault from a view fault from an assignment fault, which is exactly the confusion that filled the queue. Each row set is small enough to paste into the ticket.

| Layer | Owned by | Typical complaint |
|---|---|---|
| User record | Admin provisioning | Cannot log in or sees wrong access |
| List view | View owner plus sharing | My rows vanished from the list |
| Homepage assignment | App and profile | Blank home page for one team |
| Component visibility | Page design | Chart missing inside a correct page |

## Common pitfalls

- **Resetting passwords for provisioning faults.** Role, profile, and license faults survive password resets. Read the user row first.
- **Assuming a vanished list view was deleted.** Filters, owners, and sharing explain most cases. Check all three.
- **Testing homepages only as admin.** Assignment is per app and profile. Verify as the affected user.
- **Deactivating users before transferring ownership.** Views and records strand silently. Transfer first, deactivate second.
- **Fixing one layer per ticket round trip.** Homepage, view, and user faults arrive together. Verify all three in one session.

## Exam focus

- Read user identity, role, profile, and license as one provisioning row.
- Diagnose list views by owner, sharing, and filter values in that order.
- Verify homepage assignment per app and profile, then component visibility.
- Transfer ownership before deactivation and freeze when investigation comes first.

## Summary

- **User records carry identity, role, and profile together**: A user record combines login identity, manager and role hierarchy position, profile permissions, and license type.
- **List views are shared objects with owners**: A list view belongs to an owner, carries filters and visible columns, and is shared according to its settings.
- **Homepage layouts assign components by app and profile**: Lightning homepages show components such as dashboards, tasks, and reports, assigned per app and profile combination.
- **Delegation and ownership keep work moving**: Approval delegation, task ownership, and record ownership rules decide who acts when someone is away.
- Prove the end state as an affected user and record before and after values in the ticket.
