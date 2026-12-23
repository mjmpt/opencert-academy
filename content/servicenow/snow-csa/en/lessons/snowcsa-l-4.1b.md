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

:::brief Knowledge Governance Audit: 300 Stalled Drafts and Unassigned Flagged Articles
A quarterly audit discovers that writers publish well inside one team, yet flagged articles sit untouched for six weeks because no one owns the feedback queue, and another category holds 300 orphaned drafts created by departed contractors. Fixing knowledge quality sustainably requires clear **Knowledge roles**, **User Criteria**, **Ownership Group / Article & Category ownership**, and a recurring weekly triage rhythm.
:::

## Knowledge Management roles and User Criteria access model

ServiceNow separates **platform administrative roles** from **per-Knowledge-Base User Criteria**:

| Role / Governance Object | Primary Responsibility | Typical Holder |
|---|---|---|
| **`knowledge_admin`** | Full administration of all Knowledge Bases, properties, workflows, templates, and categories | Platform / Knowledge Administrator |
| **`knowledge_manager`** | Manages assigned Knowledge Bases, reviews/approves/publishes/retires articles, manages categories & feedback | Knowledge Base Manager |
| **`knowledge`** | Creates, edits, and submits Draft articles in Knowledge Bases where they meet `Can Contribute` | Support Engineers / SMEs |
| **User Criteria (`Can Read` / `Cannot Read`)** | Controls **who can view** published articles in a specific Knowledge Base (by User, Group, Role, Company, Location, Department) | Configured per KB (and optionally per article) |
| **User Criteria (`Can Contribute` / `Cannot Contribute`)** | Controls **who can create, edit, and retire** articles in that Knowledge Base | Configured per KB |

Remember the evaluation order of **User Criteria**: explicit **`Cannot Read`** / **`Cannot Contribute`** overrides **`Can Read`** / **`Can Contribute`**. Also remember that **Draft** and **Retired** articles remain invisible to ordinary self-service readers even if they satisfy `Can Read` on the Knowledge Base.

## Ownership Groups, Category Owners, and recurring quality queues

| Ownership Role | What Breaks When Left Vacant | Best Practice |
|---|---|---|
| **Knowledge Base Owner & Managers** | Approval workflows stall; `Can Read` / `Can Contribute` drifts out of date | Name a primary owner plus backup managers |
| **Ownership Group (Article / Category)** | When one individual author leaves the company, Feedback Tasks route to an inactive user and age indefinitely | Assign an **Ownership Group** rather than relying solely on a single individual author so group members can edit and work feedback tasks smoothly during absences |
| **Weekly Quality Triage** | Duplicate articles, low-rated guides, and expired `Valid to` articles degrade search accuracy | Staff a recurring weekly queue covering: open `kb_feedback_task` items, expiring articles, lowest-rated high-view guides, and duplicate consolidation |

## Auditing governance & verifying visibility with non-admin accounts

```text
1. Inventory Knowledge Base owners, managers, and User Criteria (Can Read / Cannot Read / Can Contribute).
2. Reassign orphaned articles/categories from inactive users to active Ownership Groups.
3. Run an end-to-end feedback drill in TEST:
   - Flag a published article -> confirm kb_feedback_task routes to the active Ownership Group.
   - Update article, republish through approval, close feedback task with resolution notes.
4. Impersonate an ordinary self-service employee (no itil/knowledge role):
   - Confirm Published articles in employee KB are visible.
   - Confirm Draft articles and internal IT-only KB articles are strictly HIDDEN.
```

:::predict Predict before changing access: an employee belongs to the `All Employees` group (listed in `Can Read` on the IT Knowledge Base) AND also belongs to the `External Contractors` group (listed in `Cannot Read` on that same Knowledge Base). Can they read articles in that Knowledge Base?
**No.** In ServiceNow Knowledge User Criteria, **`Cannot Read` takes precedence over `Can Read`** (and `Cannot Contribute` overrides `Can Contribute`). Always test overlapping group memberships by impersonating a real test user in sub-production.
:::

:::warning Common Knowledge governance & ownership pitfalls
- **Granting `knowledge_admin` to every SME who only needs to write articles**: violates least privilege; grant `knowledge` plus `Can Contribute` User Criteria on their specific Knowledge Base.
- **Assigning articles only to individual authors instead of Ownership Groups**: when an employee leaves, flagged Feedback Tasks stall on an inactive account.
- **Testing Draft or internal-KB visibility while logged in as `admin` or `knowledge_admin`**: admins see Drafts and restricted KBs; always verify via impersonation of an ordinary employee/external user.
- **Treating knowledge cleanup as a once-a-year project**: search quality decays continuously without weekly feedback-task triage and `Valid to` reviews.
- **Leaving orphaned categories with zero owners after team reorganizations**: review Knowledge ownership during every leaver and reorg workflow.
:::

:::exam-lens ServiceNow CSA objective snc-4.1 knowledge governance checklist
- Distinguish `knowledge_admin`, `knowledge_manager`, and `knowledge` roles from **User Criteria** (`Can Read`, `Cannot Read`, `Can Contribute`, `Cannot Contribute`, where `Cannot` overrides `Can`).
- Explain why **Ownership Groups** and living Category/KB owners prevent stalled Feedback Tasks when authors depart.
- Run recurring weekly quality triage (feedback queues, ratings, duplicates, `Valid to` expirations) and verify Draft/KB visibility using non-admin impersonation.
:::
