---
id: sfadmin-l-7.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: en
title: Approval processes and date formulas for governed work
summary: "Route approvals with criteria, approvers, and field updates, and compute dates that survive calendars and time zones."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=000386954&language=en_US&type=1
    title: "Unable to Add, Edit, Reorder or Delete Steps in an Active Salesforce Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Clone the existing Approval Process", "deactivated"]
  - url: https://help.salesforce.com/s/articleView?id=platform.core_actions_recall_approval_submission.htm&language=en_US&type=5
    title: "Recall Approval Submission Action (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Recall Approval Submission", "In Progress"]
  - url: https://help.salesforce.com/s/articleView?id=approvals_create_recordeditability.htm&language=en_US&type=0
    title: "Specify Who Can Edit Locked Records in a Classic Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Modify All Records", "assigned approver and admins"]
  - url: https://help.salesforce.com/s/articleView?id=approvals_create_submitters.htm&language=en_US&type=0
    title: "Specify Who Can Submit Records to a Classic Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Allow submitters to recall approval requests", "submitters can recall their approval requests"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_automated_approvals_considerations_migrating_from_legacy_approval_processes.htm&language=en_US&type=5
    title: "Considerations for Migrating from Approval Processes (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Approval Admin system permission", "in-progress approval"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Governance ticket: multi-tier discount approvals with locked Opportunity records
Sales reps occasionally request discounts above 15% on enterprise renewals. Today, approvals happen over Slack messages, leaving zero audit trail for finance auditors and allowing reps to edit the discount field *after* a VP approves it. You need to build a two-step **Approval Process** (Manager approves 15% to 25%; VP of Sales also approves >25%), lock records while pending approval, and add clear **Email Templates** and date-based **SLA tracking formulas**.
:::

## Anatomy of a Salesforce Approval Process

This lesson describes the **Classic Approval Process** model used in the Summer ’25 exam guide. Salesforce also documents **Flow Approval Processes**, a distinct newer workflow model. Do not copy Classic process controls, record-lock behavior, or recall settings into a Flow Approval Process without checking that process type’s documentation.

An **Approval Process** automates structured sign-off with complete audit history (`ProcessInstance` / Approval History related list). Every Approval Process moves through four distinct phases:

```oca-walkthrough
{
  "id": "sfadmin-l-7-2b-approval-process",
  "mode": "flow",
  "platform": "Salesforce Approvals",
  "title": "Multi-step Approval Process lifecycle",
  "caption": "How an Opportunity moves through entry criteria, initial record lock, sequential approval steps, and final actions.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "entry", "label": "Entry Criteria", "sub": "Discount > 15%"},
    {"id": "init", "label": "Initial Submission", "sub": "Lock record + Pending"},
    {"id": "steps", "label": "Approval Steps", "sub": "Manager -> VP Sales"},
    {"id": "final", "label": "Final Actions", "sub": "Approved / Rejected"}
  ],
  "steps": [
    {"label": "1. Check Entry Criteria", "note": "When a rep clicks Submit for Approval (or a Flow submits it), Salesforce checks Entry Criteria (e.g., Discount__c > 0.15).", "activeNodes": ["entry"]},
    {"label": "2. Initial Submission Actions", "note": "Salesforce locks the record from editing (default), sets Approval_Status__c = Pending, and notifies the first approver.", "activeNodes": ["init"]},
    {"label": "3. Multi-Step Evaluation", "note": "Step 1 routes to the rep's Manager. If Discount > 25%, Step 2 routes to the VP of Sales; otherwise Step 2 is skipped automatically.", "activeNodes": ["steps"]},
    {"label": "4. Final / Recall Actions", "note": "On final Approval, stamp Approved and optionally unlock. On Rejection, notify the rep and unlock so they can revise and resubmit.", "activeNodes": ["final"]}
  ]
}
```

Choose between two setup wizards in **Setup > Process Automation > Approval Processes**:

- **Jump Start Wizard**: fast single-step approval process for simple workflows.
- **Standard Setup Wizard**: full multi-step control with custom **Approval Assignment Email Templates**, **Delegated Approvers**, **Recall Actions**, and step-by-step **Else** routing (`Approve record`, `Reject record`, or `Go to next step`).

## Lock records, handle Recalls, and avoid stuck approvals

By default, Salesforce **locks** any record submitted for approval so neither the owner nor colleagues can alter `Amount` or `Discount__c` while approvers review it. By default, administrators with **Modify All Records** for the object or **Modify All Data** can edit the locked record. The process can also be configured to let the currently assigned approver edit it. Check the classic process record-editability setting rather than assuming every administrator-like profile has identical access.

Configure all four action groups intentionally so nothing gets stuck in limbo:

| Action group | When it fires | Typical action in our discount ticket |
|---|---|---|
| **Initial Submission Actions** | Immediately on Submit | Lock record, update `Approval_Status__c` to `Pending` |
| **Step Approval / Rejection Actions** | After an individual step is decided | Update `Manager_Approved_Date__c` |
| **Final Approval Actions** | After all required steps approve | Set `Approval_Status__c = Approved`, email rep, leave locked (or remove the lock) |
| **Final Rejection Actions** | When any required step rejects | Set `Approval_Status__c = Rejected`, email rep, **remove the lock** for edits |
| **Recall Actions** | When submitter withdraws request | Reset `Approval_Status__c = Draft`, **remove the lock** on the record |

Always specify a **Next Automated Approver** field (commonly the hierarchical `Manager` lookup on User) **and** check what happens if that field is blank on a newly hired rep's User record; otherwise submitting the Opportunity fails immediately with `No applicable approval process was found` or `Missing Manager`.

## Track approval turnaround with Date and Date/Time Formulas

Finance wants to measure how many days deals sit waiting for approval. Pair **Field Updates** (stamping `Submitted_Date__c = TODAY()` on Initial Submission and `Decided_Date__c = TODAY()` on Final Approval/Rejection) with simple **Formula Fields**:

- Calendar days waiting: `Decided_Date__c-Submitted_Date__c` (returns a `Number`).
- Open pending age: `IF(ISPICKVAL(Approval_Status__c, "Pending"), TODAY()-Submitted_Date__c, NULL)`.
- **Date vs Date/Time caution**: never subtract a `Date` directly from a `Date/Time` field; wrap the `Date/Time` value with `DATEVALUE(CreatedDate)` first so both sides share the `Date` data type.

:::warning You cannot add or reorder Steps in an active Approval Process
Once a classic Approval Process is **Active**, Salesforce locks its step structure. Deactivate the current process first, then **Clone** it and edit the inactive copy. Save and activate the new version after checking in-flight submissions, which continue under the old process definition.
:::

:::predict A sales rep submits an Opportunity for a 20% discount approval, and immediately realizes they accidentally entered the wrong customer email. They want to withdraw the request and fix it. Which option must the admin enable inside the Approval Process?
In a **Classic Approval Process**, enable **Allow submitters to recall approval requests** if the sales rep needs to withdraw a request. Configure Recall Actions to remove the record lock and reset its status to `Draft`. Test with the original submitter.

A **Flow Approval Process** has different controls. The Approval Admin system permission allows recall of any in-progress approval. The **Recall Approval Submission** flow action checks the submitter and accepts submissions in `In Progress` or `Suspended` status.
:::

## Test every branch with a sandbox rep and approver

Before enabling the discount Approval Process in production, run three sandbox test records as a standard sales rep: one at 12% (verify entry criteria blocks submission), one at 20% (verify Step 1 Manager approval succeeds and skips Step 2), and one at 30% (verify Step 1 + Step 2 sequential approval, email notifications, record lock, and date formula calculations). Record the approval route and field values in Approval History, including rejection and recall behavior, not only the success toast.


## Handle multi-step routing, Approver Unavailability, and Audit History

Enterprise discount approvals break most frequently when an assigned approver goes on vacation or leaves the company mid-quarter. Plan for availability up front:

- Configure **Delegated Approver** on every Manager and VP User record so out-of-office leaders automatically route pending approval emails and queue items to a designated backup.
- Assign **Queues** instead of individual Users for shared operational reviews (for example, `Legal Deal Desk Queue` or `Finance Discount Queue`). Any authorized member of the Queue can claim and approve the record without waiting on a single inbox.
- Place the **Approval History** related list prominently on the Opportunity Lightning Record Page (and optionally use **Items to Approve** on the Home Page) so approvers see pending discounts with one-click Approve/Reject buttons as soon as they log in.

For recurring audits, create a **Process Instance** report (or `Opportunities with Approval History`) listing every approved discount above 15%, who submitted it, who approved each step, and the calculated turnaround days from your date formula. Never let executives approve exceptions exclusively in chat threads when native Approval Processes deliver immutable compliance history automatically.

## Integrate Approval Processes cleanly with Flow Builder

Modern Salesforce orgs frequently combine **Flow Builder** and **Approval Processes** to deliver smooth user experiences without losing audit rigor. Instead of expecting sales reps to remember when to click the **Submit for Approval** button on an Opportunity with a 22% discount, build a guided **Screen Flow** (or conditional **After-Save Record-Triggered Flow**) that checks required justification fields, validates that `Manager` is populated on the submitter's User record, and automatically calls the **Submit for Approval** core Flow Action.

Pair that with clear **Email Alerts** containing a direct record link so busy VPs can review deal context and approve or reject quickly from desktop or the **Salesforce Mobile App**. During sandbox QA, test **Rejection**, **Recall**, and **Out-of-Office Delegation** paths alongside the happy path: an Approval Process that only works when everyone approves on the first try will stall real deals the moment a manager travels.

Before closing the ticket for any new **Approval Process**, review four final operational details with finance and sales ops: confirm **Email Approval Response** is tested if executives approve via email replies, confirm **Delegated Approvers** are set for key approvers, confirm the **Approval History** related list sits visibly on the Lightning Record Page (not hidden inside a rarely clicked tab), and confirm **Recall** notifications reach the approver promptly when a rep withdraws a request. Clear end-to-end documentation keeps multi-step discount governance smooth during high-pressure quarter-end negotiations.

Also review **Process Instance** queue items weekly so no Opportunity sits stalled for days because an approver changed roles, went on extended leave, or forgot to configure a **Delegated Approver**. Pair automated approval reminders with clear SLA targets inside your sales operations handbook so executives review pending discounts promptly and deals keep moving cleanly toward signature.

Re-check this configuration inside a sandbox after every major seasonal Salesforce release before promoting changes to production.

:::exam-lens Know Record Locking, Recall, Cloning, and Date Formulas
Exam questions regularly highlight: **Initial Submission Actions** lock records automatically; **Submitter Recall** must be enabled explicitly; **active Approval Processes must be cloned** to add/remove/reorder steps; **Manager** hierarchy fields drive automated approver routing; and **`DATEVALUE()`** converts `Date/Time` to `Date` for subtraction formulas.
:::
