---
id: secai-l-2.5
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-2.5]
lang: en
title: "Monitoring, logging, cost control, and auditing for AI systems"
summary: "Implement prompt and log monitoring, log sanitization and protection, confidence and rate tracking, cost attribution, and quality and compliance auditing."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/ai-foundry/concepts/observability
    title: "Observability in generative AI (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["monitoring", "tracing"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-cw.html
    title: "Monitor inference using Amazon CloudWatch metrics (AWS)"
    checked: 2026-12-08
    expect: ["cloudwatch", "metrics"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-management.html
    title: "Track usage and costs in Amazon Bedrock (AWS)"
    checked: 2026-12-08
    expect: ["usage", "cost"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
    title: "Contextual grounding check to filter hallucinations (AWS)"
    checked: 2026-12-08
    expect: ["hallucinations", "grounding"]
  - url: https://www.cisa.gov/resources-tools/resources/managing-ai-token-consumption-operational-resilience
    title: "Managing AI Token Consumption for Operational Resilience (CISA)"
    checked: 2026-12-08
    expect: ["token", "denial"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Two months after launching an enterprise customer-service AI assistant, the finance team flags a sudden 400% spike in monthly token charges, while compliance auditors ask for proof that recent model updates did not increase hallucinations or demographic bias. When the SOC inspects the logging bucket to investigate the billing spike, they discover raw customer prompts containing credit-card numbers stored in plaintext alongside unrestricted developer read access. You need to overhaul AI monitoring, log handling, cost tracking, and continuous auditing.

## What you need to know

### Why AI observability goes beyond HTTP uptime

Standard infrastructure telemetry tracks CPU load, HTTP 500 rates, and disk space. An AI service can return HTTP 200 OK while hallucinating dangerous instructions, leaking sensitive data, degrading in fairness after a minor model swap, or burning through a monthly token budget in an afternoon. AI monitoring and auditing combine security telemetry, operational cost attribution, and output-quality governance.

### Prompt and log monitoring, sanitization, and protection

- **Prompt monitoring (query and response)**: inspecting incoming user queries and outgoing model responses (either synchronously at the gateway or asynchronously via sampled audit streams) for guardrail triggers, jailbreak attempts, denied topics, and sensitive data leaks.
- **Log monitoring**: shipping structured AI gateway telemetry (caller identity, model version, guardrail verdict, token counts, latency, tool calls) into a SIEM for correlation and anomaly alerting.
- **Log sanitization**: scrubbing or redacting PII, payment card numbers, API keys, and sensitive business payloads **before** writing prompt or response records to log storage. Sanitization stops debug logs from turning into an unencrypted shadow database of sensitive user inputs.
- **Log protection**: locking down stored telemetry with encryption at rest (KMS/CMEK), strict least-privilege RBAC (separating operations readers from security investigators), immutability or WORM retention policies, and defined retention windows so logs cannot be tampered with after an incident.

### Confidence, rate, and AI cost monitoring

- **Response confidence level**: tracking model probability scores, log-probabilities, retriever similarity scores, or contextual grounding scores. Sudden drops in confidence or grounding scores warn teams of data drift, missing RAG index entries, or out-of-distribution adversarial probing, allowing the orchestrator to abstain or escalate to a human reviewer.
- **Rate monitoring**: measuring requests per second, concurrent connections, error/throttling codes (HTTP 429), and guardrail block rates per caller or tenant. Sharp bursts in blocked prompts from one account often reveal automated jailbreak fuzzing.
- **AI cost monitoring**: CISA's token-consumption guidance and cloud billing docs emphasize attributing costs across four distinct buckets:
  1. **Prompts**: input tokens sent in system instructions, conversation history, and retrieved RAG context. Long system prompts or bloated RAG chunks multiply input costs on every single turn.
  2. **Storage**: vector database indexes, fine-tuned checkpoint snapshots, cached prompt prefixes, and archived audit logs.
  3. **Response**: output tokens generated by the model (which typically cost several times more per token than input tokens).
  4. **Processing**: GPU compute hours for fine-tuning, batch evaluation runs, guardrail classifiers, embedding generation, and agent reasoning loops.

Tracking cost per user, team, and application catches runaway agent loops and denial-of-wallet attacks early.

### Auditing for quality and compliance

Continuous auditing evaluates whether an AI system stays accurate, fair, and compliant after launch:

- **Hallucinations**: measuring unsupported or fabricated claims using contextual grounding checks (comparing generated claims against retrieved RAG source chunks) and human spot-audits.
- **Accuracy**: tracking precision, recall, F1, or task-completion metrics against labeled golden evaluation sets whenever a model version, embedding model, or prompt template changes.
- **Bias and fairness**: evaluating output disparity across demographic groups, protected attributes, or regional dialects to ensure automated decisions (such as hiring screens or credit scoring) remain equitable.
- **Access**: reviewing IAM role assignments, API key inventories, vector-store permission filters, and prompt-log access trails to confirm least privilege remains intact.

| Telemetry area | Key metrics / signals | Alert trigger example | Remediation action |
|---|---|---|---|
| Prompt & log security | Guardrail blocks, PII detections, prompt length | Surge in `PROMPT_ATTACK` blocks from one user ID | Throttle caller, inspect sanitized trace, rotate key |
| Response confidence | Grounding score, retriever top-k similarity | Grounding score drops below 0.70 threshold | Fallback to "I cannot verify" or route to human |
| Rate & cost monitoring | Input/output tokens, storage GB, GPU hours | Output tokens/min > 3x baseline or budget 80% | Trigger circuit-breaker cap, trim RAG context |
| Quality & compliance audit | Hallucination rate, accuracy, demographic parity | Accuracy drops 5% after model minor update | Roll back model alias, re-run full evaluation |

## How it works in practice

To fix the scenario's billing spike, plaintext logs, and compliance audit gaps, you add a sanitized structured logger, a contextual grounding check, and CloudWatch-style token-cost alarms.

First, sanitize prompt and response fields before emitting structured JSON logs to the SIEM and object storage:

```python
import hashlib, json, re, time

def sanitize_text(text: str) -> str:
    # Mask 13 to 16 digit card patterns and email addresses prior to logging
    text = re.sub(r"\b(?:\d[ -]*?){13,16}\b", "[REDACTED_PAN]", text)
    text = re.sub(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}", "[REDACTED_EMAIL]", text)
    return text

def emit_ai_audit_event(user_id: str, model_id: str, prompt: str, response: str,
                        in_tokens: int, out_tokens: int, grounding_score: float, guardrail_action: str):
    event = {
        "ts": int(time.time()),
        "user_hash": hashlib.sha256(user_id.encode()).hexdigest()[:16],
        "model_id": model_id,
        "prompt_preview": sanitize_text(prompt[:200]),
        "response_preview": sanitize_text(response[:200]),
        "usage": {"input_tokens": in_tokens, "output_tokens": out_tokens},
        "grounding_score": round(grounding_score, 3),
        "guardrail_action": guardrail_action,
    }
    print(json.dumps(event))
```

Second, define threshold alerts that detect runaway token usage and quality regression automatically:

```yaml
monitoring_alerts:
  - name: high_output_token_burn
    metric: OutputTokenCount
    window: 5m
    threshold: 500000
    action: "notify_finops_and_enforce_tenant_throttle"
  - name: grounding_degradation
    metric: ContextualGroundingScore
    window: 1h
    threshold_below: 0.75
    action: "page_mlops_and_enable_strict_refusal"
  - name: repeated_prompt_attack_blocks
    metric: GuardrailPromptAttackCount
    group_by: user_hash
    window: 10m
    threshold: 15
    action: "suspend_api_token_and_open_soc_ticket"
```

Third, configure automated evaluation jobs in CI/CD and on weekly production samples so compliance auditors receive timestamped reports tracking accuracy, hallucination rate, demographic fairness parity, and IAM access reviews.

## Common pitfalls

- **Logging raw, unsanitized prompts and responses in debug mode.** Engineers enable full payload logging to troubleshoot formatting issues and accidentally capture passwords, SSNs, or PHI in plaintext log buckets accessible to dozens of developers.
- **Monitoring only request count while ignoring token consumption.** A few long-context RAG requests or looping agent calls can consume orders of magnitude more tokens and cost than thousands of short queries.
- **Disabling prompt logging completely to avoid compliance work.** Having zero telemetry leaves the SOC blind during a prompt-injection incident or data exfiltration investigation. The right pattern is logging **sanitized**, access-controlled, encrypted metadata and masked previews.
- **Assuming model accuracy is static after launch.** Upstream provider updates, seasonal traffic shifts, or stale RAG documents silently degrade accuracy and increase hallucinations unless audited continuously.
- **Ignoring low confidence or grounding scores.** Returning low-confidence guesses with authoritative phrasing misleads users and creates legal liability; wire confidence thresholds to safe refusals or human escalation.

## Exam focus

- Know the four components of **AI cost monitoring** (**prompts**, **storage**, **response**, **processing**) and how token/rate monitoring mitigates denial-of-wallet and operational outages.
- Differentiate **log sanitization** (redacting sensitive content before writing logs) from **log protection** (encrypting logs, restricting access, preserving immutability).
- Explain why **response confidence levels** and **contextual grounding checks** matter for hallucination detection and human fallback.
- Identify the four **quality and compliance audit** dimensions: **hallucinations**, **accuracy**, **bias and fairness**, and **access**.

## Summary

- Effective AI observability monitors query/response safety, confidence levels, request rates, and end-to-end token and compute costs.
- Always sanitize sensitive PII and secrets before writing prompt logs, and protect log stores with encryption, least-privilege IAM, and immutable retention.
- AI cost monitoring must attribute spend across prompts, storage, responses, and processing to prevent runaway agents and resource exhaustion.
- Regular compliance and quality audits track hallucinations, accuracy, bias and fairness, and access permissions over the life of the system.
