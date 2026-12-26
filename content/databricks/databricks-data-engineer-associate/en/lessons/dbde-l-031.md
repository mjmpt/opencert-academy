---
id: dbde-l-031
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-2
lang: en
title: Trace Unity Catalog privileges through the hierarchy
summary: Review Unity Catalog security controls for the selected governance objective.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/access-control/permissions-concepts
  title: Unity Catalog permissions model concepts
  checked: '2026-12-13'
  expect:
  - Privilege inheritance is a key feature of the Unity Catalog permissions model
  - These inheritance rules apply whether you assign a privilege manually
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/manage-privileges/
  title: Manage privileges in Unity Catalog
  checked: '2026-12-13'
  expect:
  - This page explains how to grant, revoke, and inspect privileges
  - Privileges can be granted by any of the following
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health network has 40 Unity Catalog tables containing patient operations data. Its audit found that analysts can query one new schema because a broad catalog grant was added months earlier. The platform team needs to explain who can grant access, how privileges flow to new tables, and how to remove an unintended grant without disturbing unrelated access.
:::

## What you need to know

### The object tree and inherited access

Unity Catalog organizes data securables in a hierarchy: metastore, catalog, schema, then tables, views, volumes, and functions. A privilege granted on a catalog applies to its schemas and their supported child objects. A privilege granted on a schema applies to its child objects. These grants cover existing children and future children. This inheritance is useful for a group with a stable responsibility across a whole domain, but dangerous when a parent is broader than the business boundary.

A metastore grant is different. Most metastore privileges control metastore-scoped actions and do not flow down to data objects. `READ METADATA` is a documented exception. Do not reason from the word “parent” alone. Confirm the securable type and privilege semantics before predicting effective access.

Data access usually requires both traversal privileges and object privileges. `USE CATALOG` and `USE SCHEMA` let a principal use the containers. By themselves they do not grant `SELECT`. A reader also needs `SELECT` on the table, view, or an ancestor where that privilege inherits. For example, an inherited `SELECT` on a catalog still needs the required usage privileges for the path to the table. `BROWSE` supports discovery of metadata without data access, so it is not a substitute for `SELECT`.

### Grant, revoke, ownership, and manage

Use `GRANT` to add a privilege for a principal, and `REVOKE` to remove that grant. `SHOW GRANTS` helps inspect the grants recorded on a securable. Revoking a grant at one level does not mean every other route to access disappears. The user may receive the same privilege from a group, another ancestor, ownership, or a policy. Check effective access through every relevant path before closing an audit finding.

Object owners can manage their object and grant privileges. A user with `MANAGE` can manage privileges and ownership without being the owner, but `MANAGE` is not itself a data-reading privilege. A catalog or schema owner can manage child objects, yet ownership itself does not make that person the owner of every child. This distinction matters in incident response: a platform team can administer a child without silently becoming its business owner.

`ALL PRIVILEGES` is broad and should be treated as an explicit risk decision. It does not include every special capability. Composite and child privileges are independently granted and revoked. Removing a composite privilege does not erase a child privilege that someone granted separately. When permissions look surprising, inspect the precise grants rather than assuming a parent privilege is the only source.

### DENY and explicit policy controls

Unity Catalog also documents ABAC DENY policies as Beta. A denial applies to matching principals and securables and takes precedence over a grant of the same privilege, including inherited access. That is a distinct policy mechanism, not a way to interpret `REVOKE`. A revoke removes a grant at a scope; a denial is an explicit rule that blocks matching access. Because DENY is a preview feature, confirm feature availability and governance approval before relying on it in production.

A least-privilege design assigns common work to groups rather than individual accounts. Put broad, intended access at the narrowest parent that matches the role. Put one-off exceptions on the specific child. Keep ownership and permission-management responsibilities limited to trusted operators. Revisit inherited permissions when adding schemas or tables because those new children may immediately fall under existing parent grants.

### Decision table

| Need | Appropriate control | What to verify |
|---|---|---|
| Analysts read every table in a domain | `SELECT` at an intentionally scoped catalog or schema, plus usage privileges | Future child objects inherit the intended access |
| A team discovers available datasets | `BROWSE` on the catalog | Metadata discovery does not expose table rows |
| One service reads one table | Direct table `SELECT` and required container usage | No broader group or ancestor grant exists |
| Remove an accidental grant | `REVOKE` at the grant's actual securable | Group, inherited, owner, and policy paths remain checked |
| Block a tagged class of objects | Approved ABAC DENY policy where supported | Beta availability, scope, and matching tags |

## How it works in practice

A hospital analytics team should read only the curated schema. An administrator reviews the current grants before making a change:

```sql
SHOW GRANTS ON CATALOG clinical;
SHOW GRANTS ON SCHEMA clinical.curated;
SHOW GRANTS ON TABLE clinical.curated.daily_census;
```

Suppose `analyst-readers` has `SELECT` on the entire catalog, while its intended role is only the curated schema. The administrator removes the broad catalog grant and creates the smaller grant set. The container privileges allow traversal; the schema privilege provides the data read permission to descendants.

```sql
REVOKE SELECT ON CATALOG clinical FROM `analyst-readers`;
GRANT USE CATALOG ON CATALOG clinical TO `analyst-readers`;
GRANT USE SCHEMA ON SCHEMA clinical.curated TO `analyst-readers`;
GRANT SELECT ON SCHEMA clinical.curated TO `analyst-readers`;
```

The principal syntax uses backticks for a group name. The commands require an authorized grantor, such as the object owner, a user with `MANAGE`, an eligible container owner, or a metastore administrator. A data engineer who can query the schema is not automatically authorized to change its grants.

After applying the change, inspect the grants again and test with a representative group member using a read-only query. Include a table created after the grant in the validation. That verifies the inherited behavior the design relies upon. Check a restricted schema as a negative control. If the member still sees data there, inspect group membership, direct grants, parent grants, and ownership before assuming the revoke failed.

Keep the change record specific: ticket number, principal, object scope, old grant, new grant, approver, and validation result. If the request changes from one schema to many, prefer a deliberate parent grant over a series of manually copied table grants. Conversely, if only one object is needed, avoid using a catalog grant simply because it is faster to type.

A successful `SHOW GRANTS` output is not always a complete answer for the caller. Visibility depends on permissions, and `INFORMATION_SCHEMA` behavior for users with `MANAGE` has documented limitations. Use the supported SQL command or Catalog Explorer with an appropriate audit identity when the task is to inspect all grants. Never broaden access merely to make an inspection query work.

:::predict A user can query `clinical.curated` but cannot read tables created there after a group grant. `SHOW GRANTS` confirms `USE SCHEMA` and `SELECT ON SCHEMA` for `analyst-readers`; a restricted schema remains inaccessible. What should be checked next?
Verify that the user is an effective member of `analyst-readers` and test a newly created table with a representative member. Then inspect direct grants, parent grants, and ownership if access still differs. The restricted schema is a useful negative control. Do not broaden catalog privileges merely to make the grant inspection easier.
:::

```oca-lab
{
  "id": "dbde-031-schema-grant-branch",
  "type": "branch",
  "title": "Verify inherited schema access",
  "start": "grant",
  "nodes": {
    "grant": {
      "prompt": "`analyst-readers` has `USE SCHEMA` and `SELECT ON SCHEMA` on `clinical.curated`, but a member reports no access to a recently created table. What evidence should be checked first?",
      "choices": [
        {
          "label": "Grant the group `SELECT ON CATALOG` so it can reach every table more easily.",
          "verdict": "avoid",
          "outcome": "Access expands beyond the requested schema",
          "explain": "The reported issue is limited to a new table in one schema. A catalog-wide grant is broader than needed and does not diagnose membership or object-specific access."
        },
        {
          "label": "Verify effective group membership and test the new table with a representative member, then inspect direct and parent grants if needed.",
          "verdict": "best",
          "outcome": "The test checks inherited access at the affected object",
          "explain": "Existing schema grants should be evaluated with the user's effective identity and the new table. A restricted schema can serve as a negative control.",
          "next": "control"
        }
      ]
    },
    "control": {
      "prompt": "The same member can read the new table but cannot read a restricted schema. What should the change record and next action be?",
      "choices": [
        {
          "label": "Record the principal, schema scope, grants, approver, and test result; leave the restricted schema unchanged.",
          "verdict": "best",
          "outcome": "The requested access is verified without broadening the boundary",
          "explain": "The negative control confirms that the grant did not unintentionally cross into the restricted schema. Preserve the evidence and avoid unrelated privilege changes."
        },
        {
          "label": "Add a direct grant on the restricted schema so both tests have the same result.",
          "verdict": "avoid",
          "outcome": "The negative control becomes an unauthorized access expansion",
          "explain": "Different results are expected when schema boundaries differ. Do not change the restricted schema without a separate approved request."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `USE CATALOG` as read permission.** It enables use of the container. Grant the object privilege separately.
- **Assuming a grant on a metastore flows to tables.** Most metastore privileges are scoped operations. Check the exception list.
- **Revoking only the visible table grant.** A parent or group grant may still provide access. Trace all paths.
- **Treating `MANAGE` as `SELECT`.** It administers permissions; it does not automatically grant data access.
- **Expecting ownership to inherit.** Owners can manage child objects but do not become child owners.
- **Using `ALL PRIVILEGES` for convenience.** Grant the specific operations required and review special privilege boundaries.
:::

:::exam-lens Exam focus
- Trace catalog and schema privileges down to existing and future child objects.
- Distinguish usage privileges from data privileges such as `SELECT`.
- Identify who may grant or revoke privileges on a securable.
- Explain why a successful revoke may leave another access path intact.
- Distinguish ordinary grants from a DENY policy and recognize its Beta status.
:::

## Summary

- Catalog grants inherit to descendant data objects, and schema grants inherit to their children.
- Metastore grants are generally scoped to metastore operations; `READ METADATA` is a special case.
- Data access requires the relevant object privilege and required container usage privileges.
- Owners and `MANAGE` users administer access, but those roles are distinct from data-reading grants.
- Audit effective access through groups, ancestors, ownership, and policies after a change.
