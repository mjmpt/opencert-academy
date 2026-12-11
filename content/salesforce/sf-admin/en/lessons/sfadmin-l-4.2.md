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

## Scenario

Support sells response promises it cannot prove, cases breach targets nobody sees coming, and entitlement checks happen from memory during calls. The administrator attaches entitlements to accounts, defines milestone timers, and wires breach alerts, then demonstrates one entitled case tracking its clocks from creation to resolution with warnings before each breach.

## What you need to know

### Entitlements define the purchased promise

An entitlement records what a customer bought: support level, covered products or assets, start and end dates, and service levels attached. Cases link to entitlements so the promise travels with the work. Without the link, agents improvise eligibility during calls and managers cannot report promise adherence. The audit attached entitlements by account and asset, then required entitlement checks in the case layout workflow.

Entitlement belongs on the case, not in agent memory. Link the promise where the work happens.

### Milestones turn promises into timers

Service level milestones define timed steps such as first response and resolution with target hours and business hour calendars. Cases gain running clocks per milestone. Warning thresholds alert before breach, and breached milestones record the miss for reporting. The silent breaches traced to milestones defined without warnings and calendars that ignored weekends the contract excluded. Fixing calendars mattered as much as fixing targets.

Timers without warnings announce failures after customers notice. Warn before breach, record after.

### Business hours decide when clocks run

Milestone targets usually count business hours defined by calendars with weekends and holidays excluded per contract. A calendar mismatch makes every timer wrong in a consistent, confident direction. The administrator aligned calendars to contract terms per support level and tested a weekend case against expected pause behaviour. Exam scenarios hide this fault inside otherwise correct milestone definitions.

Wrong calendars make correct targets lie. Align business hours to contract terms first.

### Breach handling closes the loop

Breaches need escalation paths, owner notifications, and report visibility, not just red icons. The rebuild escalated breached milestones to supervisors with case context attached and added a weekly breach review report. Repeated breaches of one milestone then drive staffing or process fixes instead of apologies. Without the review habit, timers become decoration that everyone ignores until renewal season.

Breached timers need escalation and weekly review. Decoration does not improve service.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the service level promise rebuild and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Attach entitlements, define timed milestones with business calendars, and wire breach escalation. The order matters because calendars and warning thresholds change timer behaviour before the first entitled case is ever created in production.

1. Attach entitlements by account and asset with levels, dates, and covered items.
2. Define first response and resolution milestones with warning thresholds.
3. Align business hour calendars to contract terms per support level.
4. Link entitlements to cases in layout and workflow so checks happen at intake.
5. Demonstrate one entitled case across a weekend with clocks pausing correctly.

```sql
SELECT Id, Name, AccountId, StartDate, EndDate FROM Entitlement WHERE IsActive = true LIMIT 10
SELECT Id, CaseNumber, Status, EntitlementId FROM Case WHERE EntitlementId != null AND IsClosed = false LIMIT 10
SELECT Id, Name, TargetHrs, WarningHrs FROM CaseMilestone LIMIT 10
```

The queries prove the promise chain. Active entitlements show coverage with dates per account. Open entitled cases show links from work to promise. Milestone definitions show targets and warning thresholds that drive timers. A case missing its EntitlementId in this company is a broken promise waiting for a call, which is why the rebuild checks the link at intake instead of auditing it quarterly.

| Promise part | Job | Silent failure |
|---|---|---|
| Entitlement | Purchased coverage record | Eligibility from agent memory |
| Milestone | Timed service steps | Breach discovered by customer |
| Business calendar | When clocks count | Weekends counted against targets |
| Breach escalation | Supervisor action path | Red icons nobody reviews |

## Common pitfalls

- **Promising levels without entitlements attached.** Agents improvise eligibility. Link coverage to cases at intake.
- **Defining milestones without warnings.** Breaches announce themselves late. Warn before target hits.
- **Ignoring business calendars.** Timers count excluded hours confidently. Align calendars to contracts.
- **Skipping breach review.** Decoration replaces improvement. Escalate and review weekly with owners.
- **Testing timers on weekday cases only.** Weekend pause behaviour hides faults. Prove across a weekend.

## Exam focus

- Attach entitlements by account and asset with dated coverage.
- Define milestone timers with warnings and business hour calendars.
- Link entitlements to cases so eligibility checks happen at intake.
- Escalate breaches with context and review them weekly.

## Summary

- **Entitlements define the purchased promise**: An entitlement records what a customer bought: support level, covered products or assets, start and end dates, and service levels attached.
- **Milestones turn promises into timers**: Service level milestones define timed steps such as first response and resolution with target hours and business hour calendars.
- **Business hours decide when clocks run**: Milestone targets usually count business hours defined by calendars with weekends and holidays excluded per contract.
- **Breach handling closes the loop**: Breaches need escalation paths, owner notifications, and report visibility, not just red icons.
- Prove the end state as an affected user and record before and after values in the ticket.
