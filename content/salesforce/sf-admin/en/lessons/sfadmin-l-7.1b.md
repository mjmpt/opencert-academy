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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A live flow starts failing for records with missing account managers, a scheduled reminder double sends after a retry, and nobody can reproduce the error from the canvas screenshot in the ticket. The administrator uses debug runs with failing sample data, adds a fault path with owner alerts, and makes the scheduled work idempotent so retries send once.

## What you need to know

### Debug runs replay sample data through paths

Debug feeds chosen inputs into the most recent saved version and walks elements showing resource values and branch choices. Reproducing the missing manager case in debug proved the assignment element read a blank related field. Screenshots of success paths hide exactly the branches failures use. Debug discipline means designing a failing case per decision, not celebrating the happy path run captured for the ticket appendix.

Debug failures deliberately. Happy path runs prove almost nothing about production.

### Fault paths turn errors into owned alerts

Data and action elements can route failures down fault connectors to alert elements notifying owners with record context. Without fault paths, transaction rollbacks surface to end users as generic errors and admins learn from angry tickets. The rebuilt flow faulted to a queue post naming the record, the failed element, and the missing field. Fault handling is observability designed during the build, not a support ritual after launch.

Route faults to owners with context. Silent rollbacks teach users to distrust automation.

### Scheduled paths respect time and idempotence

Time based paths wait inside a running flow interview or start by schedule in autolaunched flows. Retries and edits can duplicate sends when the path lacks a sent flag check. The reminder flow now stamps the record when sent and enters only unstamped records, making retries harmless. Scheduling without idempotence trains customers to ignore duplicate messages and trains teams to disable the flow entirely.

Scheduled sends need stamps and entry checks. Idempotent reminders survive retries safely.

### Version discipline governs activation

Flows save as versions. Activation chooses which version users encounter, and debug runs the most recent saved version whether active or not. Confusion between saved and active versions caused a tested fix to stay inactive while the old version kept faulting. The change ritual now saves, debugs, activates the named version, and verifies with a live sample record in a quiet window.

Saved, debugged, and active are three states. Activate the named version and prove live.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the flow fault and schedule fix and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Debug the failing path, add owned fault handling, and make scheduled sends idempotent.

1. Reproduce the missing manager failure with a debug run using blank related data.
2. Add a fault path alerting the flow owner queue with record and element context.
3. Stamp records on send and restrict scheduled entry to unstamped records.
4. Save, debug all paths, activate the named version, and verify on a live sample.
5. Monitor the first scheduled run and compare sends against eligible records.

```text
Debug inputs: Opportunity with AccountId present, Manager lookup blank (failing case)
Expected path: Assignment reads blank manager, Update skipped, Fault connector fires
Fault action: Chatter post to owner queue with record Id and failed element name
Schedule guard: ReminderSent__c stamped true on send, entry requires ReminderSent__c equals false
```

The sheet captures the failing debug case, the expected fault route, and the scheduling guard as testable statements. Reviewers can rerun the blank manager case and watch the fault connector fire. Idempotence is expressed as a field stamp plus entry condition, which survives retries and edits. Flow tickets written this way close with evidence instead of canvas art.

| Failure point | Design answer | Proof |
|---|---|---|
| Blank related field | Decision branch before assignment | Debug run with blank input |
| Element error live | Fault path with owner alert | Forced fault test record |
| Duplicate scheduled send | Stamp plus entry guard | Retry run sends once |
| Wrong version active | Named version activation | Live sample verification |

## Common pitfalls

- **Debugging only happy paths.** Failures use other branches. Design a failing case per decision.
- **Letting faults surface as user errors.** Owners learn from tickets. Fault paths alert with context.
- **Sending on schedules without stamps.** Retries duplicate customer mail. Guard entry idempotently.
- **Confusing saved with active versions.** Fixes sit inactive. Activate by name and verify live.
- **Testing schedules at noon only.** Time paths behave at boundaries. Test date edges deliberately.

## Exam focus

- Debug flows with failing sample data per decision branch.
- Handle faults with owned alert paths carrying record context.
- Make scheduled paths idempotent with stamps and entry guards.
- Activate named versions and verify live on sample records.

## Summary

- **Debug runs replay sample data through paths**: Debug feeds chosen inputs into the most recent saved version and walks elements showing resource values and branch choices.
- **Fault paths turn errors into owned alerts**: Data and action elements can route failures down fault connectors to alert elements notifying owners with record context.
- **Scheduled paths respect time and idempotence**: Time based paths wait inside a running flow interview or start by schedule in autolaunched flows.
- **Version discipline governs activation**: Flows save as versions.
- Prove the end state as an affected user and record before and after values in the ticket.
