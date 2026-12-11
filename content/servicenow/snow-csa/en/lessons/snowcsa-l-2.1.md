---
id: snowcsa-l-2.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-2.1]
lang: en
title: "Install applications and activate plugins"
summary: "Activate plugins and applications in the right instance, respect dependencies and subscriptions, and prove the new capability works."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/c_ServiceNowPlugins.html
    title: "ServiceNow plugins (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["After a plugin is activated, you cannot disable or deactivate it"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_ActivateAPlugin.html
    title: "Activate a plugin (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["activate most plugins to expand features"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a change window the team needs knowledge feedback tasks in the test instance before the go live. The administrator finds the required plugin, checks whether it needs a subscription or a support request, activates it in test, and only then repeats the request for production. A colleague had tried to activate the same plugin directly in production and hit a greyed out button. The difference is entitlement and environment, not effort.

## What you need to know

### Plugins add features to the platform

You can activate most plugins to expand features and functionalities in the platform. Activation installs tables, roles, menus, and sometimes demo data. Some plugins activate by default, others wait for an administrator, and others need ServiceNow personnel through a support request. The deciding factors are the licence the organisation bought and whether the instance is production. An administrator reads the plugin description and its activation method before choosing a path, because the greyed out button in production is a policy control, not a fault to work around.

Read the activation method first. Entitlement decides the route.

### Dependencies activate with the plugin or block it

A plugin can depend on other plugins. When activation starts, the system notifies the administrator of dependencies before it completes, and continuing activates the required plugins as well. Some plugins install without features that depend on unmet plugins, which produces a half working capability that confuses support teams. Checking the dependency list in advance prevents the classic outcome where the main plugin is active and the screens that need its partner plugin are missing. The change record should list every plugin that activation touched.

List dependencies before activation and record every plugin that changed state.

### Activated plugins cannot simply be switched off

After a plugin is activated, you cannot disable or deactivate it. Restricting access through roles and ACLs hides the functionality instead. Some plugins support rollback contexts, but rollback is recovery work, not a routine off switch. That irreversibility is why activation happens in a non production instance first, with the installed features tested there. In production, paid plugins that were not activated automatically are normally requested through support so the subscription is verified before tables are created in the live instance.

Treat activation as permanent. Test in a lower instance and hide by role if needed.

### Proof means using the new capability, not seeing active status

Activation success is proven by using the feature: the menu appears for a test user with the right role, a record can be created in the new table, and dependent screens load. Status pages and plugin lists confirm the state, while a task based check confirms the value. Demo data installed by some plugins must be identified and removed or ignored deliberately, because leftover demo records pollute reports and confuse training. The ticket closes when a user with the intended role completes the intended task.

Verify with a real task by a role holder. Active status alone proves little.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the plugin activation change and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Activate a plugin in the test instance, prove the capability, then request production activation correctly.

1. Confirm the business need and the exact plugin name from the change record.
2. Open System Applications and locate the plugin in All Available Applications.
3. Read the description for subscription needs, dependencies, and demo data notes.
4. Activate in the test instance and accept listed dependencies explicitly.
5. Sign in as a test user with the new role and complete one real task end to end.
6. File the production request through the support route if the button is unavailable there.

```text
All > System Applications > All Available Applications > All
Find the plugin by name, read dependencies, then Activate
Test instance: complete one task with a role holder account
Production: request activation through Now Support when entitlement applies
```

The path differs by instance on purpose. Test activation proves features and demo data effects where mistakes are cheap. Production activation through support proves entitlement before live tables change. Both routes end with the same evidence: a role holder completing a real task.

| Situation | Correct route | Why |
|---|---|---|
| Free plugin, test instance | Activate from All Available Applications | Standard admin action with dependency notice |
| Paid plugin, production | Request through Now Support | Subscription verified before live change |
| Plugin already active | Use it and assign roles | Activation cannot be repeated or undone |
| Feature must be hidden | Restrict by roles and ACLs | Deactivation is not available after activation |

## Common pitfalls

- **Activating straight in production.** Test first. Activation installs tables and cannot be undone cleanly.
- **Ignoring the dependency notice.** Partner plugins arrive with your choice. Record them all.
- **Leaving demo data unexamined.** Demo records distort lists and reports. Identify and handle them.
- **Calling a greyed out button a bug.** It usually signals entitlement or production controls.
- **Closing on active status.** Prove a real task with a role holder before closing.

## Exam focus

- Choose the activation route by entitlement and instance.
- Read dependencies and demo data notes before activating.
- Accept that activation is effectively permanent and hide features by role instead.
- Prove the capability with a real task, not a status flag.

## Summary

- The plugin activation change comes first: read the current state before changing anything.
- **Plugins add features to the platform**: You can activate most plugins to expand features and functionalities in the platform.
- **Dependencies activate with the plugin or block it**: A plugin can depend on other plugins.
- **Activated plugins cannot simply be switched off**: After a plugin is activated, you cannot disable or deactivate it.
- **Proof means using the new capability, not seeing active status**: Activation success is proven by using the feature: the menu appears for a test user with the right role, a record can be created in the new table, and dependent screens load.
- Prove the end state with a fresh check as the affected user where access is involved.
