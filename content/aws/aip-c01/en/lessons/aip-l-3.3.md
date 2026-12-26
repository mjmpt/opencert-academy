---
id: aip-l-3.3
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.3]
lang: en
title: "Governance and audit: invocation logging, CloudTrail, compliance, tagging and model cards"
summary: "How to build an auditable governance layer for generative AI on AWS using Bedrock model invocation logging, CloudTrail management and data events, AWS Artifact compliance reports, resource tagging, and SageMaker Model Cards."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
    title: "Monitor model invocation using CloudWatch Logs and Amazon S3"
    checked: 2026-12-06
    expect: ["model invocation logging", "CloudWatch Logs destinations"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
    title: "Monitor Amazon Bedrock API calls using CloudTrail"
    checked: 2026-12-06
    expect: ["management events", "stream-completion event"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/compliance-validation.html
    title: "Compliance validation for Amazon Bedrock"
    checked: 2026-12-06
    expect: ["AWS Artifact", "regulated workloads"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/tagging.html
    title: "Tagging Amazon Bedrock resources"
    checked: 2026-12-06
    expect: ["cost allocation tags", "TagResource request"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
    title: "Amazon SageMaker Model Cards"
    checked: 2026-12-06
    expect: ["Model Registry", "risk rating"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Before an enterprise healthcare analytics division launches a generative AI portal on AWS, internal audit and FinOps teams issue four governance requirements. First, compliance needs complete records of every prompt, model output, caller identity, and token count on `bedrock-runtime` retained for auditing and Athena queries. Second, security operations needs an API-level audit trail tracking control plane changes, Knowledge Base and Guardrail data-plane calls, and accurate streaming call counts without double-counting token-accounting events. Third, external auditors request third-party SOC and ISO compliance reports for Amazon Bedrock. Fourth, FinOps requires cost allocation tags across agents and projects, while model risk management requires standardized documentation of intended uses, risk ratings, and evaluation results for custom models.
:::

## What you need to know

### Model invocation logging (CloudWatch Logs and Amazon S3)

**Model invocation logging** is disabled by default; when enabled via `PutModelInvocationLoggingConfiguration` (inspected with `GetModelInvocationLoggingConfiguration` and removed with `DeleteModelInvocationLoggingConfiguration`), it captures full request bodies, response bodies, token counts, and metadata for `Converse`, `ConverseStream`, `InvokeModel`, and `InvokeModelWithResponseStream`. Only calls to the `bedrock-runtime` endpoint (including OpenAI-compatible Responses and Chat Completions APIs on `bedrock-runtime`) are logged; calls to `bedrock-mantle` are not captured by invocation logging.

Key architectural constraints apply to destinations:

- **Same account and Region**: Your CloudWatch Logs log group or Amazon S3 bucket must reside in the same AWS account and AWS Region as the logging configuration.
- **Permissions and encryption**: S3 buckets must have bucket ACLs disabled and grant `s3:PutObject` to `bedrock.amazonaws.com` scoped with `aws:SourceAccount` and `aws:SourceArn` conditions (plus `kms:GenerateDataKey` on the KMS key if using SSE-KMS). CloudWatch Logs requires an IAM role trusted by `bedrock.amazonaws.com` with `logs:CreateLogStream` and `logs:PutLogEvents`.
- **Modality selection and 100 KB payload split**: You select which modalities to log (`Text`, `Image`, `Embedding`, `Video`). Both CloudWatch Logs and S3 inline JSON bodies up to 100 KB inside each `ModelInvocationLog` entry; binary payloads (such as images) and JSON bodies larger than 100 KB are uploaded as separate objects under the S3 `data` prefix (so large data or binary image outputs require an S3 destination).

Every log entry follows the `ModelInvocationLog` JSON schema, capturing `timestamp`, `accountId`, `region`, `requestId`, `operation`, `modelId`, `identity.arn` (the IAM or STS caller ARN populated automatically), `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, `output.outputTokenCount`, and optional caller-supplied `requestMetadata` key-value pairs. You can query logs directly in CloudWatch Logs Insights (grouping by `identity.arn`) or query gzipped S3 JSON batches using Amazon Athena or process them in AWS Glue ETL.

### CloudTrail management events, data events and stream-completion events

While invocation logging records prompt and completion payloads, **AWS CloudTrail** records who called which Bedrock API, when, and from what IP address (`userIdentity`, `sourceIPAddress`, `tlsDetails`). CloudTrail is enabled by default for recent Event history; creating a multi-Region trail delivers ongoing logs to Amazon S3, where **Amazon GuardDuty** automatically analyzes them for suspicious activity such as removing guardrails or altering training data buckets.

Distinguish **management events** from **data events** carefully on the exam:

- **Management events (logged by default)**: Control plane operations (`CreateAgent`, `StopModelCustomizationJob`) and core inference APIs (`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, `ListAsyncInvokes`).
- **Data events (not logged by default, incur extra charges)**: High-volume data-plane calls require **advanced event selectors** (`eventCategory` equal to `Data`) targeting specific `resources.type` values: `AWS::Bedrock::AgentAlias` (`InvokeAgent`), `AWS::Bedrock::InlineAgent` (`InvokeInlineAgent`), `AWS::Bedrock::KnowledgeBase` (`Retrieve`, `RetrieveAndGenerate`), `AWS::Bedrock::FlowAlias` (`InvokeFlow`), `AWS::Bedrock::Prompt` (`RenderPrompt`), `AWS::Bedrock::Guardrail` (`ApplyGuardrail`, including evaluations during model invocation), and `AWS::Bedrock::Model` / `AWS:Bedrock::AsyncInvoke` (`InvokeModelWithBidirectionalStream`, `GetAsyncInvoke`, `StartAsyncInvoke`).

Two CloudTrail nuances prevent audit errors. First, when multiple guardrails evaluate one invocation, the `assessments` array in the `ApplyGuardrail` data event has no per-assessment identifier and unpredictable ordering, so never map array index to the `resources` list; when an enforced guardrail applies with no request guardrail, `guardrailIdentifier` and `guardrailVersion` carry the marker `ENFORCED`. Use guardrail traces for attribution instead. Second, every streaming call (`InvokeModelWithResponseStream` or `ConverseStream`) emits a second **stream-completion event** with `eventType` equal to `AwsServiceEvent` carrying `inputTokens`, `outputTokens`, and `inferenceRegion` under `serviceEventDetails.AdditionalEventData` (joined to the API call via `serviceEventDetails.parentRequestId`). Because `AwsServiceEvent` is not an authorized API call, always filter CloudTrail queries on `eventType = "AwsApiCall"` when counting invocations or verifying whether IAM/SCPs blocked a request.

### Compliance validation and AWS Artifact

Regulated workloads require formal third-party audit documentation. Note that AWS's new sign-up experience is not designed for regulated workloads; organizations running regulated workloads should sign up for AWS (advanced) or activate advanced features. To verify whether Amazon Bedrock meets specific standards (such as SOC, ISO, or HIPAA), consult **AWS Services in Scope by Compliance Program** and download third-party audit reports directly from **AWS Artifact**. Your overall compliance posture remains governed by data sensitivity, company objectives, and applicable laws.

### Resource tagging for cost and access governance

Tagging assigns key-value metadata to Bedrock resources for resource organization, **cost allocation tags** in AWS Billing and Cost Management, and tag-based IAM access control. Tagging mechanics differ by endpoint:

- **`bedrock-runtime`, `bedrock-agent`, and Bedrock Data Automation control planes**: Supply `tags` at creation time, or use `TagResource`, `UntagResource`, and `ListTagsForResource` against the resource ARN using the matching service client (`bedrock`, `bedrock-agent`, or Data Automation).
- **`bedrock-mantle` endpoint**: Does not expose separate `TagResource` endpoints. Instead, pass `tags` when creating projects, customized models, or reservations, and update them inline via `add_tags` and `remove_tag_keys`. IAM still evaluates `bedrock-mantle:TagResource`, `bedrock-mantle:UntagResource`, and `bedrock-mantle:ListTagsForResource` with `aws:RequestTag`, `aws:TagKeys`, and `aws:ResourceTag` conditions.

### SageMaker Model Cards for model documentation

For customized or fine-tuned models, **Amazon SageMaker Model Cards** (integrated with **SageMaker Model Registry**) provide a structured governance record throughout the model lifecycle. A model card uses a validated JSON schema covering `model_overview`, `intended_uses` (purpose, intended vs non-intended scenarios, `factors_affecting_model_efficiency`, and a `risk_rating` of `Unknown`, `Low`, `Medium`, or `High`), `business_details`, `training_details`, `evaluation_details` (capable of parsing S3 JSON reports from SageMaker Clarify or SageMaker AI Model Monitor), and `additional_information` (ethical considerations and caveats). Any edit other than an approval status change creates a new immutable model card version, and cards can be exported as PDFs for auditors.

### Governance and audit controls compared

| Governance tool | What it captures | Enabled by default | Primary audience and use |
|---|---|---|---|
| Model invocation logging | Full prompts, responses, tokens, `identity.arn`, `requestMetadata` | No (explicit config per Region) | Compliance archives, prompt debugging, token chargeback |
| CloudTrail management events | Control plane APIs plus `InvokeModel` and `Converse` calls | Yes (90-day Event history; trail for S3) | Security forensics, GuardDuty threat detection |
| CloudTrail data events | `InvokeAgent`, `Retrieve`, `InvokeFlow`, `ApplyGuardrail`, async status | No (requires advanced event selectors) | Granular RAG, agent, and guardrail audit trails |
| Resource tagging | Key-value metadata on resources and `bedrock-mantle` projects | Optional | Cost allocation reports and ABAC IAM policies |
| SageMaker Model Cards | Intended use, non-intended use, `risk_rating`, training and Clarify metrics | Optional (integrated with Model Registry) | Model risk committees, external audit PDF exports |

## How it works in practice

First, configure a CloudTrail trail with advanced event selectors in the AWS CLI to record data events for Knowledge Bases (`Retrieve`, `RetrieveAndGenerate`) and Guardrails (`ApplyGuardrail`):

```bash
aws cloudtrail put-event-selectors \
  --trail-name bedrock-governance-trail \
  --advanced-event-selectors '[
    {
      "Name": "Log all data events on a knowledge base in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::KnowledgeBase"] }
      ]
    },
    {
      "Name": "Log all data events on a guardrail in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::Guardrail"] }
      ]
    }
  ]'
```

Second, apply FinOps cost allocation tags to an existing Amazon Bedrock agent using Python `boto3`:

```python
import boto3

bedrock_agent = boto3.client("bedrock-agent", region_name="us-east-1")
agent_arn = "arn:aws:bedrock:us-east-1:111122223333:agent/AGENT12345"

bedrock_agent.tag_resource(
    resourceArn=agent_arn,
    tags={
        "department": "clinical-analytics",
        "environment": "production",
    },
)

current_tags = bedrock_agent.list_tags_for_resource(resourceArn=agent_arn)
print(current_tags["tags"])
```

Together with `PutModelInvocationLoggingConfiguration` delivering gzipped logs to an encrypted S3 bucket, auditors gain end-to-end visibility: CloudTrail proves who called `RetrieveAndGenerate` and `ApplyGuardrail`, invocation logs preserve the exact text and token counts per `identity.arn`, tags attribute spend by department, and Model Cards document approved risk ratings.

:::predict Evidence: finance cannot attribute Bedrock spend to departments, and an auditor cannot connect a retrieval response to the caller. Which records should the team establish?
Require department cost allocation tags and activate them for billing reports. Also retain CloudTrail records for the relevant retrieval and guardrail API calls, with access controlled for audit use. Tags support cost grouping, while CloudTrail provides caller and action evidence.
:::

:::warning Common pitfalls
- **Double-counting streaming calls in CloudTrail**: Counting both `AwsApiCall` and `AwsServiceEvent` stream-completion events doubles reported call volume; always filter on `eventType = "AwsApiCall"` for call counts and authorization checks.
- **Expecting invocation logging to capture `bedrock-mantle` or cross-Region buckets**: Model invocation logging only logs `bedrock-runtime` calls and requires the CloudWatch log group or S3 bucket to be in the exact same account and Region.
- **Leaving S3 ACLs enabled on the invocation logging bucket**: Bucket policies granting `bedrock.amazonaws.com` `s3:PutObject` fail to take effect unless bucket ACLs are disabled.
- **Assuming `InvokeAgent` or `Retrieve` appear in CloudTrail by default**: Unlike `InvokeModel` and `Converse`, agent, flow, prompt, guardrail, and knowledge base runtime operations are data events that require explicit advanced event selectors.
- **Mapping CloudTrail `assessments` array positions to specific guardrails**: When multiple guardrails apply, CloudTrail does not guarantee assessment order or include per-assessment guardrail IDs.
:::

:::exam-lens Exam focus
- Know what **model invocation logging** logs (`Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream` on `bedrock-runtime`), the 100 KB inline JSON threshold (larger JSON or binary goes to S3), and the automatic `identity.arn` vs caller-supplied `requestMetadata`.
- Know **CloudTrail** event classification: `InvokeModel` and `Converse` are management events (logged by default), whereas `InvokeAgent`, `Retrieve`, `RetrieveAndGenerate`, `InvokeFlow`, `RenderPrompt`, and `ApplyGuardrail` are data events requiring advanced event selectors.
- Know the **stream-completion `AwsServiceEvent`** pattern (`serviceEventDetails.parentRequestId`, `AdditionalEventData` token counts, and filtering by `AwsApiCall`).
- Know **AWS Artifact** for third-party audit reports and **AWS Services in Scope by Compliance Program**.
- Know **SageMaker Model Cards** schema sections, `risk_rating` values (`Unknown`, `Low`, `Medium`, `High`), immutable versioning on content edits, and Model Registry integration.
:::

## Summary

- Model invocation logging captures full prompts, responses, token counts, and `identity.arn` to same-account, same-Region S3 or CloudWatch Logs (with payloads over 100 KB or binary images offloaded to S3).
- CloudTrail logs `InvokeModel` and `Converse` as management events by default, while agent, knowledge base, flow, prompt, and guardrail runtime calls require data-event selectors.
- Streaming calls generate a follow-up `AwsServiceEvent` carrying token counts; restrict invocation counts and authorization audits to `AwsApiCall`.
- AWS Artifact provides third-party compliance audit reports, while resource tagging (`TagResource` or inline `bedrock-mantle` tags) enables cost allocation and tag-based IAM policies.
- SageMaker Model Cards integrate with Model Registry to maintain versioned, PDF-exportable documentation of intended uses, risk ratings, training, and evaluation metrics.
