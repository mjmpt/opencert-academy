---
id: secai-l-4.1
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-4.1]
lang: en
title: "Organizational governance structures and AI roles"
summary: "Establish an AI Center of Excellence, formal AI policies and procedures, and clear role separation across engineering, security, risk, and audit teams."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework (NIST)"
    checked: 2026-12-08
    expect: ["govern", "map", "measure", "manage"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework/nist-ai-rmf-playbook
    title: "NIST AI RMF Playbook (NIST)"
    checked: 2026-12-08
    expect: ["playbook", "govern"]
  - url: https://cloudsecurityalliance.org/artifacts/ai-controls-matrix
    title: "AI Controls Matrix (Cloud Security Alliance)"
    checked: 2026-12-08
    expect: ["ai controls matrix", "governance"]
  - url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
    title: "The Generative AI Security Scoping Matrix (AWS)"
    checked: 2026-12-08
    expect: ["scoping matrix", "governance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Three business units at a mid-sized logistics company launched separate AI pilots over the past quarter: marketing bought a third-party copywriting tool, engineering deployed an open-weight coding assistant on cloud GPUs, and customer support connected an external chatbot to order history. When the board asks who approved those tools, who monitors bias and data exposure, and who owns incident response if a model leaks customer addresses, every department points to someone else. You are asked to propose a formal organizational governance structure, draft core policies and procedures, and define role responsibilities across ten specialized AI roles.
:::

## What you need to know

### Why AI governance requires dedicated structures

NIST AI RMF places **Govern** as the cross-cutting foundation supporting Map, Measure, and Manage. Without clear ownership, engineering teams optimize purely for model launch speed while risk, legal, and security teams lack visibility into shadow deployments, vendor data retention, and model drift. Strong governance aligns AI adoption with corporate risk tolerance while defining who builds, who secures, who approves, and who audits.

### Organizational structures supporting AI

- **AI Center of Excellence (AI CoE)**: a cross-functional hub bringing together representatives from engineering, data science, cybersecurity, legal, privacy, compliance, and business leadership. Rather than blocking projects as an isolated gatekeeper, the CoE establishes reusable reference architectures, maintains an approved catalog of vetted models and platforms, provides shared guardrail templates, shares training across departments, and standardizes intake reviews for new AI use cases.
- **AI policies and procedures**: formal written standards translating executive risk appetite into day-to-day rules. Policies cover acceptable use (what employees may paste into AI tools), data classification boundaries (prohibiting Restricted PII or source code in unapproved public endpoints), procurement vetting, model inventory registration, third-party vendor expectations, human-in-the-loop thresholds, incident escalation, and periodic model retirement. Procedures turn those policy statements into repeatable checklists for intake, security testing, and change control.

### AI-related roles and separation of duties

SecAI+ defines ten distinct roles across building, operating, securing, governing, and auditing AI systems. Understanding how they collaborate and why duties must stay separated is essential for exam scenarios:

1. **Data engineer**: builds and maintains data ingestion pipelines, ETL/ELT workflows, storage schemas, vector database indexing, data cleansing, and lineage tracking so datasets arrive reliable and properly tagged.
2. **Data scientist**: explores datasets, engineers features, selects statistical or ML algorithms, designs experiments, and evaluates model validity, bias, and performance against business metrics.
3. **Machine learning (ML) engineer**: translates research prototypes into production-grade training and inference pipelines, optimizing model packaging, pruning, quantization, latency, and scalability.
4. **AI architect**: designs the overarching end-to-end AI system blueprint, deciding how foundation models, RAG stores, agents, APIs, and enterprise applications fit together to meet functional and reliability targets.
5. **Platform engineer**: provisions and maintains the shared underlying compute, GPU clusters, Kubernetes infrastructure, container registries, CI/CD runners, and internal developer self-service tooling that AI teams run on.
6. **MLOps engineer**: automates the continuous training, versioning, model registry promotion, monitoring, drift detection, and rollback pipelines (CI/CD/CT) for deployed models.
7. **AI security architect**: designs security controls specifically for AI trust boundaries, including threat modeling (OWASP/ATLAS), prompt firewalls, guardrail architectures, RAG ACL enforcement, confidential computing, and API isolation.
8. **AI governance engineer**: operationalizes governance frameworks (NIST AI RMF, ISO/IEC 42001, EU AI Act) into technical guardrails, automated compliance checks, model-card registries, and policy-as-code enforcement inside engineering pipelines.
9. **AI risk analyst**: identifies, scores, and tracks technical, operational, legal, and ethical AI risks across the organization's model inventory, mapping likelihood and impact to risk-treatment plans.
10. **AI auditor**: conducts independent assessments of AI systems, controls, data provenance, fairness metrics, access logs, and policy adherence, verifying evidence objectively without having built the system under review.

| Role group | Roles | Core responsibility | Separation-of-duties rule |
|---|---|---|---|
| Data & modeling | Data engineer, Data scientist, ML engineer | Prepare data, train models, optimize inference | Should not self-approve production compliance sign-offs |
| Architecture & infra | AI architect, Platform engineer, MLOps engineer | Design systems, manage GPUs, automate deployment/drift ops | MLOps enforces release gates; platform isolates environments |
| Security & governance | AI security architect, AI governance engineer | Design AI controls, encode compliance checks into pipelines | Security architect sets control standards independently of feature delivery |
| Risk & assurance | AI risk analyst, AI auditor | Quantify organizational risk; independently verify controls | AI auditor must remain independent from teams building or operating the model |

Notice how the Cloud Security Alliance (CSA) AI Controls Matrix and AWS Generative AI Security Scoping Matrix complement internal roles by mapping which controls belong to the customer versus the cloud or model provider.

## How it works in practice

To bring the logistics company's three uncoordinated pilots under governance, you establish a lightweight AI CoE intake workflow and publish a formal RACI (Responsible, Accountable, Consulted, Informed) matrix enforced through the engineering portal.

First, define a mandatory AI system registration record stored in the central model inventory before any pilot reaches production or touches customer data:

```yaml
ai_system_registration:
  system_id: "ai-cust-support-bot-01"
  business_owner: "VP Customer Experience"
  deployment_scope: "scope_3_rag_enterprise_api"
  classification_ceiling: "Internal"
  assigned_roles:
    ai_architect: "a.patel"
    ai_security_architect: "m.chen"
    ai_governance_engineer: "r.silva"
    mlops_engineer: "j.okafor"
    ai_auditor: "independent_internal_audit"
  intake_gates:
    use_case_approved_by_coe: true
    vendor_zdr_contract_signed: true
    threat_model_id: "TM-AI-2026-09"
    next_audit_date: "2026-06-01"
```

Second, codify separation of duties inside the release pipeline so the engineer or data scientist who trains a model cannot bypass independent security and audit checks:

```python
def can_promote_to_prod(requester: str, approvers: dict, checks_passed: bool) -> tuple[bool, str]:
    if not checks_passed:
        return False, "Automated governance and security pipeline checks failed"
    required = {"ai_security_architect", "ai_risk_analyst"}
    if not required.issubset(approvers.keys()):
        return False, "Missing independent security or risk sign-off"
    if requester in approvers.values():
        return False, "Separation of duties violation: requester cannot approve own release"
    return True, "Approved for MLOps production promotion"
```

Third, publish a clear two-page Acceptable AI Use Policy linked from the company SSO portal: it points staff directly to the CoE's approved enterprise chat and coding tools while banning customer PII in unvetted consumer apps.

:::predict The chatbot team reports that an order address appeared in a generated answer, but the vendor says it does not train on customer prompts; what evidence should governance request before assigning a cause or closing the incident?
Request the affected request and response, retrieval source and access logs, index scope, application permissions, provider retention and processing records, and the incident timeline. The no-training statement narrows one hypothesis but does not explain internal retrieval exposure or logging behavior.
:::

:::warning Common pitfalls
- **Setting up an AI Center of Excellence that only says "no" without offering sanctioned tools.** When governance teams block pilots without providing a fast, vetted internal platform, employees simply move to shadow AI on personal credit cards.
- **Letting the ML engineer or data scientist serve as the sole AI auditor.** Self-auditing creates a conflict of interest and misses blind spots in bias, privacy, and documentation. Keep the AI auditor independent.
- **Confusing the data engineer, ML engineer, and MLOps engineer roles.** Data pipelines (data engineer), model training optimization (ML engineer), and automated lifecycle CI/CD/monitoring (MLOps engineer) require distinct controls and permissions.
- **Writing vague high-level AI principles with no enforceable procedures.** Saying "We commit to safe AI" means nothing until AI governance engineers and security architects translate principles into intake gates, DLP rules, and model-card templates.
- **Leaving third-party SaaS tools with embedded AI outside the AI inventory.** Vendors constantly add generative features to HR, CRM, and ticketing suites; procurement and AI risk analysts must review embedded AI features too.
:::

:::exam-lens Exam focus
- Explain the purpose of an **AI Center of Excellence (CoE)** (cross-functional guidance, reusable patterns, approved catalog, alignment) and **AI policies and procedures** (acceptable use, data rules, procurement, review cadence).
- Match every **AI role** to its exact duties: **data engineer** (pipelines/storage), **data scientist** (modeling/experiments/metrics), **ML engineer** (production model code/optimization), **AI architect** (end-to-end AI system design), **platform engineer** (compute/GPU/infrastructure), **MLOps engineer** (automated deployment, registries, drift ops), **AI security architect** (AI controls/threat modeling), **AI governance engineer** (operationalizing frameworks into policy-as-code), **AI risk analyst** (scoring/tracking AI risks), and **AI auditor** (independent control verification).
- Recognize why **separation of duties** keeps auditors and risk/security reviewers independent from builders.
:::

### Assigning ownership from observable evidence

In the logistics scenario, each pilot has a different operational boundary. Marketing's copywriting service is a procurement and data-use question. The coding assistant on cloud GPUs involves platform configuration, model lifecycle, and security review. The customer-support chatbot has access to order history, so data minimization, access scope, and incident ownership must be explicit. A single generic approval does not answer all three cases. Record each use case separately in the inventory, including business owner, provider, data classes, model or service version, intended users, and the team that can suspend access.

Role names are less important than decision rights and evidence. A data engineer can document where order fields enter a retrieval index, but the data owner decides whether those fields are necessary for the support task. An AI security architect can specify access and logging controls, while the platform engineer implements them. A risk analyst tracks residual risk and due dates; an independent auditor checks whether controls operate as stated. The model builder should provide artifacts and respond to findings, but should not be the only person who accepts their own control evidence.

When a concern is reported, route it to the person who can contain the relevant exposure and to the accountable business owner. If a customer address appears in an output, preserve the affected request and response under approved evidence handling, identify which data source and access path were used, and suspend or narrow the feature if policy requires. Do not assume the provider caused the event simply because an external service is involved. A retrieval permission mistake, overly broad internal index, logging configuration, or vendor retention behavior are competing explanations. The incident lead coordinates the investigation, while privacy, security, and legal functions assess their respective obligations. Keep the chronology and decision owner visible in the record.

Governance is effective when it reduces ambiguity during ordinary operation and during an incident. A useful policy defines who can accept a use case, who can approve an exception, what evidence is required before release, and how to revisit a decision after a material change. The CoE can maintain standard intake forms and approved patterns, but local service owners remain responsible for their systems. A catalog entry without an owner or review date is not meaningful oversight. Similarly, a committee meeting does not replace operational alerting or a tested escalation path.

## Summary

- Effective AI governance establishes clear accountability before models reach production, anchored by NIST AI RMF's Govern function.
- An AI Center of Excellence coordinates cross-functional standards, shared guardrails, and vetted tool catalogs while AI policies and procedures define enforceable rules.
- Ten specialized roles split responsibilities across data pipelines, modeling, infrastructure, MLOps, security architecture, governance engineering, risk analysis, and independent auditing.
- Enforcing separation of duties in intake and CI/CD pipelines prevents builders from self-approving high-risk AI releases.
