---
id: sfadmin-l-4.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.2]
lang: en
title: Entitlements, milestones, and service levels
summary: "Configure entitlements, service level milestones, and breach handling so support promises are tracked automatically."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SLA ticket: enforcing contracted response times with Entitlements and Milestones
Enterprise customers sign support contracts guaranteeing a 1-hour First Response Time and a 24-hour Resolution Time on Priority 1 Cases. Today, support managers discover SLA breaches only during quarterly business reviews by exporting spreadsheets. You are asked to enable **Entitlement Management**, model customer contracts as **Entitlements**, define an **Entitlement Process** with **Warning** and **Violation** actions on **Milestones**, and surface a live countdown clock inside the Service Console.
:::

## How Entitlement Management tracks SLAs automatically

Salesforce **Entitlement Management** connects what a customer is contractually promised (**Entitlements**) with automated countdown timers (**Milestones**) attached to individual **Cases**.

Think of the four building blocks as a hierarchy from contract to live timer:

1. **Entitlement**: links a specific `Account` (and optionally a `Contact` or `Asset`) to its active support dates (`Start Date`, `End Date`), remaining Case count (optional), **Business Hours**, and assigned **Entitlement Process**.
2. **Entitlement Process**: a versioned blueprint defining **which** Milestones apply to matching Cases, how they start and stop, and whether **Business Hours** apply.
3. **Milestone**: an individual time-bound SLA target (for example, `First Response` = 60 minutes, `Resolution` = 24 hours), classified by **Recurrence Type** (**No Recurrence**, **Independent**, or **Sequential**).
4. **Milestone Actions**: automated actions firing at three exact moments: **Success Actions** (when completed on time), **Warning Actions** (for example, 15 minutes before deadline), and **Violation Actions** (if the clock expires).

```oca-walkthrough
{
  "id": "sfadmin-l-4-2-entitlement-milestone",
  "mode": "flow",
  "platform": "Salesforce Service Cloud",
  "title": "Entitlement Process and Milestone SLA lifecycle",
  "caption": "How a Case matches an Entitlement, starts Milestone timers, fires Warning alerts, and records Success or Violation.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Service Cloud are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "ent", "label": "Active Entitlement", "sub": "Account + Process link"},
    {"id": "case", "label": "Case Matches Criteria", "sub": "Priority = P1 / Status"},
    {"id": "warn", "label": "Warning Action", "sub": "15 min before SLA"},
    {"id": "end", "label": "Success / Violation", "sub": "Completed or breached"}
  ],
  "steps": [
    {"label": "1. Link Entitlement", "note": "The Case associates with the customer's active Entitlement (manually or via Flow/automation).", "activeNodes": ["ent"]},
    {"label": "2. Start Milestone", "note": "When Case fields match the Milestone criteria (e.g., Priority = High), the countdown clock begins respecting Business Hours.", "activeNodes": ["case"]},
    {"label": "3. Warning Alert", "note": "At 15 minutes remaining, a Warning Action sends an email alert or Flow notification to the support manager.", "activeNodes": ["warn"]},
    {"label": "4. Close or Breach", "note": "If the agent sends the first reply in time, mark the Milestone Completed (Success Action). Otherwise, Violation Actions trigger automatically.", "activeNodes": ["end"]}
  ]
}
```

## Choose the right Milestone Recurrence Type

When creating a Milestone in Setup, Salesforce asks you to pick its **Recurrence Type**:

| Recurrence Type | Behavior on a Case | Example SLA use case |
|---|---|---|
| **No Recurrence** | Occurs **only once** per Case | Initial `First Response` or final `Case Resolution` |
| **Independent** | Fires **every time** Case criteria are met (multiple concurrent timers possible) | Ongoing `Customer Update Every 2 Hours` while Priority = P1 |
| **Sequential** | Repeats **one after another** in order when the prior occurrence finishes | Repeated `Daily Follow-Up` until Case closes |

A subtle operational requirement: **Milestones do not automatically mark themselves completed just because an agent replied.** You must either update the `CaseMilestone.CompletionDate` using a **Record-Triggered Flow** (for example, when an outbound Email Message is sent or `Status` changes to `Closed`) or train agents to click **Mark Completed** inside the **Milestones** component on the Case Record Page.

## Use Business Hours and Pause Criteria fairly

Support contracts distinguish between **24×7 clock time** (typical for Severity 1 outages) and **business-hours SLA time** (typical for Severity 3 questions). Assign the matching **Business Hours** record on the Entitlement Process or individual Milestone so timers pause automatically overnight and on configured **Holidays**.

Also define **Stopped/Paused Criteria** on the Entitlement Process (for example, `Status = Waiting on Customer`). Pausing the Resolution Milestone while waiting for a customer to supply log files prevents unfair SLA breach statistics when the ball is in the customer's court.

## Versioning active Entitlement Processes

Just like Flows, **you cannot heavily edit an active Entitlement Process that already has Entitlements linked to it**. Enable **Entitlement Versioning** in Setup > Entitlement Settings so you can clone the active process into Version 2, adjust target minutes or Warning Actions safely, test in a sandbox, activate Version 2, and decide whether to migrate existing Entitlements or let new contracts pick up Version 2 automatically.

:::warning A Case without an Entitlement gets zero Milestone timers
Simply activating an Entitlement Process in Setup does nothing until Cases actually link to an active **Entitlement** record (`EntitlementId`). Many organizations use a simple Record-Triggered Flow on Case creation to look up the Account's active Entitlement automatically so agents never forget to populate it.
:::

:::predict An admin sets up a `First Response` Milestone with a 60-minute target and a **Violation Action** sending an alert email to the Support VP. An agent sends a reply after 20 minutes, yet 40 minutes later the VP still receives the violation email. Why?
Nothing marked the `CaseMilestone` record as **Completed**. Outbound email creation does not auto-complete Milestones natively; configure a Record-Triggered Flow (or Apex trigger) to stamp `CompletionDate` on the `CaseMilestone` when the agent sends the first outbound email.
:::

## Place the Milestones component in Service Console

Add the standard **Milestones** component to your Service Console Case Record Page so agents see a live red/yellow/green countdown timer right beside the Case Feed. Verify both **Success** and **Violation** paths inside a sandbox using a short test Milestone (for example, 5 minutes target, 2 minutes warning) before activating production contracts.

## Report on SLA attainment and monitor Milestone health

After Entitlements and Milestones run in production for a few weeks, support leaders will ask for monthly SLA attainment dashboards. Create a **Custom Report Type** for `Cases with Case Milestones` so you can build Summary reports tracking:

- **First Response Compliance %**: percentage of P1/P2 Cases where `IsViolated = False` on the `First Response` Milestone.
- **Average Time Remaining vs Elapsed**: broken down by **Queue**, **Account Tier**, or **Product Family** to expose staffing bottlenecks during peak hours.
- **Open At-Risk Cases**: Cases whose active Milestone target date falls within the next 60 minutes.

Watch out for **Contract Renewals** and **Expired Entitlements**. An Entitlement whose `EndDate` passed yesterday stops matching new Cases automatically, leaving agents without Milestone timers even if the customer just signed a renewal addendum. Schedule a monthly report (or a **Schedule-Triggered Flow** alert 30 days before `EndDate`) notifying Customer Success Managers and Support Ops to activate the renewed Entitlement record ahead of time.

When troubleshooting a Case where a Milestone refuses to fire despite an active Entitlement, check four items in order: the Case actually has `EntitlementId` populated, the Entitlement's `Status` is `Active` (within `StartDate` and `EndDate`), the Case fields match the Milestone's exact entry criteria (including `IsClosed = False` and Priority), and the **Entitlement Process** version linked to that Entitlement is `Active`.

## Coordinate Entitlement updates across Support, Legal, and Renewals

An accurate SLA program requires ongoing partnership beyond initial Setup. Work with Customer Success and Renewals to confirm every newly closed-won enterprise **Opportunity** automatically creates or updates an **Entitlement** record (typically via a clean After-Save **Record-Triggered Flow**), linking the right **Support Tier** Entitlement Process (`Gold 24x7` vs `Standard Business Hours`). Establish a monthly exception audit reviewing Cases closed with `Entitlement = Blank` so revenue ops catches unentitled customers quickly before a P1 outage occurs. When updating an **Entitlement Process** to Version 2 for a new fiscal year, document clearly in the change ticket whether existing active contracts stay on Version 1 until renewal or migrate immediately, keeping SLA reporting consistent across historical and current quarters.

Review `CaseMilestone` completion Flows after any Case Email or Status picklist change so automated SLA stamping never stops silently. Keep a clean sandbox copy of your `Gold 24x7` and `Standard Business Hours` processes so future contract tiers can be cloned and tested in minutes without interrupting live customer support timers.

Periodically validate that newly added support agents can view the **Milestones** countdown component inside the Service Console on both desktop and split-screen layouts.

:::exam-lens Connect Entitlements, Processes, Milestones, and Completion automation
Know the exact relationship chain: **Account > Entitlement > Entitlement Process > Milestones > CaseMilestones**. Remember the three Milestone recurrence types (**No Recurrence**, **Independent**, **Sequential**), **Warning/Success/Violation Actions**, **Pause Criteria** (e.g., Waiting on Customer), **Business Hours**, and the fact that **automation (Flow)** is typically needed to mark Milestones completed.
:::
