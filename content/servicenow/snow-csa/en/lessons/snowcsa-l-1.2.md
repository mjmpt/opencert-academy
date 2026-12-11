---
id: snowcsa-l-1.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.2]
lang: en
title: "Unified navigation and personalization with Next Experience"
summary: "Navigate with the Next Experience unified navigation, use search and history, and set personal preferences without changing configuration for everyone."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/using-the-next-experience-global-header.html
    title: "Unified Navigation (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["provides controls for navigating your instance", "appears at the top of every page"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A service desk agent says the incident menu vanished after an upgrade, while a colleague on the same instance still sees it. The administrator checks the unified navigation at the top of the page, confirms the menu entries exist, and finds the difference in personal menu configuration and favorites rather than in the application. The ticket becomes a short lesson in navigation layers: what every user gets, what a workspace adds, and what stays personal to one account.

## What you need to know

### Unified navigation sits at the top of every page

The Next Experience unified navigation provides controls for navigating your instance, accessing records and data, checking notifications, and setting preferences. It appears at the top of every page and includes the application menu, search, history, notifications, and the user menu. Because it is always present, missing menu entries are rarely a rendering fault. The usual causes are application access restricted by role, a personalised menu that hides entries, or the user looking in a workspace that does not expose that table. Diagnosis starts by confirming the user, the workspace, and the navigation view before anyone edits menus.

The header is constant. Variation comes from roles, workspaces, and personal settings.

### Search finds records the menus do not list

Global search in the header searches records across tables the user can access, which helps when the exact menu path is unknown. Application search inside the menu filters menu entries by text. The two searches answer different questions: one finds data, the other finds navigation. Agents who type a record number into application search waste time, and administrators who debug a missing table by searching records miss the role problem entirely. Naming which search a ticket used makes the next reproduction attempt precise.

Menu search finds modules. Global search finds records.

### Personal settings stay with the user account

Preferences such as landing page, notification channels, and menu favourites belong to the signed in user. They follow the account across instances only where each instance holds that account, and they never change other users. An administrator can impersonate a user, with permission and a ticket reason, to see exactly what that person sees. That is the fastest proof in a navigation dispute, because it replaces screenshots and guesses with the real header, menus, and lists for that account.

Prove navigation problems by impersonation where policy allows, not by asking for screenshots.

### Workspaces change the surface, not the underlying tables

Agent Workspace and configurable workspaces present records from the same tables through different layouts, lists, and tabs. A field hidden in one workspace may be visible on the classic form because views differ, while the stored value is identical. Role based access still applies underneath. Administrators must therefore ask which interface the reporter used before concluding that data is missing. Most such tickets resolve as view differences once the workspace and view names are recorded in the ticket.

Same tables, different views. Record the interface before judging the data.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the missing menu investigation and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Reproduce a missing menu report as the affected user and separate personal settings from role access.

1. Sign in to the test instance and open the unified navigation application menu.
2. Filter the menu for Incidents and open the incidents list.
3. Open the user menu and note where preferences and notifications are set.
4. Impersonate the reporting user in the test instance and repeat the menu check.
5. Record whether the difference followed the user, the role, or the workspace view.

```text
Header: All menu, global search, history, notifications, user menu
Menu filter text: Incidents
Open: Incidents > Open (list) in the application menu
User menu: Preferences, Notifications, Impersonate is an admin action
```

The worked paths show the three places agents confuse: the menu filter finds the module, global search finds records, and the user menu holds personal preferences. Impersonation in a test instance proves which layer carries the difference without touching production accounts.

| Control | Finds or sets | Scope |
|---|---|---|
| Application menu filter | Modules and applications | Navigation for the signed in user |
| Global search | Records across accessible tables | Data the user may read |
| User preferences | Landing page and personal options | One user account |
| Workspace view | Layout of the same records | Users of that workspace |

## Common pitfalls

- **Blaming the upgrade for a personal menu change.** Compare accounts by impersonation before editing configuration.
- **Searching records to debug a missing module.** Module access is a role and menu question, not a data question.
- **Editing shared menus for one user complaint.** Personal settings belong to the account. Fix them there.
- **Skipping the workspace name.** The same table looks different per workspace and view.
- **Impersonating in production without a ticket reason.** Impersonation is visible in logs. Use test first.

## Exam focus

- Explain what the unified navigation contains and where preferences live.
- Choose menu search for modules and global search for records.
- Use impersonation to reproduce navigation differences for one user.
- Record workspace and view before judging missing data.

## Summary

- The missing menu investigation comes first: read the current state before changing anything.
- **Unified navigation sits at the top of every page**: The Next Experience unified navigation provides controls for navigating your instance, accessing records and data, checking notifications, and setting preferences.
- **Search finds records the menus do not list**: Global search in the header searches records across tables the user can access, which helps when the exact menu path is unknown.
- **Personal settings stay with the user account**: Preferences such as landing page, notification channels, and menu favourites belong to the signed in user.
- **Workspaces change the surface, not the underlying tables**: Agent Workspace and configurable workspaces present records from the same tables through different layouts, lists, and tabs.
- Prove the end state with a fresh check as the affected user where access is involved.
