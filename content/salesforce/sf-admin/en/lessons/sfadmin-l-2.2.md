---
id: sfadmin-l-2.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: en
title: Lightning pages with the Lightning App Builder
summary: "Build app, home, and record pages with templates, regions, and components that assign cleanly per app and profile."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Sales managers work from three different record layouts copied over years, mobile users see a truncated page, and a new dashboard style home page must reach only the enterprise team. The administrator rebuilds the experience in the Lightning App Builder, choosing page types deliberately, assigning pages per app and profile, and verifying desktop and mobile views before the sales kickoff.

## What you need to know

### Page types answer different placement questions

App pages act as destinations inside an application. Home pages land users in an app workspace. Record pages customise one object record view. Picking the type first prevents building a record layout and assigning it as a home page, a mistake that surfaces as missing navigation rather than an error message. The enterprise dashboard belonged on a home page assigned to that app and profile, not on each opportunity record.

Classify the page by where users land on it. Type first, components second, assignment third.

### Templates and regions control device layout

A Lightning page template divides the canvas into regions, and the structure adapts per device. A two column desktop template can collapse awkwardly on phones when components carry wide tables. The mobile truncation traced to a wide related list in a narrow region. Fixing the template and component order for the smallest device first kept desktop tidy without a second design. Exam scenarios test this device reasoning directly.

Design for the smallest device first. Wide components in narrow regions truncate on mobile.

### Components are reusable placed elements

Standard components arrive with the platform. Custom components arrive from developers or packages. Each placed component carries properties set in the builder. Duplicating pages to change one chart property creates maintenance debt, while a shared component changed once updates everywhere it is placed. The managers three layouts differed by copied components with diverging properties, which the rebuild replaced with one governed record page.

Shared components update everywhere. Copied pages drift. Reuse deliberately.

### Activation and assignment decide who sees the page

A built page does nothing until activated and assigned. Record pages assign per object, app, and profile with form factor reasoning. Home pages assign per app and profile. The enterprise home page reached nobody until its assignment listed the enterprise profile in the sales app. Testing assignment as an affected profile user is the only proof, because builders see their own drafts and defaults that assignees never receive.

Built is not assigned. Verify activation and assignment in the assignees session.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the sales page rebuild and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Rebuild the sales record and home pages and assign them per app and profile.

1. Inventory the three manager layouts and list where their components diverge.
2. Create one governed record page with the agreed template and region order.
3. Create the enterprise home page as a dashboard style app page set.
4. Activate both pages and assign record page per object, app, and profile with mobile checked.
5. Verify as a sales manager on desktop and as enterprise user on the home page.

```text
Page: Opportunity record page (governed)
Template: Record page with highlights, tabs, related lists
Assign: Sales app, Sales profile and Enterprise profile, desktop and phone
Page: Enterprise home page
Assign: Sales app, Enterprise profile only
Verify: manager record view, enterprise home view, phone truncation check
```

The text block is the build sheet the ticket reviews. Each page line names type, template, and assignment together, because any one alone is an incomplete instruction. The verification line forces desktop, enterprise, and phone checks. Builders who record assignments in this shape stop shipping unassigned pages that look finished in the builder and invisible to users.

| Page type | Lands the user | Assignment key |
|---|---|---|
| App page | Navigation destination in an app | App placement |
| Home page | App landing workspace | App plus profile |
| Record page | One object record view | Object, app, profile, form factor |

## Common pitfalls

- **Building the wrong page type.** Record layouts assigned as homes vanish from navigation. Classify landing first.
- **Ignoring phone form factors.** Wide components truncate silently. Check the smallest device view.
- **Copying pages per manager.** Diverging copies rot. Govern one page with shared components.
- **Activating without assigning.** Builders see drafts users never receive. Assign and test as assignee.
- **Skipping component properties.** Defaults rarely match the business. Set and record each property.

## Exam focus

- Choose app, home, or record page by landing behaviour first.
- Design templates and regions for the smallest device first.
- Reuse components instead of copying diverging pages.
- Activate and assign per app and profile, then verify as assignee.

## Summary

- **Page types answer different placement questions**: App pages act as destinations inside an application.
- **Templates and regions control device layout**: A Lightning page template divides the canvas into regions, and the structure adapts per device.
- **Components are reusable placed elements**: Standard components arrive with the platform.
- **Activation and assignment decide who sees the page**: A built page does nothing until activated and assigned.
- Prove the end state as an affected user and record before and after values in the ticket.
