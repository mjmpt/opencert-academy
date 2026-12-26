---
id: pcdb-l-018
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.1
lang: en
title: Scope IAM roles for database operators and applications
summary: Assign principals the minimum Cloud SQL or Spanner permissions at a suitable
  resource scope.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/roles-and-permissions
  title: Cloud SQL roles and permissions
  checked: '2026-12-13'
  expect:
  - Each role is a collection of one or more permissions
  - the account must have the Cloud SQL > Client role
- url: https://docs.cloud.google.com/spanner/docs/iam
  title: Spanner IAM overview
  checked: '2026-12-13'
  expect:
  - project, Spanner instance, Spanner database, backup, and backup schedule levels
  - you grant them predefined roles or custom roles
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
A regional retailer is splitting its analytics platform into production and test projects. A support engineer needs to inspect Cloud SQL instances, an application service account needs to connect to one production database, and a database engineer manages Spanner schemas. The current project-wide Editor grant makes all three tasks possible, but it exposes unrelated resources and gives the application administrative capabilities it does not need.
:::

## What you need to know

### Model access as principal, role, permission, and resource

An IAM principal is a user, group, or service account. A role groups permissions, and a binding associates that role with a principal at a resource. The permission is the atomic action, such as connecting to Cloud SQL or reading a Spanner database. A policy at an organization, folder, or project can be inherited by descendants. A binding at a narrower resource can reduce exposure when the service supports that policy level.

Start with the task, not the broad role name. An operator who needs to inspect instances may need view permissions. A workload that connects to Cloud SQL needs the Cloud SQL Client role, which contains `cloudsql.instances.connect`. That role is about establishing the Cloud SQL connection. It does not provide table reads or writes inside MySQL or PostgreSQL. Database authorization must be handled separately.

Basic roles such as Owner, Editor, and Viewer span resources across Google Cloud. They can grant more reach than a database task requires. Prefer service-specific predefined roles when they fit. If predefined roles are too broad or lack the required combination, examine the permission set before designing a custom role. Custom roles create maintenance work as services change.

### Use workload service accounts as application principals

A Google Cloud workload can use an attached service account as its identity. The application should not need a developer’s personal credential or a long-lived key downloaded into an image. Give the service account only the permissions needed by the workload. Separate service accounts can distinguish a batch exporter from a customer API, even when both run in the same project.

The scope of a role binding matters. A project-level Cloud SQL Client grant allows the principal to connect to all instances in that project. Where appropriate, an IAM condition can restrict the connection permission to a specific instance. A condition does not grant SQL privileges. Review the condition’s resource expression and test the resulting access path during change review.

Compute Engine introduces an additional consideration: access scopes on the VM. Google’s Cloud SQL role documentation notes that a connecting service account needs the Cloud SQL Client role and the VM must have an appropriate access scope. A correct IAM binding can therefore coexist with a failed API call when the VM’s access scopes do not permit the relevant API. Diagnose both identity policy and workload configuration.

### Choose resource boundaries for Spanner

Spanner supports IAM control at project, Spanner instance, database, backup, and backup schedule levels. A developer who needs to query one database should not automatically receive permissions to create or delete every instance in the project. Resource-level binding can align access to the actual database or instance. IAM roles bundle permissions, and some database actions have distinct permissions. For example, Spanner distinguishes a read API permission from permission to execute SQL `SELECT` statements.

IAM and SQL privileges in Spanner are related but should not be collapsed into one mental model. IAM determines whether a principal can call supported service operations. Fine-grained access control can be used for database-level SQL access when the design requires it. Confirm the application’s access method and the role model in the current Spanner documentation. A role sufficient for one API path may not authorize a different SQL operation.

### Compare roles and scopes

| Need | Candidate control | Scope question |
|---|---|---|
| Application establishes Cloud SQL connection | Cloud SQL Client role | Project wide, or conditional to one instance? |
| IAM database user logs into Cloud SQL | Cloud SQL Instance User permission set | Which principals can authenticate? |
| Operator inspects Cloud SQL configuration | Cloud SQL view role | Which projects and instances are in scope? |
| Application reads Spanner data through API | Spanner role with required read permissions | Can it be bound to the target database? |
| Schema engineer changes Spanner schema | Appropriate database or instance administration role | Is instance creation also required? |

## How it works in practice

For the retailer, inventory each identity and its specific task. Use a group for the support staff if they share the same inspection duties. Keep the application identity separate. Identify the Spanner database and the exact operation the engineer performs. Then inspect predefined roles and permissions before creating bindings. The resulting access design might use a viewer role for support, Cloud SQL Client for the API service account, and a narrowly scoped Spanner role for the database engineer.

A policy query can show the project’s bindings and their members. Use it as an inventory step, then inspect each role’s permissions and inherited parent policies. For a service account, check the deployed service configuration to confirm that the intended identity is actually attached. Do not assume a binding is in use merely because it exists.

```sh
gcloud projects get-iam-policy retail-prod \
  --format='table(bindings.role,bindings.members,bindings.condition.expression)'
gcloud run services describe inventory-api --region=us-east1 \
  --format='value(spec.template.spec.serviceAccountName)'
gcloud iam roles describe roles/cloudsql.client
```

These commands are read-oriented inventory examples. Policy output does not show database-native grants. The service description tells you the configured Cloud Run principal. The role description lets you verify the permission set rather than relying on a remembered role name. To review a Spanner resource policy, use the relevant service command or Console view for the specific instance or database and confirm that the binding sits at the intended resource.

Before changing access, state the expected task in the ticket. For example: “inventory-api connects to retail-db and reads the orders schema.” That requirement points to separate connection and SQL grants. If the project-level role lets the service connect to every database, decide whether a condition can narrow the binding. If a team role is inherited from a folder, determine whether removing a project-level binding would actually change effective access. Inherited access continues until the parent binding changes.

After applying a policy change, test using the real workload identity. A developer’s account may have permissions that mask a missing service binding. Test the intended operation and a nearby operation that should remain denied. For example, verify that the application can connect and execute its required read, but cannot create a new Cloud SQL instance or alter unrelated schemas. Capture the principal, resource, action, and result in the change record.

### Least privilege review

| Review question | Why it matters |
|---|---|
| Is the principal the deployed identity? | Prevents testing with a more privileged user account |
| Does the role include only required actions? | Avoids broad project administration for a narrow task |
| Is the binding inherited? | Parent policies may preserve access unexpectedly |
| Is the resource scope as narrow as supported? | Limits impact if an identity is compromised |
| Did the test include a denied action? | Confirms the boundary, not only successful access |

:::predict A reporting service can connect to its Cloud SQL instance but cannot query its schema; a separate Spanner job can read through an API but its SQL SELECT fails. Which pair of authorization boundaries should the operator inspect?

Inspect Cloud SQL database-native identity and object grants because connection permission does not imply table access. For Spanner, compare the actual SQL operation with granted permissions, including the documented distinction between read API and SQL permissions. Validate the runtime principal and resource scope in each service before broadening a project-level role.
:::

:::warning Common pitfalls
- **Confusing authentication and authorization.** A valid Google identity still needs permission for the operation and may need a database user and SQL grant.
- **Using Editor as a connectivity shortcut.** The application needs a specific connection permission, not project-wide editing.
- **Granting Cloud SQL Client and expecting table access.** Add database privileges only for the required objects and statements.
- **Ignoring parent policies.** A narrow project binding cannot cancel broader access inherited from a folder or organization.
- **Testing with a human administrator.** Validate with the actual runtime service account and its real resource path.
- **Creating a custom role too early.** Compare predefined role permissions first and maintain custom role definitions deliberately.
:::

:::exam-lens Exam focus
- Identify the principal, permission, role, resource, and policy scope in an access requirement.
- Select service-specific roles instead of broad basic roles where possible.
- Separate Cloud SQL connection permissions from database-native privileges.
- Recognize Spanner’s resource hierarchy and evaluate database-level access needs.
:::

## Summary

- IAM roles bundle permissions and are bound to principals at resource scopes.
- Parent policies can grant inherited access to child database resources.
- Cloud SQL Client permits connection actions, not SQL data access.
- Use workload service accounts and verify the identity actually deployed.
- Spanner supports access control across projects, instances, databases, backups, and schedules.
