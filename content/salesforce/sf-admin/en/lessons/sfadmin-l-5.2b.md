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

:::brief Enablement ticket: standardizing email templates and connecting Outlook/Gmail calendars
Account executives send follow-up emails from Gmail and Outlook using outdated attachments and inconsistent pricing boilerplate. Managers ask you to centralize **Lightning Email Templates**, explain **Enhanced Email** and **Email Log** troubleshooting, and guide the selection between **Einstein Activity Capture** and the **Outlook/Gmail Integration** add-in so emails and calendar events sync cleanly into Salesforce.
:::

## Build reusable Lightning Email Templates in shared folders

**Lightning Email Templates** let sales and support teams send consistent, personalized emails in seconds using **merge fields** (for example, `{{{Recipient.FirstName}}}` and `{{{Sender.Name}}}` using Handlebars Merge Language, HML). Organize templates inside **Public** or role-shared **Email Template Folders** (`Sales Discovery`, `Renewal Outreach`, `Support Resolutions`) so every rep pulls from one approved library rather than personal drafts.

When a user reports "I cannot see the new `Q3 Renewal` Email Template," verify two things in order: is the user's Profile or Permission Set granted **Access Lightning Email Templates**, and is the **Folder** containing that template shared with their User, Role, or Public Group (with at least `Viewer` access)?

Note the difference between **Classic Email Templates** (Text, HTML, Custom, Visualforce) and **Lightning Email Templates**: Classic templates still power legacy Workflow/Approval email alerts and Web-to-Case Auto-Response rules, whereas Lightning templates give reps drag-and-drop **Email Template Builder** support and HML merge fields right inside Lightning composers.

## Connect email and calendars: Integration vs Einstein Activity Capture

Admins frequently confuse **Outlook/Gmail Integration** with **Einstein Activity Capture (EAC)**. Understanding both helps you give stakeholders an accurate architecture recommendation:

| Feature | Outlook / Gmail Integration (Add-In) | Einstein Activity Capture (EAC) |
|---|---|---|
| **How it works** | Side panel inside Outlook or Gmail | Automated background sync between Salesforce & Microsoft 365 / Google |
| **User effort** | Manual click to log specific emails/events | Automatic capture of emails, Events, and Contacts |
| **Where emails live** | Stored as Salesforce `EmailMessage` / `Task` records (standard reporting) | Stored in AWS (visible in Activity Timeline; check edition/reporting limits) |
| **Best suited for** | Teams wanting selective, permanent CRM email records | Teams wanting zero-click calendar sync and automatic timeline capture |

Because **Einstein Activity Capture** lets users define **Excluded Addresses** (for example, `@company.com` internal emails, HR threads, or personal banking domains), always configure org-wide exclusion lists **before** rolling out EAC so sensitive internal discussions never appear on customer Account timelines.

## Enable Enhanced Email for richer tracking

Enabling **Enhanced Email** (Setup > Feature Settings > Sales > Enhanced Email) stores sent and received emails as full **`EmailMessage`** objects rather than bare `Task` rows. Benefits include full HTML formatting preservation, CC/BCC/sender header fields, attachments, thread linking, and accurate email-based reporting and Flow triggers.

## Troubleshoot email delivery with Email Logs and Deliverability

When a user opens a ticket saying "Salesforce never sent my Auto-Response or Approval alert email," follow a three-step diagnostic sequence before blaming the Email Template:

1. **Check Deliverability** (Setup > Email > Deliverability): sandboxes default to **System email only** (or **No access**), blocking all user-triggered and automation emails until switched to **All email** during testing.
2. **Verify SPF / DKIM / Email Relay**: spoofed `From` domains without proper DKIM signing or SPF alignment get silently quarantined by corporate mail servers.
3. **Request an Email Log** (Setup > Email > Email Log Files): download CSV delivery logs covering up to the last 30 days (up to 7 days per request window) to see exact SMTP status codes (`250 OK`, `550 Relay denied`, or soft bounce errors) between Salesforce and the recipient's mail server.

:::warning Sandbox refreshes reset Email Deliverability
After every Sandbox creation or refresh, Salesforce resets **Deliverability** to **System email only** intentionally so test automations never email real customers. Remember to re-enable **All email** only when testing with safe internal or `.invalid` addresses.
:::

:::predict A sales manager enables **Einstein Activity Capture** for a team of ten reps, and immediately asks for a standard Salesforce **Tasks and Events** report counting every captured email from Outlook. Why might emails be missing from that standard report?
Einstein Activity Capture automatically syncs emails onto the Activity Timeline, but historically stores captured email data outside standard Salesforce `Task`/`EmailMessage` storage (unless using newer sync modes configured for CRM storage). Check **EAC Activity Metrics** or standard **Enhanced Email / Outlook Integration** logging when full CRM-stored email reporting is strictly required.
:::

## Audit templates and sync settings quarterly

Review Email Template folders once a quarter to archive outdated pricing language, confirm **DKIM** keys remain active, and check **EAC Sync Status** dashboards for users whose OAuth connections expired after a corporate password reset. Keeping integration health visible prevents silent gaps in customer timelines.

## Govern Email-to-CRM compliance and Sender verification

Before enabling sales reps to send automated or templated emails through Salesforce, confirm three security and compliance controls are active under **Setup > Email**:

1. **Test and Verify Email Address**: Salesforce requires reps to verify their return email address before sending emails through Salesforce servers (preventing spoofed `From` headers).
2. **Bounce Management**: enable **Activate bounce management** and **Return bounced emails to sender** so invalid customer email addresses are visibly flagged right on Lead and Contact records (`IsEmailBounced`), keeping marketing sender reputation healthy.
3. **Compliance BCC**: for regulated industries (financial services, healthcare) that must archive every outbound CRM email into an external compliance vault, configure **Compliance BCC Email** so Salesforce silently copies every outbound message to the immutable archive address.

For **Einstein Activity Capture (EAC)** rollouts, document clearly which **Sync Direction** applies to Contacts and Events (`Both Directions`, `Salesforce to Exchange/Google`, or `Exchange/Google to Salesforce`). Setting the wrong sync direction during a pilot can accidentally duplicate personal contacts inside a rep's corporate Outlook address book or overwrite clean Salesforce phone numbers.

## Build a repeatable email troubleshooting runbook for the helpdesk

Save Tier 1 admins hours of guesswork by posting a concise email delivery runbook inside your internal wiki:

1. **Template missing from composer**: verify the user has **Access Lightning Email Templates** permission and at least `Viewer` access on the **Email Template Folder**.
2. **Merge field renders blank**: check Field-Level Security (**FLS**) on the referenced field for the sending user, and confirm the target record actually has a value populated.
3. **Automation email never arrived in sandbox**: check **Setup > Email > Deliverability** and confirm it is set to **All email** (not `System email only`).
4. **External recipient reports missing message**: request an **Email Log File** for the affected date window, inspect the SMTP response code, and verify **SPF**, **DKIM**, and corporate **Email Relay** settings with your mail-ops team.
5. **Sensitive internal thread synced to an Account**: add the internal domain or mailbox to **Einstein Activity Capture Excluded Addresses** and remove the stray synced item immediately.

When rotating corporate mail-server relays or updating sender authentication records with your IT messaging team, coordinate a quick sandbox and production send test afterward using a verified external test inbox so automated Case acknowledgments, Lead notifications, and Approval Alerts stay out of spam folders.

:::exam-lens Know Deliverability, Email Logs, and EAC exclusions
Remember three staple exam scenarios: sandbox emails failing because **Deliverability** is `System email only`; pulling **Email Log Files** (7-day windows, up to 30 days back) to diagnose SMTP delivery; and configuring **EAC Excluded Addresses** so private/internal emails stay off customer timelines.
:::
