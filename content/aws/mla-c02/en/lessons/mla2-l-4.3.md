---
id: mla2-l-4.3
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.3]
lang: en
title: "Securing ML and AI workloads with IAM least privilege, Bedrock API keys, VPCs, and CloudTrail"
summary: "Enforce IAM least privilege for SageMaker AI and Bedrock artifacts, select short-term Amazon Bedrock API keys over IAM users, isolate endpoints in private VPCs, and audit APIs with CloudTrail and AWS Config."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/security-iam.html
    title: "Identity and access management for Amazon Bedrock (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["identity and access management for amazon bedrock"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
    title: "API keys (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["short-term", "long-term"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/host-vpc.html
    title: "Give SageMaker AI Hosted Endpoints Access to Resources in Your Amazon VPC (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["vpcconfig"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS CloudTrail)"
    checked: 2026-12-30
    expect: ["aws cloudtrail"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security audit flags wildcard IAM roles, public egress, and static keys
A quarterly security review uncovered three high-severity findings in a healthcare AI environment: the SageMaker AI execution role grants `s3:*` across every bucket in the account, a prototype web app calls Amazon Bedrock using a long-term bearer key checked into a staging `.env` file, and a production inference endpoint sits outside any private VPC with no KMS encryption on its EBS storage volume.
:::

## Least-privilege IAM for ML and AI artifacts

Securing ML workflows starts with separating **who deploys/trains** from **what the model runtime itself can read**. Every SageMaker AI training job, processing job, and endpoint assumes an **IAM execution role**, while client applications assume an application role (or ECS task / Lambda execution role) to invoke endpoints or Amazon Bedrock models.

Apply four IAM least-privilege controls across ML artifacts:

1. **Scope actions and resource ARNs strictly**: Grant inference callers only `sagemaker:InvokeEndpoint` on specific endpoint ARNs or `bedrock:InvokeModel` / `bedrock:InvokeModelWithResponseStream` on approved foundation model or inference profile ARNs, never `bedrock:*` or `Resource: "*"` for data-plane calls.
2. **Restrict `iam:PassRole` with `iam:PassedToService`**: Data scientists launching SageMaker jobs only need `iam:PassRole` scoped to the exact approved execution role ARN with condition `StringEquals: {"iam:PassedToService": "sagemaker.amazonaws.com"}` so they cannot pass an administrative role to a training container.
3. **Protect S3 training data and model artifacts with KMS CMKs**: Encrypt S3 model artifacts, EBS endpoint volumes (`VolumeKmsKeyId`), and Knowledge Base vector stores with customer-managed **AWS KMS** keys (`kms:Encrypt`, `kms:Decrypt`, `kms:GenerateDataKey`), enforcing bucket policies that reject unencrypted `PutObject` requests (`aws:SecureTransport` and `s3:x-amz-server-side-encryption`).
4. **Enforce network and tag conditions**: Use `aws:SourceVpce` on S3 bucket policies and KMS key policies so sensitive datasets can only be decrypted from inside your approved VPC endpoints.

In the interactive policy evaluator below, toggle the IAM rules so the Bedrock application role can invoke only the approved model while blocking access to raw PII training buckets and IAM mutations.

```oca-lab
{
  "id": "mla2-l-4-3-iam-least-privilege",
  "type": "policy",
  "title": "Enforce least privilege for an AI application role",
  "prompt": "Allow bedrock:InvokeModel on the approved Nova model and ensure raw training PII bucket reads are denied.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services, Amazon Bedrock, and AWS are trademarks of Amazon Web Services, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "evaluation": "deny-overrides",
  "rules": [
    {
      "id": "allow-approved-bedrock-model",
      "effect": "ALLOW",
      "subject": "ml_app_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0",
      "enabled": true
    },
    {
      "id": "legacy-wildcard-s3-read",
      "effect": "ALLOW",
      "subject": "ml_app_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-raw-clinical-pii/*",
      "enabled": true
    },
    {
      "id": "deny-raw-pii-bucket",
      "effect": "DENY",
      "subject": "ml_app_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-raw-clinical-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "ml_app_role calls InvokeModel on approved Amazon Nova model",
      "subject": "ml_app_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0",
      "expect": "ALLOW",
      "explain": "The application role requires InvokeModel scoped to the approved model ARN."
    },
    {
      "label": "ml_app_role attempts to read raw clinical PII from S3",
      "subject": "ml_app_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-raw-clinical-pii/*",
      "expect": "DENY",
      "explain": "Enable deny-raw-pii-bucket (or disable legacy-wildcard-s3-read) so runtime inference cannot read raw training PII."
    },
    {
      "label": "ml_app_role attempts unapproved sagemaker:CreateEndpoint",
      "subject": "ml_app_role",
      "action": "sagemaker:CreateEndpoint",
      "resource": "*",
      "expect": "DENY",
      "explain": "No Allow statement grants endpoint provisioning to the runtime application role."
    }
  ]
}
```

## Selecting credential types: IAM vs. Bedrock API keys

How applications authenticate to Amazon Bedrock determines blast radius if a credential leaks. AWS supports three primary authentication patterns:

| Credential type | Lifetime and scope | Underlying identity | Recommended environment |
|---|---|---|---|
| **IAM Roles (SigV4 via STS)** | Temporary short-lived credentials rotated automatically | EC2/ECS/Lambda/OIDC IAM role | Standard AWS production workloads using AWS SDKs/Boto3 |
| **Bedrock Short-term API keys** | Up to **12 hours** (or session end), Region-scoped bearer token | Inherits permissions from the generating IAM principal | **Recommended API key** for production bearer-token clients |
| **Bedrock Long-term API keys** | Persists until configured expiration date | Creates an underlying IAM user with attached policies | **Exploration and prototyping only** (avoid in production) |

Notice an important auditing nuance from the Bedrock API keys documentation: all Bedrock API calls are logged in **AWS CloudTrail**, while the API key bearer token itself stays in the `Authorization` header and is not written to CloudTrail logs. If an exploration long-term key leaks, revoke or delete the associated key/IAM user immediately; in production, prefer IAM roles with SigV4 or short-term auto-refreshed tokens (`aws-bedrock-token-generator`). Keep API key lifetimes aligned with workload boundaries, rotate long-term prototype credentials out before staging promotion, and use IAM permission boundaries on developer sandbox roles so teams cannot attach broader model-invocation or S3 policies to newly generated keys.

:::exam-lens Short-term vs. long-term Bedrock API keys
On MLA-C02, if a team integrates an OpenAI-compatible SDK requiring a bearer API key for a production deployment on AWS, choose **short-term Amazon Bedrock API keys** generated from a least-privilege IAM role (maximum 12 hours, Region-scoped), never long-term API keys backed by static IAM users.
:::

## Network isolation with VPCs, PrivateLink, and security groups

By default, SageMaker AI training containers and endpoints run in AWS-managed service networks. To keep inference traffic off the public internet and allow safe access to private databases or OpenSearch collections inside your network:

1. **Private VPC placement (`VpcConfig`)**: Attach private subnets across **at least two Availability Zones** and restrictive security groups to `CreateModel` and training jobs. Set `EnableNetworkIsolation: true` when a custom model container needs zero outbound network calls at all (SageMaker AI blocks all egress once the model starts). Keep inbound security group rules on the endpoint interfaces scoped to the calling application tier security group rather than wide VPC CIDRs.
2. **AWS PrivateLink Interface Endpoints**: Create VPC Interface Endpoints for `com.amazonaws.<region>.sagemaker.runtime`, `com.amazonaws.<region>.sagemaker.api`, `com.amazonaws.<region>.bedrock-runtime`, and `com.amazonaws.<region>.bedrock-agent-runtime` inside your private subnets. Security groups on those interface endpoints should permit inbound HTTPS (`TCP 443`) only from the application tier security group. Enable private DNS on each interface endpoint so standard AWS SDKs and Boto3 clients resolve regional service hostnames automatically to private ENI IP addresses without rewriting application URLs.
3. **S3 Gateway Endpoint + Endpoint Policy**: Attach an Amazon S3 Gateway Endpoint to private route tables with an endpoint policy restricting access strictly to approved account buckets (`aws:PrincipalOrgID` or explicit bucket ARNs) so a compromised container cannot exfiltrate weights to an attacker-owned S3 bucket. Combine this with an S3 bucket policy using `aws:SourceVpce` to block any data-plane reads arriving from outside the approved VPC.

## Auditing and compliance with CloudTrail and AWS Config

Governance requires proving who accessed models, changed endpoints, or altered data policies:

- **AWS CloudTrail**: Records management-plane API events (`CreateEndpoint`, `UpdateModelPackage`, `CreateGuardrail`, `PutModelInvocationLoggingConfiguration`) automatically. Enable **data events** (or CloudTrail Lake) where compliance requires logging `s3:GetObject` on training datasets or `bedrock` invocation activity, and validate CloudTrail log file integrity with KMS encryption and immutable S3 Object Lock for regulated audits.
- **Bedrock Model Invocation Logging**: Off by default; when enabled to CloudWatch Logs or S3 (encrypted with KMS), captures full prompt/response metadata and payloads. Disable payload logging or apply strict S3 retention and CloudWatch log data protection policies when handling regulated PII/PHI.
- **AWS Config**: Continuously evaluates compliance rules such as `sagemaker-endpoint-configuration-kms-key-configured`, `sagemaker-notebook-instance-inside-vpc`, and `s3-bucket-server-side-encryption-enabled`, flagging drift automatically and triggering remediation playbooks via AWS Systems Manager Automation when non-compliant resources appear.

:::warning Debugging VPC endpoint AccessDenied vs. timeout errors
If a Lambda function in a private subnet times out reaching Bedrock or SageMaker runtime, inspect **security group TCP 443 rules, NACLs, and private DNS enabled** on the Interface VPC Endpoint. If the call returns immediately with `AccessDeniedException`, check three policy layers simultaneously: the **IAM execution role**, the **VPC Endpoint policy**, and any **SCPs or KMS key policies**. Any single explicit deny or missing allow blocks the request.
:::

Returning to the healthcare audit findings, replacing `s3:*` with bucket-prefixed KMS-scoped policies, migrating the prototype app from a static `.env` long-term key to an ECS task IAM role (or auto-refreshed short-term tokens), and moving the endpoint into two private subnets with `VolumeKmsKeyId` and PrivateLink endpoints resolves all three findings.
