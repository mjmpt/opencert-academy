---
id: aip-l-3.2b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.2]
lang: en
title: "Privacy controls: Bedrock PII filters, Amazon Comprehend, Amazon Macie and data retention"
summary: "How to protect sensitive data across prompts, responses, and S3 repositories using Bedrock sensitive information filters, Comprehend PII detection, Amazon Macie, and Bedrock data retention modes."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
    title: "Remove PII from conversations by using sensitive information filters"
    checked: 2026-12-06
    expect: ["sensitive information filters", "Amazon CloudWatch log data protection"]
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
    title: "Detecting PII entities"
    checked: 2026-12-06
    expect: ["English or Spanish text documents", "asynchronous batch job"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-06
    expect: ["Automated sensitive data discovery", "custom data identifiers"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
    title: "Data retention"
    checked: 2026-12-17
    expect: ["zero data retention", "set your data retention mode to none"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A health insurance carrier operates a claims assistant on Amazon Bedrock supported by an Amazon S3 document repository. After a privacy compliance audit, the engineering team receives four urgent action items. First, auditors discovered raw email addresses and Social Security numbers inside CloudWatch model invocation logs and inside tool call arguments, even though a Bedrock guardrail was configured to mask PII. Second, 50,000 historical claim transcripts stored in S3 must be scrubbed of PII before knowledge base ingestion. Third, security wants continuous monitoring across all S3 buckets to catch newly uploaded unencrypted PII or accidentally public buckets. Fourth, legal requires zero data retention enforced across the AWS account and enforced by Organization policy, while clarifying how newer models with human review requirements behave.
:::

## What you need to know

### Bedrock Guardrails sensitive information filters

Amazon Bedrock Guardrails uses **sensitive information filters** to detect and handle PII in input prompts and model responses. It combines two detection engines: a probabilistic, context-dependent machine learning model covering built-in categories (General such as `NAME`, `EMAIL`, `PHONE`, `ADDRESS`; Finance such as `CREDIT_DEBIT_CARD_NUMBER`, `PIN`, `SWIFT_CODE`; IT such as `IP_ADDRESS`, `AWS_ACCESS_KEY`, `AWS_SECRET_KEY`; plus US, Canada, and UK government identifiers) and custom regular expressions (`regexesConfig`) for organization-specific formats like booking IDs or claim numbers. Detection works across both natural language and code domains, catching PII inside variable names, comments, or string literals.

For each PII entity or regex pattern, you configure an action of `BLOCK` (replaces the entire prompt or response with your blocked message), `ANONYMIZE` (masks the detected span with its entity type such as `{NAME}` or `{EMAIL}`), or `NONE` (detect only), and you can set separate `inputAction`/`inputEnabled` and `outputAction`/`outputEnabled` behaviors. Because ML PII detection depends on surrounding context, short isolated words or digit strings can be missed or misclassified; providing full sentences improves accuracy. Custom regex filters do not support regex lookaround matches.

Understanding what sensitive information filters do **not** cover explains the audit findings:

- **Tool use fields**: In function-calling workloads, the filter evaluates text content only and does not evaluate `toolUse.input` (or `tool_use` parameters), `toolResult` returned to the model, or `toolSpec` tool definitions. PII generated into tool call arguments is neither blocked nor masked.
- **Model invocation logs**: When invocation logging is enabled, the `input` field written to CloudWatch Logs or S3 always records the original, unmodified request regardless of guardrail masking. To mask or protect sensitive data inside logs, enable **Amazon CloudWatch log data protection**.
- **Guardrail trace output**: The `match` field inside `GuardrailPiiEntityFilter` returned in API traces contains the original unmasked PII value so your application logic can inspect what matched.

### Amazon Comprehend PII detection and redaction

When you need to inspect or scrub stored documents before they ever enter a prompt or knowledge base, **Amazon Comprehend** detects PII entities in English or Spanish text documents using two modes:

- **Real-time analysis (`Locate` PII entities)**: Processes single UTF-8 documents up to 100 KB synchronously via console or API and returns an `Entities` list containing `Type`, `Score` (confidence), `BeginOffset`, and `EndOffset` character positions. Your application can then apply custom masking, tokenization, or rejection rules using those offsets.
- **Asynchronous batch job (`Redact` PII entities)**: Processes collections of documents in S3 asynchronously and outputs redacted copies with detected PII characters replaced by asterisks (`*`).

Amazon Comprehend covers universal entity types (`NAME`, `ADDRESS`, `CREDIT_DEBIT_NUMBER`, `DATE_TIME`, `AWS_ACCESS_KEY`, `PASSWORD`) and country-specific identifiers (`SSN`, `BANK_ACCOUNT_NUMBER`, `BANK_ROUTING`, `CA_SOCIAL_INSURANCE_NUMBER`, `IN_AADHAAR`, `UK_NATIONAL_INSURANCE_NUMBER`).

### Amazon Macie for S3 sensitive data discovery

While Comprehend transforms individual documents in an ingestion pipeline, **Amazon Macie** provides continuous security posture and sensitive data discovery across your Amazon S3 general purpose bucket estate. Upon enablement, Macie builds a bucket inventory and monitors access control and encryption settings, generating **policy findings** if a bucket becomes publicly accessible or unencrypted.

Macie discovers sensitive objects through two complementary options:

- **Automated sensitive data discovery**: Continually evaluates your S3 inventory and uses sampling techniques to inspect representative objects across buckets, providing broad ongoing visibility.
- **Sensitive data discovery jobs**: On-demand or recurring jobs with targeted scope, sampling depth, and object property filters for deep compliance scans.

Macie pairs built-in **managed data identifiers** (ML and pattern matching for PII, financial data, and credentials) with **custom data identifiers** (your own regex plus optional character sequences and proximity rules for proprietary IDs) and **allow lists** (exceptions such as test datasets or public company phone numbers). Findings include severity ratings and publish to **Amazon EventBridge** (triggering Lambda remediation or SNS alerts) and **AWS Security Hub CSPM**. Multiple accounts can be managed centrally through **AWS Organizations**.

### Comparing AWS privacy and data discovery controls

| Control | Where it operates | Action taken | Key limitation or blind spot |
|---|---|---|---|
| Bedrock sensitive information filters | Real-time FM prompts and responses | `BLOCK`, `ANONYMIZE` (`{TYPE}`), or `NONE` | Skips `toolUse.input`/`toolResult`/`toolSpec`, invocation logs, and trace `match` |
| Amazon Comprehend PII | English and Spanish documents (<=100 KB sync, batch for S3) | Returns character offsets (sync) or `*` redacted text (batch) | Document/text analysis service; does not monitor S3 bucket posture |
| Amazon Macie | Amazon S3 general purpose buckets | Generates policy and sensitive data findings to EventBridge/Security Hub | Discovers and alerts on S3 objects; does not inline-redact FM prompts |
| Bedrock data retention mode | Regional account or project inference policy | Controls whether AWS retains inputs/outputs (`none`, `default`, `aws_review`) | Setting `none` makes models requiring retention unavailable (`ValidationException`) |

### Bedrock data retention modes and governance

Amazon Bedrock gives you explicit Regional control over whether inference prompts and outputs are retained across `InvokeModel`, `Converse`, Messages, Chat Completions, and Responses APIs. Amazon Bedrock does not share customer content with model providers under any current mode. Retention is governed by an ordered scale from least to most permissive:

`none < default < aws_review < provider_data_share` (plus `inherit` as the default unassigned value).

- **`none`**: Zero data retention (ZDR). AWS writes no request or response data to durable storage. On the Responses API, `store` defaults to `false` and `store=true` is rejected.
- **`default`**: Applies each model's standard retention behavior (AWS may retain data for safety and abuse prevention, never shared with providers). Note that passing `store=false` on the Responses API alone does **not** guarantee zero data retention; you must set the retention mode to `none`.
- **`aws_review`**: Retains inputs and outputs within the AWS boundary for up to 30 days so AWS can perform automated or human review for models whose provider requires human review as a condition of access (unless a trusted access program such as Anthropic EFS/EDC or OpenAI PSP changes storage or reviewers). Content never leaves AWS to the provider.
- **`provider_data_share` (legacy)**: Retained for backward compatibility; behaves identically to `aws_review` because provider sharing is not supported today.

Effective mode is resolved per request as the first non-`inherit` value in `(project -> account -> model default)`. Each model declares `allowed_modes`; if your effective mode sits below what a model requires, the model appears `unavailable` on `bedrock-mantle` and returns a `ValidationException` on `bedrock-runtime`. Setting `aws_review` at a project level does not cause models that allow `none` to retain data. Note that at launch there is no console UI for data retention: you configure it via API, CLI (`aws bedrock update-project`), or SDK. Organizations enforce retention centrally using IAM or SCPs with the `bedrock:DataRetentionMode` and `bedrock-mantle:DataRetentionMode` condition keys, making sure to cover `PutAccountDataRetention`, `CreateProject`, and `UpdateProject` because project settings override account settings.

## How it works in practice

To scrub PII from prompts and responses while catching custom claim numbers, configure a `CreateGuardrail` payload with `sensitiveInformationPolicyConfig`:

```json
{
  "name": "claims-pii-guardrail",
  "description": "Masks standard PII and internal claim identifiers",
  "blockedInputMessaging": "Your input contains restricted personal information.",
  "blockedOutputsMessaging": "The response was blocked due to sensitive information policy.",
  "sensitiveInformationPolicyConfig": {
    "piiEntitiesConfig": [
      {
        "type": "EMAIL",
        "action": "ANONYMIZE",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      },
      {
        "type": "US_SOCIAL_SECURITY_NUMBER",
        "action": "BLOCK",
        "inputAction": "BLOCK",
        "inputEnabled": true,
        "outputAction": "BLOCK",
        "outputEnabled": true
      }
    ],
    "regexesConfig": [
      {
        "name": "ClaimNumber",
        "pattern": "CLM-[0-9]{8}",
        "action": "ANONYMIZE",
        "description": "Eight digit internal claim identifier",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      }
    ]
  }
}
```

Next, enforce zero data retention on a dedicated Bedrock project (`proj_abcdefghijklmnopqrst`) using the AWS CLI, and verify the project's configuration:

```bash
aws bedrock update-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --data-retention mode=none \
  --region us-east-1

aws bedrock get-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --region us-east-1
```

Combining this project-level `none` retention setting with an SCP denying `bedrock:DataRetentionMode` values other than `none`, CloudWatch log data protection on invocation log groups, Comprehend batch redaction before S3 knowledge base ingestion, and Macie automated discovery on S3 buckets closes every privacy gap raised in the audit.

:::predict Evidence: an audit finds sensitive fields in source documents copied to an S3 knowledge base, while the organization requires retained Bedrock data to use the none setting. What should be corrected?
Apply the organization’s retention restriction and verify the effective setting for each relevant Region. Redact sensitive fields before documents enter the S3 knowledge base, then review the resulting source data and invocation logging configuration. Retention controls do not remove sensitive values already present in an ingestion source.
:::

```oca-lab
{
  "id": "privacy-ingestion",
  "type": "branch",
  "title": "Protect knowledge base inputs",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A team finds customer account numbers in documents before S3 knowledge base ingestion. What is the correct next step?",
      "choices": [
        {
          "label": "Ingest the documents unchanged and rely on a Bedrock retention setting.",
          "verdict": "avoid",
          "outcome": "Sensitive values remain in the knowledge base source.",
          "explain": "A retention setting governs retained inference data, not existing source documents."
        },
        {
          "label": "Redact the sensitive fields before ingestion and inspect the resulting source documents.",
          "verdict": "best",
          "outcome": "The knowledge base receives the reviewed content.",
          "explain": "Retention settings do not remove sensitive values from the source corpus.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The redacted corpus is ready. What should the team verify before enabling the application?",
      "choices": [
        {
          "label": "Confirm the organization retention restriction is effective in each relevant Region and review logging access.",
          "verdict": "best",
          "outcome": "The deployment matches the data handling requirement.",
          "explain": "Effective configuration and log access both matter to the audit.",
          "next": ""
        },
        {
          "label": "Assume the restriction applies globally after setting it in one Region.",
          "verdict": "avoid",
          "outcome": "A Region may use a different retention configuration.",
          "explain": "The lesson’s controls require checking the applicable Regions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming Bedrock PII masking protects CloudWatch invocation logs or tool calls**: Invocation logs capture the unmodified input, trace `match` fields contain original PII, and tool fields (`toolUse.input`, `toolResult`, `toolSpec`) are not evaluated by sensitive information filters.
- **Relying on `store=false` in the Responses API for zero data retention**: Some models still retain data for safety review unless the retention mode is explicitly set to `none`.
- **Omitting `CreateProject` and `UpdateProject` from data retention SCPs**: Because project mode overrides account mode, restricting only `PutAccountDataRetention` leaves a bypass through projects.
- **Using regex lookaround syntax in `regexesConfig`**: Guardrail custom regex filters do not support lookaround matches and will fail validation.
- **Testing Bedrock PII detection with single-word inputs**: The ML detector is context-dependent; single words or bare numbers without surrounding prose reduce detection accuracy.
:::

:::exam-lens Exam focus
- Know the exact blind spots of **Bedrock sensitive information filters**: `toolUse.input`/`toolResult`/`toolSpec`, CloudWatch model invocation logs (use CloudWatch log data protection), and trace `match` fields.
- Know when to use **Amazon Comprehend PII** (English/Spanish document detection up to 100 KB sync with offsets, or asynchronous batch S3 redaction with `*`) versus **Amazon Macie** (S3 bucket security posture, automated sampling discovery vs targeted jobs, custom data identifiers with proximity rules, EventBridge/Security Hub findings).
- Memorize the **Bedrock data retention precedence** (`project -> account -> model default` first non-`inherit` value) and mode ordering (`none < default < aws_review < provider_data_share`).
- Know that **`aws_review`** retains data within AWS for up to 30 days for AWS review only where a model requires it, never shares content with model providers, and setting `none` blocks models requiring retention with `ValidationException`.
:::

## Summary

- Bedrock sensitive information filters block or mask (`{TYPE}`) built-in PII entities and custom regex patterns across natural language and code, but skip tool payloads and invocation logs.
- Amazon Comprehend locates PII offsets in real time (up to 100 KB) and redacts collections of English or Spanish documents asynchronously via batch jobs.
- Amazon Macie inventories S3 buckets for access/encryption risks and detects sensitive objects continuously or via scheduled discovery jobs, routing findings to EventBridge and Security Hub CSPM.
- Bedrock data retention is configured per Region via API/CLI/SDK at the account or project level (`none`, `default`, `aws_review`, `inherit`) and enforced across Organizations with `bedrock:DataRetentionMode` IAM/SCP conditions.
