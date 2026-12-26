---
id: gail-l-2.4
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-2.4]
lang: en
title: "Building AI applications and agents with Gemini Enterprise Agent Platform"
summary: "How developers and teams use Model Garden, Agent Studio, Agent Search, RAG Engine, Agent Development Kit and Agent Runtime on Gemini Enterprise Agent Platform."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
    title: "Gemini Enterprise Agent Platform"
    checked: 2026-12-06
    expect: ["Agent Development Kit", "RAG Engine", "Vector Search"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agent-studio
    title: "Agent Studio overview"
    checked: 2026-12-17
    expect: ["export snippets using View Code", "test responses across up to two models"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/adk
    title: "ADK"
    checked: 2026-12-06
    expect: ["workflow agents", "dynamic routing", "multi-agent architectures"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/runtime
    title: "Agent Runtime"
    checked: 2026-12-06
    expect: ["Agent Runtime", "Agents CLI", "Agent2Agent open protocol"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
    title: "Ground responses using RAG"
    checked: 2026-12-06
    expect: ["Document layout parser", "Check grounding API", "Top-K Similarity"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
    title: "Overview of Model Garden"
    checked: 2026-12-06
    expect: ["Foundation models", "Fine-tunable models", "Task-specific solutions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After piloting a prebuilt internal assistant, an engineering organization needs to build two custom AI capabilities for its core insurance platform: a claims-triage assistant that queries internal policy manuals with strict fact verification, and a multi-agent underwriting system that delegates research, database lookups, and risk summarization across specialized sub-agents. Half the team prefers a visual canvas for rapid prompt tuning, while backend engineers want standard Python and Go code with CI/CD pipelines, container control, and VPC Service Controls compliance. As the platform architect, you must show how the developer building blocks inside **Gemini Enterprise Agent Platform** work together from model selection through production runtime.
:::

## What you need to know

### Model Garden and Agent Studio: selecting models and prototyping prompts

Every custom build on **Gemini Enterprise Agent Platform** starts with choosing a model and shaping its instructions:

- **Model Garden** serves as the central catalog to discover, test, customize, and deploy models from Google, partners, and open-source communities. It groups models into **Foundation models** (customizable via Agent Studio, API, or SDK), **Fine-tunable models** (tuned via custom notebooks or pipelines), and **Task-specific solutions** (mostly ready-to-use prebuilt models). Teams can filter by task, collection, provider, or feature, review security scan indicators, and enforce organization policies to restrict deployments to vetted models.
- **Agent Studio** provides a workspace for testing prompts before writing production code. In Configure, set the system prompt and choose the safety filters. Use Improve prompt to refine instructions. Compare models lets you run the same input against two models. Check whether each response uses the evidence you expect. Choose a grounding source such as Google Search or your own content in RAG Engine. Use View Code to export a snippet for the application.

### Grounding and RAG options: Agent Search, RAG Engine and component APIs

When prebuilt intranet search is not enough, Agent Platform offers a spectrum from managed retrieval to composable RAG APIs:

- **Prebuilt retrieval with Agent Search.** **Agent Search** (via the **Agent Search on Gemini Enterprise Agent Platform Builder API**) provides a Google-managed search engine over your data stores. In **Agent Studio**, selecting **Agent Search** lets a developer bind a prompt directly to a datastore path with minimal setup.
- **Managed context framework with RAG Engine.** **RAG Engine** connects private enterprise data to LLMs as a managed data framework for context-augmented applications, reducing hallucinations and improving answer accuracy. In **Agent Studio**, developers select **RAG Engine**, pick a corpus, and tune retrieval parameters such as **Top-K Similarity** (defaulting to `20`).
- **Mix-and-match RAG component APIs.** Teams needing granular control over the RAG lifecycle can assemble individual services: the **Grounding generation API** (linking models to retrieval providers), the **Document layout parser** (combining Document AI and Gemini for document understanding), **Gemini Enterprise Agent Platform Vector Search** (auto-tuned vector database storage and similarity search), and the **Check grounding API** (comparing generated RAG output against retrieved facts before returning answers to end users).

### Custom multi-agent orchestration with ADK

When a workflow requires tool calls, delegation, or deterministic business rules rather than a single prompt, developers use the **Agent Development Kit (ADK)**. ADK is an open-source, modular, model-agnostic framework available in **Python**, **TypeScript**, **Go**, and **Java** that makes building complex AI agents feel like standard software development.

Key ADK capabilities include:

- **Flexible orchestration.** Combine predictable pipelines built with **workflow agents** alongside **dynamic routing** coordinated by the agent for adaptive behavior.
- **Native multi-agent architectures.** Compose teams of specialized agents that collaborate and delegate subtasks.
- **Tool ecosystem and evaluation.** Integrate third-party applications and custom code, and test agent execution trajectories with built-in and partner evaluation tools before deploying locally or globally on **Agent Runtime**, **Cloud Run**, or **Google Kubernetes Engine**.

### Deploying, scaling and governing on Agent Runtime

Once built, agents need managed execution, session state, memory, and enterprise security. **Agent Runtime** (formerly named `ReasoningEngine` in legacy APIs and exposed in Agent Platform SDK v2.0.1 under `google-cloud-agentplatform` via `client.runtimes`, `client.sessions`, `client.sandboxes`, and `client.memory_banks`) provides a fully managed, opinionated runtime that abstracts underlying infrastructure.

Developers can deploy any containerized agent conforming to the runtime contract (from an Artifact Registry image, a Dockerfile, or build-time dependency scripts), with three documented framework support levels:

| Framework support level | Supported tools and frameworks | Deployment path |
|---|---|---|
| **Full integration** | **Agent Development Kit (ADK)** | Native integration across ADK, Agent Runtime, and Google Cloud via `adk` (Python) and `adkgo` (Go) CLIs |
| **Agent Platform SDK integration** | **LangChain**, **LangGraph**, **AG2**, **LlamaIndex** | Managed framework templates in the Agent Platform SDK and documentation |
| **Custom template** | **CrewAI** and custom frameworks | Adapt a custom container template to meet the Agent Runtime contract |

Agent Runtime supports **VPC-SC** compliance, **IAM** authentication, function calling, and the **Agent2Agent (A2A)** open protocol (preview) so agents built across different frameworks can interoperate. For production delivery, the unified **Agents CLI** provides prebuilt ReAct, RAG, and multi-agent templates, an interactive playground, automated **Terraform** infrastructure, **Cloud Build** CI/CD pipelines, and built-in **Cloud Trace** and **Cloud Logging** observability. Alongside **Agent Runtime**, the broader platform adds **Agent Platform Sessions**, **Agent Platform Memory Bank**, **Skill Registry**, **Agent Garden**, **Managed Agents API**, and **Agent Gateway** to manage state, reusable skills, and traffic governance at scale.

## How it works in practice

The platform architect maps the two insurance engineering projects onto Agent Platform's build and runtime stack:

```text
INSURANCE CUSTOM AI BUILD ARCHITECTURE

Project A: Claims-Triage Assistant (Rapid Prompt + Verified RAG)
  1. Model selection: vet Gemini 3.7 Flash in Model Garden under org policy.
  2. Prototyping: refine system instructions and side-by-side variants in Agent Studio.
  3. Grounding: ingest policy manuals with Document layout parser into RAG Engine
     (Top-K Similarity = 20) and verify claims with Check grounding API.

Project B: Multi-Agent Underwriting System (Custom Code + Managed Scale)
  1. Orchestration: write specialized research, DB lookup, and summary agents in ADK (Python).
  2. Data tools: connect AlloyDB/Cloud SQL and Vector Search; enable A2A interoperability.
  3. Deployment: scaffold with Agents CLI (Terraform + Cloud Build CI/CD), deploy to
     Agent Runtime with VPC-SC, IAM, Sessions, Memory Bank, and Cloud Trace telemetry.
```

Both teams work on the same governed platform while using the exact level of abstraction their problem requires: visual prompting and strict RAG verification for claims triage, and full multi-agent software engineering for underwriting.

:::predict The assistant drafts reliable release notes. The team now wants it to open change requests. What must the pilot demonstrate before granting write access?
Test the proposed request against the change schema. Require approval for the specific change, enforce the caller's permissions and verify the resulting ticket. Draft quality cannot establish that a write is authorized.
:::

```oca-lab
{
  "id": "gail-2.4-review",
  "type": "branch",
  "title": "Submit a change request",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The reviewer approved a staging change. The draft now names production. How should the agent respond?",
      "choices": [
        {
          "label": "Reuse the earlier approval.",
          "verdict": "avoid",
          "outcome": "The write exceeds the approved scope.",
          "explain": "The target is part of the decision."
        },
        {
          "label": "Pause and request approval for the new target.",
          "verdict": "best",
          "outcome": "Production stays unchanged.",
          "explain": "The original decision covered only staging.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "An approved submission times out after transmission. What comes next?",
      "choices": [
        {
          "label": "Look up the request by its unique reference.",
          "verdict": "best",
          "outcome": "The agent can detect a ticket already created.",
          "explain": "A timeout leaves the write outcome uncertain."
        },
        {
          "label": "Submit again with a fresh reference.",
          "verdict": "avoid",
          "outcome": "Two tickets may exist for one change.",
          "explain": "A new reference makes duplicate detection harder."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using raw model prompts when strict fact verification is required.** For high-stakes claims or policy answers, pair **RAG Engine** or **Agent Search** with the **Check grounding API** so statements are checked against retrieved chunks before users see them.
- **Rebuilding agent infrastructure from scratch on raw VMs.** **Agent Runtime** handles scaling, container builds, **VPC-SC**, **IAM**, sessions, and memory banks out of the box, letting engineers focus on agent logic.
- **Assuming ADK locks teams into one programming language or framework.** ADK supports Python, TypeScript, Go, and Java, while **Agent Runtime** also offers managed SDK templates for LangChain, LangGraph, AG2, and LlamaIndex plus custom containers for CrewAI or proprietary frameworks.
- **Skipping prompt tests.** Compare responses in Agent Studio with the same input and grounding source. Check whether safety filters block valid claims before building the full workflow.
- **Overlooking production lifecycle tooling.** Deploying an agent is only step one; use the **Agents CLI** with Terraform, Cloud Build, Cloud Trace, and Agent Platform observability traces to keep production agents testable and auditable.
:::

:::exam-lens Exam focus
- Know the distinct role of each **Agent Platform** building tool: **Model Garden** (model discovery, scanning, org policies), **Agent Studio** (model comparison, prompt refinement, grounding toggles), **Agent Search** (managed RAG search), **RAG Engine** (managed context framework with corpora and Top-K Similarity), **ADK** (multi-language open-source multi-agent framework), and **Agent Runtime** (managed containerized execution).
- Understand the mix-and-match RAG component APIs: **Grounding generation API**, **Document layout parser**, **Vector Search**, and **Check grounding API**.
- Recognize **Agent Runtime** framework support levels (**Full integration** for ADK, **SDK integration** for LangChain/LangGraph/AG2/LlamaIndex, **Custom template** for CrewAI/custom), **A2A** interoperability, and **Agents CLI** production automation (Terraform, Cloud Build, Cloud Trace).
- Connect business requirements to build choices: choose **Agent Studio** and **Agent Search** or **RAG Engine** for faster low-code grounding, and **ADK** plus **Agent Runtime** for custom multi-agent workflows.
:::

## Summary

- **Gemini Enterprise Agent Platform** provides an end-to-end developer stack spanning **Model Garden**, **Agent Studio**, RAG and search services, **ADK**, and **Agent Runtime**.
- **Model Garden** centralizes Google, partner, and open models with security scanning and organization policies, while **Agent Studio** accelerates visual prompt design and side-by-side testing.
- Teams choose between prebuilt **Agent Search**, **RAG Engine**, or composable APIs (**Grounding generation API**, **Document layout parser**, **Vector Search**, **Check grounding API**) based on how much RAG customization they need.
- **Agent Development Kit (ADK)** brings software engineering practices to multi-agent workflows across Python, TypeScript, Go, and Java.
- **Agent Runtime** and the **Agents CLI** deploy, secure (**VPC-SC**, **IAM**), connect (**A2A**), and monitor containerized agents in production without infrastructure boilerplate.
