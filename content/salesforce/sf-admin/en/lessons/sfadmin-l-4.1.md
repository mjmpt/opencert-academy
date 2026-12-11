---
id: sfadmin-l-4.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.1]
lang: en
title: Cases and the service console for support teams
summary: "Configure cases, case teams, queues, and the console workspace so agents handle work without losing context."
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

Support agents complain that cases vanish into personal queues, customer history hides behind clicks, and the console behaves differently per agent after years of local tweaks. The administrator standardises the console layout, case assignment, and feed views, then proves a typical case path from intake to resolution inside one console session with history visible throughout.

## What you need to know

### Cases carry the support lifecycle

A case tracks subject, description, status, origin, priority, account and contact links, and ownership. Status discipline decides reporting honesty, which is why free editing of closed cases was removed for agents. Origin values separate phone, email, and web intake for staffing decisions. The audit found origin blank on a third of cases, making channel reports fiction. Required origin at creation with sensible defaults restored the measure without slowing intake.

Case fields are staffing evidence. Blank origins and editable closures corrupt every service report.

### Queues distribute work fairly and visibly

Queues own cases that no individual owns yet, accepting members as agents who pull work. Personal ownership begins when an agent takes the case. Priorities and skills based routing match cases to teams beyond simple round robin. The vanishing complaints traced to cases assigned directly to absent individuals while queues sat empty nearby. Routing unassigned work to queues with alerts fixed the visibility before any layout work started.

Unowned work belongs in queues with alerts. Direct assignment to absent people hides backlog.

### The console keeps context in tabs and subtab

Console navigation opens records in tabs and subtabs so agents move between case, account, and knowledge without losing place. Workspace settings decide tab behaviour and list views pinned beside work. Agents with personal workspace tweaks saw a different tool than new starters, which broke peer coaching. Standardising the console app assignment and workspace defaults made every seat run the same layout.

Console context lives in workspace assignment. Personal drift breaks coaching and support alike.

### Feeds and comments keep the customer thread

Case comments and feed posts record internal discussion and customer visible replies with different audiences. Posting to the wrong audience caused the month worst incident, an internal note sent to the customer. Training plus layout emphasis on audience labels fixed behaviour, while permissions removed external posting from roles that never needed it. Feed based layouts show the thread beside fields agents update.

Internal and external posts share a screen with different consequences. Label audiences and restrict permissions.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the support console standardisation and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Standardise case intake, queue routing, and console workspace, then run one full case path.

1. Require origin and priority defaults at case creation and lock closed case editing for agents.
2. Route unassigned cases to queues with new case alerts to members.
3. Standardise the console app workspace assignment for every agent seat.
4. Emphasise audience labels on comments and feeds, and restrict external posts by permission.
5. Walk one case from intake to closure in the console with history visible in subtabs.

```sql
SELECT Status, Origin, COUNT(Id) case_count FROM Case GROUP BY Status, Origin LIMIT 20
SELECT Id, CaseNumber, Subject, OwnerId, Priority FROM Case WHERE IsClosed = false ORDER BY Priority DESC, CreatedDate ASC LIMIT 15
SELECT Id, Name FROM Group WHERE Type = 'Queue' LIMIT 10
```

The queries diagnose the support queue honestly. Status and origin groupings expose blank origins and status drift. Open cases ordered by priority and age show true backlog beside absent owners. Queue groups list the distribution targets that should hold unowned work. Layout changes then follow routing fixes, because a beautiful console over a broken queue still loses cases.

| Console part | Job | Failure symptom |
|---|---|---|
| Case record | Lifecycle and fields | Blank origin corrupts channel reports |
| Queue | Unowned work holding pen | Backlog hidden on absent owners |
| Workspace tabs | Context without losing place | Per seat layout drift |
| Feed and comments | Audience labelled thread | Internal note reaches customer |

## Common pitfalls

- **Assigning new cases to individuals directly.** Absences hide backlog. Queue first, accept deliberately.
- **Leaving origin optional and blank.** Channel staffing reports become fiction. Require or default it at intake.
- **Letting agents edit closed cases freely.** History and metrics rewrite. Lock closures by permission.
- **Tolerating per seat console drift.** Coaching breaks. Standardise workspace assignment for all seats.
- **Boosting layout work before routing fixes.** Pretty screens over broken queues still lose cases.

## Exam focus

- Configure case fields and statuses for honest service reporting.
- Route unassigned work through queues with alerts and visible backlog.
- Standardise console workspace assignment across every agent seat.
- Separate internal comments from customer visible posts by layout and permission.

## Summary

- **Cases carry the support lifecycle**: A case tracks subject, description, status, origin, priority, account and contact links, and ownership.
- **Queues distribute work fairly and visibly**: Queues own cases that no individual owns yet, accepting members as agents who pull work.
- **The console keeps context in tabs and subtab**: Console navigation opens records in tabs and subtabs so agents move between case, account, and knowledge without losing place.
- **Feeds and comments keep the customer thread**: Case comments and feed posts record internal discussion and customer visible replies with different audiences.
- Prove the end state as an affected user and record before and after values in the ticket.
