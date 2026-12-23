---
id: dva3-l-2.1c
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.1]
lang: en
title: "Programmatic access, Signature Version 4 and API authorization patterns"
summary: How the CLI and SDKs authenticate (profiles, SSO, role credentials, Signature Version 4), and how API Gateway authorizers and service-to-service calls are secured.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv.html
    title: "AWS Signature Version 4 for API requests"
    checked: 2026-12-13
    expect: ["signature version 4"]
  - url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
    title: "Credential providers (AWS SDKs and Tools reference guide)"
    checked: 2026-12-13
    expect: ["credential provider chain"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-role.html
    title: "Using an IAM role in the AWS CLI"
    checked: 2026-12-13
    expect: ["role_arn", "source_profile"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html
    title: "Configuring IAM Identity Center authentication with the AWS CLI"
    checked: 2026-12-13
    expect: ["sso"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-use-lambda-authorizer.html
    title: "Use API Gateway Lambda authorizers"
    checked: 2026-12-13
    expect: ["lambda authorizer", "token", "request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html
    title: "Sharing objects with presigned URLs (Amazon S3)"
    checked: 2026-12-13
    expect: ["time-limited permission", "presigned URL"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Internal service call fails with SignatureDoesNotMatch
A developer laptop, a CI runner, a Lambda function and an on-premises batch server all call AWS APIs, each with different credentials. The security team found an access key committed to a public repository last quarter and wants every workload moved to short-lived credentials. At the same time, a partner needs to call your internal API with its own token format, and two microservices must call each other without sharing a password. You will map each case to the right authentication method.
:::

## Apply SigV4 signing and API authorization patterns

### Where credentials come from

Programmatic access means calling the AWS API with the SDK, the CLI or raw HTTP. Every request is **signed** with credentials. The SDKs and CLI search for credentials in a fixed order called the **credential provider chain**. The exact order is defined in the SDKs and Tools reference guide, and it typically covers:

1. Explicit parameters in code or on the command line (avoid).
2. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_PROFILE`).
3. Web identity token (for example Kubernetes or GitHub Actions through `AssumeRoleWithWebIdentity`).
4. The shared `~/.aws/credentials` and `~/.aws/config` files and **profiles**, including **IAM Identity Center (SSO)** and role profiles.
5. Container credentials (ECS task role) and **instance profile** credentials (EC2).

Lambda supplies the function's execution role credentials through environment variables, so the SDK just works. The recommended choice for each workload:

| Workload | Credential source |
|---|---|
| Lambda, ECS task, EC2, EKS pod | The attached IAM role (task role, instance profile, IRSA or EKS Pod Identity) |
| Developer on a laptop | IAM Identity Center with `aws sso login`, temporary credentials |
| CI/CD (GitHub, GitLab) | OIDC federation to a role, no stored key |
| On-premises server | IAM Roles Anywhere (certificate-based), or the least-bad: a rotated key limited to one purpose |
| Cross-account access | `AssumeRole` into a role in the target account |

### CLI profiles and roles

`~/.aws/config` defines named profiles. A profile can assume a role through a source profile and refresh credentials automatically:

```ini
[profile dev]
sso_session = corp
sso_account_id = 111122223333
sso_role_name = Developer
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start
sso_region = eu-west-1
sso_registration_scopes = sso:account:access

[profile prod-deployer]
role_arn = arn:aws:iam::999988887777:role/prod-deployer
source_profile = dev
role_session_name = laptop
region = eu-west-1
```

`aws sso login --profile dev` opens a browser for sign-in. After that `aws s3 ls --profile prod-deployer` assumes the role transparently. `aws configure list` shows where the CLI found its credentials, and `aws sts get-caller-identity` shows who it resolved to.

### Signature Version 4 (SigV4)

AWS authenticates each API request by a **signature** computed with a key derived from your secret access key, the date, Region and service. The signature covers the HTTP method, path, headers, query string and a hash of the body. The request carries it in the `Authorization` header (or in query parameters for presigned URLs). Important facts:

- The **secret key itself is never sent**.
- A signature is valid for a short time (requests older than about five minutes are rejected), so **clock skew** breaks it.
- The SDKs sign for you. You sign by hand only for custom HTTP clients, for example to call an **IAM-authorized API Gateway endpoint** or an OpenSearch domain from code that is not using an AWS SDK.
- Temporary credentials add an `X-Amz-Security-Token` header.

### Authorizing calls to your own API (API Gateway)

| Mechanism | Use when | What the caller sends |
|---|---|---|
| **IAM authorization** | The callers are AWS principals (other services, internal tools) | A SigV4-signed request. The caller's IAM policy needs `execute-api:Invoke` |
| **Cognito user pool authorizer / JWT authorizer** | End users from a user pool or an OIDC provider | `Authorization: Bearer <token>` |
| **Lambda authorizer** | Custom tokens, API keys in a database, third-party identity, any logic you must write | A token (`TOKEN` type) or request parameters (`REQUEST` type) |
| **Resource policy** | Restrict by source IP, VPC endpoint or account | n/a |
| **API keys with usage plans** | Metering and throttling clients, **not** authentication | `x-api-key` |

A **Lambda authorizer** runs your code before the backend. It receives the token (or the request context), validates it, and returns an **IAM policy** that allows or denies `execute-api:Invoke` on the resource, plus an optional **context** map passed to the backend. API Gateway can **cache** the policy for a TTL keyed on the token (or selected request parameters), which saves invocations. A policy that is too narrow and cached can wrongly deny later calls to other paths, so include the right resource pattern.

### Service-to-service authentication in microservices

Services that call each other should not share static passwords. Common patterns:

- **IAM SigV4**: the caller's role signs requests, and the callee's API (API Gateway, Lambda function URL with `AWS_IAM` auth, VPC Lattice) checks IAM. No secrets to rotate.
- **Short-lived tokens**: a service obtains a JWT from an identity provider (for example Cognito with the client credentials flow and custom scopes) and sends it as a bearer token.
- **mTLS** (mutual TLS) where both sides present certificates (see the encryption lessons).
- **Propagating the end user's identity** (a JWT or signed claims) in addition to the calling service's identity, so the downstream service can do fine-grained authorization on the user.

### Application-level authorization

Authentication says who you are. **Authorization** says what you may do. Beyond IAM and gateway checks, the application must enforce **fine-grained rules**: this user may edit only their own orders, this manager may approve up to a limit. Typical tools: roles and groups from token claims, per-item checks against the data (compare the token's `sub` with the record's owner id), or a policy engine such as Amazon Verified Permissions with Cedar policies. Never trust an identifier sent in the request body when the token already tells you the user.

### Presigned URLs for temporary object access

When a customer must download one private report without receiving AWS credentials, generate a presigned S3 URL for that object and operation. It grants time-limited access using the permissions of the signer. Anyone who obtains the URL can use it while it remains valid, so send it over HTTPS, avoid logging it, and keep its validity short. A presigned URL does not bypass the bucket policy, explicit denies, or the signer’s permissions. For CloudFront, use a signed URL or signed cookie when distribution-level access is required.

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **Expecting `~/.aws/credentials` on Lambda.** There is none. The role is the credential.

## Debug clock skew, canonical headers, and IAM auth failures

Fix the stored-key problem step by step.

1. Lambda and ECS code: delete any keys and rely on the role. Code is just `boto3.client("s3")`.
2. Laptops: `aws configure sso`, then `aws sso login`. No long-lived keys on disk.
3. CI: create an OIDC identity provider and a role whose trust policy accepts the pipeline's token, then assume it. For GitHub Actions the trust policy looks like:

```json
{
  "Effect": "Allow",
  "Principal": {"Federated": "arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com"},
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
    "StringLike": {"token.actions.githubusercontent.com:sub": "repo:acme/shop:ref:refs/heads/main"}
  }
}
```

4. The leaked key: **deactivate and delete** it, review CloudTrail for its use, then rotate anything it could reach.

For the partner's custom token, write a Lambda authorizer (REQUEST or TOKEN type):

```python
def handler(event, context):
    token = event["authorizationToken"]            # TOKEN authorizer
    valid, partner = check_partner_token(token)    # your validation
    effect = "Allow" if valid else "Deny"
    return {
        "principalId": partner or "anonymous",
        "policyDocument": {
            "Version": "2012-10-17",
            "Statement": [{"Action": "execute-api:Invoke", "Effect": effect,
                           "Resource": event["methodArn"].split("/")[0] + "/*"}],
        },
        "context": {"partnerId": partner or ""},   # visible to the backend
    }
```

For the two microservices, give each a role and use IAM authorization on the callee. The caller's code signs automatically when you use a signing helper:

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

The callee's resource policy or the caller role's policy must allow `execute-api:Invoke` on that API.

:::predict Why does an AWS SDK normally prevent SignatureDoesNotMatch errors caused by manual request formatting?
The SDK automatically computes the canonical request, signed headers, region, service name, and timestamp according to Signature Version 4.
:::

:::warning Avoid hand-rolling SigV4 when an official AWS SDK handles it
- **Keys in repositories, images and CI variables.** Move to roles, SSO and OIDC. Use secret scanning, and rotate any exposed key at once.
- **Trusting API keys as security.** They identify clients for throttling only.
- **Lambda authorizer with a cached over-narrow policy.** Later calls to other routes get denied for the cache TTL. Return a policy that covers the API, or key the cache correctly.
- **Wrong signing region or service name.** Signatures fail with `SignatureDoesNotMatch` or `InvalidSignatureException`. Check clock, region and service.
- **Validating nothing about the user in the backend.** A valid token alone does not mean the user may touch this record.
- **Using one shared role for every service.** A breach of one service exposes all. Give each service its own least-privilege role.
:::

:::exam-lens Select IAM, JWT, Lambda authorizer, or resource policy controls
- Pick the credential source for each workload and name the credential provider chain.
- Configure CLI profiles for roles and SSO, and use `get-caller-identity` to debug.
- Explain SigV4 at the level of "signed request, secret never sent, short validity, temporary token header".
- Choose the right API Gateway authorization: IAM, Cognito or JWT, Lambda authorizer, resource policy. Know that API keys are not authentication.
- Design service-to-service auth without shared secrets, and enforce application-level authorization on the data.

Key takeaways:

- Workloads use roles. People use SSO. CI uses OIDC federation. Avoid long-lived keys.
- The SDK and CLI follow a credential provider chain, and sign every request with SigV4.
- API Gateway offers IAM, Cognito and JWT authorizers, Lambda authorizers, resource policies and usage plans.
- Lambda authorizers return an IAM policy and context, and can cache.
- Application code still enforces fine-grained, per-record authorization.
:::
