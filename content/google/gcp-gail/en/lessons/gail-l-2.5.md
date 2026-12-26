---
id: gail-l-2.5
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-2.5]
lang: en
title: "Agent tooling: connecting agents to tools, APIs, and memory"
summary: "How AI agents use function calling, Agent Garden samples, Memory Bank, prebuilt Google Cloud APIs, and Agent Studio versus Google AI Studio."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
    title: "Agents overview"
    checked: 2026-12-13
    expect: ["Agent Studio", "Agent Gateway", "Agent Registry"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tools/function-calling
    title: "Introduction to function calling"
    checked: 2026-12-13
    expect: ["Fetching data", "Taking action", "OpenAPI schema format"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/agent-garden
    title: "Agent Garden"
    checked: 2026-12-13
    expect: ["Ready-to-use samples", "private data stores"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/memory-bank
    title: "Agent Platform Memory Bank"
    checked: 2026-12-13
    expect: ["long-term memories", "Memory poisoning"]
  - url: https://docs.cloud.google.com/document-ai/docs/overview
    title: "Document AI overview"
    checked: 2026-12-13
    expect: ["unstructured data from documents", "Form Parser"]
  - url: https://docs.cloud.google.com/speech-to-text/docs
    title: "Cloud Speech-to-Text documentation"
    checked: 2026-12-13
    expect: ["Google speech recognition", "text transcription"]
  - url: https://docs.cloud.google.com/natural-language/docs
    title: "Cloud Natural Language documentation"
    checked: 2026-12-13
    expect: ["sentiment analysis", "entity analysis"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/migrate/migrate-google-ai
    title: "Migrate from Google AI Studio to Gemini Enterprise Agent Platform"
    checked: 2026-12-13
    expect: ["Google AI Studio", "Provisioned Throughput"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company is reviewing its quarterly AI budget after two teams built competing claims prototypes. One team used Google AI Studio with a personal API key and asked the model to guess policy limits from memory. The second team built an agent on Gemini Enterprise Agent Platform that reads uploaded accident photos, transcribes recorded adjuster calls, parses PDF repair estimates, queries a claims database, and remembers each policyholder's contact preferences across return visits. Security leaders ask how the second team prevented the agent from making unapproved payouts, and finance leaders ask why the company should move prototypes from Google AI Studio to Agent Studio on Gemini Enterprise Agent Platform before launching to customers.
:::

## What you need to know

### How agents use function calling and data stores

A standalone language model only produces text from the prompt and its training data. On Gemini Enterprise Agent Platform, AI agents use reasoning and external tools to automate workflows, discover information across systems, and take governed actions. Two core mechanisms connect an agent to outside systems: function calling and Model Context Protocol (MCP) servers.

Function calling, also known as tool use, gives the model structured definitions of external tools formatted according to the OpenAPI schema format. When a user sends a prompt, the model decides whether an external tool is needed. Instead of executing code directly, the model returns structured data naming the function and its argument values. Your application or agent runtime executes the function, sends the result back to the model in a `functionResponse` message, and lets the model complete its answer. Function calling supports two main business patterns:

- **Fetching data.** Retrieving up-to-date facts such as currency conversion, weather, knowledge base passages, or natural language queries converted into SQL queries for BigQuery.
- **Taking action.** Performing operations such as submitting forms, assigning support tickets, updating application state, or handing off a conversation.

You can also connect agents to external APIs, private data stores, and database toolboxes through Agent Garden and MCP servers. Because enterprise agents must respect access controls, Gemini Enterprise Agent Platform pairs tool use with **Agent Identity**, **Agent Registry**, and **Agent Gateway**. Agent Registry serves as a centralized, queryable store for your own, Google, and third-party agents and MCP servers, including MCP tool names and managed OAuth 2.0 connections. Agent Identity assigns each deployed agent a unique SPIFFE-formatted ID so administrators can grant IAM permissions directly to Cloud Storage buckets or BigQuery datasets. Agent Gateway intercepts every outbound tool or agent call at runtime to enforce access policies and apply Model Armor inspection.

### Prebuilt agent samples in Agent Garden

Teams do not need to build every agent workflow from scratch. **Agent Garden** is a curated library within Gemini Enterprise Agent Platform that provides ready-to-use, prebuilt agent samples for common AI patterns such as Retrieval-Augmented Generation (RAG), customer support, and research synthesis. Each sample includes pre-configured logic built to integrate with RAG Engine on Gemini Enterprise Agent Platform, Vector Search on Gemini Enterprise Agent Platform, and Gemini models, plus GitHub source code when developers want deep customization.

From the Agent Platform console, teams select a sample, set the project, region, and model, and choose one of three deployment options:

- **Deploy with Agents CLI.** The fastest path into an Agent Runtime instance for learners, prototyping, and rapid testing.
- **Deploy E2E implementation with Application Design Center.** A low-code visual configuration path using templates such as Agent Platform with governance, suited for full-scale production with FinOps cost tracking, version control, compliance, and CI/CD pipelines.
- **Deploy and register to Gemini Enterprise with Agents CLI.** Deploys the agent to Agent Runtime and registers it in Gemini Enterprise so corporate users can discover and invoke it under central governance.

After deployment, teams can test the agent in a chat interface, toggle the debug panel to inspect reasoning and tool calls, and use the Tools menu to connect private data stores or external APIs.

### Short-term sessions versus Agent Platform Memory Bank

Business agents often fail when they treat every conversation as brand new or try to cram years of customer history into one prompt. Gemini Enterprise Agent Platform separates short-term and long-term state into two complementary services:

- **Agent Platform Sessions.** Maintains the chronological history of user messages, agent replies, and tool actions (`SessionEvents`) within a single conversation, scoped to a user ID.
- **Agent Platform Memory Bank.** Dynamically extracts, consolidates, and stores long-term memories across multiple sessions so the agent recalls user preferences, past tickets, and evolving facts without bloating the context window.

Unlike RAG over a static document repository, Memory Bank evolves continuously as new conversations arrive. It supports similarity search scoped to a specific identity, customizable extraction rules, automatic time-to-live (TTL) expiration, and IAM conditions. Because stored memories persist across sessions, teams must guard against **memory poisoning**, where false or malicious information saved in memory misleads future sessions. Recommended defenses include Model Armor inspection, red teaming, sandbox execution for critical actions, Customer-Managed Encryption Keys (CMEK), regional deployment for data residency, and VPC Service Controls.

### Prebuilt Google Cloud AI services and data APIs

Agents frequently pair Gemini reasoning with specialized Google Cloud services and prebuilt AI APIs. Rather than prompting a general model to transcribe long recordings or parse complex tax forms by hand, an agent calls purpose-built APIs and stores artifacts in managed data services:

- **Cloud Storage and databases.** Agents store raw audio, PDFs, and artifacts in Cloud Storage buckets and query structured operational data or BigQuery datasets through IAM-scoped permissions and database toolboxes.
- **Cloud Speech-to-Text.** Integrates Google speech recognition into applications so an agent can send streaming, short, or long audio and receive accurate text transcription.
- **Document AI.** Transforms unstructured data from documents into structured fields, tables, and key-value pairs suitable for a database. Teams select processors such as Enterprise Document OCR, Form Parser for structured forms, Gemini layout parser for context-aware chunks, or custom extractors, classifiers, and splitters, integrating outputs with Cloud Storage, BigQuery, and Agent Search.
- **Cloud Natural Language API.** Provides prebuilt natural language understanding for sentiment analysis, entity analysis, entity sentiment analysis, content classification, and syntax analysis.

### Choosing between Google AI Studio and Agent Studio

Leaders often ask when a team should stay in Google AI Studio and when it should move to Agent Studio on Gemini Enterprise Agent Platform. Google AI Studio is a browser interface for the Gemini API (`generativelanguage.googleapis.com`) using a personal Google Account and API key authentication. It works well for early individual experiments, but it lacks enterprise Service Level Agreements (SLAs), compliance certifications, dedicated capacity, and MLOps tooling. Furthermore, on the free tier of the Gemini API, prompts and responses may be used to improve Google products.

| Dimension | Google AI Studio (Gemini API) | Agent Studio on Gemini Enterprise Agent Platform |
|---|---|---|
| Endpoint and sign up | `generativelanguage.googleapis.com` with a Google Account | `aiplatform.googleapis.com` with a Google Cloud billing account |
| Authentication and security | API key or OAuth | IAM service accounts, OAuth, and Virtual Private Cloud |
| Compliance and SLAs | No SLA; no HIPAA or SOC2 compliance certifications | 24/7 enterprise support, SLAs, HIPAA, SOC2, data residency, CMEK |
| Model and capacity access | Google models on a global endpoint | Google and third-party models in Model Garden; Provisioned Throughput |
| Data privacy guarantee | Free tier data may improve Google products (paid tier does not) | Prompts, responses, and data never used to improve Google products |
| Lifecycle and MLOps | Standard feature set; no MLOps suite | Full MLOps: model tuning, evaluation, Model Monitoring, Model Registry |

When moving from Google AI Studio to Agent Studio, teams enable the required Google Cloud APIs (including Gemini Enterprise Agent Platform API, Cloud Storage API, Cloud Logging API, Cloud Monitoring API, and Cloud Trace API), convert downloaded prompt files to JSON for import, upload tuning datasets to Cloud Storage, retrain any custom models on Agent Platform, and delete unused API keys.

## How it works in practice

The claims team maps each incoming customer request through a governed tool pipeline on Gemini Enterprise Agent Platform before any database write executes:

```text
1. Intake (Cloud Storage + Cloud Speech-to-Text + Document AI)
   * Policyholder uploads repair invoice PDF and recorded call audio to Cloud Storage.
   * Agent calls Document AI Form Parser -> extracts line items, vendor, and total.
   * Agent calls Cloud Speech-to-Text -> transcribes audio call to text.
   * Agent calls Cloud Natural Language API -> scores sentiment and detects entities.

2. Context and Memory (Memory Bank + BigQuery via Function Calling)
   * Agent calls Memory Bank RetrieveMemories (scoped to policyholder user ID).
   * Model selects get_policy_coverage(policy_id="POL-4419") using OpenAPI schema.
   * Agent Gateway verifies SPIFFE Agent Identity and Model Armor policy.
   * Runtime queries BigQuery claims table and returns coverage limits in functionResponse.

3. Governed Action (Human Confirmation + Memory Update)
   * Proposed action updates claim status in database -> requires user or adjuster confirmation.
   * After approval, Memory Bank GenerateMemories records preferred contact channel for future sessions.
```

This workflow keeps sensitive customer files inside a governed Google Cloud perimeter, routes every external call through Agent Gateway, and separates read lookups from state-changing actions.

:::predict A returning caller remembers a claim from last month. The agent's notes say it was open, but the claims API reports it closed. Which information belongs in the reply?
After confirming access and claim identity, use the current system record. Treat memory as context for the conversation. Escalate conflicting records if the service cannot establish which claim was retrieved.
:::

:::warning Common pitfalls
- **Giving an agent too many active tools at once.** Supplying too many overlapping functions can increase the risk of incorrect or suboptimal tool selection. Keep only relevant tools active and aim for a suggested maximum of around 10 to 20; this is guidance, not a minimum or hard cap. If the catalog is larger, select tools dynamically by conversation context.
- **Executing high-impact writes without validation.** Allowing function calling to update a database or submit an order without user confirmation risks costly mistakes when model arguments are wrong.
- **Writing vague function and parameter descriptions.** Models rely on schema names, descriptions, and strong parameter types (such as enums and integers) to pick the right tool and supply valid inputs.
- **Leaving production apps on Google AI Studio free tier.** Running regulated or customer-facing workloads on personal API keys sacrifices SLAs, HIPAA and SOC2 compliance, VPC controls, and enterprise data privacy commitments.
- **Skipping Memory Bank governance controls.** Persisting cross-session facts without regional isolation, TTL limits, and Model Armor checks exposes future sessions to memory poisoning and compliance violations.
:::

:::exam-lens Exam focus
- Know that function calling bridges models to external systems for fetching data and taking action, while Agent Registry and Agent Gateway govern MCP servers and tool traffic.
- Recognize Agent Garden as the source of prebuilt agent samples (with RAG, database toolboxes, and Application Design Center enterprise deployment options).
- Distinguish Agent Platform Sessions (single-conversation event history) from Agent Platform Memory Bank (cross-session long-term personalization).
- Match Google Cloud prebuilt APIs to agent tasks: Cloud Speech-to-Text for audio transcription, Document AI for turning unstructured documents into structured data, and Cloud Natural Language API for sentiment and entity analysis.
- Identify when to migrate from Google AI Studio to Agent Studio on Gemini Enterprise Agent Platform: enterprise SLAs, IAM, compliance (HIPAA, SOC2), Model Garden breadth, Provisioned Throughput, and full MLOps.
:::

## Summary

- Agents interact with external environments through OpenAPI-defined function calling, MCP servers, and private data stores governed by Agent Identity, Agent Registry, and Agent Gateway.
- Agent Garden speeds delivery with ready-to-use samples and supports rapid CLI prototyping or governed enterprise rollouts via Application Design Center.
- Agent Platform Sessions track current conversation history, while Agent Platform Memory Bank extracts and consolidates cross-session user facts with IAM and Model Armor protections.
- Prebuilt services such as Cloud Storage, BigQuery, Cloud Speech-to-Text, Document AI, and Cloud Natural Language API give agents specialized capabilities without custom ML training.
- Google AI Studio fits early individual prototyping, whereas Agent Studio on Gemini Enterprise Agent Platform provides enterprise security, SLAs, compliance, dedicated capacity, and MLOps.
