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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Sales managers update follow up fields by hand on every won deal while support sends the same internal email a hundred times daily. The administrator replaces both habits with flows, choosing trigger types deliberately, governing start conditions, and testing paths with debug runs before activation touches live records during business hours.

## What you need to know

### Flow types match entry points

Screen flows collect or display information through user interaction. Record triggered flows run when records are created or updated, often before or after save in the transaction. Autolaunched flows start from schedules, other flows, or actions without a record trigger. Picking the type is the first design decision: a scheduled nightly cleanup belongs in an autolaunched scheduled path, not a record trigger hammered by bulk edits. The won deal update belonged in an after save record triggered flow with tight entry conditions.

Entry point decides flow type. Schedules, screens, and record changes are different doors.

### Elements, connectors, and resources build the path

Elements are canvas nodes that act: screens, actions, data operations, decisions, assignments, and loops. Connectors define the runtime path between them with default and conditional routes. Resources such as variables, constants, formulas, and choices hold values off canvas. Muddying resources into elements makes debugging painful, since temporary data lives in variables the flow manipulates before any data element commits it. The debug view shows resource values at each branch, which is how the administrator proved the email path fired only on support openings.

Elements act, connectors route, resources hold. Debug views prove all three at once.

### Entry conditions protect the org from noisy flows

Record triggered flows need entry criteria so irrelevant saves stay cheap and bulk operations stay sane. A flow entering on every account edit across a 40,000 record import becomes the outage. The administrator set entry conditions on status change rather than any edit, tested with bulk updates, and activated outside the import window. Flow governor considerations reward narrow entries and penalise chatty defaults caught only in the launch post mortem.

Narrow entry conditions are production safety. Set them before activation, test under bulk.

### Order of execution decides surprises

Before save flows run before records commit and can supply values directly. After save flows run after commit and transact with other records inside the save order, alongside validation rules, triggers, and other flows. Two after save flows editing the same fields create ordering confusion nobody can debug from screenshots. The governance fix named a single owning flow per object action and documented execution expectations in the change ticket.

Save order placement changes behaviour. Name one owner flow per object action.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the flow builder replacement project and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Build the won deal update and support notification flows with narrow entries and debug proof.

1. Map each requirement to screen, record triggered, or autolaunched type with reasons.
2. Build the won deal flow with status change entry conditions and assignment resources.
3. Build the support notification flow with decision paths and an action element for mail.
4. Debug runs with sample records covering won, lost, and untouched paths.
5. Activate in a quiet window and monitor the first bulk operation closely.

```text
Flow: Won deal follow up (record triggered, Opportunity after save)
Entry: IsClosed changed to true AND StageName equals Closed Won
Elements: Assignment set FollowUpOwner, Update Records on Account, Action send Chatter post
Debug cases: new open opportunity (no entry), closed won (entry, update), bulk update of 200 records (entry count checked)
```

The build sheet records type, entry logic, and elements in reviewable form. Entry conditions are written as testable statements, not intentions. Debug cases cover no entry, entry, and bulk paths, which is the minimum proof before activation. Flow reviews that demand this sheet stop approving canvas screenshots that hide entry conditions in small text nobody reads.

| Flow type | Starts from | Typical fit |
|---|---|---|
| Screen flow | User launches and interacts | Guided data entry |
| Record triggered | Create or update event | Field updates on save |
| Autolaunched | Schedule, action, or subflow | Nightly cleanup, global actions |
| Scheduled path | Time based inside a flow | Reminders days later |

## Common pitfalls

- **Entering flows on every edit.** Bulk imports then melt. Narrow entry conditions with change checks.
- **Choosing types by canvas familiarity.** Doors differ. Match entry point to requirement first.
- **Stacking flows on the same action.** Ordering becomes luck. One owner flow per object action.
- **Activating without debug paths.** Untested branches fire live. Debug won, lost, and no entry cases.
- **Storing results only in variables.** Flow ends and memory ends. Commit with data elements deliberately.

## Exam focus

- Select screen, record triggered, or autolaunched flows by entry point.
- Build paths from elements, connectors, and resources with clear roles.
- Guard record triggered flows with narrow entry conditions tested under bulk.
- Debug every decision path before activation in a quiet window.

## Summary

- **Flow types match entry points**: Screen flows collect or display information through user interaction.
- **Elements, connectors, and resources build the path**: Elements are canvas nodes that act: screens, actions, data operations, decisions, assignments, and loops.
- **Entry conditions protect the org from noisy flows**: Record triggered flows need entry criteria so irrelevant saves stay cheap and bulk operations stay sane.
- **Order of execution decides surprises**: Before save flows run before records commit and can supply values directly.
- Prove the end state as an affected user and record before and after values in the ticket.
