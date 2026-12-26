---
id: secai-l-2.1
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-2.1]
lang: en
title: "AI threat-modeling resources: OWASP, MITRE ATLAS, MIT, and CVE"
summary: "Apply OWASP LLM and ML Top 10, MITRE ATLAS, the MIT AI Risk Repository, the CVE AI Working Group, and threat-modeling frameworks to AI architectures."
origin: ai-draft
sources:
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for LLM Applications (OWASP)"
    checked: 2026-12-08
    expect: ["prompt injection", "llm"]
  - url: https://owasp.org/www-project-machine-learning-security-top-10/
    title: "OWASP Machine Learning Security Top 10 (OWASP)"
    checked: 2026-12-08
    expect: ["machine learning", "top 10"]
  - url: https://csrc.nist.gov/pubs/ai/100/2/e2025/final
    title: "NIST AI 100-2 E2025: Adversarial Machine Learning (NIST)"
    checked: 2026-12-08
    expect: ["adversarial machine learning", "mitigations"]
  - url: https://learn.microsoft.com/en-us/security/ai-red-team/
    title: "Microsoft AI Red Team (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["ai red team", "red teaming"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your architecture team is reviewing a customer-facing support assistant backed by an external LLM API, a local reranker model, and an automated ticket-lookup plug-in. The application security lead ran a traditional web threat model using STRIDE and concluded that SQL injection and cross-site scripting are mitigated. During the design review, you note that STRIDE alone missed indirect prompt injection from customer email attachments, training-data poisoning in the reranker pipeline, and unauthorized tool invocation through the plug-in. You are tasked with rebuilding the threat model using AI-specific threat resources so every AI asset, trust boundary, and failure mode is mapped to concrete mitigations.
:::

## What you need to know

### Why AI systems need specialized threat-modeling resources

Traditional threat models inspect code execution paths, network sockets, and database queries. AI applications add probabilistic reasoning, high-dimensional model weights, external retrieval stores, and autonomous tool calls. Adversaries do not always need software memory corruption to compromise an AI service. They can alter behavior through crafted prompts, poisoned training corpora, malicious open-weight artifacts, or statistical queries against inference APIs. Specialized AI threat catalogs bridge that gap by providing shared terminology, attack taxonomies, and mitigation mappings.

### OWASP Top 10 resources for AI

The Open Web Application Security Project (OWASP) maintains two distinct Top 10 lists referenced across SecAI+ threat modeling:

- **OWASP Top 10 for Large Language Model Applications (LLM Top 10)**: focuses on generative language and agentic applications. The 2025 edition highlights Prompt Injection (LLM01), Sensitive Information Disclosure (LLM02), Supply Chain (LLM03), Data and Model Poisoning (LLM04), Improper Output Handling (LLM05), Excessive Agency (LLM06), System Prompt Leakage (LLM07), Vector and Embedding Weaknesses (LLM08), Misinformation (LLM09), and Unbounded Consumption (LLM10). Use this list whenever an application accepts natural-language input, invokes tools, or retrieves context through RAG.
- **OWASP Machine Learning Security Top 10 (ML Security Top 10)**: addresses risks specific to predictive and classical ML pipelines as well as deep-learning classifiers. Key entries include Input Manipulation Attack, Data Poisoning Attack, Model Inversion Attack, Membership Inference Attack, Model Theft, AI Supply Chain Attacks, Transfer Learning Attack, Model Skewing, Output Integrity Attack, and Model Poisoning. Use this list when threat modeling fraud detectors, image classifiers, anomaly engines, and custom training pipelines.

### MITRE ATLAS

**MITRE ATLAS (Adversarial Threat Landscape for Artificial-Intelligence Systems)** is a globally accessible knowledge base of adversary tactics, techniques, and real-world case studies targeting AI-enabled systems. Modeled after MITRE ATT&CK, ATLAS tracks how attackers interact with models across the attack lifecycle, including Reconnaissance, Resource Development, Initial Access, ML Model Access, Execution, Persistence, Privilege Escalation, Defense Evasion, Credential Access, Discovery, Collection, ML Attack Staging, Exfiltration, and Impact. Security architects map trust boundaries in an AI architecture diagram directly to ATLAS technique IDs and documented case studies to prioritize red-team scenarios and defensive telemetry.

### MIT AI Risk Repository

The **Massachusetts Institute of Technology (MIT) AI Risk Repository** provides a structured, living database categorizing AI risks compiled from academic, regulatory, and industry taxonomies. It organizes risks along two complementary dimensions: a causal taxonomy (who or what causes the risk, whether human or AI, intentional or unintentional, and pre-deployment or post-deployment) and a domain taxonomy (covering discrimination and toxicity, privacy and security, misinformation, malicious actors, human-computer interaction, socioeconomic harms, and AI system safety failures). Threat modelers consult the MIT repository during initial scoping so non-adversarial risks such as systemic bias, safety failures, and emergent autonomy are documented alongside intentional attacks.

### Common Vulnerabilities and Exposures (CVE) AI Working Group

The **CVE AI Working Group** adapts vulnerability disclosure and tracking practices for AI-related software, libraries, frameworks, and models. Traditional CVEs track deterministic software flaws such as buffer overflows or deserialization bugs in inference servers, tensor parsers, and vector databases. The CVE AI Working Group clarifies how vulnerability boundaries apply when flaws cross between ML frameworks, model artifact formats, runtime APIs, and AI-specific behaviors so defenders receive actionable advisories and severity context.

### Threat-modeling frameworks applied to AI

Frameworks give teams a repeatable step-by-step process to apply the catalogs above:

- **STRIDE (Spoofing, Tampering, Repudiation, Information Disclosure, Denial of Service, Elevation of Privilege)**: remains the baseline checklist for APIs, IAM tokens, and storage buckets, extended with AI threats (for example, Tampering covers data poisoning and prompt injection; Information Disclosure covers training-data memorization and system prompt leakage; Denial of Service covers unbounded token consumption).
- **PASTA (Process for Attack Simulation and Threat Analysis)**: a seven-stage, risk-centric methodology that aligns business impact with technical attack trees, useful for tying AI threats like model theft or excessive agency to regulatory and financial loss.
- **NIST AI 100-2 (Adversarial Machine Learning Taxonomy)**: classifies attacks by violation type (integrity, availability, privacy), attacker knowledge (white-box, gray-box, black-box), and timing (training-time vs inference-time), pairing well with red-teaming playbooks.

| Resource | Primary focus | Best used for | Typical output artifact |
|---|---|---|---|
| OWASP LLM Top 10 | Generative AI, RAG, agents, prompts | Threat modeling chatbots, copilots, tool-calling apps | Prioritized LLM risk register and guardrail checklist |
| OWASP ML Security Top 10 | Classifiers, training data, inference APIs | Fraud, vision, anomaly, and custom ML pipelines | Data/model defense and API rate-limit requirements |
| MITRE ATLAS | Adversary TTPs and case studies | Red-team planning and SOC detection mapping | Technique coverage matrix (ATLAS to SIEM alerts) |
| MIT AI Risk Repository | Causal and domain risk taxonomy | Broad safety, bias, privacy, and socio-technical scoping | Comprehensive AI risk register beyond cyber attacks |
| CVE AI Working Group | Vulnerability tracking for AI stacks | Patching inference engines, parsers, and ML libraries | Dependency remediation and AIBOM triage queue |

## How it works in practice

To rebuild the threat model for the support assistant in the scenario, you create a structured threat-mapping file that links each system component and trust boundary to the right AI threat resource and mitigation requirement.

First, decompose the architecture into four trust zones: external user channel, orchestration and RAG layer, model inference service, and internal ticketing API. Then document threats using a repeatable YAML threat-model artifact stored alongside the application repository:

```yaml
threat_model:
  system: customer-support-assistant
  methodology: STRIDE + OWASP-LLM + MITRE-ATLAS
  threats:
    - id: TM-AI-01
      component: email_attachment_ingestor
      stride: Tampering
      references:
        - "OWASP LLM01:2025 Prompt Injection"
        - "MITRE ATLAS: Prompt Injection"
      attack_path: "Hidden text inside customer PDF alters assistant instructions when summarized."
      mitigation: "Strip hidden text, delimit untrusted context, apply prompt shield at gateway."
    - id: TM-AI-02
      component: local_reranker_training_pipeline
      stride: Tampering
      references:
        - "OWASP ML02 Data Poisoning Attack"
        - "NIST AI 100-2: Poisoning"
      attack_path: "Corrupted feedback samples shift reranker scores toward malicious links."
      mitigation: "Quarantine feedback, enforce SHA-256 dataset manifests, monitor score drift."
    - id: TM-AI-03
      component: ticket_lookup_plugin
      stride: Elevation_of_Privilege
      references:
        - "OWASP LLM06:2025 Excessive Agency"
        - "CVE AI Working Group: Framework Tool Binding Review"
      attack_path: "Injected prompt invokes write/delete ticket action instead of read-only lookup."
      mitigation: "Restrict API token to read-only scope and require human confirmation for mutations."
```

Next, run an automated red-team check against each documented threat before releasing to production. For example, verify that indirect prompt strings placed inside test attachments fail to trigger any write endpoint calls in the ticket API sandbox, and track open library CVEs across the vector database and tensor runtime in your software composition analysis (SCA) pipeline.

:::predict Wrong answers follow a reranker release, but only when one newly indexed attachment appears in the retrieved context. The base model version is unchanged and the attachment has no recorded source owner. What should the administrator investigate first?
Investigate the attachment's ingestion and provenance path. Quarantine that document from retrieval while preserving its metadata and audit events, then review the index build and approval records. The unchanged model weakens the model-update explanation, and the answer's dependence on one retrieved item points to the corpus. Confirm poisoning only if evidence supports it. Keep plug-in permissions enforced outside the model throughout the investigation.
:::

```oca-lab
{
  "id": "secaiplus-2-1-support-review",
  "type": "branch",
  "title": "Review support assistant evidence",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Wrong answers follow a reranker release. What should be compared before assigning cause?",
      "choices": [
        {
          "label": "Erase the prior index and logs because poisoning is proven by timing.",
          "verdict": "avoid",
          "outcome": "The investigation loses provenance and rollback evidence.",
          "explain": "Timing alone does not establish poisoning. Preserve records and compare the affected inputs."
        },
        {
          "label": "Compare model versions, retrieved document IDs, index records, and approved training inputs.",
          "verdict": "best",
          "outcome": "The evidence can separate release and retrieval changes.",
          "explain": "Correlating component versions and document provenance helps identify the affected boundary.",
          "next": "boundary"
        }
      ]
    },
    "boundary": {
      "prompt": "An attachment asks the agent to add a ticket note. What should decide whether the action runs?",
      "choices": [
        {
          "label": "Check caller identity and ticket scope in deterministic plug-in policy, then log the decision.",
          "verdict": "best",
          "outcome": "The action remains bounded by application authorization.",
          "explain": "A policy check can deny writes outside the caller's permitted scope."
        },
        {
          "label": "Allow the model to judge trust based on its system prompt.",
          "verdict": "avoid",
          "outcome": "Untrusted text can influence the action decision.",
          "explain": "Prompt guidance cannot enforce caller identity or ticket scope."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using only traditional web threat checklists.** Checking for XSS and SQLi while ignoring prompt injection, RAG cross-tenant retrieval, and unbounded token consumption leaves the AI layer exposed.
- **Confusing the OWASP LLM Top 10 with the OWASP ML Security Top 10.** A generative agent faces excessive agency and system prompt leakage; a tabular fraud model faces model skewing, membership inference, and label poisoning. Use both when a system mixes predictive ML and LLMs.
- **Treating MITRE ATLAS as a compliance sign-off checklist.** ATLAS maps adversary techniques and case studies so you can design detections and red-team exercises; it does not replace risk governance or patch management.
- **Ignoring the underlying software stack and CVE tracking.** Teams fixate on clever prompt attacks while running unpatched inference servers, vulnerable Python serialization parsers, or exposed vector-store ports.
- **Skipping causal and societal risk scoping.** Relying strictly on attacker-focused frameworks overlooks non-malicious harms such as demographic bias or hallucinated legal advice cataloged in the MIT AI Risk Repository.
:::

:::exam-lens Exam focus
- Select the right resource for a given scenario: **OWASP LLM Top 10** for generative AI, RAG, and agentic apps; **OWASP ML Security Top 10** for ML training, inversion, theft, and skewing; **MITRE ATLAS** for adversary tactics, techniques, and case studies; **MIT AI Risk Repository** for broad causal and domain AI risk categorization; and the **CVE AI Working Group** for vulnerability disclosure in AI components.
- Map traditional threat-modeling frameworks such as STRIDE and PASTA onto AI components, trust boundaries, and data flows.
- Distinguish training-time threats (poisoning, supply chain tampering) from inference-time threats (evasion, prompt injection, membership inference, model extraction).
:::

### Evidence and resolution in the support assistant

The review team records three different observations: retrieved attachments can contain instructions, a reranker is rebuilt from feedback each week, and the ticket plug-in can add notes. The application lead argues that STRIDE and SQL validation cover the service. That explanation is incomplete because neither control establishes that retrieved text is trustworthy or that model-selected actions are authorized. Compare component versions, document identifiers, index build records, and approved training inputs before assigning cause. A model provider update is one possible explanation for wrong answers. A stale or mislabeled retrieval record is another. A changed feedback corpus is a third. If a wrong answer appears only when one newly indexed attachment is retrieved, the retrieval path deserves first investigation, while poisoning remains a hypothesis until corroborated.

Use OWASP LLM risks to classify prompt injection, excessive agency, disclosure, and vector weaknesses in the assistant. The ML Security Top 10 adds pipeline concerns relevant to the reranker. MITRE ATLAS can organize behaviors and telemetry across an AI lifecycle, while NIST adversarial machine learning guidance helps frame mitigations. These sources complement STRIDE, but none proves that an incident occurred. For every finding, identify the asset, trust boundary, evidence, owner, control, and test. Treat retrieved content as untrusted input. Keep plug-in authorization in deterministic application code. Record document identifiers and policy decisions. Restrict changes to training inputs and require a reviewed promotion step. Preserve provenance and rollback records when quarantining a suspect attachment.

## Summary

- Effective AI threat modeling combines established workflows (STRIDE, PASTA) with AI-specific catalogs.
- OWASP provides two complementary lists: the LLM Top 10 for generative applications and the ML Security Top 10 for predictive ML pipelines.
- MITRE ATLAS models adversary tactics, techniques, and real-world incidents targeting AI systems, paralleling MITRE ATT&CK.
- The MIT AI Risk Repository classifies both adversarial and non-adversarial AI risks by cause and domain.
- The CVE AI Working Group standardizes vulnerability identification and disclosure across AI software, frameworks, and models.
