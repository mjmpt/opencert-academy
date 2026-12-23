---
id: sfadmin-l-7.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.1]
lang: en
title: Flows in Flow Builder for declarative automation
summary: "Choose screen, record triggered, and autolaunched flows correctly and build with elements, connectors, and resources."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
  - url: https://help.salesforce.com/s/articleView?id=flow_trigger_explorer.htm&language=en_US&type=5
    title: "Manage Record-Triggered Flows (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Flow Trigger Explorer", "object", "trigger order"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automation_about_settings.htm&language=en_US&type=5
    title: "Process Automation Settings (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Process Automation Settings", "Deploy processes and flows as active"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Automation ticket: replacing brittle Workflow Rules with Flow Builder
A support team relies on three legacy Workflow Rules and one Process Builder to stamp default Case fields, create follow-up Tasks on Escalated Cases, and send manager email alerts. Salesforce has retired creating new Workflow Rules and Process Builders, and the team wants everything consolidated cleanly in **Flow Builder**. You need to pick the right **Flow Type** and **Optimization mode** (**Fast Field Updates** vs **Actions and Related Records**), design bulk-safe elements, and avoid governor-limit failures.
:::

## Flow Builder is the declarative automation engine

**Flow Builder** constructs automated business processes from three fundamental building blocks:

- **Elements**: visual nodes representing **Interactions** (Screens, Actions), **Logic** (Decisions, Assignments, Loops, Collection Filters), and **Data** (Get Records, Create Records, Update Records, Delete Records).
- **Connectors**: lines routing execution from one element to the next (including **Fault paths** for error handling).
- **Resources**: variables, formulas, constants, text templates, and record collections that store and transform data inside the Flow.

Choose the right **Flow Type** for every business requirement:

| Flow Type | Trigger | Primary use case |
|---|---|---|
| **Record-Triggered Flow** | Record created, updated, or deleted | Same-record field updates, child record creation, alerts |
| **Screen Flow** | User clicks a button / Quick Action / Lightning page | Guided wizards (e.g., onboarding checklist, refund request) |
| **Schedule-Triggered Flow** | Recurring clock schedule (daily/weekly/once) | Nightly cleanup, expiring warranty reminders |
| **Autolaunched Flow (No Trigger)** | Called by another Flow, Apex, or REST API | Reusable subflow logic shared across multiple automations |
| **Platform Event-Triggered Flow** | Incoming Platform Event message | Asynchronous event-driven integration orchestration |

## Optimize Record-Triggered Flows: Before-Save vs After-Save

When creating a **Record-Triggered Flow**, your most important performance decision is **Optimize the Flow for**:

```oca-walkthrough
{
  "id": "sfadmin-l-7-1-flow-lifecycle",
  "mode": "flow",
  "platform": "Salesforce Flow Builder",
  "title": "Record-Triggered Flow execution modes",
  "caption": "Choosing between Fast Field Updates (Before-Save), Actions and Related Records (After-Save), and Asynchronous Paths.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Flow Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "entry", "label": "Entry Conditions", "sub": "Filter tightly"},
    {"id": "before", "label": "Fast Field Updates", "sub": "Before-Save (same record)"},
    {"id": "after", "label": "Actions & Related", "sub": "After-Save (other records)"},
    {"id": "async", "label": "Async / Scheduled", "sub": "Callouts & delayed paths"}
  ],
  "steps": [
    {"label": "1. Entry Criteria", "note": "Tight entry conditions (e.g., IsChanged = True AND Status = Escalated) prevent the Flow from firing unnecessarily on every save.", "activeNodes": ["entry"]},
    {"label": "2. Fast Field Updates", "note": "Runs BEFORE the record saves to the database. Ideal for updating fields on $Record with zero extra DML statements (much faster).", "activeNodes": ["before"]},
    {"label": "3. Actions & Related Records", "note": "Runs AFTER the record saves. Required to create/update related records, send Email Alerts, or launch Subflows.", "activeNodes": ["after"]},
    {"label": "4. Asynchronous Path", "note": "Runs in a separate transaction after commit. Required for HTTP callouts to external systems and non-blocking heavy work.", "activeNodes": ["async"]}
  ]
}
```

Use **Fast Field Updates (Before-Save)** whenever you only need to set or calculate field values on the **triggering record itself (`$Record`)**. Before-Save Flows never execute a separate DML `Update` statement and are dramatically faster than After-Save Flows.

Use **Actions and Related Records (After-Save)** when you need to create/update **other** records (like follow-up Tasks), read the newly generated `Id` of `$Record`, send **Email Alerts**, post to **Chatter**, submit for **Approval**, or call **Subflows**.

## Design bulk-safe Flows that survive Data Loader imports

A Flow tested with 1 record in the UI can still crash during a 200-record **Data Loader** import. Always follow three bulkification rules:

1. **Never put `Get Records`, `Create Records`, `Update Records`, or `Delete Records` inside a `Loop`.** Salesforce enforces per-transaction governor limits (for example, 100 SOQL queries and 150 DML statements). Instead, loop through records in memory using an **Assignment** element to add modified records to a **Collection Variable**, then run a single `Update Records` or `Create Records` **after** the Loop finishes.
2. **Write sharp Entry Conditions**: filter right on the Start element (using `Only when a record is updated to meet the condition requirements`) so the Flow runs only on relevant transitions rather than every unrelated edit.
3. **One main Record-Triggered Flow per object/trigger context (or explicit Flow Trigger Explorer order)**: open **Flow Trigger Explorer**, choose the object and record trigger, then inspect before-save, after-save, and asynchronous paths. Use **Edit Order** to reorder eligible flows for the same object and trigger type. Standard flows can be viewed in relation to others but cannot be reordered; template-created record-triggered flows might not appear.

:::warning Never bypass governor limits by splitting logic carelessly
Running `Update Records` inside a Loop over 160 Opportunity Line Items will throw `Too many DML statements: 151` and roll back the entire user save. Always stage records into a collection variable and commit once outside the Loop.
:::

:::predict An admin needs a Record-Triggered Flow that stamps `Urgent_Review__c = true` on a Case whenever `Priority` changes to `High`. Should they choose **Fast Field Updates** or **Actions and Related Records**?
Choose **Fast Field Updates (Before-Save)**. Because the Flow only updates a field on the triggering Case record itself (`$Record`), Before-Save executes before database save without needing an extra DML update, keeping performance fast and avoiding recursive re-triggers.
:::

## Version and deploy Flows safely

Remember that **active Flows cannot be edited directly**: every change creates a new **Version** saved in Draft status until tested and activated. Deploy Flows via Change Sets or SFDX (Flows typically deploy **inactive** in production unless org Process Automation Settings allow activating on deploy with required Apex test coverage).

## Structure reusable Subflows and Flow testing habits

As an org matures past twenty active Flows, copy-pasting the same 12-element notification or error-logging sequence across five Flows creates a maintenance nightmare. Extract shared logic into an **Autolaunched Flow (No Trigger)** and call it from parent Flows using a **Subflow** element. Update the Subflow once, and every caller inherits the fix cleanly.

Always build **Flow Tests** directly inside **Flow Builder** for critical Record-Triggered Flows (especially Before-Save and After-Save Flows modifying money or ownership). Flow Tests let you assert exact expected field outcomes against sample input records, catch regressions before activating Version 2, and keep production safe during major Salesforce release updates.

Keep these five naming and documentation rules across every Flow:

- Use clear prefixes: `RT_` (Record-Triggered), `SCR_` (Screen), `SCH_` (Schedule-Triggered), `SUB_` (Subflow).
- Write a concrete **Description** on the Start element and every Decision outcome explaining *why* the rule exists and which business ticket owns it.
- Keep **Hardcoded Salesforce IDs** out of Flow logic (`005` or `012` prefixes). Query Queues, Record Types, or Custom Metadata Types dynamically with `Get Records` so your Flow promotes cleanly from Sandbox to Production without breaking on different IDs.
- Always handle empty query results gracefully using a **Decision** element (`Get_Records Is Null = False`) before referencing fields on the returned record variable.
- Keep **Version notes** concise so reviewers inspecting Flow Versions immediately see what changed between v4 and v5.

## Prepare a Flow migration and deployment checklist

When replacing legacy **Workflow Rules** or **Process Builders** with **Flow Builder**, follow a structured migration checklist so zero business logic drops silently during cutover:

1. **Audit existing actions**: list every entry criterion, immediate field update, scheduled/time-dependent action, Email Alert, and Task creation performed by the legacy rule.
2. **Design the consolidated Flow**: place same-record defaults inside a **Before-Save (Fast Field Updates)** Flow and child-record/email/subflow actions inside an **After-Save (Actions and Related Records)** Flow with tight entry criteria.
3. **Add Fault Paths and Flow Tests**: verify happy paths, boundary conditions, null values, and a simulated 200-record **Data Loader** bulk update in a Full Copy Sandbox.
4. **Deploy cleanly and deactivate legacy rules together**: validate the Change Set in production, deactivate the old Workflow Rule or Process Builder inside the **same change window** as activating the new Flow, and monitor **Paused and Failed Flow Interviews** closely for the first 48 hours.

Review **Flow Trigger Explorer** after every sprint. From the Setup Flow Trigger Explorer page, choose `Account`, `Opportunity`, or `Case` and the Created, Updated, or Deleted trigger. Check the visible flows and their order; template-created flows are a documented visibility limitation, so also review the Flows list and deployment notes. Clear trigger ordering keeps save performance predictable and simplifies troubleshooting during peak quarter-close traffic.

:::exam-lens Know Fast Field Updates vs Actions and Related Records + Bulkification
Expect exam questions testing: **Before-Save (Fast Field Updates)** for same-record updates (no DML); **After-Save (Actions and Related Records)** for child records, emails, and approvals; **Asynchronous Path** for external callouts; **never place DML/SOQL inside Loops**; and **Flow Trigger Explorer** for ordering multiple Record-Triggered Flows on the same object.
:::
