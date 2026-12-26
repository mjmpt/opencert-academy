---
id: gail-l-1.3
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-1.3]
lang: en
title: "The generative AI landscape layers: from Cloud TPUs to Gemini Enterprise"
summary: "How Google Cloud separates AI infrastructure, foundation models, Gemini Enterprise Agent Platform, autonomous agents, and business applications, and what each layer means for enterprise decisions."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU"
    checked: 2026-12-06
    expect: ["application-specific integrated circuits", "on-chip high-bandwidth memory", "128x128 systolic array"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
    title: "Gemini Enterprise Agent Platform"
    checked: 2026-12-06
    expect: ["enterprise-grade agents", "Agent Development Kit", "Agent Gateway", "Agent Platform Memory Bank"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
    title: "Agents overview"
    checked: 2026-12-06
    expect: ["low-code development environment", "Agent Runtime", "Agent Registry", "Cloud Observability"]
  - url: https://docs.cloud.google.com/gemini/enterprise/docs
    title: "What is Gemini Enterprise?"
    checked: 2026-12-06
    expect: ["intranet search, AI assistant", "permissions-aware access", "Agent Gallery", "Gemini Notebook for business"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing conglomerate is finalizing its annual AI investment plan, and four departments are pulling in opposite directions. The machine learning research team wants dedicated accelerator clusters to train a massive recommendation model. Product engineering wants to build custom multi-step workflows that call internal ERP APIs. Security insists on a single audit trail and access control plane before any bot touches company records. Meanwhile, human resources simply wants staff to search policies across SharePoint, Jira, and Confluence next month without writing code. Leadership needs a clean architecture map separating infrastructure, models, platforms, agents, and applications so each team buys or builds at the right layer.
:::

## What you need to know

### Layer 1: Infrastructure (CPUs, GPUs, and Cloud TPUs)

At the base of the generative AI stack sits compute infrastructure. On Google Cloud, organizations match hardware to workload math across CPUs, GPUs, and Cloud TPUs, accessible through Compute Engine, Google Kubernetes Engine (GKE), and Gemini Enterprise Agent Platform:

- **CPUs.** Best for quick prototyping needing maximum flexibility, simple or small models with small batch sizes, workloads with many custom C++ TensorFlow operations, or tasks limited by host I/O or network bandwidth.
- **GPUs.** Suited for medium-to-large models with larger effective batch sizes, models with custom PyTorch or JAX operations that must run partially on CPUs, or TensorFlow operations unavailable on Cloud TPU.
- **Cloud TPUs.** Tensor Processing Units are Google's custom-developed application-specific integrated circuits (ASICs) designed for large matrix operations. TPUs include on-chip high-bandwidth memory (HBM) for larger models and batch sizes, scale across connected slices with minimal code changes, and compile graphs via the accelerated linear algebra (XLA) compiler into a 128x128 systolic array matrix unit (MXU). TPUs excel at matrix-dominated models with no custom PyTorch or JAX ops in the main training loop, weeks-or-months training runs, large batch sizes, and ultra-large embeddings in ranking and recommendation systems.

For business leaders, the implication is clear: most teams do not need to provision raw TPU slices directly unless they are training or serving massive custom models. Managed upper layers consume this infrastructure automatically.

### Layer 2 and Layer 3: Models and Gemini Enterprise Agent Platform

Above hardware sits the **model layer**, which supplies foundation capabilities across Google models (Gemini, Veo, Lyria), curated third-party partner models (such as Claude, Grok, and Mistral), and open-weights models (such as Llama, DeepSeek, Mistral, and Qwen). Selecting at this layer lets teams trade off reasoning depth, modality, latency, and cost without designing neural networks from zero.

The **platform layer** is Gemini Enterprise Agent Platform, which turns raw models into production software. Agent Platform organizes the entire lifecycle around four pillars:

- **Build.** Rapidly create and ground systems using Model Garden (over 200 foundation models), RAG Engine, Vector Search, Agent Studio, Agent Garden, and the Agent Development Kit (ADK).
- **Scale.** Deploy workloads on managed serverless runtimes (Agent Engine / Agent Runtime) alongside Agent Platform Sessions and Agent Platform Memory Bank for cross-session continuity.
- **Govern.** Enforce security and compliance across every interaction using Agent Gateway, IAM, semantic governance, and content security.
- **Optimize.** Measure and debug production quality through offline evaluations, simulated evaluation, online monitoring, prompt optimization, traces, and topology views.

Investing at the platform layer removes undifferentiated infrastructure plumbing while keeping full ownership of enterprise data, model choices, and governance rules.

### Layer 4: Agents and enterprise governance

An **agent** combines a reasoning model with tools, memory, and instructions to complete multi-step enterprise tasks across external systems, such as resolving support tickets, researching prospects, or automating expense workflows. On Gemini Enterprise Agent Platform, organizations choose among three agent development paths depending on technical skill:

- **Agent Studio (Low-code).** A visual workspace for discovering models, testing prompts, and building business-centric agents without writing code.
- **Managed Agents API (Managed code).** A config-driven, REST-first API (paired with the Interactions API at runtime) for autonomous agents inside a managed sandbox with mounted skills and artifacts.
- **Agent Development Kit (ADK) (Custom code).** A modular, model-agnostic framework for developers building complex multi-agent orchestrations. Teams can also start from prebuilt samples in Agent Garden or specialized Google agents like CodeMender (code security patching) and Gemini Deep Research Agent.

Crucially, the agent layer includes enterprise governance built for multi-agent scale. Deployed agents are registered in Agent Registry, receive a unique SPIFFE-formatted Agent Identity managed in IAM (with Agent Identity Auth Manager handling OAuth 2.0 user-delegated tool access), and route traffic through Agent Gateway for Model Armor inspection. App Design Center provides repeatable secure infrastructure templates, while Cloud Observability (Cloud Trace, Cloud Logging, Cloud Monitoring, Topology) and the Gen AI evaluation service monitor latency, token cost, and reasoning traces.

### Layer 5: Applications (Gemini Enterprise)

At the top of the stack sits the **application layer**, built for everyday knowledge workers who want immediate productivity rather than APIs or SDKs. Gemini Enterprise is an intranet search, AI assistant, and agentic platform that connects organizational data through prebuilt connectors for systems such as Confluence, Jira, Microsoft SharePoint, and ServiceNow.

Gemini Enterprise provides a single multimodal search interface with built-in trust via SSO and permissions-aware access, out-of-the-box agents in the Agent Gallery, and customizable RAG assistants. Employees also use Gemini Notebook for business alongside Gemini Enterprise to organize notes, summarize sources, and draft deliverables. Gemini Enterprise comes in Business, Standard, Plus, Pay-as-you-go, and Frontline editions, and integrates across three admin surfaces: Agent Platform (for policies, gateway, and observability), Gemini Enterprise Admin (for licenses, connectors, and user permissions), and the Google Workspace Admin Console (for Workspace domain policies and audit logging).

| Landscape layer | Core Google Cloud offerings | Primary user or team | Key business decision |
|---|---|---|---|
| Infrastructure | Cloud TPUs, GPUs, CPUs (Compute Engine, GKE) | ML platform and systems engineers | Optimize raw compute cost, batch size, and training speed |
| Models | Gemini, Veo, Lyria, Claude, Mistral, Llama, Qwen | AI developers and data scientists | Balance modality, reasoning depth, and per-token price |
| Platforms | Gemini Enterprise Agent Platform (RAG Engine, Vector Search, Model Garden) | App engineering and MLOps teams | Build, scale, govern, and optimize custom AI systems |
| Agents | Agent Studio, ADK, Managed Agents API, Agent Runtime, Agent Gateway | Pro-code devs and low-code builders | Automate multi-step tasks with identity, tools, and guardrails |
| Applications | Gemini Enterprise, Agent Gallery, Gemini Notebook for business | All knowledge workers and business admins | Adopt out-of-the-box search, chat, and prebuilt agents fast |

## How it works in practice

The manufacturing conglomerate maps each department's request to the highest appropriate layer of the stack, avoiding unnecessary custom infrastructure work.

```text
Manufacturing Stack Allocation Map

Request 1: HR policy search across SharePoint, Jira, Confluence (timeline: 1 month)
  Layer  : Applications (Gemini Enterprise)
  Action : Enable prebuilt connectors, SSO, permissions-aware search, and Agent Gallery.
  Why    : Zero custom code required; governance enforced via Gemini Enterprise Admin.

Request 2: ERP order-exception workflow calling internal APIs
  Layer  : Agents + Platforms (Gemini Enterprise Agent Platform)
  Action : Build with ADK (or prototype in Agent Studio), deploy on Agent Runtime.
  Why    : Assigns SPIFFE Agent Identity, routes through Agent Gateway + Model Armor.

Request 3: Document summarization service using managed foundation models
  Layer  : Models + Platforms (MaaS + RAG Engine)
  Action : Call Gemini APIs with Cloud Observability traces and Gen AI evaluation.
  Why    : No VM or accelerator cluster management required.

Request 4: Multi-week training of massive ranking embeddings
  Layer  : Infrastructure (Cloud TPU via GKE or Agent Platform)
  Action : Use Cloud TPU slices with static tensor shapes (multiples of 128/8).
  Why    : Matrix-heavy workload with large batch sizes matches TPU HBM and MXU design.
```

By placing HR at the application layer and reserving Cloud TPUs strictly for the large-scale ranking model, the company delivers quick business wins while concentrating scarce engineering hours where hardware tuning matters.

:::predict The factory already has compute capacity and a tested model. Staff still copy results between the model console and a work order system. Which part of the investment plan addresses the delay?
Fund the application connection and its approval workflow. Time a complete work order before and after the pilot. Quicker inference alone leaves the manual transfer in place.
:::

```oca-lab
{
  "id": "gail-1.3-review",
  "type": "branch",
  "title": "Locate the factory delay",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Inference takes two seconds. A supervisor spends four minutes retyping each result. Which trial targets the delay?",
      "choices": [
        {
          "label": "Populate a draft work order for review.",
          "verdict": "best",
          "outcome": "The supervisor can check a prepared record.",
          "explain": "Drafting addresses the measured transfer time.",
          "next": "second"
        },
        {
          "label": "Buy faster accelerators.",
          "verdict": "avoid",
          "outcome": "Retyping still takes four minutes.",
          "explain": "Compute accounts for only seconds of the process."
        }
      ]
    },
    "second": {
      "prompt": "The draft saves time but sometimes names the wrong machine. What should block submission?",
      "choices": [
        {
          "label": "Require a match to the selected asset record.",
          "verdict": "best",
          "outcome": "A mismatch stops the draft for correction.",
          "explain": "The asset identifier determines where the work goes."
        },
        {
          "label": "Accept a fluent machine description.",
          "verdict": "avoid",
          "outcome": "A plausible draft can reach the wrong crew.",
          "explain": "Fluency cannot confirm equipment identity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Building from the infrastructure layer up when an application fits.** Provisioning GPU or TPU clusters for standard intranet search wastes months when Gemini Enterprise already ships with prebuilt SaaS connectors and permissions-aware access.
- **Running custom Python loops or dynamic shapes on Cloud TPUs.** Because the XLA compiler compiles graphs just in time for the first batch and pads non-128-aligned dimensions, dynamic tensor shapes or branching logic degrade TPU efficiency.
- **Deploying agents with shared service accounts.** Using generic shared credentials hides who acted on data; assign each agent a unique Agent Identity in IAM and route calls through Agent Gateway.
- **Treating model selection as the whole platform.** Raw model APIs lack enterprise RAG, session memory, observability traces, and policy enforcement unless paired with Agent Platform services.
- **Overlooking admin surface separation.** Platform security teams manage Agent Gateway and IAM in Agent Platform, while workspace and connector permissions live in Gemini Enterprise Admin and Google Workspace Admin Console.
:::

:::exam-lens Exam focus
- Know all five layers of the generative AI landscape (infrastructure, models, platforms, agents, applications) and the business value of buying or building at each layer.
- Contrast CPUs, GPUs, and Cloud TPUs (ASICs, HBM, XLA compiler, 128x128 MXU, matrix-heavy large-batch training) and know which workloads fit each.
- Recognize Gemini Enterprise Agent Platform's four pillars (Build, Scale, Govern, Optimize) and the three agent paths (Agent Studio, Managed Agents API, ADK).
- Understand how Agent Registry, Agent Identity, Agent Gateway, Model Armor, and Cloud Observability govern enterprise agents.
- Know Gemini Enterprise as the end-user application layer offering intranet search, prebuilt SaaS connectors, permissions-aware access, Agent Gallery, and Gemini Notebook for business.
:::

## Summary

- The generative AI landscape spans five layers: infrastructure, models, platforms, agents, and applications, letting organizations adopt capabilities at the right level of abstraction.
- Cloud TPUs accelerate large, matrix-dominated training and ultra-large embedding workloads using custom ASICs, HBM, and XLA compilation, while GPUs and CPUs cover custom ops and small prototypes.
- Gemini Enterprise Agent Platform connects first-party, partner, and open models to enterprise data and governance across Build, Scale, Govern, and Optimize pillars.
- The agent layer supports low-code (Agent Studio), managed-code (Managed Agents API), and pro-code (ADK) builds secured by Agent Identity, Agent Registry, and Agent Gateway.
- Gemini Enterprise delivers immediate value at the application layer with permissions-aware search across SaaS tools, Agent Gallery assistants, and Gemini Notebook for business.
