---
id: awsdeng-l-024
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-1
lang: en
title: Separate IAM identity access from Lake Formation data grants
summary: Trace an analyst's request through IAM, Lake Formation, the Data Catalog, and the registered S3 location.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/permissions-reference.html
  title: Lake Formation personas and IAM permissions reference
  checked: '2026-12-13'
  expect:
  - Data analyst
  - Has only enough permissions to run queries
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/access-control-underlying-data.html
  title: Underlying data access control
  checked: '2026-12-13'
  expect:
  - permissions always work in combination with AWS Identity and Access Management (IAM) permissions
  - lakeformation:GetDataAccess
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain4.html
  title: 'Content Domain 4: Data Security and Governance'
  checked: '2026-12-13'
  expect:
  - 'Task 4.1: Apply authentication mechanisms'
  - 'Task 4.2: Apply authorization mechanisms'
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
A regional retailer gives its finance analysts access to a shared sales lake through Athena. An analyst can open the query editor but receives an access denied error when selecting a Data Catalog table. The platform team needs to determine whether the missing permission belongs to IAM, Lake Formation, or the role that reads the registered S3 location.
:::

## What you need to know

### Authentication identifies the principal

Authentication answers which principal made a request. In AWS, a workload normally uses an IAM role session, while a person may use a federated role session or another supported identity. The resulting principal is evaluated against permissions for the requested service operation. A successful sign-in or role assumption does not grant permission to read every data set.

For a data lake, keep the identity path visible. An analyst may authenticate through an identity provider and receive a role session. Athena evaluates whether that principal can call the required Athena operations. Glue Data Catalog calls and Lake Formation authorization are additional checks. Do not treat the ability to open a console page as proof that a query can read table data.

### Authorization has more than one layer

IAM policies authorize AWS API operations and resources. Lake Formation permissions authorize access to Data Catalog databases and tables, and can control access to underlying data through integrated services. A request can therefore pass one layer and fail another. The effective result is constrained by all applicable policies and permissions, including explicit denies and resource policies where present.

For Lake Formation governed access to S3 data, the principal generally needs the appropriate catalog permission, such as `SELECT` on the table, and the IAM permission `lakeformation:GetDataAccess`. The S3 location must be registered with Lake Formation. The role used for registration must itself have the S3 access needed for the location. Lake Formation can then provide scoped credentials to an integrated service. This does not mean every analyst should receive direct S3 object permissions.

An important diagnostic distinction follows. A missing `athena:StartQueryExecution` permission prevents query submission. Missing `glue:GetTable` or related catalog access can prevent metadata lookup. Missing Lake Formation `SELECT` can block table access even when the query engine is available. Missing `lakeformation:GetDataAccess`, a broken registered-location role, or a KMS authorization issue can prevent the integrated service from reading the files. Identify the failed call and principal before changing policy.

### Choose narrow roles and grants

Use separate roles for different responsibilities. A data analyst needs query actions and data permissions for assigned tables. A data engineer may need to create catalog metadata or run crawlers. A data lake administrator can administer Lake Formation settings and grants. An IAM administrator manages identities and IAM policies. These roles are not interchangeable. An IAM administrator does not automatically become the Lake Formation administrator persona, and a Lake Formation administrator added later does not automatically gain `SELECT` on every existing table.

Prefer workload roles and federated access over long-lived credentials. Grant only the actions, resources, databases, tables, and locations needed for the job. Avoid attaching broad administrator policies to resolve a single denied query. Broad access hides the missing layer and makes future review harder. In cross-account designs, also verify the sharing configuration and recipient authorization rather than assuming a local grant is enough.

### The direct S3 path is a separate access route

Lake Formation controls access through supported integrated services. Its permissions model does not block a principal that separately has IAM or bucket-policy access to the S3 objects through the S3 API or console. If analysts are meant to query through Athena only, review direct S3 permissions as part of the design. Remove unnecessary direct access or enforce an appropriate bucket policy. Otherwise, a table filter or Lake Formation table grant may not constrain a user who can fetch the objects directly.

This boundary is useful during both design and incident response. First establish which service path the user took. Then inspect that path's identity and permissions. Do not infer that a Lake Formation grant protects an object from every possible S3 request.

## How it works in practice

The platform team receives a ticket for role `FinanceAnalyst`. The role can start Athena queries, but a query against `curated.monthly_sales` fails. Use a staged investigation rather than granting administrator access.

1. Confirm the role session identity used by the query. Check the caller and account in the request or CloudTrail event. Verify the analyst assumed the intended role and the query is in the expected Region.
2. Confirm IAM permits the Athena query workflow and required catalog reads. Do not add `s3:GetObject` automatically. The intended Lake Formation path can supply data access through the registered location role.
3. In Lake Formation, inspect the principal's grants on database `curated` and table `monthly_sales`. Confirm the necessary `SELECT` permission and any data filter expected for finance.
4. Confirm the registered S3 location covers the table's actual prefix. Inspect the registration role's trust and S3 permissions. If objects use SSE-KMS, confirm the role can use the key as required.
5. Confirm the querying principal has `lakeformation:GetDataAccess` when required by the integrated query path. Retry with a controlled query and retain the result and audit events.

The target permissions are conceptually split like this. The policy is illustrative, and its resource scope must be replaced with the account's exact resources and validated against the service workflow.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["athena:StartQueryExecution", "athena:GetQueryExecution"],
      "Resource": "*"
    },
    {
      "Effect": "Allow",
      "Action": ["lakeformation:GetDataAccess"],
      "Resource": "*"
    }
  ]
}
```

IAM permission alone is not the table grant. In Lake Formation, grant `SELECT` only on the approved table, or associate a data filter when the analyst's view must be narrower. The registered-location role provides the service's underlying storage access. Keep those three responsibilities distinct so a review can identify which team owns each boundary.

When using the console, inspect **Lake Formation, Data permissions** for the selected principal and resource. Then inspect **Data lake locations** to confirm the S3 path and role. In IAM, inspect the assumed role's attached and inline policies, permissions boundary, session policy, and any relevant explicit deny. Use CloudTrail events to identify the API operation and principal that was rejected. Avoid editing production permissions until the failing check is understood.

| Control layer | What it authorizes | Typical review question |
| --- | --- | --- |
| Identity provider or role assumption | Which principal receives a session | Did the analyst assume the expected role in the right account? |
| IAM | AWS API actions and resource access | Can the principal call the query and catalog APIs? |
| Lake Formation | Catalog data permissions and filters | Does the principal have `SELECT` on this table? |
| Registered-location role | Service access to the backing S3 location | Does the role cover the correct prefix and encryption key? |
| S3 policy and IAM S3 access | Direct object API access | Can the user bypass the intended analytics path? |

:::predict An analyst can see a table in the catalog but cannot read approved rows through Athena. What should the administrator compare before granting any additional rights?
Identify the active principal, failed operation and resource. Compare IAM permissions, Lake Formation grants and the query result location with a working authorized path. Seeing metadata does not prove access to the data.
:::

```oca-lab
{
  "id": "awsdeng-024-review",
  "type": "branch",
  "title": "Trace an analyst denial",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The query reads the source but fails while writing results. Where should the owner look?",
      "choices": [
        {
          "label": "Grant access to more source columns.",
          "verdict": "avoid",
          "outcome": "Result writes still fail.",
          "explain": "Additional columns do not change destination access."
        },
        {
          "label": "Check the configured result location and its write permissions.",
          "verdict": "best",
          "outcome": "The review targets the failed operation.",
          "explain": "The source read already succeeded.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A scoped fix allows the approved report to run. Which verification completes the review?",
      "choices": [
        {
          "label": "Test again using an administrator account.",
          "verdict": "avoid",
          "outcome": "The analyst's restrictions remain untested.",
          "explain": "A different identity has different permissions."
        },
        {
          "label": "Check that excluded data remains unavailable to the same principal.",
          "verdict": "best",
          "outcome": "The test verifies the intended boundary.",
          "explain": "A successful report establishes only the allowed operation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Adding `s3:GetObject` to the analyst role as the first fix. This can create a direct path around Lake Formation controls. Diagnose the integrated-service path first.
- Assuming a successful console login implies data authorization. Authentication establishes identity; IAM and Lake Formation still evaluate the operation.
- Giving a user `AdministratorAccess` because a query failed. This obscures the missing permission and creates unnecessary access.
- Granting database access but overlooking a table grant or data filter. Review the exact catalog resource and permission type.
- Treating the registration role and analyst role as one identity. They perform different jobs and should be reviewed separately.
- Assuming all analysts use Lake Formation. Confirm the S3 bucket policy and direct IAM permissions because those can create another access route.
:::

:::exam-lens Exam focus
- Separate authentication from authorization. A principal can be correctly authenticated and still be denied a data operation.
- Distinguish IAM API permissions from Lake Formation data permissions.
- Trace integrated access through the catalog, Lake Formation, and the registered S3 location role.
- Use least privilege for analyst, engineer, and administrator responsibilities.
- Recognize that direct S3 access is a separate route that Lake Formation table grants do not automatically eliminate.
:::

## Summary

- Authentication identifies the caller; authorization decides what that principal may do.
- Lake Formation grants do not replace IAM permissions for service API calls.
- Integrated data access can require `lakeformation:GetDataAccess` and a correctly configured registered-location role.
- The analyst, data engineer, Lake Formation administrator, and IAM administrator have different duties.
- Direct S3 permissions must be reviewed separately from Lake Formation table permissions.
- Diagnose the denied operation and principal before changing access policy.
