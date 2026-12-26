---
id: ccsp-l-1.6
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.6]
lang: en
title: "AI and machine learning in cloud security"
summary: "How AI and ML apply to cloud security: threat detection and analysis, validating data sources, SOAR automation, ethical concerns and emerging regulatory requirements, with the NIST AI Risk Management Framework as a reference."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework"
    checked: 2026-11-24
    expect: ["ai risk management framework"]
  - url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
    title: "SOAR (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["orchestration"]
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for Large Language Model Applications"
    checked: 2026-11-24
    expect: ["llm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail bank's security operations center receives 40,000 alerts a day from its cloud environments. The vendor of its new cloud security platform promises "AI that finds every attack automatically". The CISO is interested but cautious: how reliable is the AI, what data does it learn from, can it take actions on its own, and what do regulators expect when AI is used in security decisions? The cloud security manager must recommend how to adopt AI in security operations responsibly.
:::

## What you need to know

### AI and ML for threat detection and analysis

Machine learning helps security teams by:

- **Anomaly detection**: learning normal behavior (sign-ins, API calls, data access) and flagging deviations such as a user downloading far more data than usual.
- **Classification**: scoring alerts or files as likely malicious or benign.
- **Correlation and summarization**: grouping related alerts into incidents and generating readable summaries.
- **Natural language assistants**: helping analysts write queries, explain logs and draft reports.

ML reduces noise and speeds up analysis, but produces **false positives** and **false negatives**, needs good data, and can be fooled by attackers who know how it works (adversarial behavior).

### Data source validation and verification

AI is only as good as its inputs. Validate that log sources are complete, timely and accurate; check that training data represents the environment; protect data pipelines from tampering (an attacker who can inject fake events can poison detection); and verify outputs against ground truth regularly. Data used for training must also respect privacy and retention rules.

### SOAR

**Security orchestration, automation and response (SOAR)** tools run playbooks: enrich alerts with context, open tickets, isolate a VM, disable an account, block an IP. Combined with AI, SOAR can triage and act faster. Design automation with **human-in-the-loop** controls for high-impact actions, clear rollback, logging of every automated action, and testing of playbooks.

### Ethical concerns

AI in security raises ethical questions: **bias** (for example flagging certain user groups more often), **transparency** (can analysts explain why the AI flagged something), **privacy** (monitoring employee behavior), **accountability** (who is responsible for an automated wrong decision) and **proportionality** (is the monitoring justified by the risk).

### Regulatory requirements

AI regulations and guidance are emerging worldwide; examples include the EU AI Act's risk-based obligations and sector guidance from financial and data protection regulators. Common expectations: risk assessment of AI systems, documentation, human oversight, data governance, transparency to affected people, and security of the AI systems themselves. The **NIST AI Risk Management Framework** organizes AI risk work into **Govern, Map, Measure and Manage** functions and is a widely used reference.

### Securing AI systems themselves

AI applications in the cloud bring new risks listed in the **OWASP Top 10 for LLM Applications**, such as prompt injection, sensitive information disclosure, supply chain weaknesses, data and model poisoning, and excessive agency. Cloud security professionals must secure these systems as well as use AI for security.

### Where AI fits in the security program

Treat AI capabilities as tools inside the existing security program, not as a separate program. Map each AI use to a process (detection, triage, investigation, response, reporting), define who owns it, how its quality is measured and how it fails safely. Keep the classic controls in place: logging, least privilege, change management for playbooks, and incident review. An AI tool that improves triage speed but cannot explain its outputs may still be acceptable for low-risk alerts while human analysts keep the final say on high-risk decisions. Revisit the decision as tools mature and as regulators publish more specific requirements.

### Adversarial considerations

Attackers adapt to detection. They may operate slowly to stay within learned baselines, mimic normal administrative behavior, or try to poison telemetry. Combine AI detection with rule-based detections for known attack techniques, deception (honey tokens), and threat hunting by people.

## How it works in practice

The manager's recommendation for the bank:

1. **Pilot** the AI detection features in advisory mode for 60 days: the AI scores and groups alerts, analysts still decide. Measure precision (share of AI-flagged incidents that are real) and recall on known incidents.
2. **Data validation**: inventory log sources per cloud account, alert when a source stops sending, and protect the log pipeline with write-only access for sources and integrity checks.
3. **SOAR playbooks**: automatic enrichment and ticketing for all alerts; automatic isolation only for high-confidence malware detections on non-production VMs; human approval for production isolation and account disablement.
4. **Governance**: an AI use register entry for the SOC tool, a risk assessment using the NIST AI RMF functions, a privacy impact assessment for employee behavior analytics, and a quarterly review of false positives by user group to check for bias.
5. **Securing AI**: the analyst assistant has read-only access to logs, its prompts and outputs are logged, and data sent to the model excludes customer personal data.

After the pilot, analysts handle 35 percent fewer duplicate alerts, and two playbooks move to automatic mode with documented approval.

### Measuring AI performance

Track the measures that matter: precision and recall on labeled incidents, mean time to triage before and after, number of automated actions reversed by analysts, and analyst feedback on summaries. Review them monthly with the vendor, and keep the right to turn features off.

:::predict A cloud service reports a successful configuration change, but its audit record has a timestamp outside the approved window; what should the manager verify?

Compare the event with the change request, the authorized identity, the resource state, and the service’s time source. A success message proves that an operation completed, not that it was approved or correct. Preserve the event and related records, ask the change owner to confirm the action, and follow the incident process if the evidence does not reconcile. For a recurring control, define the expected window and resource scope so monitoring can flag deviations consistently. Keep the decision and supporting evidence together, since auditability depends on showing who acted, what changed, and how the organization assessed the result.
:::

:::warning Common pitfalls
- **Trusting AI output blindly.** Models make mistakes. Keep humans in the loop for high-impact decisions.
- **Unvalidated data sources.** Missing or poisoned logs produce wrong detections. Monitor source health and integrity.
- **Automation without rollback.** A wrong automated block can cause an outage. Design reversible playbooks.
- **Ignoring privacy in behavior analytics.** Employee monitoring needs legal basis and proportionality.
- **No documentation of AI use.** Regulators and auditors ask. Keep a register and risk assessment.
- **Forgetting to secure AI tools.** Assistants with broad access become a new attack path.

- **Training models on data without permission.** Using customer or employee data for AI training may break privacy rules. Check purpose and legal basis.
:::

:::exam-lens Exam focus
- Explain how AI and ML support cloud threat detection and analysis, and their limits.
- Validate and verify data sources used by AI.
- Use SOAR with appropriate human oversight.
- Identify ethical concerns and regulatory expectations for AI, including the NIST AI RMF.
:::

## Summary

- AI helps detect, correlate and summarize threats, but produces errors.
- Good, protected data sources are a precondition.
- SOAR automates response; keep humans in control of high-impact actions.
- Address bias, transparency, privacy and accountability.
- Govern AI use with risk frameworks and secure AI systems themselves.
- Treat AI tools as part of the existing security program, measured, owned and able to fail safely.
