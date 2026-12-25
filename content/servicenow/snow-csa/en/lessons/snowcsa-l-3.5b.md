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

:::brief Major-Incident Bridge Escalation: Missing Alerts, Double Sends, and a Reply That Created a Duplicate Ticket
During an active P1 bridge, three stakeholders miss the major-incident email, one engineer receives it twice, and a manager's forwarded email reply spawns a brand-new duplicate incident instead of updating the active ticket. Following a strict four-stage triage sequence (**Generation -> Content -> Recipients -> Delivery**) alongside **Inbound Email Action** matching rules isolates every fault without blind configuration churn.
:::

## The 4-stage notification triage ladder

Never guess at triggers or SMTP relays before reading evidence in strict order:

| Stage | Diagnostic Question | Exact Place to Check | What It Proves |
|---|---|---|---|
| **1. Generation** | Did ServiceNow create any `sys_email` row? | **System Logs > Emails (`sys_email.list`)** | Zero rows = Notification condition, inactive rule, or outbound email disabled; 2 rows = overlapping notifications or Flow + Notification duplicate |
| **2. Content** | Did variables and subject render cleanly? | Open the generated `sys_email` record (`Body` / `Headers`) | Blank fields point to invalid `${variable}` names or missing schema columns |
| **3. Recipients** | Why was a specific user included or skipped? | Notification **Who will receive** + user's `sys_user` email + **Notification Preferences** + **Preview Notification** | Single missing user while peers receive mail = personal preference opt-out, blank email, or `Send to event creator` unchecked |
| **4. Delivery** | Did the message leave ServiceNow cleanly? | `sys_email` `Type` (`sent` vs `send-ready` vs `send-ignored`) & SMTP logs | `Type = sent` proves ServiceNow handed mail to SMTP; escalate to Exchange/Proofpoint/spam filtering |

### Counting duplicate generation cleanly in `sys_email`

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'Major incident');
gr.addQuery('type', 'sent');
gr.query();
gs.info('Sent messages matching Major incident: ' + gr.getRowCount());
```

If two distinct `sys_email` rows exist for the exact same state change, inventory **both** `sysevent_email_action` definitions on `incident` **and** any Workflow Studio Flow `Send Email` actions firing on that table. Also check **Weight** values on competing notifications: if two notifications target the same recipient on the same event or condition, ServiceNow suppresses the lower-weight notification (higher weight wins, while Weight `0` always sends regardless of other notifications!).

### Outbound safety in sub-production instances

Before testing outbound notifications in DEV or TEST, confirm email properties so test saves never escape to real customers:
- **`glide.email.test.user`**: when populated in DEV or TEST, redirects **all** outbound emails to a single safe test mailbox instead of real `Caller` or `Watch list` addresses.
- **Disabling SMTP sending in DEV**: many organizations disable `glide.email.smtp.active` in DEV so notifications remain inspectable inside `sys_email` (`send-ready` / `send-ignored`) without leaving the instance. Always check `sys_properties` rather than guessing whether a sub-production instance will transmit real email.

## How Inbound Email Actions (`sysevent_in_email_action`) classify mail

When email arrives in the instance mailbox, ServiceNow classifies it as **New**, **Reply**, or **Forward** before running matching **Inbound Email Actions** (evaluated in ascending **`Order`** until `Stop processing` is checked):

- **Reply detection**: matches a **Watermark** (`Ref:MSG0012345` embedded in the email body) or a valid record number (`INC0012345`) plus `Re:` prefix -> routes to a **`Reply`** inbound action that appends the email text to `Comments` or `Work notes` on the existing record.
- **Forward detection**: detects `Fw:` / `Fwd:` prefix -> often invokes a **`Forward`** inbound action configured to **create a brand-new record** rather than updating an existing ticket (which explains why forwarding an outage thread spawned a duplicate Incident!).
- **New mail**: no watermark or matching record -> invokes a **`New`** inbound action (typically opening a new Incident).
- **Sender identification and security**: ServiceNow matches the `From` email address against `sys_user`. If the sender matches an active user, that user's roles and ACLs apply unless an Inbound Action explicitly handles guest or unknown callers.

Modern instances can also use **Workflow Studio Inbound Email Triggers** for richer conditional routing and attachment handling. Always test `New`, `Reply`, and `Forward` email shapes inside a **sub-production test instance** before editing production inbound actions.

### Failure modes and exam-option differentiation

Three email troubleshooting traps recur on CSA scenario questions:

- **Missing Watermark (`Ref:MSG...`) causes duplicate tickets**: if an external mail gateway strips the hidden ServiceNow watermark or rewrites the subject line completely, ServiceNow classifies an incoming customer reply as **`New`** instead of **`Reply`**, opening a brand-new Incident instead of updating the open thread.
- **Forgetting `Stop processing` on specialized Inbound Actions**: creating a dedicated Inbound Action (`Order: 10`) to route security alerts to a specialized table without checking **Stop processing** lets the default `Create Incident` action (`Order: 100`) run right afterward and generate two tickets from one email.
- **Misreading `send-ignored` in `sys_email`**: `send-ignored` means the platform intentionally blocked or discarded the message (for example because the recipient had notifications disabled, lacked a valid email address, or email sending was disabled/filtered on that instance), not that the notification trigger failed to match.

### Worked 4-stage incident triage for missing and duplicate email

Suppose two tickets hit the Platform Admin queue at once: a VIP caller says they received **zero** confirmation emails after logging `INC0041200`, while a Network lead reports receiving **two** identical alert emails whenever an outage transitions to `Resolved`.

Walking the four-stage ladder isolates both issues in five minutes:
- **Stage 1 (Generation in `sys_email`)**: searching `Target = INC0041200` shows zero rows -> checking the VIP's `sys_user` record reveals their `Notification` field was set to `Disable` (`sys_email` suppressed or skipped before send).
- **Stage 2 & 3 (Duplicate `Resolved` alerts)**: searching `sys_email` for the Network lead's email shows **two** `sent` rows two seconds apart with slightly different subjects -> inspecting `sysevent_email_action` uncovers a legacy `Incident Resolved` Notification (`Weight = 0`) firing alongside a newer Workflow Studio Flow `Send Email` step (`Weight = 0` notifications always send regardless of competition!). Deactivating the redundant rule in DEV and promoting cleanly removes the duplicate alert without breaking other queues.

Verify every outbound and inbound adjustment in TEST first using `sys_email`, `glide.email.test.user`, and controlled `New`/`Reply`/`Forward` test payloads rather than guessing in Production.

:::predict Diagnose before changing anything: an outbound `sys_email` row for `INC0012345` shows `Type = send-ignored` and `Recipients = (empty)` in TEST. Why?
Either the recipient has **Notification disabled** on their `sys_user` record / personal **Notification Preferences**, their email address is empty, or the user triggered the update themselves with **`Send to event creator`** unchecked. Inspect the user's preferences and `Preview Notification` rather than rewriting the `When to send` condition.
:::

:::warning Common notification & inbound email triage pitfalls
- **Rewriting working Notification triggers during an outage before reading `sys_email`**: always prove Generation first.
- **Assuming `One user missing mail` and `Everyone missing mail` share one root cause**: one user missing points to personal Preferences / `sys_user.notification`; everyone missing points to trigger condition, `Active=false`, or disabled outbound email (`glide.email.smtp.active`).
- **Disabling one overlapping notification without checking Workflow Studio Flows**: a Flow `Send Email` action can keep sending duplicates after you deactivate a Notification.
- **Ignoring Watermarks and `Fwd:` prefixes on Inbound Email Actions**: forwarded emails frequently trigger `Create Incident` instead of updating the original ticket.
- **Leaving sub-production outbound email misconfigured**: sub-prod instances normally route outbound mail to a single catch-all test address (`glide.email.test.user`) so tests never email real customers.
:::

:::exam-lens ServiceNow CSA objective snc-3.5 notification diagnostics checklist
- Execute the 4-stage triage ladder (**Generation -> Content -> Recipients -> Delivery**) using **`sys_email`** (`sent`, `send-ready`, `send-ignored`, `received`).
- Diagnose single-user opt-outs (Preferences), universal misses (triggers/properties), and duplicate sends (overlapping Notifications + Flows).
- Explain **Inbound Email Actions** (`New`, `Reply`, `Forward`), **Watermarks**, execution `Order`, `Stop processing`, and why forwards can create duplicate records.
:::
