---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Secure access to AWS resources: IAM identities, policies and evaluation logic"
summary: "Design a least-privilege AWS role, validate its identity policy, and verify both permitted and denied operations."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The audit asks who can download finance reports
A media company finds permanent AWS credentials on developer laptops and no clear owner for legacy access. Finance asks the team to give a reconciliation runner read access to approved reports and leave other data restricted. It also needs to show that employees use temporary sessions and that new workloads get only the permissions written in their support tickets.
:::

## Choose the identity before writing permissions

Use the AWS account root user for account-level tasks that require it. Protect its sign-in, require MFA and remove any root access keys. Keep an authorized recovery procedure for the account. In an organization that manages member account root access centrally, inspect the organization's approach to member root credentials and privileged tasks. Routine administration belongs to a separately assigned administrative role with identifiable sessions and logging.

Use federation, such as IAM Identity Center, for employees who access AWS. They sign in through the configured identity provider and get temporary sessions with the approved access. Associate MFA with the configured sign-in flow and test it using a dedicated test identity. An IAM user is a persistent identity and may be necessary for a documented legacy tool, but use least privilege and an owner-reviewed plan for any credentials it needs. An IAM group collects IAM users for assigning permissions. It cannot itself be a principal in a resource policy.

Workloads receive permissions through an IAM role supported by their compute service. The role has a trust policy that determines who or what can assume it and a permissions policy that determines what actions the resulting session can take. Keep the application role separate from the human who deploys it, so each has only its required permissions. In the finance ticket, the reconciliation job needs to read stored reports. Its deployer may need unrelated build and deployment permissions without also retaining permission to read the reports.

## Apply the policy evaluation to a concrete request

| Policy | Purpose | Question to verify |
|---|---|---|
| Identity-based policy | Grants selected permissions to a user, group or role | Is the requested action allowed for the exact resource? |
| Resource-based policy | Controls which principals can reach a supported resource | Does the resource trust the intended identity or account? |
| Permissions boundary | Limits the identity-based permissions a user or role can receive | Is the delegated identity constrained to the approved set of permissions? |
| Service control policy | Sets a maximum permission boundary for covered accounts in an organization | Does the guardrail permit the activity in that member account? |
| Resource control policy | Sets available permissions on covered resources in an organization | Does the resource-side guardrail permit the requested resource operation? |
| Session policy | Limits permissions for a temporary session | Does the action fit the current session scope? |

Start with the exact request. Record the principal, action, resource and any condition values that the policy uses. Requests lack permission by default. An applicable explicit deny overrides an allow. For an identity allowed through an identity policy, evaluate its permissions boundary and applicable organization controls as well as that policy. In a real configuration, a resource policy or cross-account trust and a service-specific authorization requirement can also affect the result. Use the evaluation documentation for which policies apply to that principal and resource rather than treating a small exercise as a full AWS policy simulator.

When delegating role creation, require an approved permissions boundary where applicable and limit who can change the boundary or trust relationship. A permissions boundary alone grants no permission. If the role needs a new data path, review the permission request against the expected workload and preserve the prior working policy version. Evaluate a customer managed policy's reuse and scope before installing a broad managed policy in an entire group.

## Adapt the vendor's S3 policy example

The [Amazon S3 identity-based policy examples](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) show object permissions restricted to a prefix. This adaptation is for the job runner that retrieves objects with known keys in the approved training prefix. Save it as `reports-read.json` in a practice directory. The bucket name is illustrative. S3 bucket listing uses a bucket ARN and the `s3:ListBucket` action. Reading a known object instead uses `s3:GetObject` and an object ARN. The runner's ticket requires object reads without a separate listing operation.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

The [AWS CLI policy validation example](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html) uses IAM Access Analyzer's `validate-policy` command. This variant explicitly selects `IDENTITY_POLICY` because the example is intended for a role's permissions. Run with an authorized AWS CLI v2 identity in a sandbox. The command analyzes the local document and does not attach it or grant permission.

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

Inspect the validation findings and compare the allowed action and ARN to the job ticket. Validation checks the document against IAM policy grammar and best practices. Verify real access separately because the result does not represent every policy and access condition in a deployed account. In a sandbox with synthetic reports, assume the training role and read a known object in `approved/`. Try a known object in another test prefix and verify that access is denied. Also check that a write operation remains outside the permitted actions. If the approved read fails, examine the exact principal and request context, the role permissions and the controls on the bucket. Record the observed results without exposing report contents.

Keep the job's permissions evidence current. The role owner reviews the approved action list and removes privileges when the job changes. IAM Access Analyzer findings, CloudTrail activity and last-accessed data can inform review. Some operations are infrequent, such as periodic recovery. Verify those use cases with the responsible team before deciding whether an apparently unused permission is safe to remove. A review distinguishes access needed in routine operations from emergency access governed by a separate workflow.

:::exam-lens Match policy type to the access decision
Identify the actor and exact request. A trust policy controls who can assume a role. Identity or resource policies provide permissions, and boundaries and organization controls limit scope where applicable. A verified least-privilege design includes successful expected access and evidence that out-of-scope actions are refused.
:::

## Retest when the workload or path changes

Run the policy check with the same role the workload will use. A developer running a command with an administrative profile exercises a different set of permissions and cannot verify the deployment. Set up two objects from the same training bucket. Put one inside the approved prefix and one beside it. The allowed read should return the approved object. The adjacent read should return an authorization error. Record the role ARN, bucket and object key for each test. Keep object contents out of the ticket.

The change owner can then review a common follow-up. The workload needs to find reports using a date prefix. Adding `s3:ListBucket` against the approved bucket is a separate change from adding `s3:GetObject` to an object ARN. Evaluate the intended prefix filter and include a listing attempt against a neighboring prefix in the next test. Keep the permissions for the previously deployed read path in place throughout the test.
