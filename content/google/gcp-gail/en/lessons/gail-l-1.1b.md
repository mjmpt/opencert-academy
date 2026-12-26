---
id: gail-l-1.1b
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-1.1]
lang: en
title: "The ML lifecycle and choosing a foundation model"
summary: "How Google Cloud structures the machine learning lifecycle across Gemini Enterprise Agent Platform and how leaders select models by modality, context, security, availability, cost, and business goal."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
    title: "Gemini Enterprise Agent Platform"
    checked: 2026-12-13
    expect: ["Build, scale, govern, and optimize", "Agent Engine", "Observability overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models
    title: "Overview of models on Agent Platform"
    checked: 2026-12-13
    expect: ["Google first-party models", "open-weights models", "Model as a Service", "Standard Pay-as-you-go"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
    title: "Google models"
    checked: 2026-12-13
    expect: ["1 million token context", "most cost-efficient model", "complex reasoning and coding"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
    title: "Overview of Model Garden"
    checked: 2026-12-13
    expect: ["consistent deployment pattern", "Active vulnerability scanning", "Model Garden organization"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
    title: "Model versions and lifecycle"
    checked: 2026-12-13
    expect: ["generally available (GA) models", "shorter availability periods", "45 days to migrate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A global logistics company holds a mid-year architecture and budget review. Four business units have pitched separate generative AI projects: an invoice extraction pipeline processing thousands of PDFs per hour, a legal contract assistant reviewing multi-hundred-page vendor agreements, a customer tracking chatbot, and a research team testing open-weights models. Each unit picked a different model without checking retirement schedules, security scanning, serving options, or token economics. The VP of Engineering asks for a single framework that maps each project to the machine learning lifecycle and establishes clear criteria for choosing the right foundation model on Google Cloud.
:::

## What you need to know

### Stages of the ML lifecycle on Gemini Enterprise Agent Platform

Delivering reliable AI in production follows a repeatable machine learning lifecycle: data ingestion, data preparation, model training, model deployment, and model management. On Gemini Enterprise Agent Platform, these stages map across four integrated platform pillars: Build, scale, govern, and optimize.

- **Data ingestion and preparation.** Teams connect enterprise records and prepare context using RAG Engine (connecting private data to LLMs) and Vector Search (storing and retrieving embeddings in an auto-tuned engine), or prepare tuning datasets in notebooks such as Colab Enterprise.
- **Model training and customization.** Teams discover pretrained foundation models, fine-tunable models, and task-specific solutions in Model Garden, or run Gemini supervised tuning, preference tuning, reinforcement learning fine-tuning, and embedding tuning.
- **Model deployment.** Depending on the model, teams either consume managed APIs with zero infrastructure management through Model as a Service (MaaS), deploy open models from Model Garden to endpoints with a consistent deployment pattern, or deploy full agentic workflows onto Agent Engine.
- **Model management.** Once live, teams assess output quality with the Gen AI evaluation service (including adaptive rubrics, offline evaluations, and simulated evaluation), monitor health, latency, and execution traces in Cloud Observability, enforce policies through Agent Gateway and IAM, and track model version retirement dates to plan upgrades before endpoints expire.

### Discovering, accessing, and securing models in Model Garden

Model Garden is the central AI/ML library on Gemini Enterprise Agent Platform for discovering, testing, customizing, and deploying models from Google, partners, and open communities. It organizes models into three categories: foundation models (pretrained multitask models customizable via Agent Studio, Agent Platform API, or SDK), fine-tunable models (models tuned via custom notebooks or pipelines), and task-specific solutions (ready-to-use prebuilt models).

Model Garden covers three model families: Google first-party models (Gemini, Gemma, Veo, and Lyria), partner models from leading AI providers (such as Anthropic Claude, Grok, and Mistral AI), and open-weights models (such as DeepSeek, Llama, and Qwen). Teams filter catalog entries by task, model collection, provider, or feature, and inspect each model card before choosing between MaaS managed APIs and custom endpoint deployment.

For enterprise governance, Model Garden applies active vulnerability scanning and benchmarking to Google-provided serving and tuning containers. Featured third-party partner models undergo checkpoint scans for authenticity, while HuggingFace Hub models are scanned for malware, pickle files, Keras Lambda layers, and secrets; unsafe models are blocked from deployment, and suspicious models are flagged for manual review. Administrators can also set a Model Garden organization policy at the organization, folder, or project level so teams can only deploy vetted models.

### Criteria for choosing a foundation model

Selecting a model is a business and architectural trade-off across seven criteria documented across Agent Platform model guides:

- **Modality and capabilities.** Match inputs and outputs to the task. Gemini models handle text, images, video, audio, and code, plus specialized capabilities such as thinking models, Computer Use for interface interaction, and bounding box detection. Image models like Gemini Nano Banana 2.1 and Gemini 3 Pro Image create and edit visual assets, Veo 3.1 and Gemini Omni 1.2 Flash generate video, and Lyria models generate music and audio clips.
- **Context window.** Long documents require models built for large context windows. Gemini 4 Argon supports long-output generation up to 1 million tokens. That is an output limit, not a statement about its input context window. Google documents a 1 million token context window for Gemini 4 Hydrogen and preview Gemini 3.1 Pro. Gemini 2.5 Pro was retired on October 20, 2026. Confirm current model limits before sizing a workload; smaller open models such as Gemma 3 offer a 128K context window.
- **Security and governance.** Confirm whether the model can be governed by a Model Garden organization policy, passed through security scanning, and routed behind Agent Gateway, IAM, and built-in safety filters.
- **Availability and reliability.** Production workloads need stable lifecycles. Generally available (GA) Gemini models on the standard track remain available for at least 12 months after initial release, while models with shorter availability periods provide at least 45 days to migrate once a retirement date is announced. Preview models are excluded from GA retirement guarantees and should not anchor production SLAs without a migration plan.
- **Cost and performance.** High-volume, latency-sensitive tasks benefit from smaller, faster tiers such as Gemini 3.1 Flash-Lite (Google's most cost-efficient model for low-latency LLM traffic) or Gemini 3.5 Flash-Lite, while Gemini 3.5 Flash delivers near-Pro coding and parallel agentic performance at Flash-tier pricing. Deep multi-step work across finance, legal, or science justifies frontier models like Gemini 4 Argon or Gemini 4 Carbon. Consumption options include Standard Pay-as-you-go, Priority Pay-as-you-go, and Flex Pay-as-you-go. Note that open models in Model Garden incur compute charges for tuning, endpoint predictions, and Colab Enterprise.
- **Customization.** When prompt design is insufficient, check whether the candidate model supports supervised fine-tuning, preference tuning, or reinforcement learning fine-tuning, or offers open weights for custom notebook tuning.

### Business use cases: create, summarize, discover, and automate

Every foundation model decision ultimately maps to one of four business value patterns highlighted in the exam guide:

- **Create.** Generate marketing copy, software code, product visuals (Gemini Nano Banana 2.1, Gemini 3 Pro Image), promotional videos (Veo 3.1, Gemini Omni 1.2 Flash), and audio tracks (Lyria 3).
- **Summarize.** Condense lengthy financial filings, legal contracts, or customer transcripts using long-context Gemini models without splitting documents manually.
- **Discover.** Connect models to enterprise documents via RAG Engine and Vector Search so employees and customers retrieve accurate, grounded answers across internal catalogs.
- **Automate.** Power multi-step agentic workflows using reasoning-first models, Computer Use capabilities, and managed deployment on Agent Engine to execute tasks across business systems.

| Model tier or option | Example models | Typical strengths | Key trade-off |
|---|---|---|---|
| Frontier and Pro reasoning | Gemini 4 Argon, Gemini 4 Carbon | Deep multi-step reasoning and coding; Argon supports up to 1M output tokens, while Gemini 4 Hydrogen has a 1M input context window | Higher per-token cost and latency than Flash-Lite tiers |
| Balanced Flash workhorse | Gemini 3.8 Flash, Gemini 3.5 Flash | Long-horizon coding, autonomous agents, controlled thinking budgets | Less specialized for ultra-deep frontier research than Argon |
| High-volume Flash-Lite | Gemini 3.1 Flash-Lite, Gemini 3.5 Flash-Lite | Lowest cost and latency for high-throughput traffic | Narrower deep-reasoning headroom on complex tasks |
| Partner and Open models | Claude, Grok, Mistral AI, Gemma, Llama, DeepSeek, Qwen | Vendor diversity, open-weights customization, portable serving | Open models require paying for endpoint compute and security review |

## How it works in practice

The logistics company applies a structured scoring worksheet during its budget review to assign each of its four projects to the right model tier, access path, and lifecycle plan.

```text
Logistics Model Selection Worksheet (Gemini Enterprise Agent Platform)

1. High-volume invoice extraction (10,000 PDFs/hour, strict JSON output)
   Criteria   : Multimodal PDF input, lowest cost per request, GA stability
   Choice     : Gemini 3.1 Flash-Lite via MaaS (Standard or Flex Pay-as-you-go)
   Lifecycle  : GA 12-month track (released May 7, 2026; retired May 7, 2027 or later)

2. Legal vendor contract review (300-page PDFs, complex clause reasoning)
   Criteria   : 1M token input context window, deep multi-step reasoning, citation quality
   Choice     : Gemini 4 Hydrogen via MaaS + RAG Engine
   Lifecycle  : Monitor retirement schedule; verify migration path before 2026/2027 dates

3. Customer shipment tracking chatbot (low-latency voice/text responses)
   Criteria   : Fast turn-around, tool use, online evaluation and observability
   Choice     : Gemini 3.8 Flash deployed with Agent Engine + Gen AI evaluation service
   Lifecycle  : Track online metrics and traces in Cloud Observability

4. Open-weights research pilot (custom domain experiment)
   Criteria   : Weight-level control, strict governance boundary
   Choice     : Open model from Model Garden with org policy allowlist
   Governance : Verify container/checkpoint scan status; budget endpoint VM compute
```

By routing high-volume extraction to Flash-Lite and reserving frontier reasoning models for complex contracts, the company avoids overspending while ensuring every production app sits on a supported GA release with an approved security posture.

:::predict A small model costs half as much per request but sends twice as many shipping records to manual review. Which comparison belongs in the budget decision?
Price the full workflow on the same shipment sample. Include review time, corrections and missed deadlines, then compare cost per correctly processed record at the required service level.
:::

```oca-lab
{
  "id": "gail-1.1b-review",
  "type": "branch",
  "title": "Choose a shipment pilot",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Both models pass the English trial. Half the planned volume is in Spanish. How should the team decide?",
      "choices": [
        {
          "label": "Test both on representative Spanish shipments.",
          "verdict": "best",
          "outcome": "The review estimate covers both languages.",
          "explain": "The English sample cannot establish Spanish accuracy.",
          "next": "second"
        },
        {
          "label": "Double the English sample.",
          "verdict": "avoid",
          "outcome": "The Spanish workload remains unmeasured.",
          "explain": "More examples from one group leave the coverage gap intact."
        }
      ]
    },
    "second": {
      "prompt": "One model misses the required accuracy on handwritten forms. Those forms can be routed separately. What can launch?",
      "choices": [
        {
          "label": "Approve all forms using the overall average.",
          "verdict": "avoid",
          "outcome": "Handwritten forms still miss the target.",
          "explain": "A large printed sample can conceal poor performance on handwriting."
        },
        {
          "label": "Pilot validated formats and send handwritten forms for review.",
          "verdict": "best",
          "outcome": "The pilot has a defined boundary.",
          "explain": "Separate routing keeps the known failure out of automated processing."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a frontier model for every workload.** Routing simple, high-throughput classification or extraction to top-tier reasoning models inflates costs and latency unnecessarily.
- **Deploying Preview models into production without a fallback.** Preview models lack GA retirement guarantees; production apps need GA models with at least 12 months of availability or a tested migration plan.
- **Ignoring retirement dates on older GA models.** Gemini 2.5 Pro, Gemini 2.5 Flash, and Gemini 2.5 Flash-Lite were retired on October 20, 2026. Treat them as historical examples and check Google's model lifecycle table for current replacement IDs before migration.
- **Assuming open models are free to run on Cloud.** Open-weights models have no proprietary API markup, but you still pay compute charges for custom training, endpoint serving VMs, and Colab Enterprise.
- **Skipping Model Garden organization policies.** Without org-level allowlists, teams may deploy unvetted or flagged third-party checkpoints that violate security standards.
:::

:::exam-lens Exam focus
- Know the five ML lifecycle stages (data ingestion, data preparation, model training, model deployment, model management) and how Agent Platform organizes work across Build, scale, govern, and optimize.
- Understand Model Garden's role as a unified catalog for Google first-party, partner, and open-weights models, plus its container/checkpoint security scans and organization policies.
- Match business requirements to selection criteria: modality, context window (such as 1 million tokens), security, GA vs. shorter-term vs. Preview availability, cost/performance tiers, and customization.
- Distinguish MaaS managed APIs (no infrastructure management) from self-deployed endpoints in Model Garden.
- Connect business goals to the four gen AI value patterns: create, summarize, discover, and automate.
:::

## Summary

- Gemini Enterprise Agent Platform unifies model discovery, tuning, deployment, governance, evaluation, and observability across the ML lifecycle.
- Model Garden offers Google, partner, and open-weights models with consistent deployment patterns, vulnerability scanning, and organization policy controls.
- Choosing a model requires balancing modality, context window, security, availability guarantees, cost tiers (Standard, Priority, and Flex Pay-as-you-go), and tuning needs.
- GA models provide either 12-month minimum availability or shorter-term tracks with at least 45 days of migration notice before retirement.
- Aligning workloads to create, summarize, discover, and automate prevents overpaying for frontier reasoning on simple high-volume tasks.
