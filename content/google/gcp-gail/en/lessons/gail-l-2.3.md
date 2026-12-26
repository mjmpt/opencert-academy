---
id: gail-l-2.3
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-2.3]
lang: en
title: "Transforming customer experience with Agent Search, Google Search grounding and Gemini for CX"
summary: "How Agent Search, Grounding with Google Search and Gemini for customer experience products power storefront discovery, conversational support and agent coaching."
origin: ai-draft
sources:
  - url: https://cloud.google.com/gemini/customer-experience
    title: "Gemini for customer experience"
    checked: 2026-12-13
    expect: ["Customer Experience Agent Studio", "AI Commerce Search", "Customer Experience Insights"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
    title: "Grounding with Agent Search"
    checked: 2026-12-13
    expect: ["Grounding with Agent Search", "Grounding metadata", "Grounding chunks"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
    title: "Grounding with Google Search"
    checked: 2026-12-13
    expect: ["Grounding with Google Search", "Google Search Suggestions", "Inline citations"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
    title: "Content generation parameters"
    checked: 2026-12-13
    expect: ["custom values for token sampling parameters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An omnichannel retailer faces two customer complaints after a busy holiday quarter. Online shoppers complain that the website search bar returns irrelevant keyword matches and cannot answer multi-part product questions, while phone and chat customers wait too long on hold and repeat their order history every time they transfer to a live representative. Contact center supervisors also spend weeks manually sampling call transcripts to figure out why refunds spiked in one region. As the customer experience lead, you need to combine Google Cloud's grounding services and **Gemini for customer experience** tools to modernize storefront discovery, automate 24/7 support, coach human representatives, and surface live service insights.
:::

## What you need to know

### Grounding customer-facing answers with Agent Search

When customers ask questions on a website or mobile app, ungrounded language models risk inventing product policies or outdated warranty terms. **Grounding with Agent Search** connects supported Gemini models directly to your own website pages or unstructured documents (such as PDF, HTML, and TXT files stored in Cloud Storage) to implement retrieval-augmented generation (RAG).

Key implementation facts for **Grounding with Agent Search**:

- **Data sources and setup.** Administrators enable **AI Applications** in the Google Cloud console (available in `global`, `eu`, and `us` locations) and create data stores from website URL patterns (with include/exclude rules and optional Advanced website indexing) or Cloud Storage document folders with configurable synchronization frequency and document parsing.
- **Scale and combination.** A request supports up to **10 Agent Search data sources** and can be combined with **Grounding with Google Search**. Access is controlled with IAM permissions (`discoveryengine.servingConfigs.search` via `Discovery Engine Viewer` or `Discovery Engine Editor` roles).
- **Verifiable citations.** Successful grounded responses return `groundingMetadata` containing `retrievalQueries`, `groundingChunks` (retrieved URIs and titles), and `groundingSupport` (mapping generated text segments to specific chunk indices) so your storefront or support widget can display inline citations. Note that low source relevance or incomplete answers can cause metadata to be omitted, and confidence scores in grounding support are not available for Gemini 2.5 and later.

### Grounding with Google Search for world knowledge and fresh web facts

While **Agent Search** anchors answers in your proprietary catalog and help center, **Grounding with Google Search** connects Gemini models to publicly available web data, world knowledge, and real-time internet information. It also includes **Grounding with Google Image Search** (in Preview) to supply visual context for image generation models.

Deploying **Grounding with Google Search** in customer-facing apps carries specific operational and compliance rules:

- **Search Suggestions display requirements.** When an API response includes **Google Search Suggestions** (previously called Search Entry Points), production applications must display the provided Search Suggestion chips unless an exemption applies under the Service Specific Terms and Pricing conditions. The chips must render using the provided HTML and CSS (`renderedContent`), match the width of the grounded response, adapt cleanly to light and dark modes, and take users directly to the Search results page on tap without intermediate screens or competing search results placed alongside them.
- **Configuration and limits.** For models that support custom temperature, Google recommends `1.0` as a starting value for ideal Search grounding results. Check the target model before setting this parameter. The service has a default limit of **one million Grounding Prompts per day**, supports geographic localization via latitude and longitude (`latLng`), allows excluding specific domains (`exclude_domains`), and respects publisher opt-outs via `Google-Extended` in `robots.txt`.
- **Tool combinations and Gemini 3 billing.** The Gemini API does not allow mixing search tools (`googleSearch`) with non-search tools (such as function calling or RAG Engine retrieval) in the same `generateContent` request; multiple tools are supported only when all tools are search tools. On **Gemini 3** models, billing is counted per search query generated by Gemini and sent to Search, meaning one complex customer prompt can trigger multiple billable search queries.

### Gemini for customer experience: commerce, support and coaching

**Gemini for customer experience** (**Gemini for CX**) unifies search, shopping, and post-purchase service on a single platform with native audio models for natural real-time voice across languages and accents, plus open protocols including the **Universal Commerce Protocol (UCP)** and **Agent Payments Protocol (AP2)**. Its core offerings cover the full customer lifecycle:

- **AI Commerce Search.** Replaces basic keyword search bars with commerce-tuned LLMs that understand shopper intent, deliver personalized results and recommendations, and generate AI-powered summaries and multi-turn answers to boost conversion and revenue per visitor.
- **Shopping agent (in preview).** Acts as a dedicated multimodal shopping concierge from product discovery through checkout, checking real-time availability, building complex carts, applying loyalty programs and promotions, and taking consented actions.
- **Customer Experience Agent Studio.** A drag-and-drop canvas that lets employees of all skill levels build, test, and deploy 24/7 multimodal support agents in days with near-zero engineering. These support agents connect directly with the **Shopping agent** so every service interaction retains historical shopping context.
- **Agent Assist.** Gives human customer service representatives in-the-moment coaching, next-best action guidance, and personalized training simulations through **AI Coach** and **AI Trainer**, helping teams resolve issues faster with greater accuracy while reducing burnout and turnover.
- **Customer Experience Insights.** Analyzes customer conversations across operations and uncovers service trends in natural language for real-time quality assurance and better outcomes.
- **Food Ordering agent.** Purpose-built for restaurants to handle multilingual, multimodal ordering across mobile, web, telephony, kiosks, and in-car systems while keeping a consistent brand voice.

| Capability or product | Primary customer touchpoint | Key data or AI mechanism | Main business outcome |
|---|---|---|---|
| **Grounding with Agent Search** | Web help centers, internal/external Q&A apps | RAG over up to 10 website or Cloud Storage document data stores | Factual, cited answers from proprietary content |
| **Grounding with Google Search** | Open-world queries, current events, visual context | Public Google Web and Image Search with Search Suggestions | Up-to-date world knowledge with inline citations |
| **AI Commerce Search** & **Shopping agent** | Digital storefront discovery and checkout | Commerce-tuned LLMs, multimodal reasoning, UCP and AP2 | Higher conversion, cart completion, revenue per visitor |
| **Customer Experience Agent Studio** | 24/7 voice and chat customer support | Drag-and-drop workflow canvas, native real-time audio, shared Shopping agent context | Faster self-service resolution without repeating history |
| **Agent Assist** & **Customer Experience Insights** | Live contact center reps and service QA | Real-time AI Coach, AI Trainer simulations, natural-language trend analysis | Faster handle times, reduced rep burnout, data-driven QA |

## How it works in practice

The retail CX team designs a connected rollout across storefront search, self-service support, and live contact center operations:

```text
OMNICHANNEL RETAIL CX ARCHITECTURE

1. Storefront Discovery & Checkout
   * AI Commerce Search replaces the keyword search bar for catalog intent.
   * Shopping agent (preview) guides multi-item cart assembly and loyalty promos.
   * Help and warranty Q&A widget uses Grounding with Agent Search (policy PDFs + site URLs)
     and displays inline citations from groundingMetadata.

2. 24/7 Self-Service Support
   * Customer Experience Agent Studio deploys voice and chat support flows.
   * Support agents read historical context directly from the Shopping agent.

3. Live Representatives & Quality Assurance
   * Complex escalations hand off to reps using Agent Assist (AI Coach + AI Trainer).
   * Customer Experience Insights monitors all transcripts to flag regional refund spikes.
```

By pairing **Agent Search** grounding on policies with **AI Commerce Search**, **Customer Experience Agent Studio**, **Agent Assist**, and **Customer Experience Insights**, the retailer solves storefront search misses, eliminates repetitive handoffs, and gives supervisors real-time visibility into refund trends.

:::predict A customer asks about today's store hours and the status of a private refund. Can a public web search ground the entire reply?
Check a current public source for store hours. For the refund, verify identity and consult the authorized order service. If that service is unavailable, state that the status is unknown.
:::

:::warning Common pitfalls
- **Combining Google Search grounding with function calling in one API call.** The Gemini API rejects requests that mix `googleSearch` with non-search tools like function calling or RAG Engine in the same `generateContent` call; keep non-search tools in separate requests or orchestration steps.
- **Stripping Search Suggestions from grounded responses.** When Grounding with Google Search returns Search Suggestions, failing to display the chips as specified (unmodified styling, matching width, direct tap to the Search results page) violates display requirements unless you qualify for an exemption.
- **Leaving customer-facing temperature at low defaults for Google Search grounding.** For models that support custom temperature, Google recommends `1.0` for Grounding with Google Search rather than overly restrictive settings. Check the target model before changing this parameter.
- **Treating storefront search and policy Q&A as disconnected silos.** When **Customer Experience Agent Studio** connects directly to the **Shopping agent** and grounded policy data stores, customers do not have to repeat their cart or order context during support.
- **Ignoring per-query billing on Gemini 3 Search grounding.** One complex prompt can cause Gemini 3 to issue multiple billable Google Search queries, so monitor prompt design and query fan-out under high traffic.
:::

:::exam-lens Exam focus
- Know when to choose **Grounding with Agent Search** (up to 10 proprietary website or Cloud Storage document data stores, IAM-controlled, inline citations) versus **Grounding with Google Search** (public web knowledge, up to 1 million prompts/day, Search Suggestions display rules, and a `1.0` temperature recommendation for models that support custom temperature).
- Know the **Gemini API** restriction against combining `googleSearch` with non-search tools in a single `generateContent` call, and how **Gemini 3** bills per generated search query.
- Identify the **Gemini for customer experience** (**Gemini for CX**) products described in Google Cloud documentation: **AI Commerce Search**, **Shopping agent**, **Customer Experience Agent Studio**, **Agent Assist** (**AI Coach** and **AI Trainer**), **Customer Experience Insights**, and **Food Ordering agent**.
- Understand how connecting **Customer Experience Agent Studio** with the **Shopping agent** preserves customer history across discovery and support.
:::

## Summary

- **Grounding with Agent Search** anchors Gemini answers in up to 10 enterprise website or document data stores with verifiable inline citations and IAM access control.
- **Grounding with Google Search** brings live public web and image context to models, governed by Search Suggestions display rules, daily prompt limits, and single-type tool constraints.
- **AI Commerce Search** and the **Shopping agent** improve storefront product discovery, cart building, and checkout conversion.
- **Customer Experience Agent Studio** enables rapid deployment of 24/7 voice and chat support agents that share historical context with shopping workflows.
- **Agent Assist** coaches live representatives with **AI Coach** and **AI Trainer**, while **Customer Experience Insights** turns customer conversations into real-time service analytics.
