---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Roles, STS and cross-account access: role-based access control"
summary: "Configure cross-account role trust, scope the resulting temporary session and verify access using an authorized test role."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A reporting runner needs access across two accounts
A media company runs reports with a workload role in an operations account. Curated monthly reports live in a separate finance account. The team needs the runner to read the approved reports and leave raw data and uploads outside the access grant. Security also asks how to distinguish a runner's activity from an employee with an unrelated role in the operations account.
:::

## Define entry into the role and subsequent access separately

An IAM role has a trust policy that defines who or what can assume it. Its permission policies help determine what the resulting session can do. Temporary credentials issued by AWS Security Token Service represent the assumed role session. The underlying application should use a supported credential provider to obtain and renew temporary credentials. Employees can get temporary role sessions through identity federation. Workloads receive an appropriate role from the service that runs them, such as an EC2 instance profile, ECS task role or Lambda execution role.

For cross-account access through a role, the originating account authorizes the caller to invoke `sts:AssumeRole` on the intended destination role. The destination role's trust policy allows the originating principal to assume it subject to any conditions. After the call succeeds, AWS evaluates access attempts that use the destination role session. The trust policy does not grant access to data by itself. Review the role permissions, the resource policy, service requirements and the applicable account controls.

| Question | Configuration to inspect | Rehearsal observation |
|---|---|---|
| Can the operations runner start a finance role session? | Source permission to assume the specific finance role and destination trust | The call returns the intended role session identity |
| Can that finance session read the approved S3 object? | Destination role's requested action and resource scope, plus applicable resource rules | The known training report opens successfully |
| Can the session read an unapproved training report or upload one? | Least-privilege restrictions and resource-side controls | The service rejects the out-of-scope requests |
| Can an employee outside the approved actor group use the same path? | Originating and destination configuration for the employee's actual role | The assumption attempt is refused |

STS returns a session token and expiration with temporary access credentials. Applications need all the required pieces and a renewal plan before they expire. Keep temporary credentials out of support logs and screenshots. Where a role session already assumes another role, the CLI and API role chain limits the next session to one hour. Work that can continue longer needs an approved refresh mechanism or a different designated credential path.

## Adapt the vendor's trusted role example

The [AWS cross-account delegation tutorial](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html) describes an originating actor who assumes a role in a destination account to access S3. This sample trusts one named workload role from the originating account. The account ID and role name are placeholders. The trust policy belongs on the destination role. A separate destination permissions policy must allow the specific approved object reads.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Ask the owning account team to grant its `ReportRunnerTraining` role `sts:AssumeRole` to the intended destination role ARN. Bind the permissions in the destination account to the synthetic reports, then set the role's maximum session duration from the task. Avoid blanket trust for a team when the request names a single automation role. For traceability, review the originating event and the destination session identity in CloudTrail. Use a consistent session name or supported source identity scheme to help operators connect activity to the triggering job.

In an authorized two-account sandbox, use the [STS assume-role command](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html) with the originating profile. This example requests a short session and prints only its role identifier. It is an assumption check, separate from a test of resource actions. If the role is configured in an approved AWS CLI credential profile, run resource checks using that profile rather than displaying or manually copying temporary credentials.

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

Before testing resources, run `aws sts get-caller-identity` using the destination role profile and verify the account and role session ARN. Then read one approved training object and try the out-of-scope read or write using the same profile. A successful role assumption alone does not establish that the object read is authorized. A credential renewal problem can also stop a job even if the policies are correct. Include a test after the first short session ends and confirm the workload follows the expected renewal path.

## Keep third-party access and passing a role scoped to the task

Where a third-party service assumes customer roles on behalf of several customers, use the AWS external ID design with a value unique to the customer relationship. Configure the trust policy for the provider's expected principal and external ID. The value identifies the relationship for the trust check. Treat IAM authentication and the scoped role permissions as the controls protecting data. Ask the provider for a successful training test using the assigned ID and verify refusal when the required ID is absent in the sandbox. During offboarding, remove the trust entry and review any independent resource permissions.

Passing a role to an AWS service is a different operation. A deployment role can need `iam:PassRole` permission to choose the execution role for a Lambda function. Scope that permission to approved role ARNs and the destination AWS service where supported. The Lambda service assumes the execution role under its trust policy. The person deploying the function does not need the function's execution permissions in their own session. Include the approved execution role ARN and receiving service in the deployment review.

:::exam-lens Follow the principal through each handoff
Check who can assume the role, which session AWS creates and what the session can do. For third-party delegation, verify the expected external ID on the trust side. For service deployments, identify the role a deployer can pass and the service that will use it.
:::

## Review the caller and destination together

During the rehearsal, the source account operator checks the active identity before attempting the role switch. The destination team owns the trust policy and confirms the caller ARN. Record the ARN returned by the role assumption call, then use an approved training profile configured to assume the role for a separate, read-only destination check. A returned role ARN proves that the trust path worked. The object read proves the subsequent AWS API authorization for that object. Review the two outcomes independently.

Schedule a second rehearsal with a role that the destination never approved. The expected outcome is a failed role assumption. Preserve the expected denial alongside the successful test and the deployment decision. If the external vendor rotates to a new AWS role, update the trust conditions through the approval process and repeat both tests. When the contract ends, remove the trust entry and review any standing resource-policy grants to the vendor as well. A change to role trust alone leaves other approved access paths to review.
