---
id: gdp-l-021
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.1
lang: en
title: Apply least-privilege access to data workloads
summary: Scope identities and roles to the data tasks people and services must perform.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/iam/docs/choose-predefined-roles
  title: Find the right predefined roles | IAM
  checked: '2026-12-13'
  expect:
  - select the role or roles that contain the fewest permissions
- url: https://docs.cloud.google.com/storage/docs/uniform-bucket-level-access
  title: Uniform bucket-level access | Cloud Storage
  checked: '2026-12-13'
  expect:
  - Uniform bucket-level access
- url: https://docs.cloud.google.com/storage/docs/access-control/iam
  title: Identity and Access Management | Cloud Storage
  checked: '2026-12-13'
  expect:
  - IAM allows you to control who has access to the resources in your Google Cloud project
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario
A retail analytics group lets analysts query curated BigQuery datasets and lets an ingestion service write daily extracts to Cloud Storage. A recent audit found that several analysts inherited broad project roles and a bucket still used object ACLs. The data owner needs a repeatable way to reduce access while preserving required reporting and ingestion tasks.

## What you need to know

### Start with the principal and task
An IAM principal can be a user, group, or service account. A role is a collection of permissions, and a policy binding grants a role to a principal on a resource. Access can inherit through the resource hierarchy, so a project-level grant may affect many datasets and buckets. Before changing policy, identify the principal, required action, target resource, and any inherited grant. A role’s name alone does not show whether it is appropriately scoped.

Google recommends choosing predefined roles that contain the fewest permissions needed for a known job function. Basic roles such as Owner, Editor, and Viewer apply broadly and can grant more access than a data task requires. Prefer service-specific predefined roles at the narrowest useful resource level. If no predefined role matches, a custom role can contain the needed permissions, but it creates maintenance responsibility when services add permissions or workflows change.

BigQuery tasks often need different capabilities. A person who runs queries needs permission to create query jobs in a project and read the relevant dataset. A steward who changes dataset access needs a separate administrative capability. A pipeline service may need to write to one destination dataset without browsing unrelated project data. Granting broad BigQuery administration to every analyst hides these distinctions and expands the effect of compromised credentials.

### Understand Cloud Storage access systems
Cloud Storage supports IAM and Access Control Lists. With fine-grained access, both systems can grant access. A user may therefore retain object access through an ACL even after an IAM role is removed. Uniform bucket-level access disables ACLs so access is granted through IAM. It simplifies centralized review and is required for features such as IAM Conditions on a bucket and managed folders.

Uniform access changes an existing bucket’s behavior. Before enabling it, review ACL usage and identify principals who rely on object ACLs. Migrate required access to equivalent IAM grants at an appropriate scope. An IAM grant at the bucket level applies to objects throughout that bucket, so it may be too broad when groups of objects have different access needs. Separate buckets or use supported managed folders where the design requires distinct access boundaries. Do not flip the setting during an incident without understanding the effect.

### Keep identity ownership clear
Human access is usually easier to review through groups tied to job functions than through direct grants to many individual accounts. Remove access from the group or role when a person changes duties. For an automated pipeline, use a dedicated service account rather than a human credential. Give it only the access needed for the source and destination, and review who can impersonate or administer that service account.

A permission error does not automatically justify granting a broad role. Identify the denied permission from the error or audit record and confirm which API operation needs it. The principal might have the right role on the wrong resource, lack an inherited permission, or be using a different identity than expected. Test with the intended identity in a controlled environment and record the reason for any additional permission.

| Requirement | Access design | Review question |
|---|---|---|
| Analysts query selected datasets | Query job permission plus dataset read access | Can they read only the approved datasets? |
| Ingestion writes curated output | Dedicated service account with scoped write access | Can it modify unrelated data? |
| Object access is centrally governed | Uniform bucket-level access with IAM | Have ACL-dependent users been identified? |
| Different teams handle separate data | Separate resources or managed folders where appropriate | Does the binding cover only the intended group? |
| An exceptional permission is required | Narrow role or reviewed custom role | Is the permission still needed after the task? |

### Use audit evidence to manage change
Before modifying a policy, export or inspect the current bindings and note inherited access. Review Cloud Audit Logs for relevant access administration changes and use policy analysis tools where available to understand effective access. A policy change should identify the principal, role, resource, task, approver, and review date. After the change, verify the intended workflow and confirm that unrelated access was not retained through another binding or ACL.

## How it works in practice

The team separates three responsibilities. Analysts belong to a group that can create query jobs and read the curated dataset. The ingestion service account writes to a dedicated landing bucket and a curated destination dataset. Dataset stewards manage access through a separate approved role. The team inspects inherited project bindings first, because a narrower dataset grant will not remove capabilities granted at the project level.

For Cloud Storage, the bucket owner checks the ACL usage metric and inventories object ACLs. The team maps each legitimate reader to a group and decides whether data with different audiences should move to separate buckets. After testing, the owner enables uniform bucket-level access in a maintenance window, then validates access with representative analyst and service identities. If a workflow fails, the team checks the denied permission and the effective policy before adding a narrowly scoped grant.

A safe review record might contain the following fields:

```text
Principal: group:analytics-readers@example.org
Task: query curated sales tables
Resource: project reporting-prod, dataset curated_sales
Grant: approved BigQuery data-reading role plus query-job permission
Reason: weekly operational reporting
Review date: 2026-12-13
Owner: data platform lead
```

The role names and precise permissions must be checked against the current role reference and the organization’s data design. The example is a review format, not a universal grant recipe. A group that reads one dataset should not automatically receive project-wide access merely because a console workflow is easier with a broader role.

For the ingestion account, verify both sides of the transfer. It needs permission to read the incoming objects and write the intended BigQuery destination. It should not be able to change bucket policies or grant itself additional access unless that is an explicit administrative requirement. Protect service account keys by avoiding downloadable keys when workload identity or another managed authentication method is available. Review which humans can impersonate the account, because impersonation can effectively exercise the account’s data permissions.

After rollout, test a successful analyst query, a permitted object upload, and a denied operation outside each role’s purpose. A denied test should use a controlled nonproduction resource and a dedicated test identity. Keep audit logs and a rollback plan available during the policy transition. If access is lost, restore only the binding required to resume the documented task, then investigate the missing permission before broadening the policy.

## Common pitfalls

- **Granting Owner or Editor to fix a single denied operation.** Find the required permission and grant the narrowest suitable role at the needed scope.
- **Reviewing IAM but ignoring ACLs.** Fine-grained Cloud Storage access can allow an object through either system.
- **Enabling uniform access without migration planning.** Inventory ACL-dependent workflows and map legitimate access first.
- **Granting project access for one dataset.** Use resource-level bindings where supported and inspect inherited permissions.
- **Using an employee account for automation.** Assign a dedicated service identity with an accountable owner.
- **Assuming a service account is safe because it has no password.** Review its role bindings and who can impersonate it.

## Exam focus

- Explain how IAM principals, roles, permissions, and resource scope relate.
- Select a predefined role with only the permissions needed for the task.
- Distinguish Cloud Storage IAM from ACL access and describe uniform bucket-level access.
- Recognize inherited project permissions and service-account impersonation as access paths.
- Plan a migration and verification before changing an existing bucket’s access model.

## Summary

- Derive access from the principal’s job and the smallest resource scope that supports it.
- Review inherited grants and alternate access mechanisms before removing a role.
- Uniform bucket-level access makes IAM the access system for bucket objects after ACL review.
- Dedicated service accounts should have task-specific permissions and a named owner.
- Verify both allowed and denied behavior and retain a review record.
