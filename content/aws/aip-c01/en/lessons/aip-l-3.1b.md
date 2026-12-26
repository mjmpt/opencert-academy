---
id: aip-l-3.1b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.1]
lang: en
title: "Grounding, Automated Reasoning checks, ApplyGuardrail and prompt injection defenses"
summary: "How to combine contextual grounding checks, Automated Reasoning formal verification, the decoupled ApplyGuardrail API, input tagging, and prompt injection defenses in Amazon Bedrock."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
    title: "Use contextual grounding check to filter hallucinations in responses"
    checked: 2026-12-06
    expect: ["contextual grounding checks", "grounding threshold and relevance threshold"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-automated-reasoning-checks.html
    title: "What are Automated Reasoning checks in Amazon Bedrock Guardrails?"
    checked: 2026-12-06
    expect: ["Automated Reasoning checks", "operate in detect mode only"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html
    title: "Use the ApplyGuardrail API in your application"
    checked: 2026-12-06
    expect: ["ApplyGuardrail API", "decoupled from foundational models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-injection.html
    title: "Prompt injection security"
    checked: 2026-12-06
    expect: ["application-level security concern", "default pre-processing prompt"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
    title: "Test your guardrail"
    checked: 2026-12-06
    expect: ["working draft", "by using streamProcessingMode"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail banking team runs a customer assistant on Amazon Bedrock backed by a retrieval pipeline for fee schedules and loan eligibility documents. During a pre-production security review, three findings block launch. First, the model occasionally states fee waivers that do not appear in the retrieved passages, or quotes an accurate domestic transfer fee when the customer asked about international wire fees. Second, an internal mortgage eligibility microservice calls a third-party model outside Amazon Bedrock, bypassing Bedrock Guardrails altogether. Third, red-team testing uncovered multi-turn prompt injection attempts hidden inside user-supplied account notes. The team needs to decide where contextual grounding checks apply, when Automated Reasoning checks are a better fit, how to apply safeguards independently through `ApplyGuardrail`, how to tag trusted reference passages separately from untrusted user text, and how to test changes before promoting a guardrail version.
:::

## What you need to know

### Contextual grounding checks and safeguard tiers

Contextual grounding checks detect and filter hallucinations in model responses when your application supplies both a reference source and a user query. Amazon Bedrock Guardrails evaluates two distinct dimensions on every response:

- **Grounding**: Checks whether the response is factually accurate based on the provided source. Any new claim introduced in the response that is absent from the source lowers the grounding score.
- **Relevance**: Checks whether the response actually answers the user query. A sentence copied verbatim from the source that addresses a different question receives a low relevance score even though it is grounded.

Both checks generate numeric scores, and you configure a grounding threshold and relevance threshold between `0` and `0.99`. Setting a threshold to `1` is invalid because it would block all content. Responses scoring below either configured threshold are detected as hallucinations and blocked when `action` is set to `BLOCK` (or flagged without blocking when `action` is set to `NONE`). Raising the threshold lowers the chance of hallucinated output reaching users, at the cost of filtering more borderline phrasing.

You choose between two safeguard tiers in `tierConfig` inside `contextualGroundingPolicyConfig`:

- **Classic tier** (the default when `tierConfig` is omitted): Evaluates strict grounding in English, French, and Spanish. Any phrasing not explicitly stated in the source, including reasonable inferences and conversational filler, lowers the grounding score. It suits strict summarization, paraphrasing, and question answering.
- **Standard tier**: Supports responses containing reasoning or conversational phrasing and produces more consistent scores when equivalent answers are worded differently. Standard tier supports the same languages as Standard tier content filters, requires cross-Region inference via `crossRegionConfig` (`guardrailProfileIdentifier`), and is available in a subset of Regions (calling it in unsupported Regions returns a `ValidationException`). A starting threshold of `0.7` for grounding and relevance works well for conversational and reasoning workloads on Standard tier.

Because Standard and Classic tiers score the same text differently, always re-test thresholds against your dataset if you switch tiers. Note an API subtlety: `UpdateGuardrail` replaces the entire policy configuration, so omitting `tierConfig` during an update silently resets a Standard tier guardrail back to `CLASSIC`.

Watch three operational limits when designing around contextual grounding. Maximum input lengths are 100,000 characters for the grounding source, 1,000 characters for the query, and 5,000 characters for the response. Multiple `grounding_source` blocks (or multiple `query` blocks) in one request are combined and evaluated together rather than per chunk. For relevance, if any single chunk is relevant, the whole response is considered relevant; on streaming APIs, an irrelevant response can therefore stream to the caller and only be marked irrelevant after the full response finishes streaming.

### Automated Reasoning checks for policy verification

Contextual grounding checks verify whether text sticks to retrieved passages, whereas **Automated Reasoning checks** use mathematical formal logic to verify natural language statements against explicit policy rules you extract from structured documents. Rather than acting as a binary pattern-matching gate like content filters or denied topics, Automated Reasoning checks operate in detect mode only: they return structured findings, cite the exact policy rules and variable assignments that justify a conclusion, highlight unstated assumptions where a response is incomplete, or prove that a statement mathematically contradicts your rules. Your application inspects these findings to decide whether to serve the answer, ask the model to rewrite it using the feedback, or request clarification from the user.

Implementing Automated Reasoning follows a four-phase lifecycle:

1. **Create a policy**: Upload a structured source document (up to 5 MB and 50,000 characters; larger policies must be split and merged). Automated Reasoning extracts formal logic rules and variables via `StartAutomatedReasoningPolicyBuildWorkflow` and builds a fidelity report with coverage and accuracy scores linked back to source statements.
2. **Test and refine**: Validate rules using generated scenarios and question-and-answer tests via `StartAutomatedReasoningPolicyTestWorkflow`, which translates natural language into logic representations using multiple foundation models.
3. **Deploy**: Save an immutable policy version and attach it to a guardrail (automatable with CloudFormation or CI/CD).
4. **Integrate**: Consume findings from `Converse`, `InvokeModel`, or `ApplyGuardrail` responses at runtime.

Know the boundaries of Automated Reasoning checks before relying on them in production. They currently support English (US) only, do not support streaming APIs, and offer no prompt injection protection and no off-topic detection, so you must pair them with content filters and topic policies. They require plaintext natural language: if any part of a submission contains Base64, hexadecimal escapes, or percent-encoding, the entire payload might not be evaluated. Validation latency grows with the number of policy variables, and overly complex rules or non-linear arithmetic (such as exponents or irrational numbers) can time out or return `TOO_COMPLEX`. A `VALID` finding only guarantees validity for facts captured by your defined policy variables.

Automated Reasoning operations (`StartAutomatedReasoningPolicyBuildWorkflow`, `StartAutomatedReasoningPolicyTestWorkflow`, and runtime validation) automatically use cross-Region inference within the originating geographic boundary (US, EU, or Australia) without extra configuration, keeping customer data inside that residency boundary.

### Comparing grounding and guardrail mechanisms

| Mechanism | Evaluation method | Streaming support | Default action | Primary use case |
|---|---|---|---|---|
| Contextual grounding check | Grounding and relevance scores against source and query | Yes (relevance checked at end) | `BLOCK` or `NONE` | Filtering RAG hallucinations against retrieved chunks |
| Automated Reasoning checks | Formal mathematical logic against extracted policy rules | No (complete text only) | Detect mode only (structured findings) | Auditable rule compliance in finance, HR, or healthcare |
| `ApplyGuardrail` API | Runs configured guardrail policies without model invocation | Not applicable (direct check) | Returns `GUARDRAIL_INTERVENED` or `NONE` | Pre-retrieval input checks and external non-Bedrock models |
| Input tags and qualifiers | Labels `grounding_source`, `query`, and `guard_content` segments | Yes (`Invoke*` and `Converse*`) | Scopes which policies inspect each block | Preventing false positives on trusted RAG context |

### Decoupling validation with the ApplyGuardrail API

The `ApplyGuardrail` API evaluates any text against your pre-configured Amazon Bedrock Guardrails without invoking a foundation model. Because it is decoupled from foundation models, it solves two architectural problems. First, in a RAG pipeline, you can call `ApplyGuardrail` with `source` set to `INPUT` to block disallowed topics, prompt attacks, or PII before spending latency and money on vector retrieval or FM generation. Second, you can enforce uniform organizational guardrails on outputs from models hosted outside Amazon Bedrock, setting `source` to `OUTPUT`.

Every `ApplyGuardrail` request specifies `guardrailIdentifier`, `guardrailVersion`, `source` (`INPUT` or `OUTPUT`), and `content` blocks. The response returns `action` (`GUARDRAIL_INTERVENED` or `NONE`), `outputs` (empty when `NONE`, masked text when anonymized, or the configured blocked message when blocked), `assessments`, and `usage` units. Note that contextual grounding checks require a model response, so they only evaluate `OUTPUT` checks rather than `INPUT` prompts. By default, `ApplyGuardrail` (and traces in `Invoke*` or `Converse*`) only reports policies that triggered a violation. Passing `outputScope` set to `FULL` in `ApplyGuardrail` (or `trace` set to the enabled full option in `Invoke*` and `Converse*`) includes non-detected policy scores for debugging, except for word filters and regex rules.

### Input tagging and content qualifiers

In RAG applications, retrieved documents often contain sensitive terms or instructions that should serve as reference material without tripping word filters or content filters meant for user input. Amazon Bedrock provides two mechanisms depending on the API family:

- **Invoke APIs (`InvokeModel`, `InvokeModelWithResponseStream`)**: Wrap segments in XML-style tags with a matching `tagSuffix` in `amazon-bedrock-guardrailConfig`. Use `<amazon-bedrock-guardrails-groundingSource_xyz>`, `<amazon-bedrock-guardrails-query_xyz>`, and `<amazon-bedrock-guardrails-guardContent_xyz>` (replacing `xyz` with your `tagSuffix`). Without `guardContent` tags, other policies skip system prompts and evaluate messages; with `guardContent` tags, other policies evaluate only what sits inside `guardContent` and skip untagged text, `groundingSource`, and `query` unless nested inside `guardContent`.
- **Converse APIs and `ApplyGuardrail`**: Assign `qualifiers` on each text block inside `guardContent` (for `Converse`) or `content` (for `ApplyGuardrail`). Blocks tagged `["grounding_source"]` or `["query"]` are evaluated only by the contextual grounding check and skipped by content, topic, word, sensitive information, and prompt attack filters. Blocks with `["guard_content"]` or no qualifier are evaluated by both contextual grounding (as the response) and all other policies. To evaluate a grounding source or query under other policies as well, supply both qualifiers, such as `["grounding_source", "guard_content"]`.

### Prompt injection defenses and guardrail testing

Under the AWS Shared Responsibility Model, AWS secures the Bedrock service and infrastructure, while customers own application-level security, including preventing prompt injection. AWS compares prompt injection to SQL injection in database workloads and recommends four application practices: validate and sanitize user input before sending it to Bedrock APIs, avoid raw string concatenation in favor of structured parameterization and least privilege, run regular penetration tests and DAST, and keep the Bedrock SDK updated.

When building with Amazon Bedrock Guardrails and Agents, layer three additional controls: enable the prompt attack content filter on your guardrail, enable the agent's default pre-processing prompt (a lightweight FM classification step that you can customize or extend with a custom AWS Lambda response parser), and clearly define allowed scope in system prompts for newer models that distinguish system and user roles.

Test changes iteratively using the mutable `DRAFT` working draft in the console test window or Text playground before creating an immutable numeric guardrail version for production. In `InvokeModel` or `InvokeModelWithResponseStream`, pass `X-Amzn-Bedrock-GuardrailIdentifier`, `X-Amzn-Bedrock-GuardrailVersion`, and `X-Amzn-Bedrock-Trace: ENABLED` headers alongside `amazon-bedrock-guardrailConfig` in the JSON body (`Content-Type: application/json`). Omitting `amazon-bedrock-guardrailConfig` when the header enables a guardrail, or including it when disabled, triggers a validation error. On `InvokeModelWithResponseStream`, `streamProcessingMode` selects `SYNCHRONOUS` or `ASYNCHRONOUS` guardrail evaluation, and the trace appears only on the final chunk.

## How it works in practice

The following Python `boto3` example uses `ApplyGuardrail` to check a response generated by an external microservice model against a Standard tier contextual grounding guardrail. It separates the retrieved fee schedule, the user's question, and the candidate response using `qualifiers`, enables `outputScope="FULL"` to inspect grounding and relevance scores even when the response passes, and prints the evaluation results.

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")

source_text = (
    "Checking account monthly maintenance fee is $10. "
    "Domestic transfers have no charge. "
    "International wire transfers carry a 1% transaction fee."
)
user_query = "What is the fee for an international wire transfer?"
candidate_response = "International wire transfers carry a 1% transaction fee."

response = client.apply_guardrail(
    guardrailIdentifier="my-guardrail-id",
    guardrailVersion="1",
    source="OUTPUT",
    outputScope="FULL",
    content=[
        {
            "text": {
                "text": source_text,
                "qualifiers": ["grounding_source"],
            }
        },
        {
            "text": {
                "text": user_query,
                "qualifiers": ["query"],
            }
        },
        {
            "text": {
                "text": candidate_response,
                "qualifiers": ["guard_content"],
            }
        },
    ],
)

print("Action:", response["action"])
for assessment in response.get("assessments", []):
    cg = assessment.get("contextualGroundingPolicy", {})
    for f in cg.get("filters", []):
        print(f["type"], "score=", f["score"], "threshold=", f["threshold"], "action=", f["action"])
```

If `candidate_response` instead said `"Domestic transfers have no charge"`, the grounding score would remain high because the fact is in `source_text`, but the relevance score would drop below threshold and `action` would return `GUARDRAIL_INTERVENED`. Because `outputScope` is set to `FULL`, your application receives exact scores on passing responses as well, allowing you to tune thresholds offline before tightening `0.7` in production.

:::predict Evidence: an automated response must be blocked when its grounding relevance is too low, and reviewers need score data to tune the threshold. Which evaluation setup supports that decision?
Use contextual grounding checks with a relevance threshold and configure the output scope to return the score information needed for analysis. Test known grounded and weakly grounded examples, confirm the intervention behavior, and use the recorded scores to calibrate the threshold before tightening production enforcement.
:::

:::warning Common pitfalls
- **Using `Automated Reasoning` alone without other policies**: Automated Reasoning checks do not detect prompt injection or off-topic responses, and ignore Base64 or hex-encoded obfuscation; always combine them with content filters and topic policies.
- **Expecting Automated Reasoning to block or stream**: Automated Reasoning checks operate in detect mode only and do not support streaming APIs, so your application must inspect findings on complete responses and handle rewrites or blocks itself.
- **Omitting `tierConfig` during `UpdateGuardrail`**: Updating a Standard tier contextual grounding guardrail without resending `tierConfig` resets the guardrail back to `CLASSIC`, changing scoring behavior for conversational responses.
- **Streaming contextual grounding relevance surprises**: Relevance is satisfied if any chunk answers the query, so on streaming endpoints an irrelevant response can finish streaming to the user before the final check flags it.
- **Forgetting `amazon-bedrock-guardrailConfig` in `InvokeModel` headers**: Enabling a guardrail via `X-Amzn-Bedrock-GuardrailIdentifier` without matching `amazon-bedrock-guardrailConfig` in the JSON body (or sending non-`application/json` content types) causes an error.
:::

:::exam-lens Exam focus
- Know the difference between **grounding** (factually supported by `grounding_source`) and **relevance** (answers `query`), the `0` to `0.99` threshold range, and the Classic vs Standard tier trade-offs (Standard supports conversational/reasoning content and requires `crossRegionConfig`).
- Know when to choose **Automated Reasoning checks** over contextual grounding: formal logic verification against explicit domain rules with auditable findings, detect mode only, English (US) only, no streaming, and no prompt injection or encoded-text protection.
- Know how **`ApplyGuardrail`** decouples guardrail enforcement from Bedrock FM invocation (`source` `INPUT` vs `OUTPUT`, `outputScope="FULL"` for debugging).
- Know how **`qualifiers`** (`grounding_source`, `query`, `guard_content`) and **`tagSuffix`** XML tags control which policies evaluate each block.
- Know that prompt injection is a customer application-level responsibility under the Shared Responsibility Model, mitigated with input validation, parameterized prompts, guardrail prompt attack filters, and agent pre-processing prompts.
:::

## Summary

- Contextual grounding checks score responses on grounding and relevance (`0` to `0.99`) against a reference source and user query.
- Standard tier supports conversational and reasoning answers and requires cross-Region inference, whereas Classic tier applies strict grounding by default.
- Automated Reasoning checks mathematically validate plaintext English (US) responses against versioned formal logic policies in detect mode only.
- `ApplyGuardrail` runs guardrail checks without invoking a Bedrock FM, supporting pre-retrieval input validation and third-party models.
- Input tags (`tagSuffix`) and `qualifiers` isolate grounding sources and queries from unrelated filters unless `guard_content` is also included.
- Defend against prompt injection in depth by combining input sanitization, scoped system prompts, agent pre-processing prompts, and tested guardrail versions.
