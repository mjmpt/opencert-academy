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

Access control rules restrict access to data by requiring a user to pass a defined set of requirements for a specific **object** (table, field, UI page, scripted REST endpoint) and **operation** (`create`, `read`, `write`, `delete`, `execute`).

Inside a single ACL rule, all populated checks are **conjunctive (AND)**:
1. **Requires role**: the user must hold at least one listed role (or satisfy the security attribute).
2. **Condition**: the record must match the condition builder filter.
3. **Script**: if Advanced is checked, the script must set `answer = true`.

If **any** populated check inside an ACL evaluates to false, that ACL fails. Conversely, if **multiple** ACLs match the same object and operation, passing **any one** matching ACL satisfies that level (OR across peer rules), unless an explicit **Deny-Unless** rule blocks access.

## Table-level ACLs versus Field-level ACLs

To interact with a field (such as writing to `incident.work_notes`), a user must pass **both** the **table-level** ACL and the **field-level** ACL for that operation. ServiceNow evaluates from **most specific to most general** at each level:

| Evaluation layer | Target naming pattern | What it controls | Typical symptom when denied |
|---|---|---|---|
| **Table-level (row)** | `incident` (None) -> `task` (None) -> `*` (None) | Whether the user can see or modify rows at all in lists, forms, reports, and APIs | "Number of rows removed from this list by Security constraints" or form cannot save |
| **Field-level (column)** | `incident.work_notes` -> `incident.*` -> `task.work_notes` -> `task.*` -> `*.*` | Whether the user can read or edit a specific column on rows they can already access | Record opens fine, but one specific field is hidden or read-only |

Notice the debugging order: **check table-level access first, then field-level access**. If a user fails the table-level `write` ACL on `incident`, granting them a field-level `write` ACL on `incident.work_notes` still leaves the field locked.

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

## Operations, `security_admin`, and deny-by-default auditing

- **Activate `security_admin` privilege first**: editing ACL records requires activating the **`security_admin`** role from the user menu for the current session.
- **Operations are independent**: holding `read` never grants `write`; holding `write` never grants `delete`. Keep `delete` grants narrowest to prevent accidental data loss.
- **Avoid empty ACL rules**: an ACL with no role, no condition, and no script passes for every authenticated user. Regularly audit `sys_security_acl` for blank rules and inactive/invalid roles.
- **Use Debug Security Rules**: enable **System Security > Debugging > Debug Security Rules** in sub-production, then impersonate both a user who **should pass** and a user who **should fail**. Green checks and red X icons show the exact table and field rules evaluated.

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
Testing an ACL only with an account that should succeed proves half the requirement. Every ACL change must also be verified by impersonating an unauthorized account (such as a standard caller with no `itil` role) to prove that deny-by-default holds on lists, forms, reports, and APIs.
:::

:::predict Predict the outcome: an administrator creates a field-level `write` ACL on `incident.work_notes` requiring the `itil` role, and leaves the condition and script blank. A user has the `itil` role, passes the `incident.work_notes` write rule, but FAILS the table-level `incident` (None) `write` ACL. Can the user edit `work_notes`?
**No.** To write a field, the user must pass **both** the table-level (`incident` None) `write` ACL **and** the field-level (`incident.work_notes`) `write` ACL. Failing either level denies the write.
:::

:::exam-lens CSA Access Control List checkpoints
- Inside one ACL rule, Role + Condition + Script are **AND** (all must pass). Across multiple matching ACLs for the same object and operation, passing one satisfies that level unless a deny rule blocks it.
- Field access requires passing **both** table-level (`table` None) and field-level (`table.field` or `table.*`) checks, evaluated most-specific to most-general.
- Modifying ACLs requires activating the **`security_admin`** role for the session.
- Verify ACL changes with **Debug Security Rules** and impersonation of both passing and failing users.
:::
