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

## Scenario

Senior agents clear twice the cases of new starters on the same queue, and side by side comparison shows feeds buried below fields, list views missing the age column, and related lists collapsed by default. The administrator tunes layouts and views from the senior agents setup, governs the shared views, and measures completion time on the same queue before and after.

## What you need to know

### Feed first layouts match how agents work

Agents read the conversation thread before editing fields. Putting feed and comments at the top with key fields compact beside them mirrors senior agent habits. Object layouts built field first forced scrolling that newcomers described as the case being broken. Reordering publishing layouts per record type kept data entry intact while putting discussion and history where eyes land first.

Agents read conversations before fields. Layout order decides speed more than training slogans.

### Console list views are queue instruments

Pinned list views in the console show queue, age, priority, and owner columns agents scan to choose next work. A view without age hides ageing breaches until managers escalate. The rebuilt views added age and sla fields, sorted by priority then age, and filtered to open work only. Shared ownership with a named steward stopped the earlier drift where each team edited views into private dialects.

Queue views need age visible. Sorting by priority alone hides breaches until escalation day.

### Related lists carry customer context

Account history, open activities, entitlements, and assets beside the case answer the questions customers ask next. Collapsed related lists by default hide that context behind clicks agents skip under pressure. Expanding the critical lists and ordering by usefulness restored context without slowing the thread. Each list addition needs a stated customer question it answers, or the page grows into a slow scroll nobody finishes.

Expand related lists that answer the next customer question. Collapse the rest deliberately.

### Productivity settings respect agent reality

Macros, quick text, and default case team assignments remove repeated clicks for common work. Settings are only useful when the queue work matches them, so they were built from the top five repeated actions measured in the queue. New starters reached senior speeds on those actions within weeks. Unmeasured automation lists built from guesswork add clicks instead of removing them.

Build productivity tools from measured repeats. Guessed macros add work with confident names.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the console productivity rebuild and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Rebuild feeds, list views, and related lists from measured senior agent patterns.

1. Measure the top repeated actions and completion times on the target queue.
2. Reorder case layouts feed first with compact key fields for agents.
3. Rebuild pinned console list views with age, priority, owner, and open only filters.
4. Expand the related lists answering the next customer question and collapse others.
5. Time new starters on the same queue after changes and compare with baseline.

```sql
SELECT OwnerId, COUNT(Id) open_cases, AVG(Age__c) avg_age FROM Case WHERE IsClosed = false GROUP BY OwnerId ORDER BY open_cases DESC LIMIT 15
SELECT Id, CaseNumber, Subject, Priority, Age__c FROM Case WHERE IsClosed = false ORDER BY Priority DESC, Age__c DESC LIMIT 10
```

The queries set the baseline the redesign must beat. Open cases per owner expose uneven distribution beside queue health. Priority and age ordering shows the exact work order the new list view presents. Comparing these counts after layout changes proves whether speed came from better tools or from cherry picked easy cases. Timing the same queue before and after is the honest productivity evidence.

| Surface | Senior pattern | New starter trap |
|---|---|---|
| Feed layout | Thread first, fields compact | Scrolling past the conversation |
| List view | Age plus priority visible | Priority only hides ageing |
| Related lists | Customer context expanded | Collapsed history skipped |
| Macros and quick text | Built from measured repeats | Guessed tools add clicks |

## Common pitfalls

- **Designing layouts field first.** Agents read threads first. Feed first layouts match the work.
- **Sorting queues without age.** Breaches surface late. Show age and sort priority then age.
- **Expanding every related list.** Pages slow into scrolls. Expand only lists answering the next question.
- **Building macros from guesses.** Unmeasured tools add clicks. Measure repeats first, then automate them.
- **Letting shared views drift per team.** Dialects confuse cover work. Steward the shared views.

## Exam focus

- Place case feeds where agents read first with compact fields beside.
- Pin console list views with age, priority, owner, and open work filters.
- Expand related lists that answer the next customer question.
- Build macros and quick text from measured repeated actions.

## Summary

- **Feed first layouts match how agents work**: Agents read the conversation thread before editing fields.
- **Console list views are queue instruments**: Pinned list views in the console show queue, age, priority, and owner columns agents scan to choose next work.
- **Related lists carry customer context**: Account history, open activities, entitlements, and assets beside the case answer the questions customers ask next.
- **Productivity settings respect agent reality**: Macros, quick text, and default case team assignments remove repeated clicks for common work.
- Prove the end state as an affected user and record before and after values in the ticket.
