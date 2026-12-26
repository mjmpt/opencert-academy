---
id: sap-l-2.5
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.5]
lang: en
title: "Security and responsible AI controls: guardrails, data protection and model access"
summary: "Guardrails enforce policy outside the prompt. Sensitive data filters mask identifiers in both directions. Tenant isolation must hold in retrieval, caching and logs. Invocation logging is a sensitive store needing retention design. Model access requires the same IAM discipline as any privileged API."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
    title: "Amazon Bedrock Guardrails (AWS)"
    checked: 2026-12-10
    expect: ["guardrails"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "Amazon Bedrock overview (AWS)"
    checked: 2026-12-10
    expect: ["bedrock"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS)"
    checked: 2026-12-10
    expect: ["aws key management service", "aws kms"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center (AWS)"
    checked: 2026-12-10
    expect: ["iam identity center"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS)"
    checked: 2026-12-10
    expect: ["aws waf", "firewall manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A bank pilots a customer chat assistant built on a foundation model. Compliance worries that the model might reveal one customer data to another, produce harmful or investment advice it should not give, or leak prompts into logs. The pilot also sends user text to a third party model provider. You need controls around the model call that protect data, constrain output and leave an audit trail.
:::

## What you need to know

### Guardrails as output and input policy

Amazon Bedrock Guardrails apply configurable policies to model interactions, including denied topics, content filters for harmful categories, word filters, sensitive information filters that detect and redact personal data, and contextual grounding checks that verify responses against a source. A guardrail is attached to a model invocation configuration, so policy travels with the application rather than depending on prompt wording alone. Prompt instructions remain necessary for task behaviour, but enforcement logic belongs in guardrails and application code, because a user prompt can always attempt to talk a model out of its instructions.

Sensitive information filters deserve emphasis in the bank scenario. Personal identifiers in user input can be detected and masked before the model processes them, and identifiers in output can be redacted before the user sees the response. Denied topics stop regulated advice categories the pilot is not approved to give, routing those conversations to a human advisor path instead. Toxicity and bias related content filters reduce harmful output probability. None of these controls make a model incapable of error, so the design also needs citation requirements, refusal behaviour for out of scope topics and human escalation, with metrics on guardrail interventions reviewed by compliance.

Guardrail tuning is an operating practice rather than a launch setting. Denied topics that are too broad push legitimate customers into human queues and train users to rephrase around controls, while filters tuned too loosely pass the harmful cases evaluation sets were built to catch. Intervention metrics per policy, reviewed with compliance owners, drive threshold changes that are themselves versioned and evaluated like prompt changes. Sensitive information filters need the same care, because masking that breaks legitimate order references destroys utility while masking that misses identifiers fails privacy review, and sample based review of filter decisions resolves which error dominates. Contextual grounding checks behave similarly, since a checker calibrated so strictly that correct answers are refused creates a shadow support channel outside the logged system. The mature pattern therefore records guardrail version beside model version on every invocation, reviews intervention and refusal rates weekly, and treats tuning changes as governed releases with the adversarial evaluation set rerun before promotion.

### Data protection around model calls

Prompt data is business data. The application should minimise what it sends: retrieve only the passages and fields the task needs, tokenise or mask identifiers the model does not need, and avoid placing one tenant data in another tenant context through shared caches or retrieval filters. Bedrock invocations run under IAM policies scoped to the model and guardrail resources, with VPC endpoints where private connectivity is required, and KMS encryption for stored conversation artefacts. Logging configuration for model invocations must be a deliberate decision, because prompts and responses in logs become a sensitive store with its own retention and access design.

Provider data handling is part of the architecture record. The design states which provider hosts the chosen model, where data is processed, retention behaviour of the provider, and whether client data trains provider models. For workloads with strict residency or confidentiality rules, model choice may be limited to providers and Regions that meet the policy, and inference profiles must respect those boundaries. Cross Region inference profiles move requests across Regions within a geography, which interacts with residency statements and must be chosen deliberately. These are architecture decisions an auditor can test, unlike a generic statement that data is encrypted.

### Access control, abuse prevention and audit

Model access is a privileged capability. IAM policies scope which roles may invoke which models, guardrails and knowledge bases, and CloudTrail records invocation APIs for audit. API Gateway or an application layer in front of the model authenticates users, applies per tenant throttling and quotas, and blocks abuse patterns, with WAF rules for common web attack traffic. Cost abuse is a security concern for generative endpoints, because a compromised client can burn token budget rapidly, so usage alarms per tenant and automatic throttling belong in the design.

Auditability closes the loop. Log records carry user identity, model identifier, guardrail identifier and version, retrieved document identifiers, latency and token usage, with prompt and response retention set by policy. Evaluation sets include adversarial prompts for each denied topic and sensitive data leakage tests between tenants. Incident response for a bad model output needs a prompt and configuration rollback path, plus a kill switch that disables the assistant or forces human only mode without a code deployment. The exam expects generative AI security answers to layer IAM, guardrails, network privacy, logging and abuse controls around the model, not to rely on prompt secrecy.

## How it works in practice

Put the assistant behind API Gateway with per tenant limits, invoke Bedrock with a guardrail, and store redacted logs. The command block applies a Bedrock guardrail listing shape and invokes a model with its identifier recorded.

```bash
aws bedrock list-guardrails --region us-east-1
aws bedrock-runtime invoke-model --cli-binary-format raw-in-base64-out --model-id amazon.nova-lite-v1:0 --body file://request.json --region us-east-1
```

Step 1: build the guardrail with denied topics for regulated advice, sensitive information filters for personal identifiers, content filters tuned for the customer channel, and a contextual grounding policy tied to the advice knowledge base.

Step 2: scope IAM so only the assistant service role can invoke the chosen model with that guardrail. Add VPC endpoint access and KMS backed log storage, and set invocation logging retention by compliance decision rather than default.

Step 3: front the service with API Gateway authentication, per tenant throttles and WAF managed rules. Alarm on token spend velocity and guardrail intervention spikes, and record model and guardrail versions on every conversation.

Step 4: test adversarial cases before launch: cross tenant retrieval attempts, requests for denied advice, personal data in prompts, and prompt injection inside retrieved documents. Keep a configuration kill switch that forces human only responses.

### Comparison

| Risk | Control layer | Evidence |
| --- | --- | --- |
| Personal data reaches the model or user | Sensitive information filters and masking | Guardrail intervention metrics and redacted logs |
| Regulated advice given without approval | Denied topics plus refusal path | Denied topic test set results |
| One tenant data in another context | Tenant filtered retrieval and cache isolation | Retrieval audit with tenant identifiers |
| Prompt injection in documents | Instruction hierarchy and tool validation in code | Adversarial evaluation set outcomes |
| Cost abuse through the endpoint | Per tenant throttles and spend alarms | Usage records per tenant and model version |

:::predict The assistant’s guardrail masks customer identifiers in model output, but an application log stores the original prompt in a broadly readable bucket. Which control gap should be fixed?
Treat the prompt log as a separate sensitive data store. Minimise or mask identifiers before invocation where possible, then restrict log access to the operational roles that need it, encrypt the store, and set retention to the approved period. Confirm whether invocation logging is necessary for this use case and avoid retaining full prompt content when metadata or redacted records meet the audit need. The output filter protects what the customer sees, but it does not retroactively protect copies written by the application. Validate tenant isolation in retrieval and logging, and keep model and guardrail versions in the audit record without exposing unnecessary customer text.
:::

:::warning Common pitfalls
- Relying on a system prompt as the only control against harmful or regulated output.
- Logging full prompts and responses into a general bucket with broad read access.
- Sharing retrieved context or caches across tenants without filtering.
- Granting model invocation rights broadly to developer roles in production.
- Launching with no kill switch, rollback version or adversarial test set.
:::

:::exam-lens Exam focus
- Enforce content, topic, sensitive data and grounding policy with Bedrock Guardrails.
- Scope model access by IAM to specific models, guardrails and service roles.
- Minimise and mask data sent to models and govern log retention deliberately.
- Throttle per tenant and alarm on spend and guardrail interventions.
- Test adversarial and cross tenant cases and keep a rollback kill switch.
:::

## Summary

- Guardrails enforce policy outside the prompt.
- Sensitive data filters mask identifiers in both directions.
- Tenant isolation must hold in retrieval, caching and logs.
- Invocation logging is a sensitive store needing retention design.
- Model access requires the same IAM discipline as any privileged API.
