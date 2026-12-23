---
id: dva3-l-2.2b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.2]
lang: en
title: "Managing sensitive data in code: Secrets Manager, Parameter Store and AppConfig"
summary: "Keep passwords, API keys and configuration out of source code: AWS Secrets Manager with rotation, Systems Manager Parameter Store SecureString, AWS AppConfig, and caching secrets in Lambda."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-13
    expect: ["secret", "rotation"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-13
    expect: ["rotation", "lambda"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
    title: "AWS Systems Manager Parameter Store"
    checked: 2026-12-13
    expect: ["securestring", "parameter"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
    title: "Managing parameter tiers (Parameter Store)"
    checked: 2026-12-13
    expect: ["advanced"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
    title: "Use AWS Secrets Manager secrets in AWS Lambda functions"
    checked: 2026-12-13
    expect: ["extension", "cache"]
  - url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
    title: "What is AWS AppConfig?"
    checked: 2026-12-13
    expect: ["feature flag", "rollback"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
    title: "Help protect sensitive log data with masking (CloudWatch Logs)"
    checked: 2026-12-13
    expect: ["audit and mask sensitive data", "logs:Unmask", "not masked"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Rotated database password breaks workers caching old secrets
A security review of a payments service finds three problems. The database password is in a `config.py` file in the repository. A third-party API key sits in a Lambda environment variable in plain text, and it has not changed in two years. A feature switch that turns on a new checkout flow is a hard-coded `if` statement, so turning it off during an incident needs a full deployment. The ticket asks the team to move secrets out of code, rotate the database password automatically, and make the feature switch changeable without a release. This lesson covers the three AWS services that solve those findings and how a developer reads from them safely.
:::

## Compare Secrets Manager, Parameter Store, and AppConfig

### What counts as sensitive data

Sensitive data in application code includes database credentials, API keys and OAuth client secrets, signing keys, connection strings with embedded passwords, and personal data that the app handles (names, emails, card data). The developer objective has three parts: keep secrets out of source code and build artifacts, retrieve them at run time with least privilege, and protect sensitive values in logs and outputs (masking, sanitizing). A secret in a Git history stays there even after a later commit deletes it, so the fix for a leaked secret is always **rotation**, not just deletion.

### AWS Secrets Manager

Secrets Manager stores secrets (text or JSON key-value pairs), encrypts them with an AWS KMS key, controls access with IAM and resource policies, and logs every retrieval in AWS CloudTrail. Its main developer features:

- **Rotation**: Secrets Manager can rotate a secret on a schedule. For Amazon RDS, Aurora, Redshift and DocumentDB credentials there are managed rotation options. For other secrets, rotation runs a **Lambda rotation function** that you write or take from AWS templates. The function follows four steps: create a new version of the secret, set it on the database or service, test it, and finish by moving the `AWSCURRENT` label to the new version.
- **Versions and staging labels**: each secret has versions. `AWSCURRENT` marks the version clients should use, `AWSPREVIOUS` the one before it, and `AWSPENDING` the one being rotated in. Clients that always ask for `AWSCURRENT` pick up the new value without a code change.
- **Cross-account access** works with a resource policy on the secret plus a customer managed KMS key whose key policy allows the other account (the AWS managed key cannot be shared).
- **Retrieval**: `GetSecretValue` from the SDK. To avoid one API call per request, cache the value: the AWS SDK caching libraries, or the **AWS Parameters and Secrets Lambda Extension**, which runs inside the Lambda execution environment and serves cached values over a local HTTP endpoint.

### Systems Manager Parameter Store

Parameter Store holds configuration values in a hierarchy such as `/payments/prod/db/host`. Parameter types are `String`, `StringList` and `SecureString`. A **SecureString** value is encrypted with a KMS key, and you read it decrypted with `GetParameter --with-decryption`, which needs both `ssm:GetParameter` and `kms:Decrypt` permissions. Parameters come in two tiers: **Standard** (no extra charge, smaller values) and **Advanced** (larger values, parameter policies such as expiration, and a charge per parameter). Parameter Store has no built-in rotation. Teams often store non-secret configuration in Parameter Store and secrets that need rotation in Secrets Manager. CloudFormation templates can reference both with dynamic references (`{{resolve:ssm:<parameter-name>}}` and `{{resolve:secretsmanager:<secret-name>}}`), which keeps values out of the template text.

### AWS AppConfig

AWS AppConfig, a capability of Systems Manager, deploys **application configuration and feature flags** to running applications without a code deployment. You create an application, an environment (for example `prod`), and a configuration profile (feature flags or free-form JSON or YAML). A **deployment strategy** controls how fast the new configuration reaches clients (for example linear over 10 minutes with a bake time), and AppConfig can roll back automatically if a CloudWatch alarm fires during the deployment. Validators (a JSON schema or a Lambda function) reject a bad configuration before it goes out. Applications fetch configuration through the AppConfig data API, or in Lambda through the AppConfig Lambda extension, which caches it.

### Choosing between them

| Need | Best fit | Why |
|---|---|---|
| Database password that must rotate | Secrets Manager | Built-in rotation with Lambda, staging labels |
| Third-party API key shared by several services | Secrets Manager | Resource policy, cross-account, audit trail |
| Non-secret settings (hostnames, table names) | Parameter Store String | Hierarchy, no extra charge in the Standard tier |
| A secret value with no rotation need, low cost | Parameter Store SecureString | KMS encryption, IAM control |
| Feature flags and runtime switches | AWS AppConfig | Gradual rollout, validation, alarm rollback |
| Value needed only at deploy time in a template | CloudFormation dynamic reference | Value never stored in the template |

### Environment variables and their limits

Lambda environment variables are encrypted at rest with a KMS key, but anyone with permission to view the function configuration can read them, and they appear in tools that dump function settings. They are fine for non-secret configuration such as a table name. For a secret, store a **reference** (the secret name or ARN) in the environment variable and fetch the value at run time.

### Keeping sensitive data out of logs

Structured logs help debugging, but a log line that prints a whole request can leak tokens, passwords or personal data. Mask fields before logging (for example keep the last four digits of a card), never log the `Authorization` header, and use CloudWatch Logs **data protection policies** to detect and mask sensitive data patterns in log groups. Do not return stack traces with secrets to API clients.

### Mask sensitive data in logs

Treat logs as another data store. Remove unnecessary PII and PHI before logging. CloudWatch Logs data protection policies can audit and mask selected managed or custom data identifiers in ingested events. Masking applies at supported egress points, while principals with `logs:Unmask` can view the original. A policy does not retroactively mask events ingested before it was configured, and detection depends on the selected identifiers and patterns. Keep application-side minimization and access control in place.

- Application: omit or redact fields before logging
- CloudWatch Logs: audit and mask selected identifiers at ingestion
- IAM: restrict logs:Unmask to approved responders

## Cache secrets carefully and refresh on authentication failure

The team fixes each finding.

**1. Move the database password to Secrets Manager with rotation.**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

The function's execution role gets only this permission (plus `kms:Decrypt` on the key if it is customer managed):

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. Read it from Lambda with caching.** With the AWS Parameters and Secrets Lambda Extension added as a layer, the function reads from the local endpoint, and the extension refreshes the cache by its time-to-live:

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

Without the extension, the same idea works with the SDK: call `get_secret_value` once outside the handler and refresh it on an authentication failure, so a rotation does not break the running function.

**3. Replace the plain-text API key variable.** The key moves into Secrets Manager. The Lambda environment variable now holds only `API_KEY_SECRET=payments/prod/partner-key`. The old key is revoked at the partner, because it was exposed.

**4. Move the feature switch to AppConfig.** A feature flag profile `checkout` holds `{"newFlow": {"enabled": false}}`. The team deploys a change to `true` with a linear strategy and a CloudWatch alarm on the checkout error rate. If the alarm fires, AppConfig rolls back the flag without a code release.

**5. Non-secret settings.** Table names and the partner API base URL go to Parameter Store under `/payments/prod/`, read once at cold start with `get_parameters_by_path`.

:::predict Which AWS service adds built-in automated secret rotation and cross-account secret management?
AWS Secrets Manager provides built-in rotation workflows (via Lambda) alongside KMS encryption and resource policies.
:::

:::warning Avoid placing plain secrets in Lambda environment variables without review
- **Deleting a leaked secret from the code without rotating it.** It stays in the repository history and in old build artifacts. Rotate first, then clean up.
- **Fetching the secret on every request.** It adds latency, cost and the risk of throttling. Cache it with the SDK cache or the Lambda extension and refresh on failure.
- **Granting `secretsmanager:*` on `*`.** Scope the role to the secret ARN and to `GetSecretValue`. Add `kms:Decrypt` only for the key that protects it.
- **Sharing a secret across accounts with the AWS managed key.** Cross-account access needs a customer managed KMS key.
- **Reading a SecureString without decryption.** The call returns the ciphertext unless you pass `WithDecryption`, and the role also needs `kms:Decrypt`.
- **Logging whole events.** Tokens and personal data land in CloudWatch Logs. Mask fields and use data protection policies.
:::

:::exam-lens Pick Secrets Manager versus Parameter Store versus AppConfig
- Choose Secrets Manager when the scenario says rotation, RDS credentials or cross-account secrets; choose Parameter Store for hierarchical configuration and low-cost SecureString values.
- Choose AppConfig for feature flags and configuration changes without redeployment, with gradual rollout and rollback.
- Know how a Lambda function reads secrets efficiently (caching, the extension) and which IAM and KMS permissions it needs.
- Recognize that environment variables suit non-secret settings, and that secrets in code or variables must be moved and rotated.
- Know how to keep sensitive data out of logs and responses.

Key takeaways:

- Secrets belong in Secrets Manager or Parameter Store SecureString, never in code, templates or plain environment variables.
- Secrets Manager adds rotation through a Lambda function, staging labels and cross-account sharing with a customer managed key.
- Parameter Store holds hierarchical configuration in Standard or Advanced tiers; SecureString uses KMS.
- AppConfig deploys feature flags and configuration gradually, with validation and alarm-based rollback.
- Cache secrets at run time and grant only `GetSecretValue` and `kms:Decrypt` on the specific resources.
- Mask sensitive values in logs, and rotate anything that leaked.
:::
