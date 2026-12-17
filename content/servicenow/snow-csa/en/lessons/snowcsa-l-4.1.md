---
id: snowcsa-l-4.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.1]
lang: en
title: "Use Knowledge Management: articles, lifecycle, and feedback"
summary: "Create and publish knowledge articles through their lifecycle, structure them with categories and templates, and close the loop with feedback."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/create-knowledge-article.html
    title: "Create a knowledge article (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["knowledge article"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/r_KnowledgeFeedback.html
    title: "Provide feedback on knowledge articles (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["view and contribute to feedback on knowledge articles", "provide a rating value for the article"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Agents answer the same password reset question forty times a week while an outdated article with wrong steps ranks first in search. The administrator rewrites the article, moves it through review and publish, retires nothing blindly, and sets feedback handling so wrong steps surface as tasks instead of silent frustration. The ticket treats knowledge as a maintained product with owners, not as a folder of documents.

## What you need to know

### Articles move through a review lifecycle

Knowledge articles are created, reviewed, approved, and published, and they can be recalled for edits or retired when wrong. That lifecycle is the quality gate: unreviewed drafts do not serve callers, and published articles carry accountability. Creating an article from a resolved incident captures handling knowledge while the fix is fresh. Administrators who publish without review trade short term speed for wrong steps served confidently to hundreds of users, which costs more than the review would have.

Draft, review, publish, retire. Unreviewed text must never serve callers.

### Categories and templates keep articles findable

Categories organise articles for browsing and search, while templates give recurring article types a consistent structure such as symptom, steps, and verification. Consistent structure helps search ranking and helps readers scan under pressure. A category change moves findability without touching content, which is why taxonomy cleanup is knowledge work in its own right. Articles dumped in a default category with free text headings decay into the unfindable pile that search results then punish.

Structure is findability. Categories and templates are maintenance, not decoration.

### Feedback turns readers into reviewers

This feature enables users to view and contribute feedback on knowledge articles, including flagging content, rating articles, marking articles as helpful or not, and commenting. Feedback creates tasks for owners when articles are flagged or rated not helpful, on instances where that handling is configured. The feedback loop is how wrong steps get caught between reviews. Administrators monitor feedback tasks like ticket queues, because an unworked feedback task is a known wrong answer left in production.

Feedback is a queue with owners. Unworked feedback tasks mean known wrong steps stay live.

### Knowledge with incidents closes the deflection loop

Creating knowledge from an incident or problem connects resolution detail to reusable guidance, and linking articles to records helps the next agent find the fix. The loop only works when the article is created at resolution time with steps a stranger can follow, not with internal shorthand. Deflection is then measurable: search sessions that end at a helpful article instead of a new ticket. Knowledge work without that loop produces document volume and no service improvement.

Create knowledge at resolution time, written for a stranger, linked from the record.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the password reset article repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Rewrite the password reset article, publish it through review, and prove the feedback task path.

1. Open the outdated article and record its rating, views, and linked incidents.
2. Edit the steps against the current process and set the correct category.
3. Submit for review, approve as a second user in the test instance, and publish.
4. Flag the old guidance path in feedback on a test copy and confirm a feedback task appears.
5. Link the published article to a test incident and confirm search finds it by symptom words.

```text
Article lifecycle in the ticket: Draft -> Review -> Published
Category: Account access (password reset template)
Feedback test: flag created a feedback task for the owner
Link: article URL added to the test incident work notes
```

The lifecycle line proves each state transition happened in order. Feedback handling is proven by the task it created, not by the intention to handle feedback someday. Linking from the incident completes the loop the lesson is about.

| Stage | Who acts | Risk if skipped |
|---|---|---|
| Draft | Author | Unreviewed text reaches callers |
| Review and approve | Knowledge approver | Wrong steps publish confidently |
| Publish | Author or approver per configuration | Search serves stale guidance |
| Feedback handling | Article owner | Known errors stay live |

## Common pitfalls

- **Publishing unreviewed fixes from memory.** Review catches steps that memory invents.
- **Leaving feedback tasks unassigned.** Flagged articles stay wrong in search. Work the queue.
- **Dumping articles in a default category.** Findability dies. Maintain categories deliberately.
- **Writing articles in internal shorthand.** The next reader is a stranger. Write steps, not notes.
- **Retiring articles without redirects or links audit.** Linked records keep pointing at withdrawn guidance.

## Exam focus

- Move articles through draft, review, publish, and retire deliberately.
- Maintain categories and templates as findability infrastructure.
- Work feedback tasks as owned queues.
- Create linked knowledge at resolution time.

## Summary

- The password reset article repair comes first: read the current state before changing anything.
- **Articles move through a review lifecycle**: Knowledge articles are created, reviewed, approved, and published, and they can be recalled for edits or retired when wrong.
- **Categories and templates keep articles findable**: Categories organise articles for browsing and search, while templates give recurring article types a consistent structure such as symptom, steps, and verification.
- **Feedback turns readers into reviewers**: This feature enables users to view and contribute feedback on knowledge articles, including flagging content, rating articles, marking articles as helpful or not, and commenting.
- **Knowledge with incidents closes the deflection loop**: Creating knowledge from an incident or problem connects resolution detail to reusable guidance, and linking articles to records helps the next agent find the fix.
- Prove the end state with a fresh check as the affected user where access is involved.
