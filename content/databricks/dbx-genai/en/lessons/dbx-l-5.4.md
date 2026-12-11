---
id: dbx-l-5.4
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-5.4]
lang: en
title: "Recommending alternatives for problematic text in a GenAI data source"
summary: "['Problem class determines the mitigation alternative.', 'Replacement preserves coverage where deletion would starve answers.', 'Redaction and filtering happen before chunking, with audit trails.', 'Owners approve replacements and accept residual risks per class.', 'Exclusion is the honest recommendation for unsalvageable sources.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
    title: "Build an unstructured data pipeline for RAG (Databricks docs)"
    checked: 2026-12-10
    expect: ["unstructured data pipeline for RAG"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
    title: "Guardrails for AI services (Databricks docs)"
    checked: 2026-12-10
    expect: ["Guardrails for AI services"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Counsel and safety reviewers flag a widely used internal wiki. Many pages contain outdated instructions, offensive examples quoted for historical reasons, and personal data pasted into articles. Deleting the whole wiki would gut the assistant, while ingesting it unchanged keeps shipping harm. The engineer must recommend mitigations per problem class that keep the useful knowledge and remove or replace the problematic text.

## What you need to know

### Classify the problem before choosing the mitigation

Problematic text is not one defect. Outdated instructions are a currency problem solved by removal or replacement with current sources. Offensive historical examples are a content problem where the pedagogical point may survive with edited or synthetic examples. Pasted personal data is a privacy problem solved by redaction before ingestion. Each class has a different alternative that preserves the articles knowledge value. Exam stems name the problem class in a clause, such as superseded steps, quoted slurs in training examples, or email addresses in articles. Matching mitigation to class is the assessed move, and blanket deletion of a valuable source is usually the lazy wrong option.

### Replace rather than only delete where knowledge matters

For outdated instructions, the alternative is replacement text from the current owner, linked through the source register so refresh duties are clear. For offensive examples, the alternative is a rewritten example that teaches the same point without reproducing harm, reviewed by the content owner. For personal data, the alternative is redacted text with identifiers removed and verified by pattern checks. Replacement keeps retrieval coverage for topics users need while removing the flagged text. Stems describing a wiki that must remain useful are asking for replacement recommendations per class, with owners named for each replacement. Deletion alone creates coverage gaps the assistant then fills by invention.

### Mitigate at preparation time with an audit trail

Mitigations belong in the preparation pipeline from domain two: filtering, redaction, and replacement occur before chunking and indexing, with counts and patterns logged per document. Post hoc prompt instructions to overlook sensitive passages fail because the text already shaped embeddings and may surface in citations. The audit trail lists problem classes found, mitigations applied, and residual risks accepted by a named owner. Reviewers can then sample mitigated documents by class. Exam options that propose handling problematic sources purely at answer time ignore the preparation discipline this domain builds on. Fix the corpus, log the fix, and verify with queries aimed at each problem class.

### Escalate unmitigable sources to exclusion decisions

Some documents cannot be mitigated economically, such as personal notebooks saturated with other people's data or pages whose entire value is harmful content. The recommendation then becomes exclusion from the corpus with coverage consequences stated openly, so the assistant refuses those topics instead of answering from poisoned sources. Exclusion uses the source register and chunk key withdrawal paths from earlier lessons. Owners accept the coverage gap in writing. Stems describing a source that is mostly harmful, with little salvageable knowledge, expect exclusion rather than elaborate rescue attempts. Judgment lies in classifying salvageable versus unmitigable, and the exam supplies the proportions in its facts.

## How it works in practice

The example encodes mitigation choices per problem class. Each row names the alternative treatment and the owner who must accept the residual result.

```python
MITIGATIONS = [
    {'problem': 'outdated instructions', 'alternative': 'replace with current owner text'},
    {'problem': 'offensive historical examples', 'alternative': 'rewrite examples, owner reviewed'},
    {'problem': 'pasted personal data', 'alternative': 'redact before ingestion, pattern verified'},
    {'problem': 'mostly harmful notebook', 'alternative': 'exclude from corpus, refuse the topic'},
]
```

Notice that only the last row deletes knowledge, because only there is the knowledge inseparable from harm. The first three rows preserve topics users need while changing the text carriers. That proportionality is the recommendation skill. Present the table to counsel and content owners with counts per class from the preparation audit, and each mitigation becomes approvable staffing rather than argument. In the exam, read the problem class clause carefully, choose its matched alternative, name the owner and pipeline stage, and reserve exclusion for sources whose value cannot be separated from the problem. Blanket answers in either direction, keep everything or delete everything, are the planted traps. Ownership closes most governance gaps. Name the person or team that approves a new data source, reviews a guardrail change, and can halt an endpoint that misbehaves. Technical controls without an owner decay as soon as the first urgent request bypasses them. In exam scenarios, phrases such as nobody reviewed the source or the team disabled the check to meet a deadline point at an ownership fault, and the fix is a named approver plus the technical control. Governance reviews work best on evidence samples rather than policy summaries. Bring a handful of real prompts, retrieved passages, outputs, and log lines into the room, with secrets handled under the masking rules being reviewed, and walk each artefact across its boundaries. Abstract policy debates dissolve when the group can see a codename in a trace field or a stale footer inside a cited passage. Sample selection should include the newest sources and the oldest ones, because governance failures cluster at both ends of that range. Record decisions per sample with owners, so the review produces changes to registers, filters, and guardrails instead of minutes nobody acts on later. Mitigation sampling should include retrieval probes aimed at each problem class after treatment. Query for the retired instruction topic, the rewritten example topic, and the redacted identifier pattern, then inspect what the assistant returns and cites. Probes prove mitigations changed behaviour rather than merely editing source files nobody indexed. Record probe results per class beside mitigation counts, so residual risk acceptance rests on observed outputs. Exam stems sometimes describe cleaned sources whose indexes still serve old chunks, which is a sync failure wearing a mitigation costume. Verify through the retrieval path users actually exercise, because source cleanliness that never reaches the index protects nothing in production answers.

### Comparison

| Problem class | Recommended alternative | Stage and owner |
| --- | --- | --- |
| Outdated instructions | Replace with current owner text | Preparation, content owner approves |
| Offensive historical examples | Rewrite teaching examples | Preparation, content owner reviews |
| Pasted personal data | Redact and pattern verify | Preparation, privacy owner samples |
| Unsalvageable harmful source | Exclude and refuse the topic | Admission register, named risk owner |

Mitigation follows problem class. Replacement preserves coverage, exclusion is reserved for unsalvageable sources.

## Common pitfalls

- Deleting an entire valuable source because some pages contain problematic text.
- Ingesting flagged text unchanged and asking prompts to handle it at answer time.
- Applying redaction to outdated instructions instead of replacing them with current text.
- Rescuing elaborate mitigations for sources whose content is mostly harmful.
- Mitigating silently with no audit counts, owners, or residual risk acceptance.

## Exam focus

- Classify problematic text by currency, content, privacy, or salvageability.
- Replace outdated, offensive, or sensitive text while preserving needed knowledge.
- Apply mitigations in preparation with logged counts and named owners.
- Exclude unsalvageable sources openly and carry the coverage gap as a refusal.

## Summary

- Problem class determines the mitigation alternative.
- Replacement preserves coverage where deletion would starve answers.
- Redaction and filtering happen before chunking, with audit trails.
- Owners approve replacements and accept residual risks per class.
- Exclusion is the honest recommendation for unsalvageable sources.
