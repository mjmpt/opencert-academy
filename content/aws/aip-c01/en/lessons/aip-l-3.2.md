---
id: aip-l-3.2
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.2]
lang: en
title: "Data security in Amazon Bedrock: isolation, encryption, VPCs and IAM"
summary: "How Amazon Bedrock protects customer data using Model Deployment Accounts, AWS KMS encryption, Amazon VPC and AWS PrivateLink endpoints, and least-privilege IAM policies."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
    title: "Data protection"
    checked: 2026-12-06
    expect: ["Model Deployment Account", "recommend TLS 1.3"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-encryption.html
    title: "Data encryption"
    checked: 2026-12-06
    expect: ["customModelKmsKeyId field", "customerEncryptionKeyArn field"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
    title: "Protect your data using Amazon VPC and AWS PrivateLink"
    checked: 2026-12-06
    expect: ["VPC Flow Logs", "default DNS settings"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
    title: "Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Enable Private DNS Name", "VPC endpoint policy"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/security_iam_id-based-policy-examples.html
    title: "Identity-based policy examples for Amazon Bedrock"
    checked: 2026-12-06
    expect: ["least-privilege permissions", "IAM Access Analyzer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare technology team is moving a clinical note summarization service from proof of concept to production on Amazon Bedrock. During an architecture security review, three mandatory controls emerge. First, legal counsel requires documented assurance that third-party foundation model providers cannot read patient prompts, completions, or Bedrock logs, and that FIPS 140-3 validated cryptography is used over the wire. Second, security engineering requires encryption at rest with customer-managed AWS KMS keys for custom models, agents, knowledge base ingestion, and evaluation jobs, along with zero internet egress from private application subnets. Third, an IAM audit found the `AmazonBedrockFullAccess` managed policy attached to the application's Lambda execution role instead of a scoped policy restricted to approved provisioned models.
:::

## What you need to know

### Shared responsibility and Model Deployment Accounts

Data protection in Amazon Bedrock follows the AWS shared responsibility model: AWS secures the global infrastructure and the Bedrock service, while you control your content and configure security settings across your AWS resources. A core architectural guarantee in Bedrock is the **Model Deployment Account**. In each AWS Region where Bedrock operates, the Amazon Bedrock service team owns and operates one isolated Model Deployment Account per model provider. When a provider delivers a model to AWS, Bedrock performs a deep copy of the provider's inference and training software into that account. Because model providers have no access to Model Deployment Accounts, they cannot access Bedrock logs, customer prompts, or completions.

For transport and operational hygiene, AWS requires TLS 1.2 and recommends TLS 1.3 for all communication with AWS resources. When regulations mandate FIPS 140-3 validated cryptographic modules for CLI or API calls, connect through FIPS endpoints (`bedrock-fips` and `bedrock-runtime-fips` in supported Regions such as `us-east-1`, `us-east-2`, `us-west-2`, `ca-central-1`, `us-gov-east-1`, and `us-gov-west-1`). AWS also advises enabling MFA on accounts, auditing activity with AWS CloudTrail, discovering sensitive S3 data with Amazon Macie, and never placing confidential values (such as customer emails) inside resource tags or free-form `Name` fields, because those fields can appear in billing or diagnostic logs. Similarly, never embed credentials inside URLs sent to external servers.

### Encryption in transit and at rest with AWS KMS

All inter-network data in transit within AWS supports TLS 1.2 encryption, and API and console requests run over SSL/TLS. When Bedrock accesses your resources during training or deployment, it assumes IAM roles that you pass to the service.

For encryption at rest, AWS Key Management Service (AWS KMS) protects Bedrock resources and their supporting data stores. When creating resources via API rather than the console, different operations use distinct parameter names for your customer-managed KMS key:

- **Model customization jobs and custom models**: Specify `customModelKmsKeyId` in `CreateModelCustomizationJob` (verified later with `GetModelCustomizationJob`).
- **Agents**: Specify `customerEncryptionKeyArn` in `CreateAgent` (verified with `GetAgent`).
- **Knowledge base data source ingestion**: Specify `kmsKeyArn` in `CreateDataSource` or `UpdateDataSource` (verified with `GetIngestionJob`).
- **Model evaluation jobs**: Specify `customerEncryptionKeyId` in `CreateEvaluationJob`.
- **Supporting storage**: Encrypt Amazon OpenSearch Service vector collections at rest during collection creation, use S3 SSE-KMS for model customization datasets and knowledge base data sources, and use AWS Secrets Manager for third-party vector store credentials.

### Private connectivity with Amazon VPC and AWS PrivateLink

To keep traffic off the public internet and monitor network flows using VPC Flow Logs, deploy Bedrock workloads inside an Amazon VPC and connect through **AWS PrivateLink** interface VPC endpoints. Using a VPC lets you protect model customization jobs, batch inference jobs, and Knowledge Bases connecting to Amazon OpenSearch Serverless. When configuring a VPC for Bedrock, keep the default DNS settings on the endpoint route table so standard Amazon S3 URLs resolve properly.

An interface VPC endpoint places requester-managed network interfaces in each subnet you select, allowing instances and Lambda functions in private subnets without public IP addresses, internet gateways, NAT devices, VPNs, or Direct Connect to reach Bedrock privately. Bedrock provides separate interface endpoint service names by API category:

- `com.amazonaws.<region>.bedrock` (Control Plane API actions)
- `com.amazonaws.<region>.bedrock-runtime` (Runtime inference actions)
- `com.amazonaws.<region>.bedrock-mantle` (Bedrock Mantle API actions)
- `com.amazonaws.<region>.bedrock-agent` (Agents build-time actions)
- `com.amazonaws.<region>.bedrock-agent-runtime` (Agents runtime actions)
- `com.amazonaws.<region>.bedrock-fips` and `com.amazonaws.<region>.bedrock-runtime-fips` (FIPS endpoints)

When creating an interface endpoint, decide whether to select **Enable Private DNS Name**. With Private DNS enabled, existing SDK and CLI code works without changes because standard Regional DNS names (such as `bedrock-runtime.<region>.amazonaws.com` or `bedrock-mantle.<region>.api.aws`) resolve directly to the private endpoint ENIs. Without Private DNS enabled, callers must explicitly override the target with `--endpoint-url` in the AWS CLI or `endpoint_url` in `boto3`.

You can also attach a resource-based **VPC endpoint policy** to the interface endpoint to control which principals, actions, and resources may traverse that endpoint. The default endpoint policy allows full access to Amazon Bedrock; replacing it with a scoped policy (for example, allowing only `bedrock:InvokeModel` and `bedrock:InvokeModelWithResponseStream`) provides a network-level perimeter even if an identity inside the VPC holds broader IAM permissions.

### Security controls across layers

| Security layer | Primary AWS mechanism | What it restricts | Key operational detail |
|---|---|---|---|
| Provider isolation | Model Deployment Account | Model provider access to prompts, completions, logs | Owned and operated by Amazon Bedrock team per provider and Region |
| Network transport | PrivateLink interface VPC endpoint | Traffic path between VPC and Bedrock APIs | Supports `bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime` |
| Network perimeter | VPC endpoint policy | Principals, actions, and resources allowed through the endpoint | Resource-based policy attached to the interface endpoint; defaults to full access |
| Identity permissions | IAM identity-based policy | Actions a user or role can perform on specific model ARNs | Denying `InvokeModel` also blocks `Converse` and `StartAsyncInvoke` |
| Data at rest | Customer-managed AWS KMS key | Encryption of models, agents, ingestion, evaluations, S3 | Parameter name varies by API (`customModelKmsKeyId`, `customerEncryptionKeyArn`, `kmsKeyArn`) |

### Least-privilege IAM identity-based policies

By default, IAM users and roles have no permission to invoke or manage Bedrock resources. While AWS managed policies such as `AmazonBedrockFullAccess` and `AmazonBedrockReadOnly` speed up initial setup, production workloads must transition to customer-managed policies following least-privilege permissions.

Separate human console users from programmatic workloads. Console users need read and list actions (such as `bedrock:ListFoundationModels`, `bedrock:ListInferenceProfiles`, `bedrock:ListGuardrails`, and `sagemaker:ListHubContents` for Playground chat, plus `aws-marketplace:ViewSubscriptions` and `aws-marketplace:Subscribe` conditioned on `aws:CalledViaLast` equal to `bedrock.amazonaws.com`) or the console will fail to render. CLI and SDK application roles should omit console discovery actions and grant only the exact inference actions needed on specific model or provisioned-model ARNs (for example, `arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model`).

To block unapproved models, add an explicit `Deny` statement targeting `bedrock:InvokeModel`, `bedrock:InvokeModelWithResponseStream`, and `bedrock:CreateModelInvocationJob`. Denying `InvokeModel` automatically blocks `Converse` and `StartAsyncInvoke` as well, or you can use `bedrock:InvokeModel*` and include `bedrock:Converse` and `bedrock:ConverseStream` explicitly. Before deploying IAM changes, validate JSON syntax and best practices against the more than 100 checks in **IAM Access Analyzer**, and use IAM conditions to enforce SSL/TLS or MFA where required.

## How it works in practice

To lock down the clinical summarization Lambda role, attach a least-privilege IAM identity-based policy that permits inference only against the approved Provisioned Throughput model ARN and explicitly denies direct calls to unapproved on-demand foundation models:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ProvisionedThroughputModelInvocation",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"
    },
    {
      "Sid": "DenyUnapprovedFoundationModels",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:CreateModelInvocationJob"
      ],
      "Resource": "arn:aws:bedrock:*::foundation-model/*"
    }
  ]
}
```

If Private DNS is disabled on the `com.amazonaws.us-east-1.bedrock-runtime` interface endpoint in your VPC, configure the `boto3` client in your Lambda function with the explicit `endpoint_url` so traffic stays inside the VPC without requiring NAT or an internet gateway:

```python
import boto3

MODEL_ID = "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize the discharge note."}]}],
)
```

Notice how both controls complement each other: the VPC endpoint ensures network packets never traverse the public internet, while the IAM policy ensures that even if application code passes a different `modelId`, Bedrock denies access to any unapproved foundation model.

:::predict Evidence: a private application must reach Bedrock through a VPC endpoint, and an application change could still supply an unapproved model ID. What two controls address these separate risks?
Use the VPC endpoint to keep the service path private, then apply IAM conditions that limit allowed model resources. Validate both controls: confirm requests use the endpoint and confirm a request for an unapproved model is denied. Network routing and authorization cover different parts of the request.
:::

:::warning Common pitfalls
- **Putting PII or credentials in resource tags or `Name` fields**: Values in tags and free-form `Name` fields can propagate to billing and diagnostic logs, leaking sensitive customer data.
- **Creating only a `bedrock-runtime` VPC endpoint when using Agents or Control Plane APIs**: Each API surface uses a distinct interface endpoint (`bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime`), so missing endpoints cause private subnet timeouts.
- **Forgetting `endpoint_url` when Private DNS is disabled**: Without Private DNS enabled on the VPC endpoint, standard Regional hostnames attempt public DNS resolution and fail inside isolated subnets unless `endpoint_url` is set explicitly.
- **Denying only `InvokeModel` without realizing `Converse` behavior or missing batch jobs**: While denying `InvokeModel` blocks `Converse` and `StartAsyncInvoke`, include `bedrock:CreateModelInvocationJob` (and `bedrock:Converse`/`ConverseStream` for clarity) to close batch inference paths.
- **Attaching minimal API-only policies to console users**: Developers using the Bedrock console or Playground need read/list and Marketplace subscription permissions (`aws:CalledViaLast`); otherwise, console pages fail to load.
:::

:::exam-lens Exam focus
- Understand **Model Deployment Accounts**: isolated accounts owned by the Amazon Bedrock team per Region and model provider, preventing model providers from accessing prompts, completions, or logs.
- Know which **AWS KMS parameter** belongs to which API (`customModelKmsKeyId` on `CreateModelCustomizationJob`, `customerEncryptionKeyArn` on `CreateAgent`, `kmsKeyArn` on `CreateDataSource`/`UpdateDataSource`, `customerEncryptionKeyId` on `CreateEvaluationJob`), plus S3 SSE-KMS and Secrets Manager.
- Distinguish **PrivateLink interface VPC endpoints** (private connectivity without internet gateway/NAT, FIPS variants `bedrock-fips` and `bedrock-runtime-fips`, Private DNS vs `endpoint_url`) from **VPC endpoint policies** (resource-based access control at the endpoint boundary).
- Know **least-privilege IAM** patterns: restricting `Resource` to specific model or `provisioned-model` ARNs, using explicit `Deny` statements for unapproved models, and validating policies with **IAM Access Analyzer**.
- Remember transport standards: **TLS 1.2 required, TLS 1.3 recommended**, and FIPS 140-3 endpoints for regulated CLI/API traffic.
:::

## Summary

- Model providers have no access to Model Deployment Accounts, protecting customer prompts, completions, and logs from provider visibility.
- Bedrock enforces TLS 1.2+ in transit (TLS 1.3 recommended), offers FIPS endpoints in supported Regions, and integrates with customer-managed AWS KMS keys across customization, agents, knowledge base ingestion, evaluations, and S3.
- Interface VPC endpoints powered by AWS PrivateLink isolate Bedrock API calls from the public internet and support custom VPC endpoint policies.
- Enabling Private DNS routes standard Regional SDK endpoints over the VPC endpoint with no code changes, whereas disabling Private DNS requires passing `endpoint_url`.
- Least-privilege IAM policies scope inference actions to approved model or provisioned-model ARNs, use explicit `Deny` statements to block unapproved models, and are validated with IAM Access Analyzer.
