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

:::brief Change-Window Request: Enabling Knowledge Feedback Tasks Without Breaking Production Entitlements
The knowledge manager needs Knowledge Feedback Tasks enabled before next month's go-live. A teammate opens Production and finds the **Activate** button greyed out. Activating ServiceNow plugins and Store applications safely requires understanding **entitlement routes**, **prerequisite dependency chains**, **demo data hygiene**, and why plugin activation is **irreversible**.
:::

## How plugins and Store applications extend the platform

**Plugins** and **ServiceNow Store applications** (managed under **All > System Applications > All Available Applications > All**) bundle new tables, roles, menus, business logic, and optional **demo data** into an instance:

- **Default active plugins**: ship already enabled on new instances.
- **Self-service admin plugins**: administrators with `admin` role activate directly in sub-production (and production where entitled).
- **Subscription / Support-gated plugins**: require a valid license entitlement; in Production, the **Activate** button is often unavailable and must be requested via **Now Support** so ServiceNow verifies subscription entitlement before modifying live schemas.

| Scenario | Correct Action | Underlying Platform Rule |
|---|---|---|
| Entitled / free plugin in DEV or TEST | Activate via **All Available Applications > All** | Verify dependencies and optional demo data first |
| Paid / greyed-out plugin in PROD | Submit activation request via **Now Support** | Greyed-out button is an entitlement/governance control, not a bug |
| Feature activated by mistake or later retired | **Restrict access via roles, menus, and ACLs** | **Activated plugins CANNOT be disabled or deactivated** |
| Plugin requires prerequisite plugins | Review & approve full dependency tree before confirming | Installing without dependencies yields half-working screens |

## Four operational rules tested heavily on CSA

1. **Irreversibility**: once a plugin is activated, **you cannot disable or deactivate it**. Always activate and validate in a **non-production instance (DEV/TEST) first**; if a capability must later be hidden, lock down its modules and tables using roles and ACLs (rollback contexts are emergency recovery tools, never a routine off switch).
2. **Dependency cascades**: activating a plugin often automatically activates prerequisite partner plugins. Record **every** plugin touched in your change ticket so DEV, TEST, and PROD remain identical.
3. **Demo data discipline**: many plugins offer a **"Load demo data"** checkbox. Demo records are useful in a sandbox or training instance, yet loading them into Production pollutes live incident queues, CMDB counts, and executive reports. Leave demo data unchecked in Production.
4. **Functional verification beats status flags**: seeing `Installed` / `Active` in the application manager is only half the check. Prove real functionality by impersonating a **non-admin user holding the new application role** and completing an end-to-end task (opening the menu, creating a record in the new table, verifying related screens load cleanly).

## Safe activation checklist from TEST to PROD

```text
1. Navigate to All > System Applications > All Available Applications > All in TEST.
2. Search exact plugin/application name; inspect description, licensing, and Dependencies list.
3. Click Install / Activate; confirm whether "Load demo data" should stay UNCHECKED.
4. Record the main plugin ID plus all dependent plugins activated in the change ticket.
5. Impersonate a test user with the newly installed role and execute a real end-to-end record workflow.
6. After UAT sign-off, activate in PROD during the change window (or request via Now Support if entitlement-gated).
```

:::predict Predict before clicking: an administrator accidentally activates an extra plugin in Production and wants to uninstall it cleanly five minutes later. What can they do?
They **cannot disable or deactivate the plugin**. ServiceNow treats plugin activation as permanent schema installation. To hide the unwanted capability from users, restrict its application menus, modules, and tables using **roles and ACLs** (and ensure future tests always run in DEV/TEST first).
:::

:::warning Common plugin and application activation pitfalls
- **Activating a brand-new plugin directly in Production**: schema changes are permanent and cannot be switched off cleanly; always validate in DEV/TEST first.
- **Checking "Load demo data" in Production**: injects fake users, CIs, and tasks directly into live reporting and queues.
- **Treating a greyed-out Activate button in Production as a browser glitch**: it indicates license entitlement or Now Support activation requirements.
- **Ignoring the prerequisite dependency notice**: leaves undocumented partner plugins enabled in TEST that are forgotten during the Production change window.
- **Signing off solely as `admin` after seeing `Active`**: `admin` bypasses many role restrictions; always test end-to-end with an ordinary role holder.
:::

:::exam-lens ServiceNow CSA objective snc-2.1 plugin & application checklist
- Locate and install plugins/applications via **All > System Applications > All Available Applications > All**, distinguishing self-service vs **Now Support** entitlement routes.
- Explain plugin dependency cascades, when to avoid **Load demo data**, and the strict rule that **activated plugins cannot be deactivated** (hide via roles/ACLs instead).
- Validate new capabilities functionally in non-production first by impersonating a target role holder rather than relying on `Active` status alone.
:::
