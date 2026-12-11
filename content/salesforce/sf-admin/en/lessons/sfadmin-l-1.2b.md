---
id: sfadmin-l-1.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: en
title: User lifecycle, list view governance, and homepage recovery
summary: "Run user lifecycle changes, govern shared list views, and recover homepages after profile and app changes."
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

Quarter end brings twenty role changes, six departures, and a profile rename that breaks homepage assignments for the support team. List views owned by departing users disappear from shared folders, and one renamed profile lands on a starter homepage with no queues. The administrator runs the lifecycle batch from a checklist, transfers view ownership, and repairs assignments before the Monday surge, proving each change in the affected profiles session.

## What you need to know

### Lifecycle changes are batches, not single clicks

Joiners, movers, and leavers each need ordered steps: create or update the user, set role and profile, transfer owned records and views, freeze or deactivate, and remove sensitive assignments. Running the batch from a written checklist with tick boxes prevents the half finished state where a mover keeps the old profile permissions for weeks. Each step writes one line of evidence into the ticket, so the reviewer can audit the batch without interviewing every manager involved.

Batch lifecycle work from a checklist. One missed transfer strands work that reports then miscount.

### Shared list views outlive their owners only by design

A list view owned by one user and shared widely still depends on that owner for edits and deletion. Transferring ownership to a team alias user or a surviving manager keeps the view editable. Folder based organisation helps only when folder access matches view sharing. Governance means naming a steward for each critical shared view during the batch, not discovering the single owner problem during quarter close when the view vanishes.

Name a steward for every critical shared view. Single owner views are a known outage waiting for a departure.

### Profile renames break assignments that reference profiles

Homepage assignments and view sharing that reference a profile by identity survive a display rename, while assignments built against the old name in documentation fail to match in the administrator mind. The support teams blank homepage traced to an assignment that pointed at the pre rename profile in the runbook, while the org held the renamed profile correctly. Verifying assignments against live profile names, not runbook memory, resolves the confusion in minutes.

Trust live profile records over runbook names. Renames make documentation lie politely.

### Recovery proves the surge path, not the settings page

After batch changes the proof is a surge simulation in the affected profile: open the app, see the homepage queues, open the shared list view, and act on one owned record. Settings pages can look perfect while the surge path fails on a missing permission set. The administrator scripts the five minute proof, runs it for each changed profile, and attaches the results. That proof is what the support manager signs before Monday.

Prove the Monday surge path in the affected profile. Settings screens are intentions, sessions are evidence.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the quarter end lifecycle batch and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Execute the quarter end lifecycle batch and prove the Monday surge path per profile.

1. Export the twenty affected users with current profile, role, and manager values.
2. Transfer list view ownership for the six departures to named stewards.
3. Update homepage assignments to the renamed profile and verify component visibility.
4. Freeze departing users, then deactivate after record transfer completes.
5. Run the surge proof in each changed profile and attach results to the ticket.

```sql
SELECT Id, Name, Profile.Name, UserRole.Name, IsActive, IsFrozen FROM User WHERE Department = 'Support'
SELECT Id, DeveloperName, OwnerId FROM ListView WHERE SobjectType = 'Case'
SELECT Id, Name FROM Profile WHERE Name LIKE '%Support%'
```

The queries frame the batch. User rows show live profile names after the rename, which exposes the runbook mismatch. ListView rows list case views with their current owners, which names the transfer targets. Profile rows confirm the renamed profile exists exactly once under its new name. Exporting the user rows before the batch and after it gives the reviewer a countable before and after pair for all twenty changes.

| Lifecycle event | First step | Never skip |
|---|---|---|
| Joiner | Create user with role and profile | Owned record proof in first session |
| Mover | Change role and profile together | Remove old sensitive assignments |
| Leaver | Transfer records and views | Freeze before deactivation |
| Profile rename | Verify live assignments | Update runbooks same day |

## Common pitfalls

- **Batching changes without a checklist.** Half finished batches strand views and records. Tick each step with evidence.
- **Leaving critical views single owned.** Departures then delete team tooling. Name stewards during transfer.
- **Trusting runbook profile names after renames.** Live records settle identity. Documentation follows.
- **Deactivating before transfer completes.** Freeze stops logins while ownership moves safely.
- **Proving settings instead of sessions.** Surge proof in the affected profile is the sign off evidence.

## Exam focus

- Run joiner, mover, and leaver batches from ordered checklists.
- Transfer shared view ownership to named stewards before departures.
- Verify assignments against live profile names after renames.
- Prove the surge path as an affected user before sign off.

## Summary

- **Lifecycle changes are batches, not single clicks**: Joiners, movers, and leavers each need ordered steps: create or update the user, set role and profile, transfer owned records and views, freeze or deactivate, and remove sensitive assignments.
- **Shared list views outlive their owners only by design**: A list view owned by one user and shared widely still depends on that owner for edits and deletion.
- **Profile renames break assignments that reference profiles**: Homepage assignments and view sharing that reference a profile by identity survive a display rename, while assignments built against the old name in documentation fail to match in the administrator mind.
- **Recovery proves the surge path, not the settings page**: After batch changes the proof is a surge simulation in the affected profile: open the app, see the homepage queues, open the shared list view, and act on one owned record.
- Prove the end state as an affected user and record before and after values in the ticket.
