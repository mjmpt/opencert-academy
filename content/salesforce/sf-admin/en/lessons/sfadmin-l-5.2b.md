---
id: sfadmin-l-5.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.2]
lang: en
title: Email templates, activity settings, and productivity integrations
summary: "Govern email templates, activity and calendar settings, and productivity integrations without breaking compliance."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Reps send near identical customer emails with drifting wording, template folders nobody owns, and calendar sync that double books travelling staff. The administrator inventories templates by owner and approval state, fixes activity defaults per team, and repairs sync settings, then proves one templated customer email lands in the record history with correct wording.

## What you need to know

### Templates need owners and approval states

Email templates store approved wording with merge fields for personalisation. Unowned folders accumulate stale offers and legal risk. The inventory found a discontinued discount template still sending from a personal folder. Assigning owners, archiving stale templates, and locking approved wording for regulated messages ended the drift. Drafts stay with builders until approval promotes them for team use.

Unowned templates send stale promises. Owner and approval state per template, always.

### Merge fields personalise without rewriting

Template merge fields pull contact, account, and opportunity values into the message at send time. Wrong object merge fields produce blank or embarrassing output. Testing each template with sample records from the affected objects catches field faults before customers do. The discount template failure was a merge field pointing at a renamed field, invisible until the blank value reached a customer mailbox.

Test templates with real sample records. Renamed fields break merges silently.

### Activity settings shape daily defaults

Org and personal activity settings control reminder behaviour, calendar display, and default subjects. Team defaults reduce setup variance for new starters. Personal overrides then respect individual working styles without breaking shared visibility. The double booking fault traced to sync settings differing per laptop after a tool change, fixed by publishing team defaults and retesting travelling calendars.

Publish team activity defaults. Personal laptops drift into conflicting sync states.

### Integrations extend reach with governed connections

Calendar sync, email clients, and productivity connectors need licensed users, correct accounts, and tested flows in both directions. Ungoverned connections duplicate events and lose mail. The administrator tested create, edit, and delete in each direction with a test colleague pair before declaring sync healthy. Integration proof is a round trip, not a connected badge in settings.

Prove integrations with round trip tests. Connected badges hide one way failures.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the template and integration governance and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Inventory templates, fix merge fields, publish activity defaults, and round trip test integrations. Each inventory row needs an owner answer before the fix list is trustworthy, because unowned folders are where stale customer wording hides for years in plain sight.

1. Inventory every template folder with owner, approval state, and last used date.
2. Archive stale templates and lock approved wording for regulated messages.
3. Test merge fields on sample records and repair fields broken by renames.
4. Publish activity and calendar defaults per team and resync travelling users.
5. Send one templated email to a test contact and verify record history and wording.

```text
Template inventory columns: folder, template, owner, approval state, last used
Test: first name, account name, opportunity amount merge fields on sample records
Defaults: reminders on, activity subject defaults per team, calendar sharing per team
Round trip: create event in connector, edit in Salesforce, delete in connector, verify no duplicates remain
```

The checklist is the governance artefact. Inventory columns force owner and approval answers per template. The merge test line names the exact sample fields that break after renames. The round trip line defines integration health as create, edit, and delete behaving in both systems. Teams signing this checklist stop rediscovering template drift at customer expense.

| Artefact | Owner needed | Failure if unowned |
|---|---|---|
| Email template | Named owner plus approver | Stale offers keep sending |
| Merge fields | Tested per object | Blank values reach customers |
| Activity defaults | Team publisher | Laptop drift and double bookings |
| Integration | Round trip tester | One way sync hides loss |

## Common pitfalls

- **Letting template folders grow ownerless.** Stale wording keeps sending. Inventory, own, and archive.
- **Trusting merge fields after field renames.** Blanks reach customers. Test with sample records.
- **Leaving activity defaults to laptops.** Sync states conflict. Publish team defaults.
- **Declaring integrations healthy on connection badges.** Round trips expose one way faults. Test create, edit, delete.
- **Locking all templates equally.** Drafts need freedom, regulated wording needs locks. Tier governance by risk.

## Exam focus

- Own and approve email templates with archived stale wording removed.
- Test merge fields against sample records after every field rename.
- Publish activity and calendar defaults per team.
- Prove integrations with bidirectional round trip tests.

## Summary

- **Templates need owners and approval states**: Email templates store approved wording with merge fields for personalisation.
- **Merge fields personalise without rewriting**: Template merge fields pull contact, account, and opportunity values into the message at send time.
- **Activity settings shape daily defaults**: Org and personal activity settings control reminder behaviour, calendar display, and default subjects.
- **Integrations extend reach with governed connections**: Calendar sync, email clients, and productivity connectors need licensed users, correct accounts, and tested flows in both directions.
- Prove the end state as an affected user and record before and after values in the ticket.
