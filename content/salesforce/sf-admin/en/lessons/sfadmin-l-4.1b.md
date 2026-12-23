---
id: sfadmin-l-4.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.1]
lang: en
title: Case feeds, list views, and console productivity
summary: "Shape case feeds, console list views, and related lists so agents clear queues fast with full history visible."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Productivity ticket: speeding up repetitive Case replies inside the Case Feed
Agents handling password resets and shipment tracking inquiries copy and paste the same four sentences into emails fifty times a day, occasionally forgetting to flip Case Status to `Waiting on Customer` or log the outbound message. The support lead wants the **Case Feed** streamlined inside the Service Console with **Quick Actions**, **Quick Text**, **Macros**, and clean **List Views** so agents resolve routine tickets in two clicks with zero missed field updates.
:::

## Streamline Case updates with the Case Feed

In Lightning Experience, the **Case Feed** brings together every interaction on a Case in one chronological timeline: inbound and outbound emails, logged phone calls, internal Chatter posts, status changes, and text updates. Instead of scrolling down past 40 unrelated fields to find out what the customer wrote yesterday, agents read the full conversation story top to bottom.

Use the **Feed Filters** so agents can jump straight to **Emails**, **Internal Posts**, or **Call Logs** during escalated calls. Keep **Internal Chatter Posts** clearly separated from customer-facing **Email** actions so sensitive internal debugging notes are never accidentally sent to an external customer.

## Compare Quick Actions, Quick Text, and Macros

Service Cloud offers three complementary productivity tools that admins configure declaratively. Picking the right tool keeps maintenance simple and adoption high:

| Productivity tool | What it automates | Typical support use case | Requires coding? |
|---|---|---|---|
| **Quick Text** | Reusable text snippets with merge fields | Standard greeting, refund policy snippet, troubleshooting links | No |
| **Quick Action** | Single record create/update/email button with preset fields | "Escalate to Tier 2" button setting Priority and Owner in one click | No |
| **Macro** | Multi-step recorded sequence across Case Feed actions | Send email template + insert Quick Text + set Status to `Closed` + log note | No |
| **Split View List Views** | Persistent left-hand Case queue selector inside Console | Stepping through `My Open Priority Cases` without losing workspace tab | No |

**Quick Text** works inside Email composer, Chatter posts, Tasks, and Chat messages, supporting merge fields like Case Number and Contact First Name merge fields. Enable **Share Quick Text** in folders so regional support teams maintain approved phrasing centrally instead of each agent keeping inconsistent personal snippets.

**Macros** go one step further by chaining multiple UI steps into a single click. For example, a `Close Resolved Password Reset` macro can select the **Email** action, populate the `Password Reset Complete` template, send the reply (or pause for review), update `Status` to `Closed`, and save the record. Note that Macros require the **Macros** utility item on the Service Console **Utility Bar** (and appropriate Macro folder/CRUD permissions for agents).

## Govern Case List Views and Pinned Lists

Inside the Service Console, **Split View** lets agents pin a favorite List View (such as `Tier 1 Billing Queue` or `My Open SLA Cases`) along the left rail. Create a compact set of standardized, team-shared List Views with clear prefixes (`T1_`, `T2_`, `Escalated_`) and restrict **Manage Public List Views** so personal experiments do not crowd out official queues.

Configure **Compact Layouts** carefully on Case so the Highlights Panel and Split View rows show the four most useful identifiers at a glance: `CaseNumber`, `Subject`, `Status`, and `Priority` (or `Account`). Good Compact Layouts cut agent click-through time dramatically during peak call hours.

## Enable Knowledge lookup beside the Case Feed

When your org uses **Salesforce Knowledge**, place the **Knowledge** component in the right sidebar of the Service Console Record Page. Salesforce automatically searches published Knowledge articles matching the Case `Subject`, lets agents attach an article link directly to the Case, and even inserts article content straight into an outbound email reply.

:::warning Test Macro permissions and irreversibility before rollout
An **Irreversible Macro** (one containing a `Send Email` or `Submit` action) executes immediately when run without giving the agent a chance to review or undo. Train agents clearly on which Macros save drafts versus send emails live, and restrict who can create **Bulk Macros** so an accidental run never emails hundreds of customers at once.
:::

:::predict An agent clicks a newly built **Macro** inside the Service Console, and it completes successfully except the `Status` field never updates to `Waiting on Customer`. What is the most likely permission or layout gap?
Either the agent's Profile or Permission Set lacks **Edit** permission on `Case.Status` (FLS), or the `Update Case` Quick Action referenced by the Macro is missing from the Case Page Layout / Lightning Record Page publisher actions. Macros perform only actions available to the running agent.
:::

## Roll out console productivity with real agent timing

Before releasing new Quick Text folders and Macros org-wide, pilot them in a sandbox with two frontline agents processing ten realistic Cases. Measure clicks saved, verify internal Chatter notes stay private from customer emails, confirm Split View Queue lists return expected Cases, and gather feedback on missing merge fields. Document approved Macro names inside the team's onboarding guide.

## Configure Service Console subtab rules and keyboard efficiency

High-volume support teams measure productivity in seconds saved per Case. Inside **Lightning App Builder** and **App Manager**, configure three Console refinements that cut unnecessary clicks during live calls:

- **Navigation Rules**: set `Case` to open as a **subtab** of its parent `Account` so agents always keep customer contract context visible on the primary tab while juggling multiple related incidents.
- **Related Record component**: place key `Account` and `Contact` fields right in the left sidebar of the Case page so agents can verify VIP tier or update a customer phone number without switching tabs.
- **Custom Feed Filters**: create role-specific filter views (`Customer Facing Only`, `Internal Escalation Notes`) so agents onboarding onto a complex ticket scan critical updates in ten seconds.

When building **Macros** that serve multiple support queues, group them into shared **Macro Folders** (`Tier 1 Billing`, `Tier 2 Technical`) and grant `Viewer` access to agents while restricting `Editor` / `Manager` rights to team leads and admins. Review Macro usage monthly using a custom report on `MacroUsage` (where enabled) to retire outdated templates and spot repetitive manual clicks worth automating next with **Flow Builder**.

## Review Case Feed governance and permission boundaries

As your support center scales, standardize which roles can author **Quick Text**, **Quick Actions**, and **Macros**. Grant frontline Tier 1 agents read/run access only to approved shared folders so messaging remains legally compliant and consistent across every channel. Give Tier 2 team leads and Support Operations admins `Edit` and `Share` permissions to iterate quickly on new phrasing when products launch or outages occur. Always test **Irreversible Macros** (such as Macros that send an email reply and close the Case simultaneously) inside a sandbox using test email addresses before sharing them with the wider support floor. Finally, audit **Split View** default List Views and **Compact Layouts** quarterly so agents never waste clicks hunting for Priority, Status, or Account context during live calls.

:::exam-lens Distinguish Quick Text, Quick Actions, and Macros
Exam scenarios regularly test: **Quick Text** inserts reusable snippets (with merge fields); **Quick Actions** pre-fill or create/update a single action; **Macros** chain **multiple** Feed/field actions in one click (and require the **Utility Bar** in a Console app); and **Irreversible Macros** (like sending emails) require extra care and permission control.
:::
