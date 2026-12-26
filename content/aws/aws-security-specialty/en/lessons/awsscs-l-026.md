---
id: awsscs-l-026
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: en
title: Authenticate workloads without long-lived AWS keys
summary: Select role credentials, OIDC federation, or cross-account role assumption
  for machine identities.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2.html
  title: Use an IAM role to grant permissions to applications running on Amazon EC2
    instances
  checked: '2026-12-13'
  expect:
  - use an IAM role to manage temporary credentials
  - role credentials are temporary and updated automatically
  - instance profile
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_oidc.html
  title: OIDC federation
  checked: '2026-12-13'
  expect:
  - do not store AWS credentials long-term
  - JSON Web Token (JWT)
  - map to an IAM role
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp.html
  title: Temporary security credentials in IAM
  checked: '2026-12-13'
  expect:
  - generated dynamically
  - limited lifetime
  - AWS Security Token Service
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
A software company runs a document processor on Amazon EC2, deploys infrastructure from a hosted CI system, and operates a reporting service in a separate AWS account. A former deployment key was copied into a build variable and remained active after the project moved teams. The security team needs each workload to prove its identity without storing reusable IAM access keys in code or image files.
:::

## What you need to know

### Workload identities should use roles

An IAM role is an identity with permissions that a trusted principal can assume. Unlike an IAM user with a long-term access key, a role produces temporary credentials through AWS STS or a service-integrated credential mechanism. Temporary credentials contain an access key ID, secret access key, and session token, and have an expiration. AWS SDK credential providers can obtain and refresh supported credentials for many compute environments without application code embedding the keys.

For Amazon EC2, attach a role through an instance profile. It makes the role available through instance metadata, where credentials are temporary and updated before expiration. Applications should use an AWS SDK or supported credential provider that refreshes credentials instead of copying them into a file. Processes on one instance share its role, so use a separate service-level role or deployment boundary when workloads need distinct permissions. An untrusted process with access to instance credentials can use that role.

### Use OIDC for supported external workloads

OpenID Connect (OIDC) federation lets an external workload present a JSON Web Token (JWT) from a configured identity provider. AWS validates the token under the configured trust and returns temporary credentials for a role. This is useful for CI/CD workflows, automated scripts, and other supported environments where the workload identity provider can issue the expected token. The pipeline does not need a permanent AWS secret stored as a repository or organization variable.

The role trust policy is critical. It should trust the intended OIDC provider and constrain claims that identify the workload, such as the expected repository, audience, branch, or environment when those claims are available and appropriate for the provider. A trust policy that accepts any token from a broad provider may allow another workload to obtain the role. The role's permissions policy then limits the actions the workload can take. The trust policy answers who can assume the role. The permissions policy answers what the resulting session can do.

Do not treat a JWT as an AWS credential or as proof that any AWS role is appropriate. AWS evaluates the configured provider and role trust conditions. The token must have the expected issuer, audience, and relevant subject claims. A deployment should request the token only for a protected job, and the role should allow only the resources and API operations needed for that job. Use a separate role for different pipelines or environments when their permissions or trust boundaries differ.

### Choose the right credential route

Choose the authentication strategy based on workload location and identity control. EC2 can use an instance role. A compatible hosted build system can use OIDC. Cross-account workloads can assume a trusted target role when the source principal may call STS. Developers can obtain temporary role credentials through an approved local profile.

Long-lived IAM keys are hard to inventory and rotate, and can leak through images, logs, or build output. If a legacy integration cannot use federation yet, store its secret in an approved secrets system, restrict and monitor access, rotate it, and track its removal.

Temporary credentials expire, but do not assume expiration is the only incident response control. AWS evaluates permissions for each request, so changing role permissions can restrict credentials already issued. Record role session names and workload identity context so investigations can distinguish deployment jobs and services.

### Separate workload authentication from authorization

Authentication proves which workload made a request. Authorization comes from the role's permissions and applicable resource and organization policies. Successful role assumption confirms trust, but does not prove that S3 or a KMS key policy permits the requested access.

For cross-account access, the target role trust policy must allow the source principal, and the source principal needs permission to call `sts:AssumeRole` for that role. Both accounts participate in the trust design. Some third-party arrangements also use an external ID to address the confused deputy problem, but it does not replace a validated principal and narrowly scoped permissions.

| Workload location | Preferred identity path | Credential handling |
|---|---|---|
| Amazon EC2 application | Instance profile with an IAM role | SDK retrieves and refreshes temporary credentials |
| Hosted CI/CD system with OIDC support | OIDC provider and tightly scoped role trust | Job exchanges an identity token for temporary credentials |
| Workload in another AWS account | Target account role assumed by authorized source role | STS session scoped by trust and permissions |
| Legacy system without federation support | Managed secret as a transitional control | Limit, monitor, rotate, and plan removal |

## How it works in practice

For the document processor, create a role trusted by the EC2 service and give it only the required object actions on the application bucket prefix. Attach the role to the instance through an instance profile. Configure the application to use the normal SDK credential provider chain. Do not set `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` in the image. During a deployment, confirm that the process can read its required objects and cannot list unrelated buckets or write to protected prefixes.

For a CI workflow, create or validate an IAM OIDC provider for the CI issuer. Create a deployment role whose trust policy names that provider and conditions the allowed audience and subject to the intended repository and deployment context. The CI job requests an identity token, calls STS to exchange it for temporary credentials, and runs its deployment commands with that role. Keep production and test roles separate if the job identities or privileges differ. Review the rendered trust policy and test both an allowed job and a job from an unauthorized repository or branch.

For the reporting service in a separate account, let its execution role assume a target role in the data account. The source role needs permission to request that specific role. The target role trust policy identifies the source account or role and any necessary conditions. The target role permission policy grants only the read access to required reporting data. Test the data account's resource and key policies too. A successful `AssumeRole` does not bypass a restrictive resource policy or KMS key policy.

When diagnosing a failure, separate token acquisition, role assumption, credential refresh, and service authorization. An expired or rejected OIDC token points to issuer, audience, subject, or job configuration. An STS access denied response points to trust or source permissions. Credentials that work initially and fail later may indicate that the application cached them rather than using a refreshing provider. A service-level access denial after role assumption requires review of identity policies, resource policies, permission boundaries, and organization controls.

:::predict Evidence check: A build runner currently stores an IAM access key in its configuration, and the workload supports OIDC federation. What credential path should replace the stored key?
Configure the workload to obtain temporary role credentials through the supported OIDC trust relationship. Restrict the role trust to the expected identity claims and grant only the build actions required. Validate credential issuance and permissions, then revoke and remove the long-lived key from the runner configuration.
:::

:::warning Common pitfalls
- **Embedding an IAM access key in a container image.** Use a role or OIDC flow so the workload obtains temporary credentials at runtime.
- **Giving the EC2 role permissions for every process on a shared host.** Separate workloads or use service-level roles where available.
- **Trusting an OIDC issuer without claim conditions.** Restrict which workload identity can exchange its token for the role.
- **Assuming the role trust policy grants service permissions.** Trust controls assumption; permissions policies control actions.
- **Caching temporary credentials past their expiration.** Use a supported provider that refreshes them and handle refresh errors.
- **Assuming an assumed role guarantees access to a resource.** Check resource policies, KMS key policies, and organization controls as well.
:::

:::exam-lens Exam focus
- Replace embedded long-term keys with workload roles and temporary credentials.
- Match EC2 applications to an instance profile and role-based credential delivery.
- Use OIDC federation for compatible external automation without stored AWS secrets.
- Evaluate both the caller's authority to assume a role and the target role's trust policy.
- Troubleshoot authentication failure separately from authorization failure.
:::

## Summary

- Prefer temporary role credentials for people and workloads that access AWS.
- EC2 applications can receive role credentials through an instance profile and metadata.
- OIDC allows a compatible external workload to exchange a JWT for role credentials.
- Trust conditions identify who may assume a role; permissions policies limit the session's actions.
- Cross-account and resource access must satisfy controls on both sides of the request.
