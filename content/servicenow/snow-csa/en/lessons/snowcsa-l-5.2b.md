---
id: snowcsa-l-5.2b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.2]
lang: en
title: "ACLs: table and field rules, operations, and evaluation"
summary: "Design ACL rules by object and operation, apply deny by default thinking, and predict who passes and who fails each rule."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/access-control-rules.html
    title: "Access Control Lists (ACLs) (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["restrict access to data by requiring users to pass a set of requirements"]
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/exploring-access-control-list.html
    title: "Explore Access Control Lists (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["govern user access to objects such as tables, fields, records"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Agents can open incidents but cannot update the work notes field, while a report shows records the agents should never see. The administrator separates table level read access from field level write access, checks the operations each rule covers, and finds a field rule with no roles that blocks the update. The redesign lists every object, operation, and condition before saving anything.

## What you need to know

### ACLs restrict access to data by requirements

Access control lists restrict access to data by requiring users to pass a set of requirements before they can interact with it. An ACL targets an object such as a table, field, record, UI page, or scripted API, and an operation such as create, read, write, delete, or execute. To gain access, a user must pass all conditions listed in an access control for the matching object and operation. That conjunction is the core exam fact: one failing condition in the applicable rule set denies the interaction.

Applicable ACL conditions are conjunctive. One failure denies access.

### Table rules gate the records, field rules gate the columns

Table level rules decide whether rows exist for the user at all, which affects lists, reports, and API results before any form opens. Field level rules decide whether a column can be read or written on records the user can already reach. The incident ticket had both layers involved: table read passed, field write failed for work notes. Administrators debug in that order, records first and columns second, because field symptoms on unreachable records send teams hunting in the wrong layer.

Table ACLs decide row visibility. Field ACLs decide column rights on visible rows.

### Operations are separate gates

Create, read, write, delete, and execute are distinct operations with distinct rules. A user can hold read without write, which produces the familiar form that opens read only. Delete rules deserve special care because broad delete grants turn mistakes into data loss. Execute rules govern UI pages and scripted endpoints that do not map to table CRUD. Ticket language should name the operation in failure: cannot create, cannot read, or cannot delete are three different fixes.

Name the failing operation. Read, write, and delete grants are independent decisions.

### Deny by default is the design posture

Practical ACL guidance stresses deny by default policies, valid roles and conditions on every rule, and regular audits for invalid roles or security attributes. A rule with no effective condition grants everyone, which is the quiet breach behind many audit findings. Administrators inventory rules per table, remove empty grants, and test each rule with accounts that should pass and accounts that should fail. Negative testing is not optional: a rule never tested from the failing side is an assumption, not a control.

Empty conditions mean open access. Audit for them and test the failing side.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the work notes ACL repair and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Repair work notes field access with a table then field rule pair and prove pass and fail accounts.

1. List ACL rules for the incident table by operation and record conditions on each.
2. List field rules for work notes and identify the empty or wrong role condition.
3. Set the field write rule to the incident handling role with the intended condition.
4. Impersonate an agent account and update work notes on a test incident.
5. Impersonate an ordinary caller account and confirm the field stays read only or hidden by rule.

```javascript
var acl = new GlideRecord('sys_security_acl');
acl.addQuery('name', 'incident.work_notes');
acl.query();
while (acl.next()) { gs.info(acl.getValue('operation') + ' active=' + acl.getValue('active')); }
```

The script lists rules protecting the work notes field by operation, which is the inventory the redesign started from. Reading operations beside active flags shows whether the blocking rule was inactive design or active policy, a distinction the ticket must preserve.

| Rule layer | Decides | Symptom when wrong |
|---|---|---|
| Table read | Rows visible in lists and APIs | Records missing everywhere for the user |
| Table write or create | Whether changes can save | Forms open but submission fails |
| Field read or write | Column rights on visible rows | One field locked while others work |
| Delete operation | Whether rows can be removed | Unexpected deletion or blocked cleanup |

## Common pitfalls

- **Empty conditions granting everyone.** Audit for rules with no effective requirement.
- **Debugging fields on rows the user cannot read.** Table access first, field access second.
- **Treating read grants as write grants.** Operations are independent. Name the failing operation.
- **Testing only accounts that should pass.** Controls need failing side proof too.
- **Broad delete rules for convenience.** Delete grants deserve the narrowest scope in the design.

## Exam focus

- Target ACLs by object and operation explicitly.
- Separate table visibility from field rights in diagnosis.
- Apply deny by default with audited conditions.
- Test pass and fail accounts by impersonation.

## Summary

- The work notes acl repair comes first: read the current state before changing anything.
- **ACLs restrict access to data by requirements**: Access control lists restrict access to data by requiring users to pass a set of requirements before they can interact with it.
- **Table rules gate the records, field rules gate the columns**: Table level rules decide whether rows exist for the user at all, which affects lists, reports, and API results before any form opens.
- **Operations are separate gates**: Create, read, write, delete, and execute are distinct operations with distinct rules.
- **Deny by default is the design posture**: Practical ACL guidance stresses deny by default policies, valid roles and conditions on every rule, and regular audits for invalid roles or security attributes.
- Prove the end state with a fresh check as the affected user where access is involved.
