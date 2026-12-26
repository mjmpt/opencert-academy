---
id: gail-l-2.2
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-2.2]
lang: en
title: "Generative AI for everyday work: Gemini Enterprise, Gemini Notebook for business and Workspace"
summary: "How consumer Gemini, Gemini Enterprise editions, Agent Gallery, Gemini Notebook for business, Gemini for Google Workspace and Gemini for Google Cloud fit different buyers."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini/enterprise/docs
    title: "What is Gemini Enterprise?"
    checked: 2026-12-06
    expect: ["multimodal search interface", "prebuilt connectors"]
  - url: https://docs.cloud.google.com/gemini/enterprise/docs/editions
    title: "Compare editions of Gemini Enterprise"
    checked: 2026-12-06
    expect: ["Consumer Gemini", "Workforce Identity Federation"]
  - url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
    title: "Gemini Notebook for business, Gemini Enterprise, or both?"
    checked: 2026-12-06
    expect: ["Gemini Notebook for business", "Enterprise-wide search"]
  - url: https://docs.cloud.google.com/gemini/enterprise/docs/agent-gallery
    title: "Browse agents with Agent Gallery"
    checked: 2026-12-06
    expect: ["Agent Gallery", "Workflow Builder"]
  - url: https://docs.cloud.google.com/gemini/docs/overview
    title: "Google Cloud with Gemini overview"
    checked: 2026-12-06
    expect: ["Gemini Cloud Assist", "Gemini Code Assist", "Gemini in BigQuery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-sized retail group just completed an internal survey and found employees pasting vendor contracts into the free public consumer Gemini website while engineers ask for AI help inside BigQuery and their code editor. Meanwhile, the merchandising team wants one assistant that searches SharePoint, Jira Cloud, and ServiceNow without exposing executive folders to store managers, and the legal research group wants an isolated workspace where answers come strictly from thirty approved compliance PDFs. During a Monday procurement review, IT leadership asks for a clear map showing how consumer Gemini, Gemini Enterprise, Gemini Notebook for business, Gemini for Google Workspace, and Gemini for Google Cloud differ and who should buy each one.
:::

## What you need to know

### Consumer Gemini versus Gemini Enterprise

The public consumer Gemini web application (`gemini.google.com`) and **Gemini Enterprise** serve fundamentally different buyers:

- **Consumer Gemini (`gemini.google.com`)** targets individual consumer Google Accounts (`@gmail.com`). It is governed by consumer terms of service (where interactions may be reviewed and used to improve Google products and models depending on account settings), grounds primarily on Google Search and personal consumer extensions, and offers no VPC perimeter, Customer-Managed Encryption Keys (CMEK), audit logging, or organizational policy controls. Support comes from the consumer Gemini Apps Help Center rather than Google Cloud SLAs.
- **Gemini Enterprise** is an intranet search, AI assistant, and agentic platform built for organizations. Customer prompts, responses, and enterprise data are not used to train foundation models and are governed by Google Cloud enterprise privacy terms. Identity and access are managed by administrators via **IAM**, **Workforce Identity Federation (SSO)**, and source-system access control lists (ACLs). Security and compliance options include **VPC Service Controls**, **CMEK**, **data residency** (`us`, `eu`, or `global`), **Access Transparency**, and **Cloud Audit Logs**, backed by Google Cloud SLAs and Cloud Customer Care.

### Core building blocks and Agent Gallery in Gemini Enterprise

Gemini Enterprise connects Google and third-party SaaS data sources such as **Confluence**, **Jira Cloud**, **Microsoft SharePoint**, and **ServiceNow** into a single, permissions-aware multimodal search and action experience. Its architecture revolves around key concepts:

- **Data sources, data stores, and apps.** Each connected data source supports entity types (for example, Jira issues, attachments, comments, and worklogs), and Gemini Enterprise creates a separate data store per entity. A **Gemini Enterprise app** connects many-to-many with data stores; connecting multiple data stores to one app enables **blended search**.
- **Assistant, Actions, and Skills.** The in-app **assistant** answers questions grounded in connected data stores with citations, summarizes uploaded PDFs or images, generates images, and builds streamed research reports. **Actions** let Gemini Enterprise modify records directly in connected systems, such as creating Google Calendar events or editing Jira Cloud issues. **Skills** provide reusable instructions and standardized prompts that teams create, save, and share without writing code.
- **Agent Gallery and Workflow Builder.** **Agent Gallery** (opened from **Agents** in the web app) lets employees search, filter, pin, and run agents or invoke them inline with `@agent_name`. Filter chips include **All**, **Pinned**, **Made by Google** (such as **Deep Research**, **Gemini Notebook for business**, and **Co-Scientist**), **From your organization**, **Your agents** (created in **Workflow Builder** as chat agents or multi-step automated workflows), and **Marketplace** (third-party partner agents on Google Cloud Marketplace that users can request from an administrator).

### Gemini Enterprise editions and Gemini Notebook for business

Gemini Enterprise is sold in five editions tailored to organization size, IT setup, and worker role:

- **Gemini Enterprise Business.** A software as a service (SaaS) web app at `business.gemini.google` for 1 to 500 users (25 GiB pooled storage and data indexing per user). Administrators do not need Google Cloud console access, project numbers, or project-level IAM roles.
- **Gemini Enterprise Standard and Plus.** Require 1 or more users (30 GiB pooled per user in Standard; 75 GiB in Plus). Both add Google Cloud console access, creating and publishing **Gemini Notebook for business** notebooks, custom full-code agents, AI developer tools, and the full data connector ecosystem, while **Plus** includes priority access to the latest Gemini models.
- **Gemini Enterprise Pay-as-you-go.** Starts with a 1-seat minimum and bills storage, indexing, and usage via prepaid credits or monthly invoice, supporting full enterprise features without upfront seat pools.
- **Gemini Enterprise Frontline.** Built for organizations with 150 or more Standard or Plus users (2 GiB pooled per user). Frontline users can install shared skills and run administrator-provisioned agents, but cannot create or upload custom skills and do not have access to Made by Google agents.

**Gemini Notebook for business** (included with Standard and Plus, or available standalone) is an AI-powered research and knowledge assistant for curated, hand-selected documents, websites, and sources. Unlike Gemini Enterprise's broad search across all enterprise systems, Notebook strictly confines Q&A to the selected notebook sources, generates one-click artifacts such as FAQs, study guides, and timelines, and transforms written sources into interactive audio podcasts. The two products complement each other: users discover documents across company systems with Gemini Enterprise and add those sources to a curated notebook.

### Gemini for Google Workspace and Gemini for Google Cloud

Alongside consumer Gemini and Gemini Enterprise, Google embeds generative AI directly inside productivity and cloud engineering suites:

- **Google Workspace with Gemini** brings Gemini AI-powered assistance directly into Google Workspace collaboration workflows for everyday productivity.
- **Gemini for Google Cloud** embeds generative AI directly inside Google Cloud tools for builders, operators, and analysts:

- **Gemini Cloud Assist.** Helps design, optimize, operate, and manage security configurations for cloud applications.
- **Gemini Code Assist.** Generates and debugs code, writes unit tests, suggests optimizations, and builds integrations with systems such as Salesforce, MySQL, and Pub/Sub.
- **Gemini in BigQuery.** Supports data preparation and analysis with data canvas, data insights, and SQL or Python code generation.
- **Gemini in Colab Enterprise.** Provides Python code completion and the Help me code tool in managed notebooks.
- **Gemini in Looker and Gemini in Data Studio.** Lets users converse with data, create visualizations and calculated fields, build custom data agents, generate LookML parameters (Looker), or export report visuals to Google Slides (Data Studio).

| Offering | Target buyer and users | Data scope and key capability | Governance and admin model |
|---|---|---|---|
| Consumer Gemini (`gemini.google.com`) | Individual consumers | Google Search and personal consumer extensions | Individual `@gmail.com` account; consumer terms; no CMEK or VPC-SC |
| Gemini Enterprise | Organizations needing intranet search, assistant, and agents | Blended search across Google and third-party SaaS apps, Actions, Agent Gallery, Workflow Builder | SSO, IAM, source ACLs, VPC-SC, CMEK, Cloud Audit Logs (or SaaS admin in Business edition) |
| Gemini Notebook for business | Researchers, project teams, content creators | Q&A, FAQs, timelines, and audio podcasts strictly confined to curated notebook sources | Data under access control; not used for external model training |
| Gemini for Google Cloud | Cloud developers, data engineers, analysts, operations | Embedded assistance inside Cloud console, Code Assist, BigQuery, Colab Enterprise, Looker, Data Studio | Google Cloud project governance and compliance |

## How it works in practice

The procurement team turns the survey findings into a concrete buyer routing sheet so each department gets the right tool without data leaks:

```text
RETAIL GROUP BUYER ROUTING DECISION SHEET

1. Block pasting company contracts into consumer gemini.google.com.
   Reason: Consumer terms lack enterprise ACLs, CMEK, VPC-SC, and non-training guarantees.

2. Merchandising & store operations -> Gemini Enterprise (Plus + Frontline)
   * Merchandising (Plus): connects SharePoint, Jira Cloud, and ServiceNow with ACL enforcement.
   * Store managers (Frontline, 150+ Standard/Plus base): run admin-provisioned agents only.

3. Legal compliance research -> Gemini Notebook for business (included in Plus)
   * Create a curated notebook with the 30 approved compliance PDFs.
   * Answers stay confined to those 30 documents; generate FAQs and timelines in one click.

4. Data & engineering teams -> Gemini for Google Cloud
   * BigQuery analysts use Gemini in BigQuery for SQL and Python data prep.
   * Application developers use Gemini Code Assist and Gemini Cloud Assist.
```

Each buyer gets purpose-built capabilities while staying inside enterprise privacy, identity, and billing boundaries.

:::predict A buyer needs to compare three approved supplier offers. A polished draft includes a price from a previous tender. What should the buyer change first?
Limit the comparison to the three current offers. Ask for the source page for each price, then verify currency, quantity and validity dates before sharing the table.
:::

:::warning Common pitfalls
- **Using consumer Gemini for internal company documents.** Consumer accounts lack enterprise IAM, source ACLs, CMEK, VPC Service Controls, and Google Cloud SLA protections, and interactions may be reviewed under consumer terms.
- **Confusing Gemini Enterprise with Gemini Notebook for business.** Choose Gemini Enterprise when employees do not know where an answer lives across SaaS systems or need agents to take actions; choose Notebook when responses must stay strictly confined to curated sources.
- **Buying Frontline licenses without meeting the prerequisite.** Gemini Enterprise Frontline requires 150 or more users on Standard or Plus editions and restricts users from uploading custom skills or running Made by Google agents.
- **Giving every small business a full cloud admin setup.** Organizations with 1 to 500 users that do not want to manage Google Cloud console projects or project-level IAM can deploy **Gemini Enterprise Business** as a SaaS web app at `business.gemini.google`.
- **Treating Gemini for Google Cloud as an intranet search tool.** Gemini Cloud Assist, Gemini Code Assist, and Gemini in BigQuery accelerate technical cloud workflows rather than replacing enterprise-wide SaaS search and agent galleries.
:::

:::exam-lens Exam focus
- Know the exact differences between **Consumer Gemini (`gemini.google.com`)** and **Gemini Enterprise** across privacy, identity (SSO/ACLs vs `@gmail.com`), security (VPC-SC, CMEK, Audit Logs), grounding, and SLAs.
- Understand **Gemini Enterprise** core concepts (**data stores**, **blended search**, **assistant**, **actions**, **skills**, **Agent Gallery**, **Workflow Builder**) and the five editions (**Business**, **Standard**, **Plus**, **Pay-as-you-go**, **Frontline**).
- Contrast **Gemini Notebook for business** (curated sources, confined Q&A, one-click artifacts, interactive audio) with **Gemini Enterprise** (broad enterprise search and autonomous agent actions) and know how they work together.
- Recognize **Gemini for Google Workspace** and the specific **Gemini for Google Cloud** products (**Gemini Cloud Assist**, **Gemini Code Assist**, **Gemini in BigQuery**, **Gemini in Colab Enterprise**, **Gemini in Looker**, **Gemini in Data Studio**).
:::

## Summary

- **Consumer Gemini** serves individual users with consumer terms, while **Gemini Enterprise** provides permissions-aware search, an AI assistant, actions, and agents backed by Google Cloud security and SLAs.
- **Gemini Enterprise** connects Google and third-party SaaS data (such as Jira Cloud, Confluence, SharePoint, and ServiceNow) through per-entity data stores and supports **blended search**, **Actions**, **Skills**, and **Agent Gallery**.
- Five **Gemini Enterprise** editions (**Business**, **Standard**, **Plus**, **Pay-as-you-go**, and **Frontline**) match company size, governance needs, and worker roles.
- **Gemini Notebook for business** delivers strictly source-confined research, timelines, FAQs, and audio podcasts over hand-picked documents and complements broad discovery in Gemini Enterprise.
- **Gemini for Google Workspace** supports everyday Workspace productivity, while **Gemini for Google Cloud** embeds AI help into Cloud Assist, Code Assist, BigQuery, Colab Enterprise, Looker, and Data Studio.
