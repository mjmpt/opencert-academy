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
4. **Functional verification beats status flags**: seeing `Installed` / `Active` in the application manager is only half the check. Prove real functionality by impersonating a **non-admin user holding the new application role** in TEST and completing an end-to-end task (opening the menu, creating a record in the new table, verifying related screens load cleanly).

### Store Applications vs Platform Plugins and Update Set behavior

Administrators also need to distinguish **platform plugins** from **ServiceNow Store applications** and **Update Sets**:

- **Platform plugins (`sys_plugins`)**: core ServiceNow capabilities bundled with the family release. Some activate directly from **All > System Applications > All Available Applications > All**, while licensed or entitlement-gated plugins require an activation request through **Now Support** linked to the customer organization.
- **ServiceNow Store applications**: delivered and updated independently of family upgrades through the ServiceNow Application Manager after entitlement sync. Store apps still respect instance isolation: install and validate in DEV and TEST before installing the matching version in PROD.
- **Update Set capture**: plugin activation itself is **not** moved between instances via an Update Set. You activate the plugin (and any Store app version) separately in DEV, TEST, and PROD, then use Update Sets only to promote your subsequent *configuration customizations* (custom forms, properties, ACLs, or UI policies built on top of the plugin).

### Navigation path differences and post-activation ACL checks

In **Next Experience**, open **All > System Applications > All Available Applications > All** (or **Application Manager** on newer releases) rather than hunting through individual module folders. After activation, verify three security items before signing off UAT:
- New **roles** installed by the plugin are mapped only to authorized groups, not granted broadly to `itil` or `snc_internal` without review.
- Table **ACLs (`read`, `create`, `write`, `delete`)** enforce least privilege when an impersonated standard user tests the module in TEST.
- Scheduled jobs or inbound integrations bundled with the plugin remain paused or scoped to sandbox endpoints in sub-production so DEV never emails real customers or writes to live third-party tools.

### Exam-option differentiation: Plugin vs Update Set vs Application Customization

When a question asks how to enable a brand-new capability such as **Performance Analytics Premium** or **Agent Workspace** across environments, eliminate answers that say "export the plugin in an Update Set from DEV to PROD" or "deactivate the plugin in Production if stakeholders reject it." Both statements violate ServiceNow architecture: plugins require explicit activation per instance and cannot be deactivated once installed.

### Worked activation log and post-clone alignment

When promoting a new application across your landscape, keep a concise activation manifest inside the change record:

1. **Plugin ID and Store version**: record the exact technical ID (`com.snc.incident.mim` for Major Incident Management or the exact Store app version string) alongside every automatically activated dependency plugin.
2. **Demo data state**: explicitly document `Load demo data = false` for TEST and PROD so historical metrics and Incident tables stay clean.
3. **Role and ACL delta**: list new roles introduced by the plugin (`major_incident_manager`, `communication_manager`), assign them to vetted groups in DEV via configuration records, and test in TEST via non-admin impersonation before production rollout.
4. **Post-clone synchronization**: if PROD has a Store app or plugin activated while DEV was waiting for a refresh, schedule a PROD-to-DEV clone after production activation so all sub-production instances stay synchronized before the next customization sprint.

## Safe activation checklist from TEST to PROD

```text
1. Navigate to All > System Applications > All Available Applications > All in TEST.
2. Search exact plugin/application name; inspect description, licensing, and Dependencies list.
3. Click Install / Activate; confirm whether "Load demo data" should stay UNCHECKED.
4. Record the main plugin ID plus all dependent plugins activated in the change ticket.
5. Impersonate a test user with the newly installed role and execute a real end-to-end record workflow.
6. After UAT sign-off, activate in PROD during the change window (or request via Now Support if entitlement-gated).
7. Restrict access immediately via roles and ACLs if business approval changes after activation, because plugins cannot be deactivated.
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
