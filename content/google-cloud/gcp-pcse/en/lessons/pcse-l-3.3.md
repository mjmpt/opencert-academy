---
id: pcse-l-3.3
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-3.3]
lang: en
title: "Securing AI workloads"
summary: "Apply Google's Secure AI Framework (SAIF), protect IaaS and PaaS model training pipelines, screen prompts and responses with Model Armor, and configure security controls for Gemini Enterprise Agent Platform."
origin: ai-draft
sources:
  - url: https://safety.google/cybersecurity-advancements/saif/
    title: "Google's Secure AI Framework (SAIF) (Google Safety Center)"
    checked: 2026-12-08
    expect: ["secure ai framework"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["model armor"]
  - url: https://cloud.google.com/gemini/enterprise/docs/overview
    title: "What is Gemini Enterprise? (Google Cloud)"
    checked: 2026-12-08
    expect: ["gemini enterprise"]
  - url: https://cloud.google.com/gemini/enterprise/docs/access-control
    title: "IAM roles and permissions for Gemini Enterprise (Google Cloud)"
    checked: 2026-12-08
    expect: ["gemini enterprise"]
  - url: https://cloud.google.com/vertex-ai/docs/general/cmek
    title: "CMEK for Gemini platform (Google Cloud)"
    checked: 2026-12-08
    expect: ["cmek"]
  - url: https://cloud.google.com/vertex-ai/docs/general/vpc-service-controls
    title: "VPC Service Controls with Gemini platform (Google Cloud)"
    checked: 2026-12-08
    expect: ["vpc service controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise healthcare group is launching two AI initiatives: a custom fine-tuned clinical summarization model trained on patient notes, and an internal customer-support agent built on **Gemini Enterprise Agent Platform** that queries internal knowledge stores and triggers backend tools. Before launch, the red team identifies three threats: raw PII from patient notes could be memorized during training or leaked in prompts, attackers could embed **indirect prompt injection** instructions inside uploaded support tickets to make the AI agent exfiltrate internal records via tool calls, and training clusters on Compute Engine VMs have public IPs and open Cloud Storage access. You must secure both the training pipeline and the runtime agent platform.
:::

## What you need to know

### Security and privacy controls for AI/ML systems (SAIF)

Google's **Secure AI Framework (SAIF)** organizes AI security across six core principles: extending strong traditional security foundations to AI, expanding detection and response to AI-specific threats, automating defenses, harmonizing platform-level controls, adapting controls for faster feedback loops, and contextualizing AI system risks in business processes.

Traditional threats (stolen credentials, exposed buckets) combine with AI-specific risks that security engineers must mitigate:

- **Prompt injection (direct and indirect)**: Malicious instructions in user input or retrieved RAG documents that hijack model behavior or trigger unauthorized tool invocations.
- **Sensitive data exposure and memorization**: Training or fine-tuning models on unredacted PII or letting prompts/responses leak regulated data across tenant boundaries.
- **Data poisoning and model theft**: Unauthorized modification of training datasets in Cloud Storage/BigQuery or unauthorized export of proprietary model weights and endpoints.
- **Zero data retention / training isolation**: Enterprise managed foundation models on Google Cloud do **not** use customer prompts, grounding data, or fine-tuning data to train Google's shared foundation models by default.

### Securing IaaS-hosted vs PaaS-hosted training models

AI workloads on Google Cloud run in two primary hosting models, and security responsibilities shift markedly between them:

- **IaaS-hosted training (Compute Engine GPU VMs or self-managed GKE clusters)**:
  - **You manage the OS, CUDA/GPU drivers, container runtime, and network stack**: Harden VM images with Shielded VMs (or Confidential VMs on supported GPU/TEE architectures), patch the guest OS with VM Manager, disable external IPs (`compute.vmExternalIpAccess`), use Private Google Access / Restricted VIP, and attach a least-privilege workload service account.
  - **Storage and supply chain**: Encrypt attached Persistent Disks and training buckets with **CMEK**, scan custom PyTorch/TensorFlow container images for CVEs in Artifact Registry using Artifact Analysis, and enforce Binary Authorization on GKE.
- **PaaS-hosted training and inference (Vertex AI / Gemini Enterprise Agent Platform)**:
  - **Google manages the underlying compute VMs, orchestration, and control plane**, while you configure **data, identity, network perimeter, and runtime guardrails**.
  - **Key PaaS controls**:
    - **CMEK**: Configure Cloud KMS encryption keys for datasets, model artifacts, tuning jobs, vector indexes, and endpoints.
    - **VPC Service Controls**: Place the AI project inside a service perimeter protecting `aiplatform.googleapis.com` and `discoveryengine.googleapis.com` alongside `storage.googleapis.com` and `bigquery.googleapis.com` so neither training data nor model artifacts can be copied outside the perimeter.
    - **Private endpoints and Private Service Connect**: Deploy private inference endpoints over Private Service Connect or VPC peering so prediction traffic never touches the public internet.
    - **Custom service accounts**: Explicitly specify a least-privilege custom service account on training jobs and custom endpoints instead of falling back to overly broad default service agents.
    - **Sensitive Data Protection (SDP)**: Run SDP de-identification pipelines before storing training data or indexing RAG documents so raw PII never enters model weights or vector embeddings.

### Runtime AI firewall: Model Armor

**Model Armor** is a Google Cloud service that screens both incoming **prompts** and outgoing **model responses** in real time before data reaches an LLM or returns to a user:

- **Prompt injection and jailbreak detection**: Identifies attempts to override system instructions, including indirect prompt injections embedded inside retrieved documents.
- **Sensitive Data Protection integration**: Inspects and redacts PII, credentials, or regulated identifiers in prompts (before an LLM processes them) and in responses (before a user sees them).
- **Malicious URL and safety filtering**: Flags unsafe links and enforces configurable thresholds for hate speech, harassment, sexually explicit content, and dangerous content.
- **Templates and floor settings**: Security engineers define reusable **Model Armor templates** (or organization/folder **floor settings**) so application teams cannot weaken minimum AI safety thresholds.

### Securing Gemini Enterprise Agent Platform

**Gemini Enterprise** (and the **Gemini Enterprise Agent Platform**) connects enterprise data sources, grounding/RAG datastores, custom AI agents, and tool integrations (such as Model Context Protocol, MCP tools, or API actions) under central governance:

- **IAM and Access Control List (ACL) enforcement for grounding**: Apply least-privilege IAM roles (`roles/discoveryengine.viewer`, `roles/aiplatform.user`, separate from `admin` roles) and enforce **document-level ACLs** on connected enterprise data sources so an agent retrieves and summarizes **only** documents the invoking user is authorized to read (never running searches with a single all-access service account that bypasses user permissions).
- **Principle of least agency for tool execution**: Scope the OAuth credentials, service accounts, and API actions available to each agent. High-impact actions (such as issuing refunds or modifying databases) should require explicit user confirmation (human-in-the-loop) and execute with the caller's delegated permissions rather than static admin credentials.
- **Enterprise data governance**: Combine **CMEK**, **data residency** (multi-region/regional locking via org policy and AI endpoint locations), **Access Transparency**, **VPC Service Controls**, and inline **Model Armor** screening to guard prompts, agent memory, RAG indexes, and external tool outputs.

### Comparing IaaS vs PaaS AI security controls

| Security area | IaaS-hosted AI (GCE / GKE) | PaaS-hosted AI (Gemini platform / Vertex AI) |
|---|---|---|
| OS & GPU driver patching | Customer responsibility (VM Manager, hardened images) | Managed by Google Cloud |
| Network perimeter | VPC firewalls, no external IP, Cloud NAT, VPC-SC | VPC Service Controls (`aiplatform.googleapis.com`), Private Service Connect |
| Data at rest encryption | Customer-selected CMEK on disks and buckets | Customer-selected CMEK on datasets, models, and indexes |
| PII hygiene | Run SDP before storing/training | Run SDP before training/indexing + inline Model Armor |
| Prompt / response safety | Call Model Armor REST API from app code | Inline Model Armor templates and organization floor settings |
| Agent tool & RAG permissions | App enforces ACLs & OAuth scopes | Document-level ACLs, scoped agent service accounts, IAM roles |

## How it works in practice

You secure both the clinical fine-tuning pipeline and the support agent runtime using layered controls.

First, sanitize the clinical training text with **Sensitive Data Protection (SDP)** before saving to Cloud Storage, then lock down the training and agent project inside a **VPC Service Controls** perimeter with **CMEK** enabled:

```bash
# Ensure the KMS key is in the same region (us-central1) as the AI workload
# Grant the Vertex AI / Gemini platform service agent permission to use the CMEK key
gcloud kms keys add-iam-policy-binding ai-clinical-key \
  --keyring=ai-keyring \
  --location=us-central1 \
  --member="serviceAccount:service-333333333333@gcp-sa-aiplatform.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter" \
  --project=sec-kms-01
```

Second, verify that your VPC Service Controls perimeter restricts `aiplatform.googleapis.com`, `discoveryengine.googleapis.com`, `storage.googleapis.com`, and `modelarmor.googleapis.com` together, and that any IaaS Compute Engine training nodes are created with `--no-address`, `--shielded-secure-boot`, and a minimal custom service account (`--service-account=clinical-trainer@prod-ai-01.iam.gserviceaccount.com`) rather than the Compute Engine default service account.

Third, create a **Model Armor template** enforcing prompt injection detection, SDP PII inspection/de-identification, and responsible AI safety thresholds, and apply it to the support agent:

```bash
# Create a Model Armor template in us-central1 using gcloud
gcloud model-armor templates create support-agent-guard \
  --location=us-central1 \
  --pi-and-jailbreak-filter-settings-enforcement=enabled \
  --pi-and-jailbreak-filter-settings-confidence-level=medium_and_above \
  --malicious-uri-filter-settings-enforcement=enabled \
  --rai-settings-filters='[{"filterType":"HATE_SPEECH","confidenceLevel":"MEDIUM_AND_ABOVE"},{"filterType":"DANGEROUS","confidenceLevel":"MEDIUM_AND_ABOVE"}]' \
  --project=prod-ai-01
```

Verify the Model Armor template and bind it to the Gemini Enterprise / agent application configuration (or call `projects.locations.templates.sanitizeUserPrompt` and `sanitizeModelResponse` in your agent middleware) while enforcing organization-level **floor settings** so individual developers cannot turn off prompt-injection filtering.

Finally, configure the support agent's RAG connector to preserve **per-user ACL enforcement** (via Workforce Identity Federation / Cloud Identity user tokens) and restrict tool-execution service accounts to read-only operations unless explicit user confirmation is granted.

```oca-lab
{
  "id": "pcse-3-3-clinical-ai-boundary",
  "type": "branch",
  "title": "Review the clinical model boundary",
  "prompt": "Follow the evidence from training input controls to the agent's runtime boundary.",
  "start": "dataset",
  "nodes": {
    "dataset": {
      "prompt": "The training export contains patient identifiers. CMEK and a VPC Service Controls perimeter are already enabled. What is the next decision?",
      "choices": [
        {
          "label": "Pause the training job and validate a Sensitive Data Protection de-identification output before approving a versioned training dataset.",
          "next": "agent",
          "verdict": "best",
          "outcome": "Training input content is reviewed before model exposure",
          "explain": "Encryption and perimeter controls protect storage and service boundaries. They do not remove identifiers from readable records. The dataset must pass de-identification and validation before it becomes a training input."
        },
        {
          "label": "Continue training because the bucket uses CMEK and the project is inside the service perimeter.",
          "verdict": "avoid",
          "outcome": "Sensitive values remain in the model input",
          "explain": "Those controls do not sanitize content. An authorized job can still read the identifiers and incorporate them into training."
        }
      ]
    },
    "agent": {
      "prompt": "A support agent retrieves internal documents using one broad service account. Which change best addresses the observed access boundary?",
      "choices": [
        {
          "label": "Keep the shared account and rely on Model Armor to remove any unauthorized document from the final response.",
          "verdict": "avoid",
          "outcome": "The retrieval layer still has excessive access",
          "explain": "Response screening does not replace authorization at retrieval time. The shared identity can fetch documents beyond the caller's permissions before response generation."
        },
        {
          "label": "Preserve the invoking user's document ACLs during retrieval and narrow each agent tool identity to the actions it needs.",
          "verdict": "best",
          "outcome": "The agent receives only authorized grounding material",
          "explain": "Per-user ACL enforcement limits retrieved records at the source. Narrow tool credentials also constrain what the agent can do after retrieval, reducing the impact of an unsafe request."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud AI security exercise. Google Cloud, Vertex AI, and Gemini are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- **Running RAG / agent searches under a single over-privileged service account.** If the agent queries an enterprise datastore using a shared admin service account without passing user identity ACLs, any employee can ask the agent to summarize HR or executive documents they are not allowed to read.
- **Training or fine-tuning models on unredacted PII.** Even with CMEK and VPC Service Controls, sensitive records memorized in model weights can surface in model outputs. Always de-identify datasets with Sensitive Data Protection first.
- **Assuming VPC Service Controls alone stops prompt injection.** VPC Service Controls stops unauthorized *network/API* data exfiltration across project boundaries, but it does not inspect semantic prompt text. Pair VPC-SC with **Model Armor** to block prompt injections, jailbreaks, and PII leakage in prompts and responses.
- **Using default service accounts for PaaS training jobs or IaaS GPU VMs.** Default service accounts often carry broad permissions. Always attach a dedicated custom service account scoped only to the exact training bucket and registry.
- **Forgetting to separate CMEK, SDP, and Model Armor regionality.** Model Armor templates, KMS CMEK keys, and Vertex AI / Gemini endpoints must match the same supported region (such as `us-central1` or `europe-west4`).
:::

:::predict A clinical fine-tuning review finds that the training bucket has CMEK enabled and sits inside a VPC Service Controls perimeter, but a sample export still contains patient names and record numbers. Which control gap does this evidence establish, and what should happen before training continues?
The dataset has not passed de-identification. CMEK protects stored bytes and VPC Service Controls constrains service access paths, but neither removes identifiers from content that an authorized training job can read. Stop the job, run a Sensitive Data Protection de-identification workflow on the source, validate the resulting fields against the clinical data policy, and train only from the approved sanitized dataset. Record the dataset version and validation result so the training input can be traced.
:::

:::exam-lens Exam focus
- Understand the **shared responsibility shift between IaaS-hosted and PaaS-hosted AI workloads** (customer OS/image/VM hardening in IaaS vs platform-managed compute with CMEK, VPC-SC, and IAM in PaaS).
- Choose **Model Armor** (prompt injection/jailbreak detection, unsafe URL checks, SDP PII redaction, floor settings) for runtime LLM and agent prompt/response protection.
- Know how to secure **Gemini Enterprise Agent Platform** and agentic systems: **per-user document ACL enforcement** on grounding datastores, **least-privilege tool scopes**, **CMEK**, **data residency**, **Access Transparency**, and **VPC Service Controls**.
- Apply **Sensitive Data Protection (SDP)** before model training or RAG indexing, and align defenses with **Google's Secure AI Framework (SAIF)**.
:::

## Summary

- Securing AI workloads requires combining traditional Google Cloud controls (IAM, CMEK, VPC-SC, Private Service Connect) with AI-specific protections guided by SAIF.
- IaaS-hosted training (GCE/GKE) places OS hardening, driver patching, and container scanning on the customer, whereas PaaS-hosted AI (Vertex AI / Gemini platform) shifts infrastructure management to Google while leaving data hygiene, IAM, CMEK, and perimeters with the customer.
- Model Armor acts as an AI runtime firewall screening prompts and responses for prompt injection, jailbreaks, malicious URLs, harmful content, and PII via SDP.
- Gemini Enterprise Agent Platform security depends on preserving user-level document ACLs during RAG retrieval, scoping agent tool permissions tightly, and enforcing CMEK, data residency, and VPC Service Controls.
