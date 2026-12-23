---
id: sfadmin-l-7.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.1]
lang: en
title: Flow debugging, faults, and scheduled paths
summary: "Debug flows with sample data, handle faults with paths and alerts, and schedule work without surprises."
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
  - url: https://help.salesforce.com/s/articleView?id=sf.flow_test_debug.htm&language=en_US&type=5
    title: "Test or Troubleshoot Flows with the Flow Builder Debugger (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Debug", "rollback mode", "Run flow as another user"]
  - url: https://help.salesforce.com/s/articleView?id=platform.flow_test_debug_as_another_user.htm&language=en_US&type=5
    title: "Turn On Debugging and Testing Flows as Another User (Salesforce Help)"
    checked: 2026-12-23
    expect: ["sandbox environments", "Process Automation Settings", "Let admins debug flows as other users"]
  - url: https://help.salesforce.com/s/articleView?id=sf.flow_considerations_troubleshooting.htm&language=en_US&type=5
    title: "Flow Builder Debugger Considerations (Salesforce Help)"
    checked: 2026-12-23
    expect: ["rollback mode", "schedule-triggered flow", "Record-triggered flows always run in rollback mode"]
  - url: https://help.salesforce.com/s/articleView?id=release-notes.rn_automate_flow_debug_failed_list_view.htm&language=en_US&release=232&type=5
    title: "Find Failed Flows Faster (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Paused and Failed Flow Interviews", "Quick Find"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_mode_scenario.htm&language=en_US&type=5
    title: "Set Up and Run a Test Scenario (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Test Mode", "record-triggered flow", "Run automation as another user", "Run automation in rollback mode"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_mode.htm&language=en_US&type=5
    title: "Testing Your Flow in Test Mode (Salesforce Help)"
    checked: 2026-12-23
    expect: ["record-triggered flows", "Test Mode", "Expected Results"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_isolated_test_data_task.htm&language=en_US&type=5
    title: "Test a Flow with Isolated Test Data (Salesforce Help)"
    checked: 2026-12-23
    expect: ["isolated test data", "rollback", "data silo"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident ticket: production Opportunity save fails with "Unhandled Flow Fault"
At 11:15, three account executives report they cannot close Opportunities because a red banner appears: `An unhandled fault has occurred in this flow`. An email alert with the cryptic Flow Interview error details lands in your admin inbox. You need to diagnose the root cause fast using **Flow Debug**, add **Fault Paths** to prevent raw crashes, verify **Scheduled Paths** and **Paused Flow Interviews**, and establish a clean **automation tool selection** checklist.
:::

## Triage automation tool choices and Flow fault handling

Use this decision tree to select the right Salesforce declarative tool and handle Flow failures gracefully without leaving users stranded.

```oca-lab
{
  "id": "sfadmin-l-7-1b-automation-triage",
  "type": "branch",
  "title": "Automation tool selection and Flow fault triage",
  "prompt": "Pick the best declarative approach for each business scenario and error condition.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Flow Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "tool",
  "nodes": {
    "tool": {
      "prompt": "A team wants to prevent users from saving an Opportunity as Closed Won if CloseDate is in the past, displaying an inline error right under the field. What tool should you build?",
      "choices": [
        {
          "label": "Validation Rule",
          "next": "fault",
          "verdict": "best",
          "outcome": "Right tool for blocking bad saves",
          "explain": "Validation Rules enforce data integrity declaratively before save with crisp field-level error messages."
        },
        {
          "label": "After-Save Record-Triggered Flow",
          "verdict": "avoid",
          "outcome": "Over-engineered and slower",
          "explain": "Validation Rules are simpler, faster, and built specifically to block invalid saves with inline error messages."
        }
      ]
    },
    "fault": {
      "prompt": "An After-Save Flow creates a child onboarding Task when an Opportunity closes, but fails if a Validation Rule on Task rejects the insert. What Flow feature prevents a raw unhandled crash and alerts admins?",
      "choices": [
        {
          "label": "Add a Fault Path connected to an error alert/log action (and optionally a Custom Error)",
          "verdict": "best",
          "outcome": "Graceful error handling enabled",
          "explain": "Fault Paths capture failed DML/Action errors cleanly so you can log details, notify admins, or show a friendly message."
        },
        {
          "label": "Disable the Task Validation Rule in production",
          "verdict": "avoid",
          "outcome": "Weakens data quality",
          "explain": "Never disable data-quality rules just to hide a broken Flow mapping; fix the Flow data and add a Fault Path."
        }
      ]
    }
  }
}
```

## Debug Flows systematically without touching production data

When a Flow fails in production, resist editing live records directly to test hypotheses. Open the failing Flow version in **Flow Builder** and click **Debug**:

1. Read the **error email** for the Flow API name, Version, failing Element, triggering Record ID, and exception (`FIELD_CUSTOM_VALIDATION_EXCEPTION`, `UNABLE_TO_LOCK_ROW`, `CANNOT_EXECUTE_FLOW_TRIGGER`, or `MIXED_DML_OPERATION`). Autolaunched and record-triggered flows use **Test Mode** in Flow Builder. Open the flow and click **Test**.
2. Use a manually configured test scenario. Select the record-triggered flow path, choose the sample Opportunity under **Set Triggering Record**, select **Updated**, and enter the field values to simulate. Salesforce says these simulated field changes are not saved to the org. Keep **Run automation in rollback mode** enabled; rollback is on by default and required for record-triggered flow scenarios.
3. To reproduce a user-specific FLS, object permission, or sharing issue, first enable **Let admins debug flows as other users** in the sandbox. From Setup, enter `Process` in Quick Find, select **Process Automation Settings**, turn on the checkbox, and save. In the manual Test Mode scenario’s run options, select **Run automation as another user**, find the test user, and run the scenario. This feature is available only in sandboxes and requires the admin to have **Manage Flow** and **View All Data**.
4. Use a disposable sandbox record and a flow path that performs only Salesforce database operations for this test. Expected evidence: Test Mode Details identifies the selected user and shows the execution path and error or success result under that user’s permissions; after the scenario, the selected record’s field values are unchanged and a test child record is absent. For record-triggered scenarios, rollback applies to the test run’s Salesforce database changes. The test runs the selected flow, not all other record-triggered automations, and does not prove that external side effects were undone. Use mock Action/Subflow outputs or keep external actions out of this permission test, then validate end-to-end integrations separately in a sandbox.

| Flow error message | Common root cause | Fastest fix |
|---|---|---|
| `FIELD_CUSTOM_VALIDATION_EXCEPTION` | A Validation Rule blocked the Flow's DML insert/update | Populate the missing required field in the Flow before saving |
| `Too many SOQL queries: 101` | `Get Records` placed inside a Loop | Move query outside Loop; use Collection Filter |
| `Too many DML statements: 151` | `Create/Update/Delete` placed inside a Loop | Collect records in a Collection variable; run DML once after Loop |
| `UNABLE_TO_LOCK_ROW` | Two automations/integrations editing the same Account concurrently | Narrow Entry Conditions or move non-urgent work to Async/Scheduled Path |
| `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` | Recursive loop or downstream trigger failure | Add `IsChanged` guards so the Flow does not re-trigger itself |

## Build resilient Fault Paths on every DML and Action element

Any element that touches the database (`Create`, `Update`, `Delete`, `Get`) or calls an external Action supports a **Fault Path**. Click **Add Fault Path** on the element and route it to:

- A **Custom Error** element (showing a clear, human-readable message to the user if rolling back a Record-Triggered Flow save).
- A **Create Records** action logging the failure into a custom `Automation_Error_Log__c` object (recording `$Flow.FaultMessage`, `$Flow.CurrentRecord`, and timestamp).
- A **Send Email** action notifying your admin distribution list.

## Monitor Scheduled Paths and Paused Flow Interviews

**Scheduled Paths** run Flow logic at an offset from a record date/time (for example, `3 days after CloseDate` or `24 hours before Renewal_Date__c`). Note that **Scheduled Paths require an `Only when a record is updated to meet the condition requirements` entry setting** (or an `IsChanged` operator) so Salesforce knows the exact moment to queue or cancel the pending timer.

To inspect queued paths and waiting Screen Flow interviews, enter `Flow` in Setup Quick Find and select **Paused and Failed Flow Interviews**. If the org’s enhanced Setup preference groups the page under **Flows**, open **Flows** and use its paused/failed interview list. Review the interview state, current Flow, and next scheduled date. Open an eligible failed interview in Flow Builder to inspect its debug details; do not assume every failed interview can be replayed as an exact production transaction. Remove obsolete interviews only after confirming that the pending work is no longer needed.

:::warning Changing Scheduled Path criteria cancels queued interviews carefully
Always check **Paused and Failed Flow Interviews** before activating a new version or deleting a Flow that relies on Scheduled Paths. Remember that time-based queues run under the **Default Workflow User** if the triggering user is deactivated.
:::

:::predict A Record-Triggered Flow updates a Case Status to `Escalated`, and emails show `An unhandled fault has occurred` when a user saves with a blank `Escalation_Reason__c` required by a Validation Rule. How do you test the fix without modifying real production Cases?
Open the Record-Triggered Flow in **Flow Builder**, click **Test**, and create a manual scenario with the affected Case under **Set Triggering Record**. Select **Updated**, enter the test value for `Escalation_Reason__c`, and run as the test user with **Run automation in rollback mode** enabled. Review the Test Mode Details for the expected path and validation result. The simulated update is not saved; verify the Case value and test child records remain unchanged after the scenario.
:::

## Control Flow run context and prevent infinite recursion

Two advanced runtime settings solve subtle production Flow failures:

1. **How to Run the Flow** (System Context vs User Context): Screen Flows default to **User Context**, obeying the clicking user's FLS and record sharing strictly. When a narrow wizard intentionally needs to stamp a hidden routing field or log an audit record that the user cannot edit directly, you can raise that specific Flow to **System Context Without Sharing** (only after explicit security review and tight internal Decisions).
2. **Preventing recursive updates**: suppose an After-Save Flow on `Opportunity` updates a field on the *same* `Opportunity`, which triggers the Flow again, or triggers an Apex handler that edits the record back. Guard every update with `IsChanged` checks or check `$Record__Prior` values (for example, update `Priority_Flag__c` only if `Priority_Flag__c` is not already `"Urgent"`).

Pair those runtime guardrails with a **Sandbox Regression Checklist** whenever migrating legacy Process Builders or Workflow Rules into Flow Builder: deactivate the old Process Builder/Workflow **in the exact same deployment window** as activating the replacement Flow so the two tools never double-create Tasks or send duplicate emails to customers. Document the retired automation names and Flow version number inside your release ticket.

## Establish proactive Flow monitoring and admin alerts

Do not wait for sales reps to report red error banners in Slack. Set up proactive monitoring in **Process Automation Settings**. From Setup, enter `Process Automation Settings` in Quick Find and open it:

- Configure **Send Process or Flow Error Email to** so failures route to a monitored **Apex Exception Email** or admin distribution group (instead of disappearing into a departed admin's personal inbox).
- Create a custom **Automation Error Log** object populated by your **Fault Paths** and add a small chart to your **Admin Health Dashboard** tracking daily Flow errors by Flow API name.
- Review **Paused and Failed Flow Interviews** every Monday morning to clear stale pending interviews and spot recurring `UNABLE_TO_LOCK_ROW` contention early.
- Keep older **inactive Flow Versions** cleaned up periodically (Salesforce limits total versions per Flow) while preserving the last known-good prior version for fast rollback.

Keep a short runbook mapping each critical Record-Triggered Flow to its owning business stakeholder, active version number, known **Fault Path** behavior, and rollback version. When a sudden save error hits production during quarter close, that one-page reference lets the on-call admin diagnose or safely roll back in minutes rather than scrambling through Setup under pressure. Test your error-notification email group twice a year so alerts never bounce silently into an unmonitored inbox or a deactivated user's mailbox.

Document one clear owner for every Scheduled Path Flow so departing admins never leave critical time-based reminders unmonitored during quarter close.

:::exam-lens Know Debug Rollback Mode, Fault Paths, and Scheduled Paths
Exam questions regularly highlight: **Test Mode with rollback** for safe testing of record-triggered flows; **Fault Paths** (and **Custom Error** elements) on DML/Action elements; **Failed Flow Interviews** under Setup for visual replay; and **Scheduled Paths** requiring `Only when updated to meet condition requirements` (or `IsChanged`).
:::
