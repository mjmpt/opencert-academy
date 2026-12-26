---
id: secai-l-1.3
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-1.3]
lang: en
title: "Security across the AI life cycle and human-centric oversight"
summary: "Embed security gates, validation, monitoring, and human-in-the-loop oversight across every phase of the AI development and operational life cycle."
origin: ai-draft
sources:
  - url: https://www.cisa.gov/news-events/news/dhs-cisa-and-uk-ncsc-release-joint-guidelines-secure-ai-system-development
    title: "Joint Guidelines for Secure AI System Development (CISA and NCSC)"
    checked: 2026-12-08
    expect: ["secure design", "secure development", "secure deployment"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/a/final
    title: "NIST SP 800-218A: Secure Software Development Practices for Generative AI"
    checked: 2026-12-08
    expect: ["sp 800-218a", "generative ai"]
  - url: https://cloud.google.com/architecture/framework/perspectives/ai-ml
    title: "Well-Architected Framework: AI and ML Perspective (Google Cloud)"
    checked: 2026-12-08
    expect: ["ai and ml", "lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fintech platform plans to deploy an automated fraud-dispute agent that reads customer claims, checks transaction logs, and issues account credits up to a threshold. During the change-advisory board review, the product team presents a single accuracy score from a notebook run and asks for immediate production approval. You point out three gaps: nobody documented whether an AI agent is even necessary compared to deterministic rules, model weights downloaded from a public hub lack cryptographic verification, and the agent can trigger refunds with no human approval step. You are asked to map out security gates across the full AI life cycle before the project moves forward.
:::

## What you need to know

### Why AI requires continuous life-cycle security

Traditional software fails mainly through code bugs or misconfigured servers. AI systems introduce dynamic dependencies on datasets, pretrained weights, external APIs, and evolving user inputs. Security bolted onto the deployment stage misses poisoned training data, unsafe model serialization formats, unverified open-weight downloads, and post-launch model drift. Frameworks such as the CISA and NCSC Guidelines for Secure AI System Development and NIST SP 800-218A organize controls across design, development, deployment, and ongoing operation.

### Phases of the AI life cycle

1. **Business use case and alignment with corporate objectives**: define the problem, expected value, risk appetite, and compliance boundaries before selecting a model. Confirm whether AI is justified or whether deterministic rules provide higher reliability at lower risk. Establish acceptable error rates and rollback criteria early.
2. **Data collection (trustworthiness and authenticity)**: source datasets from authorized, documented origins. Verify data authenticity through cryptographic hashes, supplier vetting, and licensing review so poisoned or scraped unauthorized files never enter raw landing zones.
3. **Data preparation**: cleanse, deduplicate, label, redact sensitive PII, and split data into isolated training, validation, and test partitions. Keep test sets strictly segregated to avoid data leakage that artificially inflates evaluation scores.
4. **Model development and selection**: decide whether to build from scratch, fine-tune an open-weight model, or consume a managed API. Vet third-party model artifacts, inspect serialization formats (preferring safe tensor formats over arbitrary code-executing formats such as unverified Python pickle files), and apply secure coding practices to orchestration code.
5. **Model evaluation**: measure task accuracy alongside adversarial resilience, bias, toxicity, hallucination rates, and latency against predefined acceptance thresholds. Run targeted red-teaming tests prior to promotion.
6. **Deployment**: harden the serving infrastructure, isolate inference endpoints behind authentication and rate limits, sign container images and model artifacts, and store API keys in a secrets manager.
7. **Validation**: perform pre-production and post-deployment verification in staging and canary environments. Confirm guardrails, IAM policies, logging pipelines, and fallback paths behave properly under realistic load and edge-case inputs.
8. **Monitoring and maintenance**: track telemetry continuously after launch, watching for data drift, concept drift, anomalous prompt patterns, confidence drops, cost spikes, and dependency CVEs. Patch libraries and rotate credentials on schedule.
9. **Feedback and iteration**: collect structured user reports, incident post-mortems, and labeled production edge cases to guide retraining or prompt updates. Review feedback carefully before feeding it back into training sets so attackers cannot poison future iterations through malicious user submissions.

| Life-cycle stage | Primary security objective | Key verification artifact |
|---|---|---|
| Business use case | Align risk tolerance with business need | Approved risk scope and kill-switch criteria |
| Data collection | Confirm authenticity and trustworthiness | Source provenance log and SHA-256 manifests |
| Data preparation | Prevent PII exposure and test contamination | Redaction report and isolated train/test splits |
| Model development | Eliminate supply chain and serialization risks | Signed model bill of materials (AIBOM) |
| Model evaluation | Verify safety, fairness, and robustness | Evaluation and red-team scorecard |
| Deployment and validation | Harden endpoints and enforce policy gates | Passing guardrail, IAM, and canary test suite |
| Monitoring and feedback | Detect drift, abuse, and unsafe feedback loops | Drift alerts and sanitized retraining queue |

### Human-centric AI design principles

Automation without boundaries magnifies errors at machine speed. Human-centric design keeps qualified people accountable for consequential decisions across three distinct patterns:

- **Human-in-the-loop (HITL)**: a person must review and explicitly approve an AI recommendation before the action takes effect. In the fraud-dispute scenario, the AI prepares the evidence summary and proposed credit, while a human analyst clicks approve before funds move. HITL is essential for high-impact financial, medical, access-granting, or destructive security actions.
- **Human oversight (human-on-the-loop)**: the AI executes routine low-risk steps autonomously while humans monitor dashboards, audit samples, and hold an immediate override or circuit-breaker switch to pause automation when metrics drift.
- **Human validation**: subject-matter experts periodically inspect model outputs, confidence calibration, and explanation quality against ground truth to verify that the system remains accurate and aligned over time.

Human-centric design also guards against **automation bias**, where overworked operators rubber-stamp AI outputs without checking underlying evidence. Interfaces should surface confidence scores, source citations, and uncertainty flags rather than presenting every generated answer as an established fact.

## How it works in practice

To satisfy the change-advisory board for the fintech dispute agent, you implement a YAML release-gate checklist enforced in CI/CD plus a human-in-the-loop approval gate inside the refund workflow.

First, define a machine-readable release gate manifest that blocks deployment unless life-cycle artifacts are verified:

```yaml
release_gate:
  service: dispute-triage-agent
  version: "1.4.0"
  checks:
    use_case_signoff: true
    dataset_sha256_verified: true
    pii_redaction_passed: true
    model_format: "safetensors"
    evaluation_thresholds:
      min_precision: 0.94
      max_jailbreak_success_rate: 0.01
    human_in_the_loop:
      required_above_usd: 50
      fallback_mode: "queue_for_analyst"
```

Second, enforce the human-in-the-loop decision in application code so no prompt manipulation can bypass the spending cap:

```python
MAX_AUTO_CREDIT_USD = 50.0

def process_dispute_action(claim_id: str, recommended_usd: float, confidence: float, approved_by: str | None):
    if confidence < 0.85 or recommended_usd > MAX_AUTO_CREDIT_USD:
        if not approved_by:
            return {
                "claim_id": claim_id,
                "status": "pending_human_review",
                "reason": "Exceeds autonomous credit cap or confidence floor",
            }
    return {
        "claim_id": claim_id,
        "status": "executed",
        "credit_usd": recommended_usd,
        "reviewer": approved_by or "policy_auto",
    }
```

Third, configure feedback intake so analyst corrections enter a quarantined review bucket rather than triggering automatic live retraining. A data engineer verifies labels and strips sensitive customer fields before including any feedback sample in the next scheduled evaluation cycle.

:::predict The dispute agent's notebook reports strong aggregate accuracy, but the test split reused transaction records from training and the downloaded weights have no verified origin. Is the evaluation sufficient for release approval?
No. The reused records can inflate the score, and the model artifact lacks supply-chain verification. Keep the release blocked, establish a clean held-out evaluation set, verify the artifact source and integrity, and rerun the documented gates before considering approval.
:::

:::warning Common pitfalls
- **Evaluating accuracy only once in a development notebook.** Models degrade as customer behavior, attacker tactics, and input distributions shift. Schedule recurring validation and drift checks after launch.
- **Loading unverified open-source weights in unsafe serialization formats.** Loading untrusted pickle-based checkpoints executes arbitrary code on the host. Require safe tensor formats, checksum verification, and isolated build containers.
- **Connecting user feedback buttons directly to live retraining.** Attackers or careless users can submit manipulated corrections that gradually poison future model versions. Always quarantine and validate feedback samples first.
- **Treating human-in-the-loop as a formality.** If analysts approve 500 queued items an hour with no evidence summary, automation bias turns HITL into rubber-stamping. Design clear review screens with source evidence and confidence indicators.
- **Skipping the business use-case gate.** Deploying a generative model where a deterministic rule engine works better wastes budget and creates unnecessary prompt-injection exposure.
:::

:::exam-lens Exam focus
- Order the AI life-cycle stages logically from business use-case alignment and trustworthy data collection through preparation, development, evaluation, deployment, validation, monitoring, and feedback iteration.
- Recognize why security controls must start at design and data collection rather than waiting for production deployment.
- Distinguish **human-in-the-loop** (mandatory human approval before execution), **human oversight** (continuous supervision with intervention capability), and **human validation** (expert verification of model accuracy and outputs).
- Identify safe feedback-loop practices and artifact verification controls (provenance checks, safe model serialization, and deployment gates).
:::


### Making life-cycle gates operational

A life-cycle diagram is useful only when each phase produces evidence that another person can review. For the dispute agent, the product owner should define why automated language processing is needed, which customers and transactions are in scope, and which outcomes remain outside the system's authority. The security owner can then set acceptance thresholds and a rollback condition before the team selects a model. This prevents a favorable benchmark from redefining the acceptable risk after results are known.

At intake, assign an owner to every dataset and model artifact. Record source, license, checksum, transformation history, and the environment where the artifact was evaluated. A signed manifest can establish which artifact passed a gate, but signatures do not make a poor dataset safe. Review data quality, personal information handling, and separation of training, validation, and test samples. When one source record appears in both training and test partitions, an impressive score may reflect memorization rather than general performance.

During development, use approved dependencies and reproducible build steps. A model file is part of the software supply chain. Verify its origin and format, scan the surrounding service dependencies, and keep the build identity separate from the runtime identity. The runtime should receive only the permissions needed to read the transaction evidence and submit a proposed case outcome. It should not be able to alter account balances or change its own approval policy. This is a practical boundary even if the generated recommendation is persuasive.

Evaluation should combine measures that match the consequence of each error. Precision, recall, and calibration can describe different aspects of performance, while subgroup review can reveal that an overall score hides uneven errors. Test the fallback path as well as the normal response. If the model times out, produces malformed output, or lacks supporting transaction evidence, the workflow should preserve the claim and route it for analyst review. A staging pass should include these cases and demonstrate that logs contain enough context for investigation without exposing unnecessary customer data.

After deployment, monitor changes in inputs and outcomes. Data drift means the input distribution has changed; concept drift means the relationship between inputs and the target has changed. A rise in either can make historical test results less useful. Establish alert owners, review cadence, and rollback authority. A canary release limits exposure while operators compare live behavior with the approved baseline. Feedback from analysts should enter a reviewed queue with provenance and privacy checks. It should not silently become training data because a user clicked a correction button.

Human involvement needs an explicit job. In the dispute workflow, a human-in-the-loop control means an analyst approves a consequential credit before execution. Human oversight means an operator watches low-risk automation and can pause it. Human validation means a qualified reviewer samples outputs against ground truth to determine whether quality remains acceptable. These patterns can coexist, but a dashboard does not count as approval and a reviewer who cannot see source evidence cannot validate the result. Present evidence, uncertainty, and the policy threshold in the review interface, and record who made the final decision.

The product team may argue that the single accuracy score is enough because the notebook uses a large sample. That is a plausible but incomplete explanation. Sample size does not establish representative data, correct labels, independent test separation, or acceptable performance for high-impact cases. The unverified model weights and absent approval gate remain separate release blockers even if the measured score is sound. A release decision should state which evidence passed, which control failed, who owns remediation, and what condition permits another review.

## Summary

- Securing AI requires controls across every stage of the life cycle, aligned with frameworks such as CISA's Secure AI guidelines and NIST SP 800-218A.
- Early stages verify business alignment, data trustworthiness, authenticity, and segregated evaluation splits.
- Development, deployment, and validation stages harden model artifacts, endpoints, and guardrails before live traffic arrives.
- Ongoing monitoring detects drift and anomalies, while curated feedback loops drive safe iteration.
- Human-in-the-loop, human oversight, and human validation keep accountable people in control of high-risk AI decisions.
