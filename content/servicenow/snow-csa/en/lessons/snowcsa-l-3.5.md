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

:::brief Notification Outage Ticket: Missing "On Hold" Caller Emails and Duplicate Agent Alerts
Callers report never receiving the expected "Incident On Hold" email, while agents complain of duplicate emails on every update. Auditing the notification definition exposes a broken `When to send` condition and a mistyped `${field}` template variable. Tracing ServiceNow's three-tab notification design alongside **`sys_email`** logs resolves missing-email and noise tickets deterministically.
:::

## The three-tab notification pipeline and `sys_email` audit trail

Every ServiceNow Email Notification (`sysevent_email_action`) is configured across three tabs (**When to send**, **Who will receive**, **What it will contain**), and every outbound or inbound email is permanently logged in **`sys_email`**:

```oca-walkthrough
{
  "id": "snowcsa-l-3-5-notification-flow",
  "mode": "flow",
  "title": "ServiceNow Email Notification Pipeline: Trigger -> Recipients -> Template -> sys_email",
  "caption": "Trace how a record update or Event triggers a Notification, resolves recipients + user preferences, substitutes table variables from an Email Template, and writes an auditable sys_email record.",
  "trademark": "Original OpenCert Academy instructional diagram based on ServiceNow Email Notification and System Email Log documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "when", "label": "1. When to Send", "sub": "Inserted/Updated | Event | Triggered" },
    { "id": "who", "label": "2. Who Will Receive", "sub": "Users/Groups/Fields + Preferences" },
    { "id": "what", "label": "3. What It Contains", "sub": "Email Template + ${field} Vars" },
    { "id": "log", "label": "4. sys_email Log", "sub": "Outbox -> Sent | Type & Recipients" }
  ],
  "edges": [
    { "from": "when", "to": "who" },
    { "from": "who", "to": "what" },
    { "from": "what", "to": "log" }
  ],
  "steps": [
    {
      "active": ["when"],
      "label": "Step 1: When to send evaluates trigger + conditions",
      "note": "Fires on Record inserted or updated (e.g., State changes to On Hold), a named Event fired via gs.eventQueue(), or Flow Designer trigger. Use 'Changes to' instead of 'Is' to avoid duplicate spam on later edits."
    },
    {
      "active": ["who"],
      "label": "Step 2: Who will receive resolves audience & respects preferences",
      "note": "Targets static Users/Groups or dynamic record fields (Caller, Assigned to, Watch list, Assignment group). Recipients must have active email addresses and notification preferences enabled; 'Send to event creator' controls whether the actor gets emailed."
    },
    {
      "active": ["what"],
      "label": "Step 3: What it will contain merges Email Template & schema variables",
      "note": "Reuses an Email Template (or inline HTML) and resolves variables like ${number}, ${short_description}, and dot-walked ${caller_id.first_name}. Invalid variable names render blank silently."
    },
    {
      "active": ["log"],
      "label": "Step 4: Platform writes a permanent audit row to sys_email",
      "note": "Always inspect System Logs > Emails (sys_email) first during missing-mail triage: if no row exists, the trigger or recipient check failed; if a row shows Sent, the fault lies outside ServiceNow (SMTP/spam filter)."
    }
  ]
}
```

## Diagnosing missing or duplicate notifications systematically

| Symptom / Question | Exact Table / Setting to Inspect | Typical Root Cause & Fix |
|---|---|---|
| **Did the notification fire at all?** | **`sys_email.list`** (System Logs > Emails) | Missing row -> check `When to send` condition (`Changes to On Hold`), `Active = true`, and sub-prod outbound email settings |
| **Duplicate emails on every save** | `When to send` condition | Used `State is On Hold` instead of **`State changes to On Hold`**, or two overlapping notifications fire on the same table |
| **Blank fields inside email body** | `What it will contain` / Email Template | Typo in `${variable_name}` or field renamed/missing from table schema; validate with **Preview Notification** |
| **Only one user misses emails** | User's `sys_user` email + Notification Preferences + `Send to event creator` | User opted out in Preferences, missing email address, or user triggered the update themselves with `Send to event creator` unchecked |
| **Entire team spammed unexpectedly** | `Who will receive` | Selected **`Assignment group`** (emails every group member) instead of **`Assigned to`** (single assignee) |

### Anatomy of a reliable Notification (`sysevent_email_action`)

Every core Notification balances three tabs so messages fire only once for the intended audience:

1. **When to send**: choose **Record inserted or updated** for direct table changes (`Priority changes to 1`), **Triggered** for Workflow Studio Flow `Send Notification` actions, or **Event is fired** when a Business Rule queues a custom event (`gs.eventQueue()`). Always compare **`Changes to`** (fires only on the transition) against **`Is`** (fires on *every* subsequent save while the condition remains true!).
2. **Who will receive**: pick dynamic fields (`Assigned to`, `Caller`, `Watch list`) or static groups/users cleanly. Watch two crucial checkboxes: **Send to event creator** (checked only when the person who updated the ticket should also receive the email, such as a password reset confirmation) and **Subscribable** (lets end users manage personal opt-in/opt-out preferences when appropriate).
3. **What it will contain**: combine plain text, HTML formatting, **Email Templates (`sysevent_email_template`)**, and dynamic `${field}` syntax (including dot-walked fields such as `${assignment_group.manager}` and `${URI_REF}` for a clickable record link).

### Why `sys_email` outbound logs and User Notification Preferences matter

When a user claims "ServiceNow never emailed me," administrators inspect **`sys_email`** (`System Logs > Emails`) before editing the Notification rule. Checking `sys_email` distinguishes **non-generation** (the `When to send` condition never matched, so zero rows exist), **skipped recipient** (`Send to event creator` unchecked or user disabled notification preference / empty email address), and **SMTP delivery delay** (`send-ready` vs `sent`). Note also that sub-production instances (DEV and TEST) normally route outbound email to a redirect test address (`glide.email.test.user`) or hold mail disabled so test tickets never spam real customers.

### Verifying the latest generated email in `sys_email`

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'On hold');
gr.orderByDesc('sys_created_on');
gr.query();
if (gr.next()) {
  gs.info('Latest sys_email: ' + gr.getValue('sys_created_on') +
          ' type=' + gr.getValue('type') +
          ' recipients=' + gr.getValue('recipients'));
}
```

Use **Preview Notification** directly on the Notification form against a real test Incident in DEV/TEST to verify exact rendered subject, resolved `${variables}`, and computed recipient list (including why any recipient was skipped!) before enabling the notification for production.

### Failure modes and exam-option differentiation

Keep these three notification traps separated on CSA scenario questions:

- **`Is` vs `Changes to` flood**: setting `Priority is 1 (Critical)` without `Changes to` fires an email on *every* work note or field save for the entire life of the P1 outage. Pair **`Priority changes to 1 (Critical)`** (or **`State changes to Resolved`**) whenever a notification marks a state transition.
- **`Assignment group` vs `Assigned to` broadcast**: selecting `Assignment group` in `Who will receive` emails every member of that group, which is appropriate when a ticket arrives unassigned (`Assigned to is empty`), yet causes alert fatigue if fired on every routine update once an owner is set.
- **Assuming `Preview Notification` sends live email**: **Preview Notification** renders the simulated recipient evaluation, subject, and body safely inside the form dialog without transmitting real SMTP traffic. Always verify test conditions in DEV/TEST first and never present a preview simulation as live production email delivery.

### Worked Notification design walkthrough for P1 Major Incident alerts

Imagine designing a notification alerting the Duty Manager group when an Incident escalates to `Priority = 1 (Critical)`:

1. **When to send**: set Table = `Incident [incident]`, Trigger = `Record inserted or updated`, `Inserted = true`, `Updated = true`, and Condition = `Priority changes to 1 (Critical)` (so follow-up work notes never re-fire the alert).
2. **Who will receive**: choose `Assignment group` (or `Duty Managers` group) dynamically, leave `Send to event creator` unchecked unless self-escalating engineers also expect confirmation, and leave `Weight` balanced against any duplicate Major Incident rule.
3. **What it will contain**: apply a clean corporate **Email Template**, embed `${number}`, `${short_description}`, `${priority}`, `${caller_id.name}`, and `${URI_REF}`, and avoid pasting sensitive internal diagnostics when external watchers might be copied.
4. **Preview and `sys_email` check in TEST**: run **Preview Notification** on a sample P1 record, trigger one controlled test transition in TEST (with `glide.email.test.user` active), and confirm a single clean `sys_email` row appears with zero missing variables.

:::predict Diagnose before editing SMTP settings: a caller says she never got an "On Hold" email for `INC0012345`, and checking `sys_email.list` shows ZERO records referencing `INC0012345`. Where is the fault?
The fault is **inside ServiceNow before delivery**: either the `When to send` condition never matched, the Notification is inactive, or the recipient was filtered out (for example disabled notification preference or `Send to event creator` unchecked while testing as yourself). Because nothing entered `sys_email`, SMTP relays are not the cause.
:::

:::warning Common ServiceNow email notification pitfalls
- **Using `State is On Hold` instead of `State changes to On Hold`**: re-fires the notification on every subsequent work note or field save while the incident stays On Hold.
- **Debugging SMTP or Outlook spam rules before checking `sys_email`**: `sys_email` instantly separates "never generated" from "generated and delivered."
- **Forgetting `Send to event creator` during self-testing**: when you test by updating an incident where you are also the Caller, ServiceNow suppresses the email by default unless `Send to event creator` is checked.
- **Selecting `Assignment group` when only the assignee should be alerted**: emails every member of a 30-person group on every ticket update.
- **Ignoring User Notification Preferences and Subscribable opt-ins**: recipients must have matching channel preferences enabled to receive notifications.
:::

:::exam-lens ServiceNow CSA objective snc-3.5 notifications checklist
- Configure all three Notification tabs: **When to send** (Inserted/Updated, Event, Triggered; `Changes to` vs `Is`), **Who will receive** (Users/Groups/Fields, `Send to event creator`, User Preferences, Subscribable), and **What it will contain** (reusable Email Templates + `${field}` / dot-walked variables).
- Preview rendered notifications against test records and audit every inbound/outbound message via **`sys_email`** (`System Logs > Emails`) to isolate trigger vs delivery faults.
:::
