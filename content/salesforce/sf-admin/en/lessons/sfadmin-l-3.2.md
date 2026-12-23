---
id: sfadmin-l-3.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: en
title: Campaigns and lead management for marketing
summary: "Configure campaigns, lead capture, assignment, and conversion so marketing sourced pipeline is measurable."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Marketing ticket: routing web leads and measuring campaign ROI
Marketing launches a Q3 webinar campaign expecting 1,500 registrations from an embedded web form. Previously, leads landed in one unmonitored inbox, duplicate entries created confusion across regional reps, and no one could tell which webinar generated actual closed revenue. You are asked to configure **Web-to-Lead**, build **Lead Assignment Rules** and a fallback **Lead Queue**, and structure **Campaigns** with custom **Campaign Member Statuses** so sales and marketing share one clean funnel.
:::

## Capture and route Leads systematically

A **Lead** represents an unqualified prospect or inquiry (for example, a webinar attendee or trade-show badge scan) that has not yet been vetted as a real sales opportunity. Separating unvetted Leads from qualified Accounts, Contacts, and Opportunities keeps your core customer database clean.

To capture inquiries straight from the company website, generate an HTML form using **Web-to-Lead** (Setup > Feature Settings > Marketing > Web-to-Lead). Pick the fields to collect, specify a **Default Lead Creator** (used as the fallback creator context), optionally enable reCAPTCHA verification to block spam bots, and set a return URL. Keep Salesforce's daily limit in mind: standard Web-to-Lead captures up to **500 leads per 24 hours** (any overflow above 500 queues in a notification to the Default Lead Creator so you can request a limit increase for major launches).

| Routing component | What it does | Key admin rule |
|---|---|---|
| **Lead Assignment Rule** | Routes incoming Leads to specific Users or **Queues** based on ordered criteria | Only **one** Lead Assignment Rule can be **Active** at a time |
| **Lead Queue** | Shared holding bucket for unowned regional/inbound Leads | Members can claim Leads; avoids overwhelming a single rep during PTO |
| **Auto-Response Rule** | Sends tailored confirmation emails using Email Templates | Evaluates criteria in order; stops at the **first** matching entry |
| **Default Lead Owner** | Safety-net owner when no assignment rule entry matches | Must always be an **active** User or Queue |

Because **only one Lead Assignment Rule can be active** at a time, combine all regional and product-line routing logic inside ordered rule entries (1, 2, 3, and so on) rather than trying to activate three separate rules. Salesforce evaluates entries from top to bottom and stops at the **first** rule entry that matches.

## Model marketing outreach with Campaigns and Member Statuses

A **Campaign** tracks an outbound or inbound marketing initiative (webinar, email blast, conference, paid search) along with its start/end dates, budget, actual cost, and expected revenue. People attached to a Campaign are tracked as **Campaign Members**, which can be **either Leads or Contacts**.

Standard Campaign Member Statuses default to `Sent` and `Responded`. Tailor those values per event (for example, `Invited`, `Registered`, `Attended`, `No Show`) and mark which statuses count as **Responded** so marketing dashboards report true engagement rates instead of treating every registered attendee who skipped the webinar as a response.

When you create a Campaign Member, ensure the marketing operations team has the **Marketing User** checkbox enabled on their User record (in addition to Profile/Permission Set CRUD permissions on Campaigns). Without the **Marketing User** license feature checkbox, even users with `Edit` on Campaign cannot create or import Campaign Members or use the Campaign Management wizards.

:::warning Remember the Marketing User checkbox for Campaign admins
A frequent helpdesk ticket reads "I have Read/Create/Edit on Campaigns in my Profile, why can I not create a new Campaign or import members?" Check the **Marketing User** checkbox directly on the User detail page; Salesforce requires it for Campaign creation and member management actions.
:::

## Connect Lead routing to Campaign tracking

During the Q3 webinar launch, include a hidden `Campaign_ID` field (or Flow lookup) on the Web-to-Lead form so every registration lands in Salesforce simultaneously as a Lead **and** as a Campaign Member with status `Registered`. When the Lead Assignment Rule routes the Lead to the `EMEA Inbound Queue`, regional SDRs can pick up hot attendees from the Queue while marketing watches live registration counts directly on the Campaign record.

:::predict A company creates two Lead Assignment Rules: `EMEA_Routing` and `APAC_Routing`. The admin activates `APAC_Routing` after configuring `EMEA_Routing`. Immediately afterward, European web leads start falling to the Default Lead Owner instead of EMEA reps. Why?
Only **one Lead Assignment Rule** can be active in a Salesforce org at any time. Activating `APAC_Routing` automatically deactivated `EMEA_Routing`. Combine both regions as ordered rule entries inside a single active Lead Assignment Rule.
:::

## Test Web-to-Lead end to end before launch day

Before marketing publishes the webinar landing page, test the Web-to-Lead form in a sandbox (remembering that Web-to-Lead HTML uses a sandbox-specific `oid` and post URL during testing). Submit three test leads: one matching EMEA criteria, one matching APAC criteria, and one intentionally blank/unmatched lead to confirm the fallback Default Lead Owner works. Verify the confirmation Auto-Response email arrives, check that Campaign Member Status reads `Registered`, and confirm Queue members receive notification emails.

## Prevent spam and duplicate noise on Web-to-Lead

Public Web-to-Lead forms sit directly on the open internet, making them a frequent target for automated spam bots. Always enable **reCAPTCHA v2** verification inside Setup > Web-to-Lead before embedding the form HTML on a public landing page, and monitor daily **Lead Creation** reports for sudden spikes in suspicious domains or blank company names.

Pair your **Lead Assignment Rule** with clean **Queue notifications** and a **Validation Rule** or **Duplicate Rule** tuned specifically for inbound leads (remembering to use `Allow + Report` rather than `Block` on Web-to-Lead if you never want to drop a real prospect silently due to a fuzzy match). If a genuine customer inquiry hits a strict custom Validation Rule during Web-to-Lead submission, Salesforce silently rejects the insert and emails the **Default Lead Creator** with the failed form payload. Check that inbox regularly after any marketing launch or website redesign so zero paid-campaign inquiries slip through the cracks.

## Run a clean Campaign and Lead Assignment review checklist

Before every major marketing webinar, conference, or seasonal promotion, run a five-step readiness check with Marketing Ops:

1. Confirm the **Campaign** is marked `Active`, linked to its **Parent Campaign** hierarchy if applicable, and uses the exact custom **Campaign Member Statuses** (`Registered`, `Attended`, `No Show`) with `Responded` flags checked accurately.
2. Confirm the **Web-to-Lead** HTML form points to the production `oid`, includes spam **reCAPTCHA**, and maps every custom input field API name verbatim.
3. Confirm the single active **Lead Assignment Rule** contains ordered entries matching the new campaign source or region, and verify the fallback **Default Lead Owner** is an active user or monitored **Lead Queue**.
4. Confirm every marketing coordinator has the **Marketing User** checkbox enabled on their User record plus appropriate Campaign CRUD permissions.
5. Submit one clearly labeled test Lead (`TEST_Delete_Me`), confirm it lands in the right Queue with an Auto-Response email and Campaign Member record, then delete the test record before external promotion begins.

:::exam-lens Know the single-active-rule limit and Marketing User checkbox
Expect exam questions testing: only **one active** Lead Assignment Rule (and Auto-Response Rule) at a time; first-match top-down evaluation order; **Queues** for shared inbound ownership; **500 leads/day** Web-to-Lead default cap; **Campaign Members** accepting both Leads and Contacts; and the **Marketing User** checkbox on the User record.
:::
