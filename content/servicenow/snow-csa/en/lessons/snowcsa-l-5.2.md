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

ServiceNow separates **who someone is** from **what permissions they hold** using three primary administrative tables joined through two membership tables:

1. **User (`sys_user`)**: represents an individual person or service identity with `active`, `locked_out`, `web_service_access_only`, `user_name`, `department`, `location`, and `manager` attributes. Standard logged-in employees without specialized fulfiller grants typically hold only baseline internal access (`snc_internal`, when explicit roles are enabled), while external portal users receive `snc_external`.
2. **Group (`sys_user_group`)**: represents a team, approval body, or functional queue (such as `Service Desk`, `Network Operations`, or `CAB Approval`) that owns work queues, receives group notifications, and holds assigned roles. Groups also support optional **Parent** hierarchies (allowing regional sub-teams like *Service Desk EMEA* to inherit shared roles from *Service Desk* while maintaining separate ticket queues) and **Group Types** (such as `itil`) used by Reference Qualifiers to keep approval-only groups out of Incident Assignment Group picklists.
3. **Role (`sys_user_role`)**: bundles specific permissions (visibility of Application Menus and Modules, UI Actions, and ACL checks) into a named, auditable unit. Through **role containment (`sys_user_role_contains`)**, a parent role can automatically grant contained child roles so granting one operational role enables an entire workflow cleanly.

Between those three objects sit the relationship tables that prove **why** a user has access: **`sys_user_grmember`** stores Group membership, **`sys_group_has_role`** records roles granted to a Group, and **`sys_user_has_role`** tracks every effective role held by a User along with the **`Inherited`** flag and **`Granted by`** reference showing which group or parent role supplied it.

## Best practice: assign roles to groups, add users to groups

Navigate to **User Administration > Groups**, open the team's group record, and assign the required role in the **Roles** related list. Then add individual users to the **Group Members** related list.

| Access pattern | How it scales | Governance impact | When to use |
|---|---|---|---|
| **Group-based role assignment** | Add a user to the group and they inherit every group role; remove them and access revokes automatically | Auditable, repeatable onboarding and offboarding; aligns with license tracking | **Default standard** for all operational teams |
| **Direct user role assignment** | Must be granted and removed manually on each `sys_user` record | Easily forgotten during role transfers or offboarding; causes privilege creep | Rare, time-boxed exceptions documented with an explicit expiry date |
| **Role contains role** | Parent role bundles sub-roles (for example `admin` or `knowledge_admin` containing lower roles) | Simplifies bundling, but adding a broad role to a parent widens every holder's access | Reuse delivered base roles before creating custom variants |
| **Account flags (`active`, `locked_out`)** | Controls login eligibility before roles are even evaluated | A locked or inactive account fails regardless of group roles | First check during login troubleshooting and first action on offboarding |

Keep role containment untouched on out-of-box roles unless a formally reviewed design demands it. Adding a privileged role inside `itil` silently expands access for every ITIL group across the enterprise, whereas creating a dedicated functional group (for instance `Problem Coordinators`) with one focused role preserves clean least-privilege boundaries. Also remember `web_service_access_only = true` on service accounts: integration users should authenticate strictly over REST/SOAP endpoints and never sign into interactive browser sessions.

## Diagnosing access failures in the right order

When a user reports missing application menus, invisible modules, or missing records, inspect the account from the foundation upward before changing any ACL or navigation visibility rule:

The illustrative server query below demonstrates how an administrator checks baseline account eligibility on `sys_user` before auditing group memberships or ACLs:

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

Once `active=true` and `locked_out=false` are confirmed (along with checking that `web_service_access_only` is `false` for human users):

1. Check the user's **Groups** related list (`sys_user_grmember`). Confirm they belong to the exact team group (such as `Service Desk`) rather than a similarly named distribution list or approval group.
2. Check the **Roles** related list on that group (`sys_group_has_role`) and inspect the user's **Roles** related list (`sys_user_has_role`) to confirm whether `itil` and its contained child roles show `Inherited = true` with `Granted by` pointing to the expected group.
3. Check **Application Menu** and **Module** role requirements (`sys_app_application` and `sys_app_module`). Even if a user can read `incident` rows via ACLs, if the Incident Application Menu requires `itil` and the user only holds a custom requester role, the left-hand navigation menu remains hidden.
4. For accounts synchronized from an identity provider (SSO, LDAP, or SCIM via Identity Management), fix missing attributes or group mappings in the authoritative directory or Transform Map rather than editing the synced `sys_user` fields locally only to have tonight's import revert them.
5. For the departed contractor, execute full offboarding hygiene: set `active = false`, set `locked_out = true`, remove all group memberships, strip any direct user roles (`Inherited = false`), and reassign open tasks so no stale grant lingers if the account is ever reactivated during a future rehire.

## Proving effective access via Impersonation

Reading a role list as an administrator only proves the configuration ingredients exist on paper. It does not prove the user can open the module in Next Experience / Workspace, query the list without security-constraint removals, and update a ticket end to end. Where security policy permits, use **Impersonate User** (available to `admin` and delegated `impersonator` accounts) in a sub-production test instance (`TEST`):

- Confirm the expected application menus, workspaces, and modules appear cleanly in the navigation bar.
- Open a test record and perform the exact required operation (for example, create a test incident, edit `short_description`, add `work_notes`, and verify no sensitive admin modules appear).
- **End Impersonation** immediately afterward and document the impersonated user ID, instance tested, and observed result in the change or incident ticket.

Notice two security rules around Impersonation: first, ServiceNow writes impersonation start and end events to system logs for audit accountability; second, never rely on impersonation alone to verify `security_admin` elevation or external SSO login redirects, because impersonation switches session identity inside an already authenticated platform session rather than testing SAML/OIDC handshakes.

:::warning Role sprawl and licensing risk
Cloning near-identical custom roles for every department destroys auditability and often triggers unexpected subscription license consumption because roles map directly to fulfiller entitlements in Subscription Management. Reuse out-of-the-box roles (such as `itil`, `knowledge`, `catalog_admin`) and bundle them cleanly at the group level. Remember also that removing a role from a group immediately revokes that inherited role for every member who does not hold it via another group or direct grant, and assigning direct roles on `sys_user` bypasses group offboarding controls.
:::

:::predict Predict the outcome: an analyst holds the `itil` role through membership in the `Service Desk` group AND also has `itil` assigned directly on their `sys_user` record. When they transfer teams and an admin removes them from the `Service Desk` group, do they lose `itil` access?
**No.** Removing the user from the group revokes only the **inherited** grant (`Inherited = true`) from that group. The **direct** `itil` role (`Inherited = false`) on the user record remains active until removed explicitly, which is why direct user role assignments create lingering privilege creep during transfers and offboarding.
:::

:::exam-lens CSA User Administration checkpoints
- Always assign **roles to groups** and **users to groups** (**User Administration > Groups > Roles related list**), reserving direct user roles for documented, time-limited exceptions.
- Check `sys_user` account state (`active`, `locked_out`, `web_service_access_only`) before hunting through groups, navigation modules, or ACLs.
- Distinguish `sys_user_grmember`, `sys_group_has_role`, and `sys_user_has_role` (`Inherited` and `Granted by`), understand **role containment**, and avoid cloning redundant custom roles.
- Validate effective permissions by **impersonating** the affected user in sub-production and completing the target task rather than trusting admin-view role lists alone.
:::
