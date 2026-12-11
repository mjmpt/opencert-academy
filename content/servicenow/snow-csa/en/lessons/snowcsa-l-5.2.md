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

## Scenario

A new team member cannot see incidents, while a departed contractor still can. The administrator audits the account: group memberships lapsed during onboarding, and the contractor account was never disabled. The fix follows the identity chain in order: user account state, group memberships, roles on the user and groups, then table access rules. Access tickets end with impersonation proof, not with screenshots of role lists.

## What you need to know

### Roles bundle permissions into named grants

Administrators can create and configure roles that grant specific permissions, which govern what users and groups with that role can do. A role is a named bundle, often tied to a task family such as incident handling or knowledge approval. Bundling keeps grants auditable: one role assignment explains a whole capability. Role sprawl, where near identical roles multiply per team, destroys that audit benefit, so administrators reuse delivered roles and extend them deliberately instead of cloning variants per request.

Roles are auditable bundles. Reuse delivered roles before cloning variants.

### Groups carry roles to their members

You can assign a role to a group to grant access to applications and modules to group members, by opening the group and adding roles in its Roles related list. Group grants scale onboarding: join the group, inherit the capability. They also scale mistakes: one stale group role reaches every member instantly. Group audits therefore matter as much as user audits. Removing a person from a group is part of every leaver checklist, with the same urgency as disabling the account itself.

Group roles are force multipliers for good and bad grants. Audit groups like users.

### Direct roles stay narrow and documented

Roles assigned directly to a user suit exceptional, time bounded needs such as covering an approval duty. Direct grants bypass group hygiene and are forgotten quickly, so tickets record the reason and the removal date. Administrators review direct assignments during access recertification and remove stale ones. The exam expects group based granting as the default pattern, with direct grants as the documented exception rather than the habit.

Direct user roles are exceptions with expiry notes, not the default grant route.

### Access is proven per user, never assumed from lists

Effective access is the union of the user account state, direct roles, group roles, and the access rules evaluated on the objects. Listing roles in an admin screen proves ingredients, not the meal. Impersonation as the affected user, where policy allows, proves the meal: menus, lists, and forms exactly as that person meets them. Access reviews therefore end with an impersonated task completion by a role holder, recorded in the ticket with the account name used.

Prove access by impersonation and task completion. Role lists are ingredients only.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the starter and contractor access audit and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Restore a new starter access through group membership and remove a stale contractor grant, with impersonation proof.

1. Record the new starter account state, groups, and direct roles before changing anything.
2. Add the starter to the service desk group so group roles apply.
3. Disable the contractor account and remove direct role grants from it.
4. Impersonate the starter in test and complete one incident task end to end.
5. Record accounts touched and the impersonation evidence in the ticket.

```javascript
var gr = new GlideRecord('sys_user');
gr.addQuery('user_name', 'starter.jones');
gr.query();
if (gr.next()) { gs.info('Active: ' + gr.getValue('active') + ' Locked out: ' + gr.getValue('locked_out')); }
```

Account state checked first explains a whole class of access tickets: a locked or inactive account fails before roles matter. The script proves starter state from the user table independently of any menu the administrator is looking at.

| Grant route | Scales by | Audit habit |
|---|---|---|
| Group role | Group membership | Review membership at every joiner and leaver |
| Direct user role | One account | Expiry note and removal date in ticket |
| Delivered roles | Platform design | Reuse before cloning variants |
| Account state | Active and lockout flags | Disable leavers the same day |

## Common pitfalls

- **Cloning roles per team request.** Sprawl kills auditability. Extend delivered roles deliberately.
- **Forgetting group removal for leavers.** Group roles follow membership. Offboard groups with accounts.
- **Direct grants without expiry.** Exceptions fossilise into permanent access. Record removal dates.
- **Proving access from role lists.** Impersonate and complete the task as the user.
- **Checking roles before account state.** Locked accounts fail earlier. Read the user record first.

## Exam focus

- Bundle permissions into reusable roles.
- Grant through groups by default and direct roles by exception.
- Offboard account state and group memberships together.
- Prove effective access by impersonation task completion.

## Summary

- The starter and contractor access audit comes first: read the current state before changing anything.
- **Roles bundle permissions into named grants**: Administrators can create and configure roles that grant specific permissions, which govern what users and groups with that role can do.
- **Groups carry roles to their members**: You can assign a role to a group to grant access to applications and modules to group members, by opening the group and adding roles in its Roles related list.
- **Direct roles stay narrow and documented**: Roles assigned directly to a user suit exceptional, time bounded needs such as covering an approval duty.
- **Access is proven per user, never assumed from lists**: Effective access is the union of the user account state, direct roles, group roles, and the access rules evaluated on the objects.
- Prove the end state with a fresh check as the affected user where access is involved.
