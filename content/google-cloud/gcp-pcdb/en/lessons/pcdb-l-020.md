---
id: pcdb-l-020
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.1
lang: en
title: Grant database privileges and preserve individual accountability
summary: Combine group-managed access with engine-level privileges and audit evidence.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/iam-authentication
  title: IAM authentication for Cloud SQL for MySQL
  checked: '2026-12-13'
  expect:
  - IAM group authentication lets you control access to Cloud SQL instances at a group level
  - Individual login and database activity for each user or service account appears in audit logs
- url: https://docs.cloud.google.com/spanner/docs/iam
  title: Spanner IAM overview
  checked: '2026-12-13'
  expect:
  - spanner.databases.select
  - predefined roles or custom roles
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
A finance company has twelve analysts who need read access to a reporting database, while two database engineers maintain its schema. New analysts join monthly and contractors leave after each quarter. The security team wants access changes to follow group membership while audit records continue to identify the person who ran a query. The same team also supports Spanner services, where API permissions and SQL behavior must be evaluated for each workload.
:::

## What you need to know

### Keep identity assignment separate from data privileges

Cloud SQL IAM authentication supports individual users and service accounts, and group authentication can apply IAM roles and database privileges through a Cloud Identity group. A group makes repeated membership changes easier to operate. When an analyst joins the reporting group, that member can inherit its access. When the analyst leaves, removing the membership removes privileges inherited through that group. The analyst still uses an individual Google identity and credential rather than a shared group account.

This distinction is operationally useful. The group is a management unit, not an anonymous database login. Individual login and database activity can appear in audit logs, so an investigation can identify which member performed an action. Shared database accounts erase that distinction and make revocation less reliable. Do not copy a common password or token among analysts to simplify administration.

Group access has boundaries. A member can still have permissions from another group, a direct binding, or a separate database account. Removing one membership does not prove all access has been revoked. Review the person’s other groups and individual grants during offboarding. Google’s Cloud SQL instructions also describe a migration precaution: remove an existing individually configured IAM database user before adding that principal through group authentication.

### Grant privileges using the database authorization model

IAM answers whether a principal can reach a service operation and, for IAM database authentication, whether the principal can log in. The database engine then authorizes specific actions. For PostgreSQL, a read-only analyst could need permission to connect to the target database, use a reporting schema, and select from approved tables. A schema engineer may need create or alter rights. Avoid making analysts owners of schemas simply because they need to query data.

Cloud SQL manages the underlying service, so database administrators do not have unrestricted operating system or superuser access. Use supported user and role management features. For MySQL, customer accounts cannot receive superuser attributes in Cloud SQL. This is one reason to plan delegated administrative roles around supported privileges instead of assuming full control of system accounts.

Spanner also separates service IAM from data operations. Its IAM documentation distinguishes permissions such as `spanner.databases.read` for the read API and `spanner.databases.select` for SQL `SELECT`. The workload’s access method matters. A grant that enables an API read operation does not necessarily mean SQL access is authorized. Use predefined or custom roles containing the permissions required for the selected operation, at the narrowest applicable resource scope.

### Compare identity administration patterns

| Pattern | Membership change | Audit identity | Revocation review |
|---|---|---|---|
| Shared database account | Change common credential for everyone | Shared identity obscures operator | Rotate credential and locate every consumer |
| Individual database users | Add or remove each account separately | Clear individual identity | Check direct IAM and database grants |
| IAM group authentication | Manage membership centrally | Members retain their own identities | Check alternate groups and individual access |
| Spanner service role | Update IAM binding and role permissions | Workload principal is recorded | Check project, instance, database, and API scope |

## How it works in practice

For the finance analysts, create a managed group for reporting access and assign the Cloud SQL IAM roles and database privileges through the documented group authentication workflow. Grant the group only login access and the required read grants. Keep schema change permissions in a separate engineer group. Bind the application’s service account independently because workload identities have a different lifecycle and should not inherit human access.

Write an access matrix before configuring the database. Each row should name the principal or group, target resource, connection method, allowed operation, and owner. For example:

| Principal | Resource | Operation | Owner |
|---|---|---|---|
| `finance-report-readers` | `ledger` reporting schema | Read approved views | Finance data steward |
| `db-platform-engineers` | `ledger` database | Manage schema | Database platform lead |
| `ledger-exporter` service account | `ledger` export view | Read for scheduled export | Application owner |

The matrix prevents a group membership request from silently expanding into schema administration. It also gives auditors a concrete way to compare intended access with current policy and database grants. For each principal, verify the Google Cloud role, database user mapping, engine grants, and inherited bindings. Keep the evidence in an access review record rather than a password spreadsheet.

Test both allowed and denied operations using representative member identities. A query through the reporting view should succeed for an analyst. A schema change should fail for that same analyst. A database engineer should be able to perform the approved maintenance operation. Do not infer the result from the Console’s IAM page alone because SQL grants are configured inside the database.

For Spanner, first establish whether the application uses the read API or SQL. Confirm which permission the operation requires, then choose a suitable role and resource level. If a data analyst needs SQL `SELECT`, ensure the role and any fine-grained database controls support SQL access. If an application reads rows by key through the read API, review that access path separately. Validate the specific operation with the production service identity in a controlled environment.

During offboarding, remove the person from the relevant access group, then check for direct IAM database user entries, alternate group membership, and separately granted database roles. For a service account, disable or retire the workload identity according to the application lifecycle and remove obsolete policy bindings. Retain audit logs according to organizational policy so that past actions remain attributable after access is removed.

### Access review evidence

| Evidence | What it answers |
|---|---|
| Group membership snapshot | Who inherits the group’s access now? |
| IAM policy bindings | Which Google roles and permissions are granted? |
| Database user and grant listing | Which SQL identities and object privileges exist? |
| Representative allowed test | Can the intended task complete? |
| Representative denied test | Are excessive operations blocked? |
| Audit record | Which individual or service identity performed an action? |

:::predict An analyst removed from the reporting group still runs SELECT successfully; the audit event names that analyst, and policy review finds a direct database user entry. What explains the continued access, and what should offboarding evidence include?

The direct database user path can continue to grant access after inherited group access is removed. Revoke or correct that entry, inspect alternate groups and engine grants, then test an allowed and denied operation with the individual identity. Record membership, direct IAM and database grants, test results, and audit attribution in the review evidence.
:::

:::warning Common pitfalls
- **Treating a group as a shared login.** Members authenticate with individual identities, preserving per-person audit attribution.
- **Assuming group removal revokes every permission.** Check direct grants, other groups, and database-native roles.
- **Using IAM roles as substitutes for SQL grants.** Confirm object privileges in the database engine separately.
- **Assuming a Spanner read API permission permits SQL.** Match IAM permissions to the workload’s actual API or SQL operation.
- **Granting database ownership to analysts.** Give read access to the required schemas or views and keep schema duties separate.
- **Leaving a departing account in a group because its password changed.** Remove membership and inspect alternate access paths.
:::

:::exam-lens Exam focus
- Explain how group authentication simplifies assignment while retaining individual credentials and activity identity.
- Separate Cloud SQL IAM login from database object privileges.
- Match Spanner IAM permissions to read API and SQL operations.
- Plan offboarding by checking inherited and direct access paths.
:::

## Summary

- IAM groups simplify shared policy management without creating shared user identities.
- Individual identity supports useful database audit attribution.
- Database grants control what an authenticated principal can do inside the engine.
- Spanner API reads and SQL queries can require different permissions.
- Access reviews should test both the required operation and a nearby denied operation.
