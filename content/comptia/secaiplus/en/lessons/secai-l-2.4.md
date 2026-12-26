---
id: secai-l-2.4
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-2.4]
lang: en
title: "Implementing data security controls for AI systems"
summary: "Apply encryption in transit, at rest, and in use alongside anonymization, classification labels, redaction, masking, and data minimization."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
    title: "Data protection in Amazon Bedrock (AWS)"
    checked: 2026-12-08
    expect: ["encryption", "data protection"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
    title: "Remove PII from conversations with sensitive information filters (AWS)"
    checked: 2026-12-08
    expect: ["pii", "sensitive information"]
  - url: https://cloud.google.com/vertex-ai/docs/general/cmek
    title: "Customer-managed encryption keys (CMEK) in Vertex AI (Google Cloud)"
    checked: 2026-12-08
    expect: ["customer-managed encryption keys", "cmek"]
  - url: https://cloud.google.com/vertex-ai/generative-ai/docs/data-governance
    title: "Generative AI data governance and zero data retention (Google Cloud)"
    checked: 2026-12-08
    expect: ["zero data retention", "encryption"]
  - url: https://csrc.nist.gov/pubs/sp/800/188/final
    title: "NIST SP 800-188: De-Identifying Government Datasets (NIST)"
    checked: 2026-12-08
    expect: ["de-identifying", "datasets"]
  - url: https://learn.microsoft.com/en-us/purview/ai-microsoft-purview
    title: "Microsoft Purview data security and compliance for generative AI (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["sensitivity labels", "data loss prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital network builds an internal clinical-notes summarization service using a cloud-hosted LLM. During a privacy impact review, legal counsel raises three objections: patient names and medical record numbers appear in raw prompts sent to the API, cloud-provider retention settings are still at default (storing prompts temporarily for abuse review), and internal "Confidential" sensitivity labels on source documents disappear once text is extracted into the RAG vector index. You must design the cryptographic and data-safety controls so protected health information (PHI) stays protected in transit, at rest, and in use, while minimizing what ever leaves the hospital enclave.
:::

## What you need to know

### Encryption requirements across all three data states

Protecting AI workloads means securing data across training pipelines, vector stores, inference payloads, and model weights in every state:

- **Encryption in transit**: protects data moving between clients, AI gateways, vector databases, and inference servers using TLS 1.2 or TLS 1.3 with strong cipher suites. Within multi-service architectures, enforce mutual TLS (mTLS) between orchestrators and GPU nodes so internal network sniffing or rogue pods cannot intercept raw prompts or embeddings.
- **Encryption at rest**: protects stored training sets, fine-tuned weights, prompt/response logs, evaluation caches, and vector indexes using AES-256 or equivalent symmetric encryption. Regulated industries typically require **customer-managed encryption keys (CMEK / KMS)** rather than provider-managed default keys. With CMEK, the organization controls key rotation, access policies, and cryptographic revocation: revoking key access immediately renders model artifacts and vector indexes unreadable.
- **Encryption in use**: protects data actively loaded in system or GPU memory during training or inference using **confidential computing** (hardware-based Trusted Execution Environments such as CPU enclaves and confidential GPU nodes). Encryption in use prevents cloud administrators, compromised hypervisors, or memory-scraping attacks from reading plaintext prompts, patient records, or proprietary model weights while computation runs.

### Data safety controls for AI pipelines

Encryption alone does not stop an authorized application from feeding unnecessary PII into a model that might memorize it or echo it to another user. Five data safety techniques reduce exposure before and after inference:

- **Data anonymization**: irreversibly stripping or transforming direct identifiers (names, national IDs) and generalizing quasi-identifiers (exact birth dates, full ZIP codes) so individuals cannot be re-identified even when cross-referenced with auxiliary datasets. NIST SP 800-188 details statistical techniques such as k-anonymity and differential privacy for training datasets. Unlike masking or tokenization, true anonymization cannot be reversed back to the original record.
- **Data classification labels**: tagging source documents, training shards, and vector chunks with sensitivity metadata (for example, `Public`, `Internal`, `Confidential`, `Restricted`). Classification labels drive automated Data Loss Prevention (DLP) policies: an AI orchestrator checks the source label before sending context to an external model or inherits the highest classification label onto any generated summary.
- **Data redaction**: permanently removing or replacing sensitive fields (such as `[REDACTED_SSN]`) from training data, prompt inputs, model outputs, or stored audit logs. Unlike reversible tokenization, redaction destroys the sensitive value in that copy of the text.
- **Data masking**: obscuring sensitive values while preserving format or partial structure, or substituting reversible tokens (`<PERSON_1>`) at an AI gateway before external inference and restoring the real names locally after the response returns. Masking lets external models reason over relationships ("<PERSON_1> approved <PERSON_2>'s request") without ever seeing real employee identities.
- **Data minimization**: collecting, retaining, and transmitting only the strictly necessary fields and shortest context window required for the task. Minimization includes disabling provider prompt logging or enabling **zero data retention (ZDR)** agreements so prompts and completions are never written to vendor disk or used for foundation-model training.

| Data safety control | Reversible? | Where applied | Primary goal |
|---|---|---|---|
| Data anonymization | No | Training/evaluation datasets | Remove re-identification risk while keeping statistical utility |
| Data classification labels | Metadata tag | Source files, vector chunks, outputs | Enforce DLP rules and inherit sensitivity on generated text |
| Data redaction | No | Logs, prompts, responses, training text | Permanently strip PII/PHI/secrets before storage or inference |
| Data masking / pseudonymization | Optional (token map) | AI gateway pre/post-processing | Hide real identities from external models while keeping context |
| Data minimization | Policy scope | API payloads, retention settings | Limit fields sent and disable vendor prompt retention (ZDR) |

## How it works in practice

To satisfy the hospital privacy review from the scenario, you combine CMEK encryption, a pre-inference PII masking proxy, sensitivity-label enforcement, and zero data retention settings.

First, verify CMEK and private routing configuration in your cloud AI environment (shown here with Google Cloud CLI syntax for Vertex AI CMEK key binding on a dataset or endpoint):

```bash
gcloud kms keys create vertex-ai-cmek \
  --location=us-central1 \
  --keyring=clinical-ai-keyring \
  --purpose=encryption

gcloud kms keys add-iam-policy-binding vertex-ai-cmek \
  --location=us-central1 \
  --keyring=clinical-ai-keyring \
  --member="serviceAccount:service-1234567890@gcp-sa-aiplatform.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

Second, implement a gateway masking and classification gate in Python that blocks `Restricted` files from leaving the enclave, masks patient identifiers before external inference, and restores masked tokens only inside the hospital UI:

```python
import re

PATIENTS = {"Jane Doe": "<PATIENT_1>", "MRN-884120": "<ID_1>"}

def prepare_prompt(text: str, doc_label: str) -> tuple[str, dict]:
    if doc_label == "Restricted":
        raise PermissionError("Restricted documents may not be sent to external LLM APIs")
    masked = text
    reverse_map = {}
    for raw, token in PATIENTS.items():
        if raw in masked:
            masked = masked.replace(raw, token)
            reverse_map[token] = raw
    # Redact any remaining 9-digit SSN patterns permanently
    masked = re.sub(r"\b\d{3}-\d{2}-\d{4}\b", "[REDACTED_SSN]", masked)
    return masked, reverse_map

def unmask_response(response_text: str, reverse_map: dict) -> str:
    for token, raw in reverse_map.items():
        response_text = response_text.replace(token, raw)
    return response_text
```

Third, pair this gateway with cloud sensitive-information filters (such as Amazon Bedrock Guardrails PII redaction or Microsoft Purview DLP policies) configured in block-or-redact mode on both inputs and outputs as a safety net in case a clinician pastes unmasked identifiers directly into the chat box.

:::predict A RAG test shows that a source document is labeled Restricted, but its extracted vector chunks have no label and are returned to an external summarization request. What should the administrator correct first?
Restore label propagation during ingestion and enforce the destination policy at retrieval or before inference. Block the affected Restricted chunks from the external request, then rebuild or repair the index with classification metadata and test the authorization path. Encryption does not restore missing labels, and masking identifiers alone would not authorize disclosure of Restricted content.
:::

:::warning Common pitfalls
- **Assuming "encryption at rest" prevents model memorization or API leakage.** Encryption at rest protects disks if stolen, not plaintext data processed inside a training batch or returned to an unauthorized prompt. Combine encryption with minimization, redaction, and access controls.
- **Dropping classification labels during document chunking.** Extracting plain text from labeled Word or PDF files into a vector database strips document protections unless your ingestion pipeline copies sensitivity labels into vector metadata and enforces DLP at query time.
- **Confusing reversible masking with irreversible anonymization.** Replacing a patient ID with a deterministic hash or lookup token is pseudonymization (reversible if the key or table leaks), not full anonymization under standards like NIST SP 800-188.
- **Leaving vendor prompt-logging or training opt-outs enabled.** Even over TLS, sending unredacted customer records to a third-party endpoint that retains prompts for human abuse review or future model training violates strict data minimization.
- **Ignoring confidential computing for highly regulated workloads.** When policy prohibits the cloud provider from accessing plaintext memory on shared GPU hosts, standard TLS and disk encryption leave the in-use memory state exposed unless confidential VMs or GPUs are used.
:::

:::exam-lens Exam focus
- Distinguish **encryption in transit** (TLS/mTLS), **encryption at rest** (AES-256, KMS/CMEK key control), and **encryption in use** (confidential computing / TEEs protecting active memory).
- Contrast **anonymization** (irreversible removal of re-identification risk), **redaction** (permanent removal/replacement in text/logs), **masking** (obscuring or token-swapping values while preserving format/context), **classification labels** (sensitivity metadata driving DLP), and **minimization** (sending minimum fields and disabling unnecessary retention).
- Identify how CMEK gives customers cryptographic control and revocation power over stored training datasets, fine-tuned weights, and vector indexes.
:::

### Trace the clinical summary data path

The privacy review identifies three different exposures: direct patient identifiers in prompts, provider retention settings that are still at a default, and source labels missing from extracted vector chunks. The engineering team says encryption covers the service. Encryption is important, but it does not minimize what an authorized request sends, preserve a label that was dropped during ingestion, or determine how long a provider retains a prompt. Another proposal is to replace names with stable tokens and call the result anonymous. If a local mapping can restore the names, that is reversible masking or pseudonymization, not irreversible anonymization.

Trace one record from source document to chunk, embedding, prompt, response, and audit log. Verify that the source classification is copied to each chunk and that retrieval applies the caller's permissions. Before external inference, block records whose label policy forbids the destination, remove fields not needed for summarization, and mask identifiers when the task can work with placeholders. Keep any token map inside the approved boundary with restricted access and a defined deletion schedule. Redact values from stored diagnostics when restoration is not required. Use appropriate encryption in transit and at rest, and assess encryption in use when the threat model includes access to active memory. Customer-managed keys can support control over stored resources, but key ownership does not replace authorization or minimization.

Retention requires its own verification. Read the selected service configuration and applicable provider terms, record the approved setting, and confirm the operational behavior through supported controls. Do not infer zero retention merely because transport is encrypted. If a provider setting cannot satisfy policy, route the workload to an approved environment or keep the data local. Test the complete path with synthetic records containing representative labels and identifiers. Confirm that forbidden records are blocked, allowed summaries do not expose raw values, and generated outputs inherit the appropriate classification. Record exceptions and review them when the model endpoint, index, or data policy changes.

## Summary

- Securing AI data requires encryption across all three states: in transit (TLS/mTLS), at rest (AES-256 with CMEK), and in use (confidential computing enclaves).
- Data classification labels should follow content from source repositories through vector chunking and generated summaries.
- Redaction permanently strips PII/PHI from prompts, responses, and logs, while masking lets models reason over placeholders without seeing real identifiers.
- True anonymization prevents re-identification in training sets, and data minimization paired with zero data retention limits exposure at external inference APIs.
