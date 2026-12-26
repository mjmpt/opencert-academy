---
id: secai-l-4.3
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-4.3]
lang: en
title: "AI compliance frameworks, regulations, and corporate policies"
summary: "Summarize how the EU AI Act, OECD principles, ISO AI standards, NIST AI RMF, corporate policies, and third-party evaluations shape AI business use."
origin: ai-draft
sources:
  - url: https://digital-strategy.ec.europa.eu/en/policies/regulatory-framework-ai
    title: "AI Act: Regulatory Framework on AI (European Commission)"
    checked: 2026-12-08
    expect: ["ai act", "high-risk"]
  - url: https://learn.microsoft.com/en-us/compliance/regulatory/offering-iso-42001
    title: "ISO/IEC 42001:2023 Artificial Intelligence Management System (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["iso/iec 42001", "artificial intelligence"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework (NIST)"
    checked: 2026-12-08
    expect: ["ai risk management framework", "govern"]
  - url: https://cloudsecurityalliance.org/research/working-groups/artificial-intelligence
    title: "AI Safety Initiative and Governance Research (Cloud Security Alliance)"
    checked: 2026-12-08
    expect: ["ai safety", "governance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A global software company wants to sell an AI-powered candidate-screening feature to European and North American enterprise buyers while allowing internal engineers to adopt coding assistants. During procurement due diligence, a European customer asks how the product classifies under the EU AI Act, requests evidence of ISO/IEC 42001 governance alignment, and sends a 90-question third-party AI vendor assessment. Meanwhile, a network proxy report reveals 60 employees uploading internal spreadsheets to unsanctioned public AI websites. You need to summarize how international laws, voluntary standards, internal corporate policies, and vendor assessments constrain and guide AI development and business use.
:::

## What you need to know

### Major regulatory and standards frameworks

Organizations building or buying AI navigate a mix of binding regional laws and voluntary international standards:

- **European Union (EU) AI Act**: the first comprehensive binding legal framework for AI, structured around a **risk-based classification** model with obligations scaling by potential harm:
  1. **Unacceptable risk**: prohibited systems such as social scoring, manipulative behavioral exploitation, or untargeted facial-recognition scraping.
  2. **High-risk**: AI used in sensitive domains including employment/recruitment screening, creditworthiness, education admissions, critical infrastructure, medical devices, and law enforcement. High-risk systems face strict mandatory duties: risk management systems, high-quality training data governance, technical documentation, activity logging, transparency to users, human oversight, and robustness/cybersecurity controls.
  3. **Limited / transparency risk**: chatbots and synthetic media generators requiring clear user disclosure ("you are interacting with AI") or synthetic-content marking.
  4. **Minimal or no risk**: low-impact tools such as spam filters or basic inventory forecasts with minimal added legal burden.
  The EU AI Act also places dedicated transparency and systemic-risk obligations on **general-purpose AI (GPAI)** models, and applies extraterritorially whenever outputs are used inside the EU market.

- **Organisation for Economic Co-operation and Development (OECD) AI Principles**: intergovernmental recommendations endorsed by dozens of countries emphasizing inclusive growth, human-centered values and fairness, transparency and explainability, robustness and safety, and accountability. OECD principles serve as the conceptual foundation informing national laws and international policy alignment.

- **ISO AI standards**: international certifiable and guidance standards developed by ISO/IEC JTC 1/SC 42. Key standards include **ISO/IEC 42001** (Artificial Intelligence Management System, or AIMS, providing auditable requirements to establish, maintain, and continually improve AI governance across an organization, analogous to ISO/IEC 27001 for information security), **ISO/IEC 23894** (guidance on AI risk management), and **ISO/IEC 42005** (AI system impact assessment). ISO/IEC 42001 enables formal third-party certification that enterprise customers increasingly request during procurement.

- **NIST AI Risk Management Framework (AI RMF)**: voluntary U.S. framework organizing trustworthy AI practices into four lifecycle functions (**Govern, Map, Measure, Manage**) paired with companion resources such as the Generative AI Profile (NIST AI 600-1) and Playbook. While voluntary, NIST AI RMF serves as a widely accepted benchmark in U.S. federal procurement, vendor questionnaires, and industry risk programs.

| Framework | Binding or voluntary | Primary organizing model | Main business impact |
|---|---|---|---|
| EU AI Act | Binding law (with extraterritorial reach) | Four-tier risk pyramid + GPAI rules | Prohibits banned uses; mandates heavy controls and conformity for high-risk AI |
| OECD AI Principles | Intergovernmental guidance | Five value-based principles + policy actions | Aligns global cross-border regulatory expectations |
| ISO/IEC 42001 & ISO AI standards | Voluntary / certifiable management standard | Plan-Do-Check-Act AIMS (like ISO 27001) | Provides independent certification to satisfy enterprise buyers |
| NIST AI RMF | Voluntary framework | Four functions: Govern, Map, Measure, Manage | Structures internal AI risk registers, testing, and vendor reviews |

### Corporate policies governing internal AI use

External laws set the floor, while internal **corporate policies** translate rules into daily engineering and employee controls across three key decisions:

- **Sanctioned vs. unsanctioned AI (shadow AI)**: maintaining an explicit allowlist of enterprise-approved AI tools (backed by legal DPAs, SSO authentication, and logging) while blocking or monitoring unsanctioned consumer chatbots via Secure Web Gateways (SWG), CASB, and browser policies. Without sanctioned alternatives, employees bypass bans to hit productivity targets.
- **Private vs. public models**: deciding when workloads may call shared public multi-tenant APIs (acceptable for public marketing drafts under zero-data-retention contracts) versus requiring private dedicated instances, VPC-isolated endpoints, or self-hosted open-weight models inside controlled enclaves (required for regulated source code, PHI, defense data, or proprietary IP).
- **Sensitive data governance**: tying data classification (Public, Internal, Confidential, Restricted) directly to AI eligibility rules, specifying which fields require anonymization or masking, enforcing retention limits, and forbidding customer data from entering foundation-model training unless explicit opt-in consent and contracts exist.

### Third-party compliance evaluations

Organizations rarely build every model in-house; they rely on SaaS vendors, API providers, and open-weight hubs. **Third-party compliance evaluations** (such as vendor risk assessments, CSA AI-CAIQ questionnaires, SOC 2/ISO 42001 certificate reviews, Data Processing Agreements, and model-card inspections) verify before contract signing:

- Whether the vendor trains foundation models on customer prompts or uploads by default.
- How long prompts, logs, and embeddings are retained and where data is hosted (data residency).
- What subprocessors, external APIs, or open-source licenses sit inside the vendor's AI stack.
- How the vendor tests for bias, hallucinations, prompt injection, and incident notification timelines.

## How it works in practice

Returning to the scenario, the candidate-screening product falls into the EU AI Act's **high-risk** category (employment and worker selection), while internal shadow-AI usage requires immediate policy and vendor governance action.

First, build a compliance-mapping checklist for the candidate-screening feature before European launch:

```yaml
eu_ai_act_high_risk_readiness:
  system: "talent-screen-assistant"
  risk_tier: "high_risk_employment"
  mandatory_controls:
    risk_management_file: "docs/risk/talent-screen-rmf.md"
    data_governance_and_bias_audit: "passed_2026_q4"
    automatic_event_logging: "enabled_immutable_3yr"
    user_transparency_notice: "Candidate informed of AI assistance prior to screen"
    human_oversight_rule: "AI cannot reject candidates autonomously; recruiter review mandatory"
    iso_42001_aims_control_ref: "A.6.2.4_data_quality_and_A.9.3_monitoring"
```

Second, construct a scored third-party vendor compliance evaluation matrix so procurement applies uniform rules before approving any external AI tool:

```python
def evaluate_ai_vendor(responses: dict) -> tuple[str, list[str]]:
    blockers = []
    if responses.get("trains_on_customer_data", True):
        blockers.append("Vendor must disable training on customer prompts via contract (ZDR)")
    if not responses.get("supports_sso_and_audit_logs", False):
        blockers.append("Enterprise SSO and audit log export are mandatory")
    if not (responses.get("iso_42001_certified") or responses.get("soc2_type2")):
        blockers.append("Missing independent third-party assurance attestation")
    if responses.get("data_residency") not in {"EU", "US_isolated"}:
        blockers.append("Unapproved data residency region")
    status = "APPROVED" if not blockers else "REJECTED_OR_REMEDIATE"
    return status, blockers
```

Third, pair your CASB/SWG proxy alert blocking unsanctioned public AI sites with an internal self-service portal offering a sanctioned private enterprise LLM instance so engineers stop pasting spreadsheets into consumer websites.

:::predict A vendor submits an ISO/IEC 42001 certificate and answers “no” to model training on customer inputs, but its service schedule lists a support subprocessor and does not specify prompt retention; what remains unresolved before onboarding?
Verify the certificate scope and dates, obtain binding retention and deletion terms covering prompts and support access, review the subprocessor's role and data location, and reconcile the contract with deployed settings. The certificate and no-training answer do not settle retention or processing scope.
:::

:::warning Common pitfalls
- **Assuming the EU AI Act applies only to companies headquartered in Europe.** Like GDPR, the EU AI Act covers providers and deployers outside the EU whenever their AI system's outputs are placed on or used in the EU market.
- **Treating compliance as a one-time legal checkbox before launch.** High-risk systems and ISO/IEC 42001 AIMS require continuous post-market monitoring, bias re-testing, incident reporting, and management reviews across the entire lifecycle.
- **Banning all public AI tools without providing a sanctioned enterprise option.** Hard proxy blocks with zero sanctioned alternatives drive staff to personal devices and cellular hotspots, worsening shadow AI blindness.
- **Skipping third-party AI reviews for existing SaaS vendors.** A CRM or HR platform you vetted three years ago may quietly activate generative features that ship your tenant data to an unapproved LLM subprocessor unless contracts require opt-in review.
- **Assuming private hosting alone solves compliance.** Moving a biased or undocumented hiring model onto a private VPC protects data confidentiality, but it does not satisfy EU AI Act transparency, human oversight, or fairness requirements.
:::

:::exam-lens Exam focus
- Distinguish the four key external frameworks: **EU AI Act** (binding risk-based law with prohibited, high-risk, limited-risk, and minimal-risk tiers plus GPAI rules), **OECD standards** (intergovernmental trustworthy AI principles), **ISO AI standards** (certifiable AIMS via **ISO/IEC 42001** and risk guidance via **ISO/IEC 23894**), and **NIST AI RMF** (voluntary **Govern, Map, Measure, Manage** framework).
- Contrast **corporate policy** decisions: **sanctioned vs. unsanctioned** tools (controlling shadow AI), **private vs. public models** (isolating regulated workloads), and **sensitive data governance** (classification, retention, training opt-outs).
- Explain the purpose of **third-party compliance evaluations** in verifying vendor retention, training opt-outs, residency, subprocessors, and independent attestations before adoption.
:::

### Build a traceable compliance decision

The screening feature in the opening case should not be approved because a vendor questionnaire has been completed or because an internal team labels the product “responsible.” Start with the actual intended use, affected people, market, provider and deployer responsibilities, and system behavior. The European Commission material describes the AI Act's risk-based framework; the organization's legal and compliance owners must determine how current requirements apply to the specific product and role. A feature used to support candidate selection raises a different level of concern from an internal tool that reformats public marketing text. Preserve the rationale and source used for the classification so a later reviewer can see what facts informed it.

Standards and frameworks answer different questions. NIST AI RMF provides a lifecycle structure for governing and managing risks. ISO/IEC 42001 describes an AI management system that can organize responsibilities and continual improvement. OECD principles provide policy guidance. None of these, by itself, proves that a particular product meets every binding legal obligation. A certificate or framework mapping is useful evidence of a management practice, but the reviewer should check scope, covered entities, exclusions, dates, and the controls relevant to the specific service. A certificate for a corporate management system does not establish that a particular hiring model has appropriate data or human review.

The 90-question assessment should become a set of verifiable claims, not a score alone. For each answer, record its evidence owner, source document, scope, date, and any exception. Confirm whether the vendor's no-training statement covers prompts, uploaded files, telemetry, and support access. Check retention and deletion commitments, subprocessors, regional processing, incident notice, access logs, and the contract language that makes these commitments enforceable. A sales response and a product setting can conflict; resolve that conflict with the contract owner and technical service owner before approval. A missing answer is an open risk, not an affirmative control.

The proxy report showing sixty uploads requires parallel operational handling. Identify which sites and accounts were involved, which classifications were present, and whether any approved enterprise endpoint was used. A block list may reduce direct access but does not show whether data was already uploaded or whether browser extensions and embedded SaaS features create other paths. Provide a sanctioned tool with clear data rules, then monitor and review the specific events through approved channels. The compliance file should connect policy, vendor evidence, deployment settings, user notice, and follow-up review triggers. Reassess when intended use, model, data, contract, or region changes.

## Summary

- Compliance shapes both how organizations develop AI products for regulated markets and how employees adopt third-party AI tools internally.
- The EU AI Act enforces binding risk-tiered obligations (especially strict for high-risk systems like hiring and credit), while OECD principles, ISO/IEC 42001, and NIST AI RMF provide global alignment, certifiable management systems, and voluntary risk structures.
- Corporate policies control shadow AI by pairing clear sanctioned vs. unsanctioned boundaries, private vs. public model selection rules, and sensitive data governance with practical approved tools.
- Third-party compliance evaluations verify vendor data retention, training restrictions, residency, and independent security attestations before onboarding.
