---
id: snowcsa-l-4.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.1]
lang: en
title: "Knowledge roles, ownership, and article quality work"
summary: "Assign knowledge roles correctly, own categories and feedback queues, and run the recurring quality work that keeps search useful."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/r_KnowledgeFeedback.html
    title: "Provide feedback on knowledge articles (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["view and contribute to feedback on knowledge articles", "provide a rating value for the article"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/create-knowledge-article.html
    title: "Create a knowledge article (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["knowledge article"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Knowledge editors publish well, yet flagged articles age for weeks because nobody owns the feedback queue, and one category holds three hundred unreviewed drafts. The administrator maps who can create, approve, and publish, assigns category and feedback ownership, and sets a weekly review rhythm. The fix is ownership design, proven by a flagged test article reaching a named person within the agreed time.

## What you need to know

### Roles separate writing from publishing authority

Knowledge roles govern who can create, edit, approve, and publish articles, with approvers able to approve articles and work feedback tasks and edit articles in their ownership scope. Role design prevents the two classic failures: writers publishing unchecked text, and approvers too scarce to review anything. Administrators grant the narrowest role that lets each person do their named job, and review role membership when teams change. Knowledge permissions are platform security like any other, with the same audit expectations.

Writers, approvers, and owners are different jobs. Grant roles per job.

### Ownership covers categories as well as articles

Article owners maintain content quality for their articles, while category owners maintain structure, naming, and retirement decisions for a topic area. Feedback tasks route to owners, so an account with no owner strands its feedback. Ownership audits belong in team restructures, because departing owners leave orphans that search continues to serve. The administrator maintains an ownership list per category and reassigns it during handovers, exactly like assignment group membership for operational queues.

Every category and article needs a living owner. Audit ownership at every restructure.

### Quality work is a recurring queue, not a project

Flagged content, low ratings, stale articles, and duplicate candidates arrive continuously. The weekly habit triages feedback tasks, refreshes aging high traffic articles, merges duplicates, and retires superseded guidance. Metrics such as helpful marks and search deflection show whether the work matters. Teams that treat knowledge quality as a one time cleanup watch the same decay return within a quarter, with the added cost of proven neglect in the feedback queue timestamps.

Knowledge quality is operations work. Schedule it weekly or watch decay compound.

### Access rules still govern who sees drafts and feedback

Draft articles, feedback comments, and internal guidance can contain operational detail that must not reach every reader. Roles and access rules therefore apply to knowledge tables like any other data. Unauthenticated and external users face stricter limits on feedback participation on configured instances. Administrators prove knowledge access with ordinary and external style accounts in test, because administrator sessions hide every visibility mistake that matters.

Drafts and feedback are data too. Prove visibility with non admin accounts. Ownership lists are reviewed with the same seriousness as group membership during every team restructure and leaver process.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the knowledge ownership audit and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Assign knowledge roles and owners, then run one feedback cycle end to end in the test instance.

1. List current knowledge role holders and compare them with the editor roster.
2. Assign a category owner and an article owner for the account access topic.
3. Flag a test article and confirm the feedback task routes to the named owner.
4. Work the feedback task: edit or rebut with evidence, then close with notes.
5. Verify a draft article is invisible to an ordinary test user account.

```text
Roles in scope: author, approver, category owner assignments recorded
Feedback cycle: flag -> task to owner -> edit -> close with evidence
Visibility proof: draft hidden from ordinary account in test
Ownership list updated in the ticket for handover
```

The cycle entry proves ownership by behaviour, not by intention. A flag that reaches a named owner and closes with evidence is the whole quality system in miniature, and it is repeatable for every category.

| Responsibility | Held by | Failure when vacant |
|---|---|---|
| Create and edit articles | Authors with editing roles | Knowledge updates stall |
| Approve and publish | Approvers | Unchecked text goes live or queues grow |
| Category structure | Category owners | Findability decays silently |
| Feedback tasks | Article owners | Known errors stay published |

## Common pitfalls

- **Letting writers publish unchecked.** Approval exists to catch confident errors.
- **Orphaning articles when owners leave.** Reassign during every handover.
- **Treating quality cleanup as a one time project.** Decay is continuous. Staff the queue weekly.
- **Exposing drafts to all readers.** Visibility rules apply to knowledge tables too.
- **Granting broad roles for convenience.** Narrow roles per job, reviewed at restructures.

## Exam focus

- Grant knowledge roles per named job.
- Own categories and articles with named people.
- Run feedback and refresh work as a weekly queue.
- Prove draft and feedback visibility with ordinary accounts.

## Summary

- The knowledge ownership audit comes first: read the current state before changing anything.
- **Roles separate writing from publishing authority**: Knowledge roles govern who can create, edit, approve, and publish articles, with approvers able to approve articles and work feedback tasks and edit articles in their ownership scope.
- **Ownership covers categories as well as articles**: Article owners maintain content quality for their articles, while category owners maintain structure, naming, and retirement decisions for a topic area.
- **Quality work is a recurring queue, not a project**: Flagged content, low ratings, stale articles, and duplicate candidates arrive continuously.
- **Access rules still govern who sees drafts and feedback**: Draft articles, feedback comments, and internal guidance can contain operational detail that must not reach every reader.
- Prove the end state with a fresh check as the affected user where access is involved.
