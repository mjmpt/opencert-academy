---
id: aip-l-2.5b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.5]
lang: en
title: "Developer tools for Bedrock: Q Developer, API keys, CloudFormation, and playgrounds"
summary: "Using Amazon Q Developer, Bedrock playgrounds, AWS SDKs, short-term and long-term API keys, and CloudFormation templates for repeatable Bedrock deployments."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazonq/latest/qdeveloper-ug/what-is.html
    title: "What is Amazon Q Developer?"
    checked: 2026-12-06
    expect: ["inline code completions", "AWS Builder ID"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
    title: "Create Amazon Bedrock resources with AWS CloudFormation"
    checked: 2026-12-06
    expect: ["CloudFormation namespaces", "control-plane resources"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
    title: "Generate responses in the console using playgrounds"
    checked: 2026-12-06
    expect: ["console playgrounds", "provisioned throughput"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
    title: "Get started with the API"
    checked: 2026-12-06
    expect: ["Cryptographically sign", "IAM Identity Center"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
    title: "API keys"
    checked: 2026-12-06
    expect: ["Amazon Bedrock API keys", "bearer token instead of AWS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A newly formed engineering team is building its first generative AI application on Amazon Bedrock. Developers want fast prompt iteration in the console, IDE code assistance while writing Python services, quick local API testing without configuring full IAM Identity Center profiles on day one, and a repeatable infrastructure-as-code pipeline for promoting agents, knowledge bases, flows, and guardrails from dev to production. During an architecture review, one developer asks why a fine-tuned model does not appear in the console playground, and security flags a draft script containing hardcoded IAM user access keys. You must select the right developer tools for each phase and establish safe credential and infrastructure practices.
:::

## What you need to know

### Amazon Q Developer in the IDE

Amazon Q Developer is a generative AI conversational assistant built on Amazon Bedrock (including Bedrock automated abuse detection) and augmented with AWS architecture, documentation, resource, and best-practice knowledge. Inside supported IDEs (Visual Studio Code, JetBrains IDEs, Visual Studio via AWS Toolkit, and Eclipse in Preview), developers can chat about code, receive inline code completions, generate net-new code, scan for security vulnerabilities, and run code upgrades, debugging, and optimizations. Individual developers can sign in free using an AWS Builder ID without an AWS account, or organizations can use Amazon Q Developer Pro subscriptions. Note two product updates documented by AWS: the console chat experience formerly labeled Q Developer in the AWS Management Console is now the AWS assistant, and AWS plans to discontinue support for Amazon Q Developer IDE plugins on April 30, 2027, recommending Kiro for agentic coding, chat, and MCP support.

### Bedrock console playgrounds

The Amazon Bedrock console includes built-in playgrounds for rapid prompt experimentation and response testing against supported foundation models before writing application code. However, playgrounds have an explicit limitation: **custom models** (such as fine-tuned image generation models) are not supported in the console playgrounds. Once you customize a model and purchase Provisioned Throughput for it, you must test and invoke it programmatically through the Bedrock API rather than through console playgrounds.

### AWS SDKs, CLI, and programmatic credential hygiene

To move from console tests to application code, AWS provides the AWS Command Line Interface (AWS CLI), language-specific AWS SDKs, and Amazon SageMaker AI notebooks. AWS SDKs eliminate boilerplate by automatically handling three core tasks on every request:

1. **Cryptographically signing service requests** (SigV4).
2. **Retrying failed requests** according to configured retry modes and backoff rules.
3. **Handling error responses** in language-native exception types.

Programmatic access should follow strict credential hygiene. Never use AWS account root user credentials for development or application calls; enable MFA on root and reserve it only for root-required tasks. Never embed literal access keys or credential files inside application repositories. Prefer temporary credentials through IAM roles (for compute environments) or workforce identity via AWS IAM Identity Center (for developers using the CLI or SDKs). If an IAM user access key is temporarily unavoidable, restrict its lifetime with an inline deny policy conditioned on `aws:CurrentTime` (IAM recommends limiting keys to 12 hours) and remove the IAM user once temporary credentials are in place. To let a developer role or user subscribe to Marketplace-backed models in addition to calling Bedrock, attach `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, and `aws-marketplace:Unsubscribe` permissions alongside Bedrock permissions such as `AmazonBedrockFullAccess` or least-privilege scoped policies.

### Bedrock API keys for quick tests versus production

Amazon Bedrock API keys allow HTTP or SDK requests to authenticate with a bearer token (`AWS_BEARER_TOKEN_BEDROCK` environment variable or `Authorization: Bearer` header) without configuring SigV4 IAM credentials on the client. As covered in the API keys documentation, **long-term API keys** tie to an IAM user via `iam:CreateServiceSpecificCredential` (`ServiceName="bedrock.amazonaws.com"`) and are intended strictly for quick exploration, never production. **Short-term API keys** inherit permissions from the calling IAM principal, expire in at most 12 hours (or session end), stay scoped to one AWS Region, and auto-refresh via `aws-bedrock-token-generator` (`provide_token()`), making them suitable when bearer-token auth is required in production.

### Infrastructure as Code with AWS CloudFormation

Manual console configuration works for a single prototype, but promoting generative AI stacks reliably across accounts and Regions requires AWS CloudFormation. Describing resources once in a CloudFormation template lets teams provision identical configurations repeatedly across dev, staging, and production accounts. Amazon Bedrock exposes two CloudFormation resource namespaces:

- **`AWS::Bedrock`** for control-plane resources including agents, knowledge bases, flows, guardrails, and prompts.
- **`AWS::BedrockMantle`** for managing projects on the `bedrock-mantle` endpoint.

Pairing CloudFormation templates with versioned Prompt management, Bedrock Flows, and Guardrails ensures repeatable, auditable deployments without console drift.

## How it works in practice

For the team's local quick-start phase, grant developers temporary IAM Identity Center access or let them test bearer auth safely with a short-term token generated from their active IAM session rather than embedding IAM user access keys. Meanwhile, enforce a time-bound safeguard on any legacy IAM test user, or grant Marketplace subscription rights cleanly via IAM JSON:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

When a developer needs to test a quick bearer-token call in Python without committing credentials to Git, generate a short-term key from the active session and pass it via `AWS_BEARER_TOKEN_BEDROCK` or the token generator helper:

```python
import os
import boto3
from aws_bedrock_token_generator import provide_token

MODEL_ID = "MODEL_ID"

os.environ["AWS_BEARER_TOKEN_BEDROCK"] = provide_token()

client = boto3.client("bedrock-runtime", region_name="us-east-1")
response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "List three Bedrock developer tools."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

Once prompts and guardrails pass testing, codify the control-plane components under `AWS::Bedrock` (and any Mantle project resources under `AWS::BedrockMantle`) in CloudFormation templates so staging and production stacks deploy identically across Regions and accounts.

### Choosing the right Bedrock developer tool

| Tool | Stage | Primary capability | Key limitation or rule |
|---|---|---|---|
| Bedrock playgrounds | Early prototyping | Interactive prompt testing in the console | Does not support custom models |
| Amazon Q Developer (IDE) | Implementation and refactoring | Code completion, chat, security scans, upgrades | IDE plugins end of support April 30, 2027 |
| Short-term API keys | Quick API tests or bearer auth | Auto-refreshed bearer token up to 12 hours | Scoped to the Region where generated |
| Long-term API keys | Solo exploration only | IAM user service-specific credential | Not recommended for production workloads |
| AWS SDKs and CLI | Application integration | Auto request signing, retries, error handling | Prefer IAM roles or Identity Center credentials |
| AWS CloudFormation | Staging and production rollout | Repeatable templates (`AWS::Bedrock`, `AWS::BedrockMantle`) | Covers control-plane and Mantle project resources |

:::predict Evidence: a service needs Bedrock access from a managed runtime, and its deployment review rejects a long-lived API key stored in a container environment variable. What credential pattern fits?
Use the runtime’s assigned IAM role and grant only the Bedrock actions and resources the service needs. Let the AWS SDK obtain temporary role credentials. This avoids distributing a durable bearer key and keeps access review in the normal IAM policy path.
:::

:::warning Common pitfalls
- **Trying to test custom models in console playgrounds.** Fine-tuned or custom models with Provisioned Throughput are not supported in playgrounds and must be invoked programmatically via the API.
- **Hardcoding IAM user access keys or long-term Bedrock API keys in code.** Credentials in source files or shared plaintext credential files risk exposure; use IAM roles, IAM Identity Center, or short-term auto-refreshed tokens.
- **Forgetting AWS Marketplace permissions for third-party models.** Even with `AmazonBedrockFullAccess`, subscribing to models requires `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, and `aws-marketplace:Unsubscribe`.
- **Creating Bedrock resources manually in production.** Clicking through the console causes drift across environments; define agents, knowledge bases, flows, guardrails, and prompts in `AWS::Bedrock` CloudFormation templates.
- **Reusing a short-term API key across AWS Regions.** Short-term keys work only in the Region where they were generated; generate a new token when switching Regions.
:::

:::exam-lens Exam focus
- Know what AWS SDKs handle automatically (cryptographic signing, retries, error handling) and the recommended credential hierarchy (IAM roles and IAM Identity Center over IAM user keys, never root).
- Know that console playgrounds exclude custom models, which require programmatic API calls with Provisioned Throughput.
- Know the role of Amazon Q Developer in IDEs (powered by Bedrock, Builder ID sign-in, security scanning, code upgrades, and the April 30, 2027 IDE plugin end-of-support transition to Kiro).
- Know the two CloudFormation namespaces for Bedrock (`AWS::Bedrock` for agents, knowledge bases, flows, guardrails, and prompts; `AWS::BedrockMantle` for Mantle projects).
- Know short-term vs long-term Bedrock API keys and how Marketplace subscription permissions work with IAM.
:::

## Summary

- Use console playgrounds for fast base-model prototyping, and switch to programmatic API calls when evaluating custom models.
- Use Amazon Q Developer in the IDE for code generation, security scanning, debugging, and upgrades, noting the console experience is now the AWS assistant.
- Rely on AWS SDKs for automatic request signing, retries, and error handling, authenticated through IAM roles, IAM Identity Center, or short-term bearer tokens rather than static keys.
- Treat long-term Bedrock API keys strictly as exploration tools and enforce short-term or IAM role authentication in shared environments.
- Provision control-plane Bedrock resources (`AWS::Bedrock`) and Mantle projects (`AWS::BedrockMantle`) with AWS CloudFormation for consistent multi-account, multi-Region deployments.
