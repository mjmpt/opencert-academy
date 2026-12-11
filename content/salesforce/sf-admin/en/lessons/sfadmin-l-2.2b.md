---
id: sfadmin-l-2.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: en
title: Flexipages, assignments, and page governance
summary: "Govern Flexipage assignments, troubleshoot blank pages, and keep app and profile assignments auditable after releases."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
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

After each release the support console occasionally shows a blank record page for one profile while admins see a rich layout, and nobody can say which assignment wins when app and profile rules overlap. The administrator documents the assignment model, audits every Flexipage with its targets, and fixes the blank page by correcting a form factor assignment instead of rebuilding the page that was never broken.

## What you need to know

### Flexipages carry multiple assignments

One Flexipage can serve several assignments distinguished by object, app, profile, and form factor. The platform resolves the best matching assignment for the session. Overlapping vague assignments create the blank page symptom when the winning assignment points at a page without the needed components or at a form factor the device does not match. Listing assignments from the page record beats guessing from memory during the outage.

Blank for one profile means assignment resolution. List the assignments before touching the page.

### Default pages hide assignment faults

Every object has a default record page that renders when no specific assignment matches. Admins often see the default because their profile assignment works, while a shifted profile falls back to a sparse default. The support blank page was the default landing after a profile rename moved the assignment target. Restoring the assignment to the live profile fixed the page without editing a single component.

Fallback to default looks like a broken page. Check whether a specific assignment should have won.

### App edits open the builder in app context

Editing an app returns the administrator to the builder with app settings such as branding, navigation, utility bar, and assigned pages in one place. Teams that edit pages and apps in separate rituals lose track of which pages an app actually lists. The governance fix was a single app inventory reviewed at release time: navigation items, utility items, home page, and record page assignments per profile.

Inventory apps whole at release time. Page lists inside apps are part of the app record.

### Governance means owners and review dates

Each critical page gets a named owner, a change log entry per release, and a review date. Without owners, copied pages multiply and assignments rot silently until a profile rename exposes them. The administrator assigned stewards per object page, recorded the blank page root cause in the change log, and scheduled quarterly assignment audits. Governance is what stops the same ticket recurring with new names each quarter.

Pages without owners rot by assignment drift. Name a steward and a review date per critical page.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the support Flexipage assignment audit and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Audit Flexipage assignments and restore the support record page by assignment fix.

1. List every assignment on the support case record page with object, app, profile, and form factor.
2. Identify the profile rename mismatch and the default page fallback it caused.
3. Repoint the assignment to the live profile and confirm the rich page renders.
4. Inventory the support app navigation, utility bar, and home page assignment in one review.
5. Record owners and review dates for critical pages in the change log.

```text
Flexipage: Case record page (support)
Assignment A: Case, Support Console app, Support profile, desktop -> rich page OK
Assignment B: Case, Support Console app, pre rename profile, phone -> stale target FIX
Fallback: default case page renders when no assignment matches
Action: repoint B to live profile, retest phone session as support user
```

The listing is the diagnostic artefact. Assignment A proves the desktop path healthy. Assignment B names the stale profile target that caused the fallback. The fallback line explains the blank symptom without blaming components. Repointing the assignment and retesting on a phone session closes the ticket with evidence a reviewer can recheck from this record alone.

| Symptom | Likely layer | First check |
|---|---|---|
| Rich for admin, blank for support | Assignment resolution | List assignments per profile |
| Blank after profile rename | Stale assignment target | Live profile name vs assignment |
| Works on desktop only | Form factor assignment | Phone assignment target |
| Page missing in app nav | App page inventory | App assigned pages list |

## Common pitfalls

- **Rebuilding pages for assignment faults.** The page was healthy. Repoint the assignment and retest.
- **Ignoring form factor in assignments.** Desktop proof hides phone fallback. Verify both factors.
- **Editing apps and pages in separate rituals.** The app inventory drifts. Review navigation and pages together.
- **Leaving pages ownerless.** Drift recurs each release. Assign stewards with review dates.
- **Testing only as admin.** Admin assignments mask profile faults. Prove in the affected profile session.

## Exam focus

- Resolve blank page tickets through assignment lists before editing pages.
- Match assignments to live profile names after every rename.
- Verify desktop and phone form factor assignments separately.
- Govern critical pages with owners, change logs, and review dates.

## Summary

- **Flexipages carry multiple assignments**: One Flexipage can serve several assignments distinguished by object, app, profile, and form factor.
- **Default pages hide assignment faults**: Every object has a default record page that renders when no specific assignment matches.
- **App edits open the builder in app context**: Editing an app returns the administrator to the builder with app settings such as branding, navigation, utility bar, and assigned pages in one place.
- **Governance means owners and review dates**: Each critical page gets a named owner, a change log entry per release, and a review date.
- Prove the end state as an affected user and record before and after values in the ticket.
