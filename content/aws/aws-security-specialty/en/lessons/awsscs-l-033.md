---
id: awsscs-l-033
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: en
title: Secret lifecycle controls for application credentials
summary: Select a managed secret store, narrow retrieval access, rotate credentials,
  and prevent disclosure through deployment and logging paths.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/best-practices.html
  title: AWS Secrets Manager best practices
  checked: '2026-12-13'
  expect:
  - Store credentials and other sensitive information in AWS Secrets Manager
  - Rotate your secrets
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-a-parameter.html
  title: Parameter Store reference
  checked: '2026-12-13'
  expect:
  - For secrets such as database credentials, API keys, or tokens, we recommend AWS
    Secrets Manager
  - Only the parameter value is encrypted
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret.
  - Rotation is the process of periodically updating a secret.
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
A regional retailer receives an audit finding after a database password appears in a deployment repository. The application team also shares one database login across a batch job and two web services. You must move the credential to a controlled store, limit which workloads can retrieve it, and establish a rotation process that does not cause an avoidable outage.
:::

## What you need to know

### Choose storage by lifecycle need

A secret is sensitive data that grants access or enables cryptographic operations. Examples include database passwords, API tokens, private keys, and third-party credentials. A value does not become safe merely because it is placed in a configuration file or encoded as Base64. Treat the credential as compromised if it has been committed, pasted into a ticket, or emitted in a log. Remove the exposure path, rotate the value, and assess where prior copies may remain.

AWS Secrets Manager is designed for credentials and other secrets. Its lifecycle features include managed versions, rotation integration, fine-grained access controls, and replication. Systems Manager Parameter Store is useful for centralized configuration and also supports encrypted `SecureString` parameters. AWS recommends Secrets Manager for credentials requiring automatic rotation, cross-account access, or detailed audit controls. A `SecureString` is still appropriate for some encrypted configuration values, but it does not by itself provide a rotation workflow.

Use the operational requirement to decide. A static endpoint or a non-rotating encrypted configuration value may fit Parameter Store. A database password that must be changed on a schedule should use Secrets Manager with a tested rotation design. This is not a claim that one service is universally safer. Both rely on IAM and KMS permissions, and a principal allowed to retrieve plaintext can still disclose it.

### Retrieval rights are separate from storage

A workload should retrieve only the secret it needs. Give an application an IAM role and allow the specific read action against the specific secret ARN. Avoid broad policies such as access to every secret in an account. Separate production and non-production credentials, and avoid using a human administrator's long-lived access keys inside a service. The identity used by the workload should be short-lived and obtained through its supported AWS role mechanism.

A successful retrieval path depends on more than one permission. The caller needs permission for the Secrets Manager operation. If the secret uses a customer managed KMS key, the caller also needs the applicable KMS authorization, subject to both IAM policy and key policy evaluation. Resource policies can support cross-account access when configured with the required KMS permissions. A deny in a key policy or organization control can still block decryption. Debug the authorization chain using the secret ARN, caller identity, region, and KMS key rather than widening access account-wide.

### Rotation changes both sides of a credential

Rotation is a coordinated update: the secret store receives a new value and the target database or service accepts that value. A rotation function performs the service-specific operations. For database credentials, a workflow can create a pending credential, test it, and then mark it current after the database accepts it. The exact operations depend on the database engine and rotation strategy. Do not assume that enabling a schedule alone guarantees a safe result.

Before enabling rotation, confirm network reachability from the rotation function to the database, permission to read and update the secret, and permission to update the target credential. Check that the application retrieves current values instead of caching an obsolete value indefinitely. If a client caches secrets, set a bounded refresh interval and decide how it reacts to authentication failure. Test the entire path in a non-production environment, including rollback and alerting. Rotation can expose application defects that static credentials have hidden.

### Reduce secondary exposure

Secret values can leak through command histories, process arguments, debug logs, crash reports, build output, and support bundles. Avoid passing literal credentials on command lines. Use a secure retrieval API at runtime, keep the value in memory only as long as needed, and ensure the application never logs request objects that contain it. Do not put secret values in resource names, tags, descriptions, or parameter names. Parameter Store encrypts only the `SecureString` value; metadata remains visible to principals with metadata access.

For local work, use a separate development credential with limited data access. Do not copy production secrets into a developer environment. Repository scans can find exposures, but cannot erase existing copies, so rotate exposed values and follow the incident process.

### Compare managed storage options

| Need | Secrets Manager | Parameter Store |
|---|---|---|
| Credential with scheduled rotation | Purpose-built rotation integration | `SecureString` encrypts a value but does not supply automatic rotation |
| Centralized non-secret configuration | Can store secret values, but this may be unnecessary | `String` or `StringList` fits ordinary configuration |
| Encrypted value with KMS | Secret value encrypted using KMS-backed envelope encryption | `SecureString` value encrypted using KMS |
| Access design | IAM, resource policies, and KMS authorization | IAM parameter access and, for `SecureString`, KMS authorization |
| Metadata confidentiality | Names, descriptions, tags, and rotation settings are not secret | Parameter names and descriptions are not encrypted |

## How it works in practice

The retailer creates one secret per application boundary, such as `prod/orders/database`. The workload runs with an IAM role scoped to that secret. A separate operations role can configure rotation, while the application's role cannot change the secret or its schedule. The team first tests retrieval and rotation against a staging database. It then deploys the runtime retrieval change, confirms healthy database connections, and schedules production rotation during an observed low-traffic window.

An illustrative policy statement for the application role is deliberately narrow. Replace the example account, region, and ARN with the actual resource identifiers. The policy grants read access only; it does not allow secret creation, deletion, or rotation configuration.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["secretsmanager:GetSecretValue"],
    "Resource": "arn:aws:secretsmanager:us-east-1:111122223333:secret:prod/orders/database-AbCdEf"
  }]
}
```

The secret's encryption key and resource policy may also matter, especially for a customer managed key or cross-account use. Test as the actual application role. Do not test only with an administrator identity because its broad rights can mask missing workload permissions. Use CloudTrail and service logs to confirm the expected principal accessed the secret, while ensuring the application logs only a success or failure signal and not the returned value.

Plan rotation with measurable checks. Record its state without copying the credential into a ticket. Verify the function can reach the database and has the required role permissions. Test a new authenticated connection, application restart, cache refresh, and rejected credential response. An old open connection does not prove that new connections can authenticate.

After deployment, monitor rotation failures and authentication errors. Route alerts to an owner who can distinguish a failed rotation from an application outage. If the rotation fails before the target accepts the new value, preserve service and investigate the stage that failed. If the target changed but the secret store did not advance to the expected version, follow the documented recovery procedure for that rotation strategy. Never solve a rotation incident by printing the value into a shared terminal transcript.

:::predict A database password was committed to a deployment repository, and three workloads share it. What should the incident owner do first?
Treat the credential as exposed, rotate it at the database, move the new value to the approved secret store, and migrate workloads to distinct least-privilege access.
:::

:::warning Common pitfalls
- **Treating encrypted storage as automatic rotation.** `SecureString` protects a value at rest, but a separate process must change the target credential and stored value.
- **Granting account-wide read access.** Scope the role to the secret it needs, then add KMS permissions only when required by the selected key.
- **Rotating without testing consumers.** Validate fresh connections, caches, pools, and restart behavior before production scheduling.
- **Putting credentials in command arguments.** Shell history, process inspection, and automation logs can expose literal values.
- **Believing secret metadata is confidential.** Keep names and descriptions free of passwords, tokens, and sensitive customer details.
- **Assuming successful retrieval means safe handling.** Review application logs, traces, and error reporting so retrieved values do not escape.
:::

:::exam-lens Exam focus
- Choose Secrets Manager when credentials need managed rotation or other secret lifecycle controls.
- Distinguish secret storage from the IAM and KMS permissions required to retrieve plaintext.
- Design workload access around a role and a narrowly scoped secret resource.
- Identify metadata, command-line, and logging paths that can reveal sensitive values.
- Treat rotation as a coordinated change to the store, the target system, and application consumers.
:::

## Summary

- Secrets Manager is designed for credentials and lifecycle needs such as rotation.
- Parameter Store `SecureString` encrypts its value, but does not itself rotate a credential.
- Retrieval depends on a principal's service permissions and applicable KMS authorization.
- Rotation must work for both the credential store and the target database or service.
- Names, logs, command histories, and copied artifacts can expose information even when the value is encrypted at rest.
