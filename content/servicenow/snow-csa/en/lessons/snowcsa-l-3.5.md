---
id: snowcsa-l-3.5
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.5]
lang: en
title: "Configure email notifications and templates"
summary: "Create notifications that fire on the right record events, use templates and variables safely, and choose recipients deliberately."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-security/r_EmailLogs.html
    title: "System email log and mailboxes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Every notification email that the instance creates or receives is recorded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Callers never receive the on hold email that the process promises, while agents receive duplicates. The administrator opens the notification definition, finds the event condition matching the wrong state, and finds the template carrying a variable from a field the table does not have. The fix corrects the trigger condition, repairs the template variable, and tests with one controlled incident in the test instance.

## What you need to know

### Notifications start from record events

Email notifications send automated messages based on database operations, custom events, or manual triggers on a chosen table. The definition states when it fires, such as when an incident moves to on hold, and who receives it. Condition logic therefore decides volume more than wording does. A notification built on the wrong state sends the right text at the wrong moments, and users learn to ignore it. Administrators test triggers with controlled record changes in test and read the generated email before enabling the notification widely.

Trigger conditions decide volume. Test the exact state change that must fire.

### Templates and variables build the message

Message content can come from the notification itself or from an email template, with variables mapping to column names available from the notification table, its parent tables, and reference tables. A variable such as the incident short description lets one template serve many records. Variables must exist on the tables in the path, or the message ships with blanks or errors. Template owners review variables after table changes, because a renamed field breaks every message that still references the old name.

Variables are contracts with the table schema. Rename a field and templates break.

### Recipients are configuration, not an afterthought

Your notification recipients must have the appropriate notification preferences enabled before messages reach them. Recipient fields can name the caller, the assigned person, watch list members, or groups, and each source has a different blast radius. Sending to the assignment group mails every member, while sending to assigned to mails one person. Subscribable notifications add a personal opt in layer on top. Administrators list recipients per notification in the ticket, because surprises in recipient choice become incidents of their own.

Name recipients by source and count the humans before enabling.

### Every message leaves a record in the email log

Every notification email that the instance creates or receives is recorded in an Email sys_email record. That log is the support tool for missing mail disputes: it shows what was generated, to whom, and when, or proves nothing was generated at all. Checking the log separates trigger failures from delivery failures in one step. Administrators who skip the log argue from absence, while administrators who read it answer with the record identifier and move to the correct layer.

Missing mail? Read the sys_email log before touching SMTP or preferences.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the missing on hold email and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Fix the on hold notification trigger and template, then prove one generated email in the log.

1. Record the current condition, recipients, and template variables of the notification.
2. Correct the trigger state and the broken variable against the incident table fields.
3. Create one test incident and move it to the trigger state in the test instance.
4. Open the email log and confirm exactly one generated message with correct recipient.
5. Enable the fixed notification and note the test record in the ticket.

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'On hold');
gr.orderByDesc('sys_created_on');
gr.query();
if (gr.next()) { gs.info('Latest: ' + gr.getValue('sys_created_on') + ' type=' + gr.getValue('type')); }
```

The script reads the newest matching sys_email record, which is the generated evidence that the trigger fired. Type distinguishes outbound notifications from inbound mail in the same table, a distinction the ticket should preserve when reporting results.

| Question | Answer lives in | Fix layer |
|---|---|---|
| Did it fire? | sys_email log | Notification condition |
| Was text correct? | Generated email record | Template and variables |
| Did it reach the user? | Recipient preferences and mail path | User settings or mail delivery |
| Too many recipients? | Recipient fields on the definition | Notification definition |

## Common pitfalls

- **Debugging wording when the trigger never fired.** Check the log for generation first.
- **Mailing the whole assignment group by habit.** Recipient source decides audience size. Choose deliberately.
- **Referencing variables from fields that do not exist.** Blanks ship silently. Validate against the table.
- **Enabling wide notifications without a controlled test.** One test record proves trigger, text, and log together.
- **Ignoring recipient preferences.** A perfect trigger still sends nothing to opted out users.

## Exam focus

- Define notifications by table, trigger condition, and recipients.
- Build message text from templates with validated variables.
- Respect recipient notification preferences.
- Prove firing and content through the sys_email log.

## Summary

- The missing on hold email comes first: read the current state before changing anything.
- **Notifications start from record events**: Email notifications send automated messages based on database operations, custom events, or manual triggers on a chosen table.
- **Templates and variables build the message**: Message content can come from the notification itself or from an email template, with variables mapping to column names available from the notification table, its parent tables, and reference tables.
- **Recipients are configuration, not an afterthought**: Your notification recipients must have the appropriate notification preferences enabled before messages reach them.
- **Every message leaves a record in the email log**: Every notification email that the instance creates or receives is recorded in an Email sys_email record.
- Prove the end state with a fresh check as the affected user where access is involved.
