---
id: ccsp-l-2.9
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.9]
lang: en
title: "Protecting AI and ML data and models"
summary: "How to protect data and models in AI and ML systems in the cloud: dataset and model privacy, training data governance, model security through validation and verification, poisoning and extraction threats, and controls for AI pipelines."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework"
    checked: 2026-11-24
    expect: ["ai risk management framework"]
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for LLM Applications"
    checked: 2026-11-24
    expect: ["llm"]
  - url: https://csrc.nist.gov/pubs/sp/800/188/final
    title: "NIST SP 800-188, De-Identifying Government Data Sets"
    checked: 2026-11-24
    expect: ["de-identif"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A health insurer trains a claims-fraud model on five years of claims data in a cloud ML platform, and fine-tunes a language model on customer service transcripts to help agents. The privacy officer asks whether customer data can be extracted from the models, the security team worries that someone could manipulate training data to make fraud invisible, and auditors want to know how models are validated before use. The cloud security manager must design protections for AI datasets and models.
:::

## What you need to know

### Dataset privacy

Training data often contains personal or confidential information. Controls:

- **Minimization**: use only the fields needed for the model's purpose.
- **De-identification**: pseudonymize or remove direct identifiers, generalize quasi-identifiers, and assess re-identification risk (NIST SP 800-188 describes methods).
- **Purpose and legal basis**: using customer data to train models must be compatible with the purpose of collection and privacy notices.
- **Access control and segregation**: training data in dedicated, restricted projects; no copies on notebooks or laptops.
- **Retention**: keep training snapshots as long as needed for reproducibility and audit, then delete.

### Model privacy

Models can leak training data:

- **Membership inference**: an attacker determines whether a person's record was in the training set.
- **Model inversion and extraction**: reconstructing training examples or copying the model through many queries.
- **Memorization in language models**: models may repeat sensitive text from training data in responses.

Mitigations include removing sensitive data before training, privacy-preserving techniques such as differential privacy where suitable, limiting query rates and output detail, output filtering for sensitive data, and access control on model endpoints.

### Dataset and model security

- **Data poisoning**: manipulated training data changes model behavior (for example making certain fraud patterns look normal). Protect data pipelines, track data lineage, validate data quality and distributions, and restrict who can change training data.
- **Model tampering**: replace or modify model files. Store models in registries with access control, versioning and integrity checks (hashes, signatures).
- **Supply chain**: pre-trained models and libraries from third parties may contain vulnerabilities or backdoors. Use trusted sources, scan artifacts, and document provenance.
- **Validation and verification**: evaluate models on held-out data, test for bias and robustness, verify against requirements before deployment, and monitor for drift afterward.

The OWASP Top 10 for LLM Applications lists related risks such as sensitive information disclosure, data and model poisoning, and supply chain weaknesses. The NIST AI RMF structures governance of these risks.

### Controls in the AI pipeline

| Stage | Controls |
|---|---|
| Data collection | Minimization, consent and purpose checks, classification |
| Data preparation | De-identification, lineage, quality and poisoning checks |
| Training | Isolated environments, least-privilege service accounts, logged runs |
| Model registry | Versioning, signatures, approval workflow |
| Deployment | Access control on endpoints, rate limits, output filtering |
| Monitoring | Drift, abuse detection, logging of inputs and outputs with privacy controls |

### Governance of AI data

Treat AI datasets as governed assets with owners, classifications and approvals. Before a team uses a dataset for training, require a short request that states the purpose, the fields used, the legal basis for personal data, the de-identification applied, the retention of the training copy and the people with access. The data owner and the privacy team approve it. Keep a register linking datasets to the models trained on them, so that if a data subject asks for erasure, or a dataset is found to be biased or poisoned, you know which models are affected and may need retraining. The NIST AI RMF "Map" and "Govern" functions support this kind of inventory and accountability.

### Third-party AI services

When data is sent to an external model provider, check the provider's terms: whether inputs are used for training, where data is processed, how long it is kept and who can access it. Prefer enterprise offerings with contractual commitments, regional processing and no training on customer data.

## How it works in practice

The manager's design:

1. **Claims data**: training extracts remove names, addresses and policy numbers; member IDs replaced with keyed pseudonyms; dates generalized to month. Extracts live in a restricted ML project; notebooks run in managed workbenches without download permission.
2. **Transcripts for the agent assistant**: a pre-processing job removes names, phone numbers, account numbers and health details with automated detection, followed by a manual review of a sample. The fine-tuned model is tested with prompts designed to elicit personal data.
3. **Poisoning protection**: training data is read from versioned, write-protected snapshots; changes to the claims feature pipeline require code review; data validation checks compare distributions with previous snapshots and block training on large unexplained shifts.
4. **Model registry**: models are signed after evaluation; deployment only from the registry; each model has a card describing data sources, intended use, evaluation results and known limits.
5. **Endpoints**: the fraud model is internal only; the agent assistant has rate limits per user and output filtering for personal data patterns.

Data validation check (simplified):

```
Check: claims_training_snapshot_2026_11
- row_count within 5% of previous snapshot: PASS (1,842,110 vs 1,815,402)
- fraud_label_rate within 0.5 points of 12-month average: FAIL (2.1% vs 4.3%)
Action: training blocked; data engineering ticket opened to explain label drop
```

The failed check reveals a bug that had stopped importing confirmed fraud labels, which would have trained a weaker model.

### Accountability for AI decisions

When models support decisions about people (claims, credit, hiring), regulations may require explanations, human review and records. Keep the link between each decision, the model version, its inputs and the human reviewer, and test regularly for unfair outcomes across groups.

### Worked example: AI service governance

A department proposes a hosted language model to summarize support tickets. Before approval, the service owner records what data enters the model, whether prompts or outputs are retained, who can access them, and whether the provider uses them for additional purposes. The team evaluates the business task and decides whether a smaller data set can achieve it. Names, account numbers, and secrets should not be sent simply because the interface accepts them. Contract terms, regional handling, deletion behavior, and incident responsibilities need review by the appropriate owners. The service should have a named business owner, a technical contact, and a route for reporting unexpected output or exposure. Evaluation should use representative but approved data, with human review for consequential decisions. Monitoring includes changes to provider terms and model behavior. A pilot is bounded by purpose, users, duration, and measurable exit criteria so that a convenient experiment does not become an unmanaged data path.

:::predict A support team removes names before submitting ticket text to an AI service, but attachments contain customer account numbers. What must change before the pilot?
Exclude the attachments until the team has inventoried and approved their fields. Test the actual request with synthetic tickets, inspect the resulting logs and check provider retention and access terms. A clean text field gives no assurance about files that travel with it.
:::

:::warning Common pitfalls
- **Training on raw personal data by default.** Models can memorize and leak it. Minimize and de-identify first.
- **No lineage.** Poisoned or wrong data cannot be traced. Version datasets and record lineage.
- **Models stored without integrity controls.** Tampered models can be deployed. Use signed models in registries.
- **Public endpoints without rate limits.** Extraction and inference attacks become easy. Limit and monitor queries.
- **Third-party models trusted blindly.** Supply chain risks follow. Verify sources and scan artifacts.
- **Validation only for accuracy.** Bias and robustness problems remain. Test broadly.
:::

:::exam-lens Exam focus
- Protect privacy of AI datasets: minimization, de-identification, purpose limitation.
- Recognize model privacy threats: membership inference, inversion, extraction, memorization.
- Protect against poisoning and tampering with lineage, validation, registries and signatures.
- Apply controls across the AI pipeline and validate and verify models before use.
:::

## Summary

- Training data needs minimization, de-identification and strict access control.
- Models can leak data; limit what goes in and what comes out.
- Lineage and validation protect against poisoning.
- Registries with signatures protect models from tampering.
- Validate, document and monitor models throughout their life.
