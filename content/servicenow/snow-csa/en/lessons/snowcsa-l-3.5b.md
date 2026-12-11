---
id: snowcsa-l-3.5b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.5]
lang: en
title: "Diagnose notifications: preferences, logs, and inbound mail"
summary: "Trace a missing or duplicate notification through preferences, the email log, and trigger logic, and handle inbound email actions safely."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/r_EmailLogs.html
    title: "System email log and mailboxes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Every notification email that the instance creates or receives is recorded"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-administration/c_InboundEmailActions.html
    title: "Inbound email actions (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["inbound email action"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During an outage bridge, three people miss the major incident email, one person gets it twice, and a reply email creates a duplicate incident. The administrator works the evidence in order: preferences for the three missing recipients, duplicate conditions for the double send, and inbound action rules for the accidental creation. Each symptom gets a different fix, and the bridge stops changing configuration blindly.

## What you need to know

### Preferences decide whether a generated email is wanted

Notification preferences let each user enable or disable notification channels and subscribable notifications. An administrator can review them for a user, with impersonation where policy allows, which makes preference disputes provable instead of anecdotal. Preferences explain missing mail to one person while colleagues receive the same message normally. They never explain missing generation for everyone, which points back to trigger conditions. Reading preferences and the email log together separates personal filtering from instance failure in minutes.

One user missing mail points at preferences. Everyone missing points at the trigger.

### Duplicates come from overlapping definitions

Two notifications with overlapping conditions, or one notification plus a flow email step, send twice for the same event. Duplicate reports therefore call for a definition inventory: which notifications exist on this table and state, and which fired into the log. The log shows each generated message separately, so the duplicate count is provable. Deleting one definition without checking the second leaves the behaviour half fixed, and disabling both loses the legitimate message the process needs.

Count generated messages in the log, then inventory overlapping definitions.

### Inbound email actions create or update records from mail

Inbound email actions configure what happens when mail arrives, commonly creating a task or updating a record from a reply. Reply handling depends on markers and references in the mail, so forwarded mail and fresh mail can create new records instead of updating the intended one. That is how a reply during the bridge became a duplicate incident. Administrators test inbound actions with forwarded and reply samples in test, because production mailboxes are unforgiving classrooms.

Replies update. Forwards often create. Test both shapes.

### Diagnosis order prevents random configuration churn

The reliable order is generation, content, recipients, then delivery. Generation is proven in the email log. Content is read on the generated record. Recipients are checked against definition fields and preferences. Delivery beyond the instance belongs to mail infrastructure evidence. Skipping to the last step is how teams rewrite working triggers during outages. The bridge habit is to name the current step, produce its evidence, and only then change the layer that evidence indicts.

Generation, content, recipients, delivery. Work the order and stop at the guilty layer. Bridge notes record the step number beside each finding so the next shift resumes at the guilty layer instead of restarting suspicion from zero.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the outage bridge mail trace and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Trace the three outage mail symptoms to preferences, overlap, and inbound handling, then fix each layer once.

1. Check recipient preferences for one missing recipient in the test instance.
2. Query the email log for the major incident subject and count generated messages.
3. Inventory notification definitions on the incident table with overlapping states.
4. Send a forwarded test email to the inbound address and observe record creation.
5. Apply one fix per layer and repeat the log check to prove single generation.

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'Major incident');
gr.query();
var n = 0;
while (gr.next()) { n++; }
gs.info('Generated messages for subject: ' + n);
```

The count loop gives the bridge a number instead of an impression. Two generated records for one event prove overlap at generation layer, before preferences or mail delivery enter the discussion.

| Symptom | First evidence | Likely layer |
|---|---|---|
| One user receives nothing | Preferences for that user | Personal notification settings |
| Everyone receives nothing | No sys_email record | Trigger condition or definition inactive |
| Duplicate messages | Two log records per event | Overlapping notification definitions |
| Reply creates new incident | Inbound action result | Inbound email action rules |

## Common pitfalls

- **Rewriting triggers during an outage without log evidence.** Generation first, opinions second.
- **Blaming mail servers for personal opt outs.** Preferences filter per user. Read them.
- **Deleting one duplicate definition blindly.** Inventory overlaps before removing anything.
- **Testing inbound actions on live mailboxes.** Forwards create records. Use test samples.
- **Mailing bridges from memory.** Recipient lists belong in the ticket, counted and named.

## Exam focus

- Trace generation in the sys_email log before changing definitions.
- Check per user preferences for single recipient failures.
- Inventory overlapping definitions for duplicates.
- Test inbound actions with reply and forward samples.

## Summary

- The outage bridge mail trace comes first: read the current state before changing anything.
- **Preferences decide whether a generated email is wanted**: Notification preferences let each user enable or disable notification channels and subscribable notifications.
- **Duplicates come from overlapping definitions**: Two notifications with overlapping conditions, or one notification plus a flow email step, send twice for the same event.
- **Inbound email actions create or update records from mail**: Inbound email actions configure what happens when mail arrives, commonly creating a task or updating a record from a reply.
- **Diagnosis order prevents random configuration churn**: The reliable order is generation, content, recipients, then delivery.
- Prove the end state with a fresh check as the affected user where access is involved.
