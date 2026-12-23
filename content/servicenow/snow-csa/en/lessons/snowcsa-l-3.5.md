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
