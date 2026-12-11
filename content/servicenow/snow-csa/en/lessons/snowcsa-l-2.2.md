---
id: snowcsa-l-2.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-2.2]
lang: en
title: "Personalize and customize the instance and common interfaces"
summary: "Set property driven behaviour, branding, and landing pages correctly, and tell personal settings apart from instance wide configuration."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
  - url: https://www.servicenow.com/docs/r/platform-administration/c_ServiceNowPlugins.html
    title: "ServiceNow plugins (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["After a plugin is activated, you cannot disable or deactivate it"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After an upgrade, service desk agents land on a generic page and lose the team queue shortcut they used daily. The administrator separates three layers in the ticket: the property that controls a behaviour, the branding and landing settings that affect everyone, and each agent personal favourites. Fixing only the shared landing page would still leave individual preferences untouched, so the change covers all three layers deliberately and proves each one with a fresh login.

## What you need to know

### System properties drive behaviour by name and value

Much instance behaviour is controlled by system properties: named settings with a value that code and configuration read at runtime. One verified example is the property that enables unified navigation instance tools, named glide.ui.next_experience.instance_tools_disabled, which must be set to false for the tools row to show. Properties are powerful because a single value change alters behaviour everywhere the code reads it. They are risky for the same reason. Administrators read the property description, current value, and scope before editing, and they record the old value so the change can be reversed precisely.

Read the description and record the old value before touching any property.

### Branding and landing pages shape the first minute

The Next Experience landing experience is a personalized surface that drives productivity and surfaces work. Landing settings decide where users arrive and which widgets or links they meet first. Branding elements such as the instance name and colours set recognition, but they do not change access. A common incident after upgrades is a landing page that points at retired dashboards. The fix is a configuration change to the shared page, proven with a fresh login as an ordinary user, not with an administrator session that hides the problem.

Prove landing changes with a fresh login as a normal user.

### Personal settings follow the account, not the instance

Favourites, recent items, list personalisation, and notification preferences belong to the user account. They explain why two agents on the same instance see different shortcuts and columns. Support work fails when an administrator changes shared configuration to fix one persons layout. The correct move is to identify the personal layer, adjust it for that account or show the user where it lives, and leave shared settings alone. Impersonation in test proves which layer owns the symptom fastest.

One user only means personal layer. Do not edit shared configuration for it.

### Customisation moves between instances as configuration

Changes to properties, landing pages, menus, and branding are configuration records. They travel in update sets like other customisations, and they must be built in development and promoted, not retyped in each instance. Hand typed copies drift: one instance keeps the old property value while another moves on. The change record lists each property or page changed with before and after values, so promotion and any rollback are exact repeats of recorded steps.

Promote customisation with update sets. Never retype it per instance.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the landing page repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Restore a team landing shortcut by fixing the shared page, the property, and personal favourites in the right layers.

1. Record the current landing page and one affected property value in the test instance.
2. Correct the shared landing configuration to point at the live team queue.
3. Adjust the single property that controls the missing header tools row.
4. Set the queue as a favourite for the affected test user account only.
5. Sign in fresh as an ordinary agent and confirm landing, tools row, and favourite.

```text
sys_properties record (example)
name: glide.ui.next_experience.instance_tools_disabled
value: false
Landing configuration: point the entry at the live team queue
Personal favourite: set on the affected user account only
```

Each line belongs to a different layer. The property changes behaviour for every reader of that setting. The landing entry changes the shared first screen. The favourite changes one account. Naming the layer in the ticket prevents a shared change where a personal one was needed.

| Layer | Examples | Blast radius |
|---|---|---|
| System property | Feature toggles read by code | Everyone served by that code path |
| Shared landing and branding | First page, instance name, colours | All users of the instance |
| Personal settings | Favourites, list columns, preferences | One user account |
| Update set | The vehicle that moves the change | Instances it is promoted through |

## Common pitfalls

- **Editing a property without recording the old value.** Rollback becomes guesswork. Capture before and after.
- **Fixing one user layout in shared configuration.** Personal symptoms need personal fixes.
- **Retyping instance settings by hand everywhere.** Promote by update set so copies cannot drift.
- **Proving landing pages as an administrator.** Admin sessions hide landing faults. Test as a normal user.
- **Treating branding as access control.** Colours and names change recognition, never permissions.

## Exam focus

- Tell property, shared page, and personal setting layers apart before editing.
- Record before and after values for every property change.
- Promote instance customisation through update sets, not manual copies.
- Prove landing and navigation fixes with a fresh ordinary login.

## Summary

- The landing page repair comes first: read the current state before changing anything.
- **System properties drive behaviour by name and value**: Much instance behaviour is controlled by system properties: named settings with a value that code and configuration read at runtime.
- **Branding and landing pages shape the first minute**: The Next Experience landing experience is a personalized surface that drives productivity and surfaces work.
- **Personal settings follow the account, not the instance**: Favourites, recent items, list personalisation, and notification preferences belong to the user account.
- **Customisation moves between instances as configuration**: Changes to properties, landing pages, menus, and branding are configuration records.
- Prove the end state with a fresh check as the affected user where access is involved.
