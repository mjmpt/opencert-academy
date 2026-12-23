---
id: snowcsa-l-5.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.2]
lang: en
title: "Control access with roles, groups, and users"
summary: "Grant access through roles assigned directly or by group, keep role design least privilege, and prove access as the affected user."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/user-administration/ua-creating-roles.html
    title: "Managing roles (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create and configure roles that grant specific permissions"]
  - url: https://www.servicenow.com/docs/r/platform-administration/user-administration/t_AssignRoleToGroup.html
    title: "Assign a group role (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["User Administration > Groups"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Access incident: a newly onboarded service desk analyst cannot see the Incident module in the navigation menu, while a contractor who left two weeks ago still appears active with direct `itil` access. Before touching any Access Control List (ACL), trace the identity chain in order: user account state, group membership, inherited roles, and impersonation verification.
:::

## The identity and access chain: Users, Groups, and Roles

ServiceNow separates **who someone is** from **what permissions they hold** using three connected tables:

1. **User (`sys_user`)**: represents an individual account with `active` and `locked_out` flags, department, manager, and authentication attributes.
2. **Group (`sys_user_group`)**: represents a team or functional unit (such as `Service Desk` or `CAB Approval`) that owns work queues, receives notifications, and holds roles.
3. **Role (`sys_user_role`)**: bundles specific permissions (access to applications, modules, and ACL gates) into a named, auditable grant. Roles can also **contain** other roles (role inheritance), so granting one parent role automatically grants every contained child role.

## Best practice: assign roles to groups, add users to groups

Navigate to **User Administration > Groups**, open the team's group record, and assign the required role in the **Roles** related list. Then add individual users to the **Group Members** related list.

| Access pattern | How it scales | Governance impact | When to use |
|---|---|---|---|
| **Group-based role assignment** | Add a user to the group and they inherit every group role; remove them and access revokes automatically | Auditable, repeatable onboarding and offboarding; aligns with license tracking | **Default standard** for all operational teams |
| **Direct user role assignment** | Must be granted and removed manually on each `sys_user` record | Easily forgotten during role transfers or offboarding; causes privilege creep | Rare, time-boxed exceptions documented with an explicit expiry date |
| **Role contains role** | Parent role bundles sub-roles (for example `admin` or `knowledge_admin` containing lower roles) | Simplifies bundling, but adding a broad role to a parent widens every holder's access | Reuse delivered base roles before creating custom variants |
| **Account flags (`active`, `locked_out`)** | Controls login eligibility before roles are even evaluated | A locked or inactive account fails regardless of group roles | First check during login troubleshooting and first action on offboarding |

## Diagnosing access failures in the right order

When a user reports missing modules or records, inspect the account from the foundation upward before assuming an ACL is broken:

```javascript
// Step 1: Verify user account state before auditing roles or ACLs
var usr = new GlideRecord('sys_user');
usr.addQuery('user_name', 'starter.jones');
usr.query();
if (usr.next()) {
  gs.info('User=' + usr.getValue('user_name') +
    ' active=' + usr.getValue('active') +
    ' locked_out=' + usr.getValue('locked_out'));
}
```

Once `active=true` and `locked_out=false` are confirmed:
1. Check the user's **Groups** related list (`sys_user_grmember`). Confirm they belong to the team group (such as `Service Desk`).
2. Check the **Roles** related list on that group (`sys_group_has_role`) and verify whether roles were inherited (`Inherited = true` on `sys_user_has_role`).
3. For the departed contractor, set `active=false`, set `locked_out=true`, remove group memberships, and strip any direct roles so no stale grant lingers if the account is ever reactivated.

## Proving effective access via Impersonation

Reading a role list as an administrator only proves the ingredients are present. It does not prove the user can actually open the module, query the list, and save a record. Where security policy permits, use **Impersonate User** in a sub-production instance (or approved verification flow) to test as the affected user:

- Confirm the expected application menu and modules render.
- Open a test record and perform the real workflow (for example, create and update a test incident).
- End impersonation and record the impersonated account name and outcome in the ticket.

:::warning Role sprawl and licensing risk
Cloning near-identical custom roles for every department destroys auditability and often triggers unexpected subscription license consumption because roles map to fulfiller entitlements. Reuse out-of-the-box roles (such as `itil`, `knowledge`, `catalog_admin`) and bundle them cleanly at the group level. Remember also that removing a role from a group immediately revokes that inherited role for every member who does not hold it via another group or direct grant.
:::

:::predict Predict the outcome: an analyst holds the `itil` role through membership in the `Service Desk` group AND also has `itil` assigned directly on their `sys_user` record. When they transfer teams and an admin removes them from the `Service Desk` group, do they lose `itil` access?
**No.** Removing the user from the group revokes only the **inherited** grant from that group. The **direct** `itil` role on the user record remains active until removed explicitly, which is why direct user role assignments create lingering privilege creep during transfers and offboarding.
:::

:::exam-lens CSA User Administration checkpoints
- Always assign **roles to groups** and **users to groups** (**User Administration > Groups > Roles related list**), reserving direct user roles for documented, time-limited exceptions.
- Check `sys_user` account state (`active` and `locked_out`) before hunting through groups or ACLs.
- Understand **role containment** (roles containing other roles) and avoid cloning redundant custom roles.
- Validate effective permissions by **impersonating** the affected user and completing the target task rather than trusting admin-view role lists alone.
:::
