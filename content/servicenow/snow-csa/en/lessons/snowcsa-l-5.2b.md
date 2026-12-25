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
    checked: 2026-12-17
    expect: ["the conditions required to access the object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security escalation: Service Desk agents (`itil`) can open Incident records and edit `short_description`, yet the `work_notes` field renders read-only on every incident. Meanwhile, a custom report exposes internal HR cases to users who should not see them. Both defects live in **Access Control Lists (ACLs)** (`sys_security_acl`), and fixing them requires separating table-level row gates from field-level column gates.
:::

## How ServiceNow evaluates Access Control Lists (ACLs)

Access control rules enforce row-level and column-level authorization across forms, lists, workspaces, reports, and REST APIs by requiring a user to pass a defined set of requirements for a specific **Type** (such as `record`, `ui_page`, `rest_endpoint`, or `client_callable_script_include`), **Object** (table or `table.field`), and **Operation** (`create`, `read`, `write`, `delete`, `list_edit`, `report_on`, or `execute`). ServiceNow defaults to **deny by default**: if no matching ACL permits an operation, access is denied even if the user holds an application menu role.

Inside a single **Allow-If** ACL rule, all populated checks are **conjunctive (AND)**:

1. **Requires role / Security attribute**: the user must hold at least one listed role (or satisfy the attached security attribute).
2. **Condition**: the record must satisfy the condition builder expression (for example `active=true^caller_idDYNAMIC...`).
3. **Script**: if **Advanced** is checked, the server script must evaluate `answer = true`.

If **any** populated requirement inside an ACL evaluates to false, that individual rule fails. Conversely, when **multiple** `Allow-If` ACLs match the exact same object and operation, passing **any one** matching rule satisfies that level (logical **OR** across peer rules). Note also that modern ServiceNow security rules support **Deny-Unless** ACLs alongside standard `Allow-If` rules: if a matching `Deny-Unless` rule fails for the user, access is blocked even when another `Allow-If` rule would have granted it. Finally, remember the **`Admin overrides`** checkbox on each ACL: when checked (the default on many rules), `admin` bypasses the role, condition, and script; when unchecked, even an administrator must satisfy the rule explicitly.

## Table-level ACLs versus Field-level ACLs

To read or update a specific column (such as writing to `incident.work_notes`), a user must pass **both** the **table-level** ACL and the **field-level** ACL for that operation. At each level, ServiceNow searches from **most specific to most general**, stopping at the first specificity tier that contains one or more matching rules:

| Evaluation layer | Target naming pattern | What it controls | Typical symptom when denied |
|---|---|---|---|
| **Table-level (row)** | `incident` (None) -> `task` (None) -> `*` (None) | Whether the user can see or modify rows at all in lists, forms, reports, and APIs | "Number of rows removed from this list by Security constraints" or form cannot save |
| **Field-level (column)** | `incident.work_notes` -> `incident.*` -> `task.work_notes` -> `task.*` -> `*.*` | Whether the user can read or edit a specific column on rows they can already access | Record opens fine, but one specific field is hidden or read-only |

Two distinctions catch CSA candidates repeatedly. First, **`incident` (`None`)** is the **table-level** rule controlling the row itself, whereas **`incident.*`** is a **wildcard field-level** rule covering every column on `incident` that lacks a more specific `incident.<field>` rule. If an admin creates `incident.*` (`write`) for `itil`, then `incident.work_notes` inherits that wildcard rule **unless** an explicit `incident.work_notes` (`write`) rule exists; as soon as a specific `incident.work_notes` rule exists, ServiceNow evaluates **only** the `incident.work_notes` rule(s) at the field level and stops walking upward to `incident.*`.

Second, debug from coarse to fine: **check table-level access first, then field-level access**. If a user fails the table-level `write` ACL on `incident` (`None`), creating an open field-level `write` ACL on `incident.work_notes` leaves `work_notes` locked because the user never cleared the table-level gate. Conversely, if a custom report leaks HR cases, inspect the table-level `read` and `report_on` ACLs on that HR table first rather than masking individual fields in a list layout.

## Interactive lab: debug an Incident ACL policy set

Toggle the ACL rules below and run the access test suite. Observe why both table-level and field-level permissions matter, and why an overly broad rule leaks restricted data to callers.

```oca-lab
{
  "id": "snowcsa-l-5-2b-acl-policy",
  "type": "policy",
  "title": "ServiceNow ACL evaluation: Incident table and work_notes",
  "prompt": "Toggle the ACL rules below so itil_agent can read and write incident records and update incident.work_notes, while caller can read their own incidents but is denied writing to incident.work_notes and denied deleting incidents.",
  "trademark": "Simulated ServiceNow ACL policy exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "rules": [
    {
      "id": "acl-inc-read-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "read",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-inc-read-caller",
      "effect": "ALLOW",
      "subject": "caller",
      "action": "read",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-inc-write-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-worknotes-write-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident.work_notes",
      "enabled": false
    },
    {
      "id": "acl-worknotes-write-caller-leak",
      "effect": "ALLOW",
      "subject": "caller",
      "action": "write",
      "resource": "incident.work_notes",
      "enabled": true
    },
    {
      "id": "acl-inc-delete-admin",
      "effect": "ALLOW",
      "subject": "admin",
      "action": "delete",
      "resource": "incident",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "ITIL agent reads incident record",
      "subject": "itil_agent",
      "action": "read",
      "resource": "incident",
      "expect": "ALLOW",
      "explain": "Table-level read ACL permits itil_agent to view incident rows."
    },
    {
      "label": "ITIL agent updates incident.work_notes",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident.work_notes",
      "expect": "ALLOW",
      "explain": "Enabling acl-worknotes-write-itil restores field-level write access for agents."
    },
    {
      "label": "Caller reads their own incident",
      "subject": "caller",
      "action": "read",
      "resource": "incident",
      "expect": "ALLOW",
      "explain": "Self-service callers keep table-level read access for their incidents."
    },
    {
      "label": "Caller tries to write internal work_notes",
      "subject": "caller",
      "action": "write",
      "resource": "incident.work_notes",
      "expect": "DENY",
      "explain": "Disabling acl-worknotes-write-caller-leak enforces deny-by-default on internal work notes."
    },
    {
      "label": "ITIL agent tries to delete an incident",
      "subject": "itil_agent",
      "action": "delete",
      "resource": "incident",
      "expect": "DENY",
      "explain": "Delete is an independent operation restricted strictly to admin under deny-by-default."
    }
  ]
}
```

Notice what the failing and passing cases teach together: restoring `acl-worknotes-write-itil` restores write permission on `work_notes` for agents, while removing `acl-worknotes-write-caller-leak` shuts down unauthorized internal note edits by callers. Meanwhile, `delete` stays isolated to `admin` because each CRUD operation is governed independently. Note also how an administrator can combine `Allow-If` rules with a `Deny-Unless` rule when an explicit condition (such as requiring active membership in the assigned group or restricting a sensitive HR subclass) must block access even if another broad `Allow-If` rule matches elsewhere in the hierarchy.

## Operations, `security_admin`, and deny-by-default auditing

- **Activate `security_admin` privilege first**: even full `admin` users cannot create, edit, or delete `sys_security_acl` records until they explicitly switch on the **`security_admin`** high-security role from the user profile menu. Activated `security_admin` sessions time out automatically after a brief period, minimizing the window during which security rules remain editable.
- **Operations are strictly independent**: holding `read` never implies `write`; holding `write` never implies `delete` or `create`; UI inline list editing requires `list_edit` alongside `write`; and exposing columns inside reports or list builders honors `report_on` and `add_to_list`. Keep `delete` grants tightly constrained (often restricted to `admin` or cancelled via workflow state rather than physical deletion) so audit trails stay intact.
- **Eliminate empty ACL rules**: an active `Allow-If` ACL with no role, no condition, and no script evaluates to true for every authenticated user. Regularly audit `sys_security_acl` for blank rules or references to deprecated roles.
- **Understand ACL post-filtering versus Query Business Rules**: when a list query includes rows a user fails table-level `read` ACLs on, ServiceNow removes those rows and prints `"Number of rows removed from this list by Security constraints"`. On very high-volume tables, administrators sometimes add a **Before Query Business Rule** (which appends a `current.addQuery(...)` filter before SQL runs) to improve pagination cleanliness and speed, while always retaining the authoritative **ACLs** as the true server enforcement layer across REST APIs, reports, and direct record loads.
- **Use Debug Security Rules and Access Analyzer**: in a sub-production `TEST` instance, enable **System Security > Debugging > Debug Security Rules**, then impersonate both a persona who **should pass** and a persona who **should fail**. Green checkmarks (`✓`) and red cross icons (`✗`) appear alongside each evaluated object path (`record/incident/read`, `record/incident.work_notes/write`) showing whether role, condition, or script failed.

The illustrative server query below shows how an administrator inventories active ACLs targeting `incident.work_notes` across operations before modifying security rules:

```javascript
// Audit active ACL rules targeting incident.work_notes by operation
var acl = new GlideRecord('sys_security_acl');
acl.addQuery('name', 'incident.work_notes');
acl.query();
while (acl.next()) {
  gs.info('operation=' + acl.getValue('operation') +
    ' active=' + acl.getValue('active') +
    ' admin_overrides=' + acl.getValue('admin_overrides'));
}
```

:::warning Negative testing is mandatory
Testing an ACL only with an `admin` or `itil` account that should succeed proves only half the requirement (and `Admin overrides` often masks subtle condition errors when tested as `admin`). Every ACL change must also be verified in sub-production by impersonating an unauthorized account (such as a standard caller with no `itil` role) to prove that deny-by-default holds across lists, forms, reports, and Table API queries.
:::

:::predict Predict the outcome: an administrator creates a field-level `write` ACL on `incident.work_notes` requiring the `itil` role, and leaves the condition and script blank. A user has the `itil` role, passes the `incident.work_notes` write rule, but FAILS the table-level `incident` (None) `write` ACL. Can the user edit `work_notes`?
**No.** To write a field, the user must pass **both** the table-level (`incident` None) `write` ACL **and** the field-level (`incident.work_notes`) `write` ACL. Failing either level denies the write.
:::

:::exam-lens CSA Access Control List checkpoints
- Inside one `Allow-If` ACL rule, Role + Security Attribute + Condition + Script are **AND** (all populated checks must pass). Across multiple matching `Allow-If` ACLs for the same object and operation, passing one satisfies that level (OR), unless a **Deny-Unless** rule blocks access.
- Field access requires passing **both** table-level (`table` None -> `parent` None -> `*` None) and field-level (`table.field` -> `table.*` -> `parent.field` -> `*.*`) checks, evaluated most-specific to most-general.
- Modifying ACLs requires elevating to the **`security_admin`** role for the active session, and remembering how **`Admin overrides`** behaves when testing.
- Verify ACL changes with **Debug Security Rules** and impersonation of both passing and failing non-admin users in sub-production.
:::
