---
id: sfadmin-l-5.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.2]
lang: en
title: Activities, calendar, tasks, and email productivity
summary: "Configure activities, task assignment, calendars, and email tools so follow ups happen on time and stay visible."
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

:::brief Sales ops ticket: unifying Tasks, Events, and Activity Timeline across teams
Sales managers report they cannot tell which accounts received follow-up calls this week because half the team tracks to-dos in personal notebooks, a few log Tasks on Contacts instead of Opportunities, and calendar invites never appear inside Salesforce. You are asked to configure **Activity Settings**, standardize **Tasks** and **Events**, optimize the **Activity Timeline**, and enable **Roll up activities to a contact's primary account** so leaders get one accurate view of customer engagement.
:::

## Distinguish Tasks, Events, and Logged Calls

Salesforce models customer engagement using two core Activity objects:

| Activity type | Time shape | Typical use case | Key fields |
|---|---|---|---|
| **Task** | Point-in-time action item with a Due Date | Follow-up call, send contract, prepare demo | `Subject`, `ActivityDate` (Due Date), `Status`, `Priority`, `WhoId`, `WhatId` |
| **Event** | Calendar entry with Start and End Date/Time | Discovery meeting, QBR, onsite workshop | `Subject`, `StartDateTime`, `EndDateTime`, `Location`, `Attendees` |
| **Log a Call** | Completed Task pre-set to `Status = Completed` | Recording notes from a phone call that just happened | `CallOutcome`, `Comments`, `WhoId`, `WhatId` |

Understand the two critical polymorphic lookup fields on every Task and Event:

- **`WhoId` (Name)**: points exclusively to a **human** record (**Contact** or **Lead**).
- **`WhatId` (Related To)**: points to a **non-human** record (**Account**, **Opportunity**, **Case**, **Campaign**, or custom object with **Allow Activities** enabled).

Knowing the difference between `WhoId` and `WhatId` explains why reps cannot put an `Opportunity` into the `Name` field: Opportunities belong in `Related To`. Note also that when linking a `Lead` in `WhoId`, Salesforce blocks populating `WhatId` because Leads stand independently prior to conversion.

## Optimize Activity Settings and Rollups

Open **Setup > Feature Settings > Sales > Activity Settings** to control org-wide productivity behaviors:

- **Enable Activity Reminders**: pops up browser reminder alerts for due Tasks and upcoming Events.
- **Enable Group Tasks**: lets a manager assign a single Task to multiple users simultaneously, creating one independent copy per assignee (so everyone tracks their own completion).
- **Allow Users to Relate Multiple Contacts to Tasks and Events (Shared Activities)**: lets reps associate up to **50 Contacts** with a single discovery call Event or follow-up Task instead of logging the same meeting ten times.
- **Roll up activities to a contact's primary account**: displays Activities logged on a Contact or Opportunity right inside the parent Account's **Activity Timeline**, giving executives one complete engagement history on the Account page.

## Configure the Lightning Activity Timeline

In Lightning Experience, the **Activity Timeline** separates **Next Steps** (upcoming open Tasks and Events) from **Past Activity** (completed Tasks, logged calls, sent emails, and past Events). Users can filter the timeline by activity type (`Calls`, `Emails`, `Events`, `Tasks`) or date range so busy renewal accounts remain readable.

If a team says "my Tasks tab shows completed items but the Activity Timeline on the custom object is missing," check two places: confirm **Allow Activities** is checked on the custom object in Object Manager, and confirm the **Activity** Lightning component is placed on that object's Lightning Record Page.

## Calendar sharing and recurring Tasks/Events

Salesforce Calendars let users manage personal meetings alongside **Public Calendars** (for shared resources such as `HQ Demo Room` or `Customer Training Schedule`). Users control personal Calendar sharing with colleagues (`Hide Details`, `Show Details`, `Full Access`) under their personal Calendar settings.

For regular account reviews, enable **Recurring Tasks** and **Recurring Events** (like a bi-weekly check-in call). Remind reps that editing a recurring series updates future occurrences consistently without leaving orphaned meetings after an Opportunity closes.

:::warning Activity archiving affects historical reports
Salesforce automatically archives older closed Tasks (typically over 365 days past due/closed) and Events (over 365 days past end date) from standard queries and standard UI views to preserve platform performance. Archived activities remain viewable on the record's Activity Timeline and exportable via **Data Loader (Export All)** or `ALL ROWS` in SOQL, so plan compliance reports accordingly.
:::

:::predict A sales rep creates a custom `Project__c` object and wants team members to log follow-up Tasks on it. When they open Lightning App Builder, the **Activity** component shows no `New Task` or `Log a Call` options. What setting on `Project__c` was missed?
The **Allow Activities** checkbox on the `Project__c` custom object definition in Object Manager is unchecked. Checking **Allow Activities** enables Tasks, Events, and Activity Timeline components on the object.
:::

## Verify activity hygiene across sales personas

In a sandbox, log a test Call on a Contact, schedule an Event linking three Contacts using **Shared Activities** plus an Opportunity, and create a due Task. Open the parent **Account** as a sales manager to confirm all three items roll up cleanly into the Activity Timeline, verify reminder notifications trigger, and verify reporting using an `Activities with Accounts` report type captures the engagement accurately.

## Standardize Task Types, Priority picks, and Event visibility

Out of the box, Salesforce provides simple `Task` Status (`Not Started`, `In Progress`, `Completed`, `Waiting on someone else`, `Deferred`) and `Priority` (`High`, `Normal`, `Low`) picklists. Customize the `Type` picklist (`Discovery Call`, `Renewal Follow-Up`, `Executive Check-In`, `Support Escalation`) so sales managers can report accurately on activity mix rather than counting all tasks together.

Remember two **Activity Reporting** nuances that trip up new admins:

- **Tasks vs Events filters**: inside standard `Tasks and Events` reports, always check the **Show** filter (`Open Activities`, `Completed Activities`, or `Open & Completed Activities`) and verify `Date` range boundaries.
- **Event visibility and Private Events**: a user can mark a sensitive HR or personal medical meeting as **Private** on their Salesforce Calendar, hiding its subject and details from colleagues (even admins viewing the calendar UI directly) while blocking the time slot.

Pair clear `Task` and `Event` conventions with lightweight **Lightning Quick Actions** (`New Discovery Call`, `Log Executive QBR`) that pre-populate `Type` and `Status` automatically. Removing tedious dropdown clicks is the fastest way to boost rep adoption and keep CRM timelines trustworthy.

## Plan Activity migration and archiving retention with Compliance

When migrating legacy CRM activities into Salesforce during an acquisition or system consolidation, verify how **WhoId** (Contact/Lead) and **WhatId** (Account/Opportunity/Case) columns map before running Data Loader. Remember that **Tasks** and **Events** linked to `Lead` cannot also populate `WhatId`, and historical closed Activities older than 365 days automatically archive out of standard UI list views and standard reports after import. Coordinate with legal and compliance early to document how long archived Activities must remain queryable via **Data Loader (Export All)** or external archival warehouses, and keep **Allow Activities** enabled on any custom object requiring ongoing audit trails. Running a 20-row sandbox load first verifies `ActivityDate`, `Status`, `OwnerId`, and **Activity Timeline** rollups display accurately for end users.

Confirm during quarterly audits that **Shared Activities** reporting matches leadership expectations and that key Activity custom fields are included on standard `Activities with Accounts` and `Activities with Opportunities` report types. Clear, consistent activity logging powers trustworthy sales coaching and accurate account health tracking.

:::exam-lens Know WhoId vs WhatId, Shared Activities, and Allow Activities
Remember: **`WhoId` (Name)** = Lead or Contact (people); **`WhatId` (Related To)** = Account, Opportunity, Case, or custom object (records); **Shared Activities** allows up to **50 Contacts** per Task/Event; **Group Tasks** creates separate task copies per assignee; and custom objects require **Allow Activities** before hosting Tasks or Events.
:::
