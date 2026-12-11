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

## Scenario

Follow ups slip because tasks sit in personal lists, calendar invites miss account context, and sent emails never reach the record timeline. The administrator standardises activity settings, task ownership rules, and email integration points, then demonstrates one customer path where calls, tasks, meetings, and emails all appear on the account timeline in order.

## What you need to know

### Activities attach work to records

Calls, tasks, events, and emails logged against records build the activity timeline teams trust. Logging discipline decides whether the next person sees history or repeats questions. The audit found calls logged as notes and emails sent from personal boxes, both invisible to colleagues. Requiring activity logging from the timeline with defaults for subject and related record restored shared memory without adding forms.

History off the timeline does not exist for the team. Log activities where the record lives.

### Tasks need owners, due dates, and visibility

A task without an owner and due date is a wish. Assignment rules, list views filtered to overdue tasks, and notifications before due dates keep follow ups moving. Delegation during leave reassigns owned tasks in bulk instead of letting them age silently. The overdue report the administrator built became the Monday ritual item, because aged tasks surfaced in minutes instead of at customer escalation time.

Tasks without owners and dates age invisibly. Overdue views plus delegation keep them honest.

### Calendar shows shared reality

Calendar sharing lets teams see availability without exposing private detail beyond settings chosen. Events linked to accounts and contacts carry context into meetings. Duplicate calendars and personal invites for customer meetings caused double bookings and missing context. The standardisation set default calendar sharing per team and required related records on customer events through layout guidance.

Team calendars need agreed sharing. Customer events need related records for context.

### Email tools connect messages to records

Email to case, integrated email clients, and logged outgoing mail attach correspondence to records. Templates speed common replies with approved wording. Personal inbox habits outside the system break visibility and compliance searches. The rebuild logged integrated mail automatically where licensed and added approved templates for the top replies, then verified sent mail appears on the contact timeline.

Customer mail outside records is invisible at audit time. Integrate, template, and verify the timeline.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the activity timeline standard and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Standardise activity logging, task ownership, calendar sharing, and email capture for one customer timeline.

1. Set activity defaults so calls, tasks, and events log against the related record from the timeline.
2. Build overdue and due soon task views with owner filters for the Monday review.
3. Set team calendar sharing defaults and require related records on customer events.
4. Enable integrated email logging and publish approved templates for top replies.
5. Walk one customer path and verify calls, tasks, meetings, and emails in timeline order.

```sql
SELECT Status, COUNT(Id) task_count FROM Task GROUP BY Status LIMIT 10
SELECT Id, Subject, OwnerId, ActivityDate, Status FROM Task WHERE IsClosed = false ORDER BY ActivityDate ASC LIMIT 10
SELECT Id, Subject, StartDateTime, AccountId FROM Event WHERE StartDateTime >= TODAY() LIMIT 10
```

The queries expose follow up health. Task status groupings show what proportion of work still needs action. Open tasks by due date show the overdue edge teams must clear first. Upcoming events with account links show whether meetings carry customer context. Together they turn productivity complaints into dated lists with owners, which is the form in which managers actually fix follow ups.

| Activity | Owns | Visibility trap |
|---|---|---|
| Call log | Conversation history | Notes fields hide calls from timelines |
| Task | Owned follow up | Ownerless tasks age silently |
| Event | Meeting context | Personal invites lack account links |
| Email | Correspondence record | Personal inboxes invisible at audit |

## Common pitfalls

- **Logging customer work in notes fields.** Timelines stay empty for the next person. Log activities properly.
- **Creating ownerless tasks.** Wishes do not escalate. Assign owners and due dates always.
- **Booking customer meetings personally.** Context and availability vanish. Share calendars and link records.
- **Sending customer mail outside the system.** Audits find nothing. Integrate email and verify timelines.
- **Skipping delegation for leave.** Tasks age while owners travel. Delegate in bulk before absence.

## Exam focus

- Log calls, tasks, events, and emails on the related record timeline.
- Assign every task an owner and due date with overdue views reviewed weekly.
- Share team calendars deliberately and link customer events to records.
- Integrate email capture and publish approved templates for common replies.

## Summary

- **Activities attach work to records**: Calls, tasks, events, and emails logged against records build the activity timeline teams trust.
- **Tasks need owners, due dates, and visibility**: A task without an owner and due date is a wish.
- **Calendar shows shared reality**: Calendar sharing lets teams see availability without exposing private detail beyond settings chosen.
- **Email tools connect messages to records**: Email to case, integrated email clients, and logged outgoing mail attach correspondence to records.
- Prove the end state as an affected user and record before and after values in the ticket.
