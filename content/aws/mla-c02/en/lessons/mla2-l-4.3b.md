---
id: mla2-l-4.3b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.3]
lang: en
title: "Implementing Amazon Bedrock Guardrails, sensitive data protection, and CI/CD security"
summary: "Apply Amazon Bedrock Guardrails for content filtering, PII redaction, prompt-attack defense, and contextual grounding, and secure MLOps CI/CD pipelines with Amazon Inspector and supply-chain controls."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
    title: "Detect and filter harmful content by using Amazon Bedrock Guardrails (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["amazon bedrock guardrails"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (Amazon Inspector)"
    checked: 2026-12-30
    expect: ["amazon inspector"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/security-iam.html
    title: "Identity and access management for Amazon Bedrock (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["identity and access management for amazon bedrock"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/mlops-checklist/introduction.html
    title: "Evaluating your ML project with the MLOps checklist (AWS Prescriptive Guidance)"
    checked: 2026-12-30
    expect: ["mlops checklist"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Prompt injection and unpatched container CVEs discovered before launch
Two days before launching a customer-facing banking assistant, red-team testing uncovered two vulnerabilities: a customer query containing hidden instructions tricked the assistant into ignoring system rules and offering unauthorized tax advice, while a third-party RAG document leaked a support agent's Social Security Number from a ticket note. Simultaneously, security engineering blocked the deployment pipeline because the custom SageMaker PyTorch container in Amazon ECR had never been scanned for critical OS CVEs.
:::

## Configuring Amazon Bedrock Guardrails safeguards

**Amazon Bedrock Guardrails** provides centralized, model-independent safety, privacy, and hallucination controls across Bedrock foundation models, Bedrock Knowledge Bases, Bedrock Agents, and even external or SageMaker-hosted models via the standalone **`ApplyGuardrail` API**.

You configure up to six complementary guardrail policies in one versioned guardrail resource:

| Guardrail policy | What it evaluates | Typical action |
|---|---|---|
| **Content filters** | Hate, Insults, Sexual, Violence, Misconduct, and **Prompt Attack** (text/image) | Block harmful input prompts or toxic model outputs per strength tier |
| **Denied topics** | Natural-language topic definitions (for example, unauthorized tax or investment advice) | Return a custom blocked message before or after model generation |
| **Word filters** | Custom profanity lists, competitor names, or confidential project codenames | Block exact words or phrases |
| **Sensitive information filters** | Built-in PII entities (SSN, credit card, email, AWS keys) and custom regex patterns | **Block** the turn entirely or **Anonymize (mask)** PII with placeholders (`{SSN}`) |
| **Contextual grounding checks** | Grounding score (supported by retrieved RAG source) and Relevance score (answers user query) | Block responses falling below threshold to curb RAG hallucinations |
| **Automated Reasoning checks** | Formal mathematical logic verification against declared policy rules | Validate rule-heavy HR/compliance answers and explain violations |

Two operational details are vital when deploying Bedrock Guardrails in production:

- **Input tagging for indirect prompt injection (`guardContent` qualifiers)**: When assembling prompts that mix trusted system instructions with untrusted retrieved RAG chunks or web text, tag untrusted segments so **Prompt Attack** filters inspect user inputs and external text without falsely blocking your own system instructions.
- **Reasoning block behavior**: AWS notes that Bedrock Guardrails filters user inputs and model responses, **excluding reasoning content blocks** (chain-of-thought reasoning blocks emitted by reasoning models). Never rely solely on guardrails to scrub secrets inside internal reasoning traces; keep confidential secrets out of model context in the first place.

:::exam-lens Use ApplyGuardrail for models hosted outside Amazon Bedrock
If an exam scenario asks how to enforce consistent PII redaction and denied-topic checks on a **self-hosted open-weight LLM running on a SageMaker AI endpoint** (or a third-party external LLM), the answer is calling the **`ApplyGuardrail` API** in your application middleware before sending prompts to the endpoint and after receiving responses.
:::

## Mitigating AI-specific security risks and responsible AI controls

Prompt injection and data leakage require defense in depth beyond a single guardrail filter:

1. **Indirect prompt injection in RAG**: Malicious instructions embedded inside ingested PDFs, emails, or web pages can instruct an agent to exfiltrate chat history via a tool call. Combine Guardrails **Prompt Attack** detection with **least-privilege tool scopes** (never give a public chatbot write/delete/email tools without Return of Control or explicit user confirmation) and strict output URL/schema validation.
2. **Sensitive data minimization**: Redact PII upstream during ETL (using AWS Glue / Amazon Comprehend PII detection or CloudWatch Logs data protection) before indexing documents into a vector database, rather than relying exclusively on output masking at inference time.
3. **Immutable guardrail versioning**: Just like Prompt Management, publish numbered guardrail versions (`guardrailVersion: "1"`) and reference the pinned version from production applications so edits to `DRAFT` never disrupt live safety thresholds.

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

# Standalone ApplyGuardrail check usable even before/after SageMaker AI endpoints
guard_res = bedrock_runtime.apply_guardrail(
    guardrailIdentifier="gr-banking-safety-01",
    guardrailVersion="2",
    source="OUTPUT",
    content=[{"text": {"text": "Contact Alex at 123-45-6789 for tax filing tricks."}}],
)

print("Action:", guard_res["action"])  # GUARDRAIL_INTERVENED when blocked or masked
```

## Securing CI/CD pipelines and ML container supply chains

Model weights and Python inference images carry traditional software supply-chain risks. Attackers target unpinned `pip` packages, vulnerable base OS libraries inside containers, and untrusted pickle/PyTorch checkpoint serialization formats (`pickle` code execution during `torch.load`).

Harden ML CI/CD pipelines in **CodeBuild** and **CodePipeline** with four automated security gates:

- **Amazon Inspector ECR image scanning**: Enable **Amazon Inspector** enhanced continuous scanning on Amazon ECR repositories. On every `docker push` from CodeBuild, Inspector builds an SBOM and scans OS packages and Python/language dependencies for CVEs; fail the CodePipeline build stage automatically if `CRITICAL` or `HIGH` CVEs with available fixes appear.
- **Static code and IaC security analysis (`Amazon CodeGuru Security` / linters)**: Scan training scripts, inference handlers, and CloudFormation/CDK templates in CodeBuild for hardcoded credentials, SQL injection in feature queries, unsafe `pickle` deserialization (prefer **Safetensors** weights over raw pickle `.pt`/`.bin` checkpoints), and overly permissive IAM wildcards.
- **Immutable image digests and signed artifacts**: Deploy containers by immutable SHA-256 **image digest** (`@sha256:...`) rather than mutable `:latest` tags, and sign release artifacts or restrict `ecr:PutImage` to the CI/CD build role only.
- **Artifact quarantine and KMS isolation**: Separate developer sandbox ECR/S3 buckets from production registries so only pipelines passing Inspector scans and Model Registry approvals can promote artifacts into production.
- **Automated IAM Access Analyzer and IaC linting**: Run IAM Access Analyzer policy validation and `cfn-lint` / `checkov` checks inside CodeBuild before deployment stages execute, rejecting templates that introduce public S3 buckets, unencrypted EBS volumes, or wildcard `iam:PassRole` permissions.

## Incident response and responsible AI audits

Defense in depth also covers post-deployment audits and fast containment when an AI guardrail or dependency vulnerability triggers in production:

1. **Pin and roll back guardrail versions**: When a new guardrail policy version causes unexpected false-positive blocks on legitimate customer queries, revert the application configuration parameter to the previous immutable `guardrailVersion` immediately without redeploying application code.
2. **Audit intervention telemetry**: Route `GUARDRAIL_INTERVENED` trace spans and blocked category counts to CloudWatch Logs Insights (with PII masking enabled) so security teams spot coordinated prompt-attack probing or recurring RAG grounding gaps.
3. **Continuous CVE re-evaluation**: Amazon Inspector continuously rescans already-pushed ECR images whenever new CVEs are disclosed, firing EventBridge findings even for models deployed months earlier so teams rebuild and redeploy patched inference containers proactively.

:::warning Unsafe deserialization in imported model checkpoints
Loading untrusted `.pkl` or legacy PyTorch `.pt` files executes arbitrary Python code embedded in pickle opcodes at load time. When importing external open-weight models or third-party adapters into SageMaker AI, require **Safetensors** format (`.safetensors`), verify SHA-256 checksums, and run untrusted containers with `EnableNetworkIsolation: true` and read-only root filesystems where supported.
:::

:::predict Predict before checking: your banking assistant uses a Bedrock Guardrail configured to **Anonymize** SSNs (`{US_SOCIAL_SECURITY_NUMBER}`) on `OUTPUT`, and you also add a **Contextual Grounding** threshold of `0.80`. A user asks a policy question, and the RAG model fabricates an ungrounded fee schedule while mentioning no PII. What does `apply_guardrail` / `converse` return?
`GUARDRAIL_INTERVENED` with the blocked guardrail message. Even though no PII triggered the sensitive information filter, the **Contextual Grounding** check detected that the fabricated fee schedule lacked support in the retrieved RAG context (`grounding < 0.80`) and intervened.
:::

Returning to the pre-launch vulnerabilities, enabling **Amazon Bedrock Guardrails** with **Prompt Attack** content filtering, a **Denied Topic** rule for tax advice, and **Sensitive Information PII anonymization** closes the red-team findings, while wiring **Amazon Inspector** ECR scans, CodeGuru Security checks, Safetensors verification, and immutable image-digest promotion into **CodePipeline** clears the security engineering block.
