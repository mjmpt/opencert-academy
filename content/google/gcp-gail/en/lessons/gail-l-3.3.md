---
id: gail-l-3.3
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-3.3]
lang: en
title: "Grounding model outputs: Google Search, Agent Search and RAG"
summary: "How grounding connects Gemini responses to verifiable enterprise, third-party and world data using Google Search, Agent Search and RAG Engine."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
    title: "Grounding overview"
    checked: 2026-12-06
    expect: ["Reduces model hallucinations", "Anchors model responses", "configurable managed RAG service"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
    title: "Grounding with Google Search"
    checked: 2026-12-06
    expect: ["world knowledge", "Google Search Suggestions"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
    title: "Grounding with Agent Search"
    checked: 2026-12-06
    expect: ["Grounding with Agent Search", "responses include grounding metadata"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
    title: "Ground responses using RAG"
    checked: 2026-12-06
    expect: ["Grounding generation API", "Check grounding API"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail bank runs a pilot FAQ assistant for branch advisors. During a steering meeting, compliance officers flag a major failure: when an advisor asked about a fee change announced three days earlier, the model invented a plausible-sounding waiver policy from its static training data. The pilot also struggled with internal mortgage checklists stored in PDF folders and could not show which document backed any claim. Leadership halts the rollout and asks the AI lead to design a grounding strategy that separates public web facts from internal bank policies and gives auditors clear source links.
:::

## What you need to know

### What grounding is and why it matters

Foundation models generate answers from patterns learned during training, which creates a knowledge cutoff and leaves them blind to private company documents. In generative AI, grounding is the ability to connect model output to verifiable sources of information. Providing access to specific data sources tethers the model response to those facts and lowers the chance of invented content.

On Gemini Enterprise Agent Platform, grounding delivers three practical business benefits:

- **Fewer hallucinations.** Grounding reduces model hallucinations, which happen when a model produces fluent content that is not factual.
- **Anchored answers.** Responses stay tied to your approved data sources instead of generic training patterns.
- **Auditability.** Grounded responses can return grounding support, which includes links and metadata showing which source chunks substantiate specific claims.

When a prompt successfully grounds to an Agent Search data store, the response includes `groundingMetadata`. That metadata contains `groundingChunks` (the retrieved source items) and `groundingSupport` (the response segments paired with chunk indices). Older models also returned confidence scores from 0 to 1 for each claim, though confidence scores are not available for Gemini 2.5 and later. If source relevance is low or information is incomplete, grounding metadata may be omitted and the response will not be grounded.

### First-party enterprise data, third-party data and world data

Choosing the right grounding source starts with classifying where the truth lives for your business use case.

- **First-party enterprise data.** Internal policies, product catalogs, HR handbooks, and customer-facing websites owned by your organization. On Gemini Enterprise Agent Platform, you connect this data through Grounding with Agent Search or Grounding with RAG Engine.
- **Third-party data.** External partner indexes, specialized web indexes, or existing search systems managed outside Google's public search index. Agent Platform supports Grounding with Elasticsearch, Grounding with your search API, Grounding with Parallel web search for an LLM-optimized web index, and Web Grounding for Enterprise, which uses a web index designed for highly regulated industries with compliance controls.
- **World data.** Broad, publicly available information and current events on the open web, or location-aware geographic context. You connect models to world knowledge with Grounding with Google Search and add geospatial context with Grounding with Google Maps.

### Grounding with Google Search

Use Grounding with Google Search when your application needs world knowledge, broad topic coverage, or up-to-date public web information. You can turn it on with a toggle in Agent Studio or attach the Google Search tool in the Gemini API. For ideal results, the documentation recommends a temperature of `1.0`. You can exclude specific domains, and you can customize results for an end user's geographic location using latitude and longitude coordinates.

Three operational and policy rules apply to Google Search grounding:

- **Google Search Suggestions.** When a response includes Search Suggestions, you must display them in production applications unless you meet the omission conditions in the Service Specific Terms and Pricing page. The API returns `webSearchQueries` and compliant HTML and CSS in `renderedContent`. You must display the suggestion unchanged, keep it visible alongside the grounded answer, and send users directly to the Search results page on tap without extra interstitial screens.
- **Publisher controls and quotas.** Grounding with Google Search does not use web pages that disallow `Google-Extended` in `robots.txt`. The service also has a limit of one million Grounding Prompts per day unless you contact Google Cloud support for more.
- **Tool combinations and billing.** In the Gemini API, you cannot combine search tools such as `googleSearch` with non-search tools such as function calling or the RAG Engine retrieval tool in the same `generateContent` request. On Gemini 3 models, billing occurs for each search query generated by Gemini and sent to Search, and a single complex prompt can trigger multiple search queries.

### Agent Search, RAG Engine and component RAG APIs

For private company content, the recommended practice is retrieval-augmented generation (RAG). A RAG workflow searches an index embedded with the semantic meaning of your source text, retrieves the top matching passages, and feeds them to the model before generation.

Google Cloud offers two managed RAG paths plus modular building blocks:

- **Grounding with Agent Search.** Uses a Google-managed search engine created in AI Applications. You build data stores from website URL patterns (with optional inclusion and exclusion rules) or unstructured documents in Cloud Storage such as PDF, HTML, and TXT files, with configurable synchronization frequency and parsing options. Grounding supports up to 10 Agent Search data sources in a request and can be combined with Grounding with Google Search. Access requires the `discoveryengine.servingConfigs.search` permission, provided by Discovery Engine Viewer or Editor IAM roles.
- **Grounding with RAG Engine.** A configurable, managed RAG service on Gemini Enterprise Agent Platform for teams that want direct control over corpora and retrieval settings. In Agent Studio, you select your corpus and set Top-K Similarity, which defaults to 20.
- **Mix-and-match RAG APIs.** Using the Agent Search Builder API, teams can assemble custom RAG pipelines from individual components: the Grounding generation API to link retrieval and generation, the Document layout parser combining Document AI and Gemini for complex documents, Gemini Enterprise Agent Platform Vector Search for high-performance vector storage, and the Check grounding API, which compares RAG output against retrieved facts to verify that statements are grounded before returning the answer to a user.

| Grounding option | Data source | Management model | Best business fit |
|---|---|---|---|
| Grounding with Google Search | Public web data and world knowledge | Google-managed web index | Market news, public facts, current events |
| Grounding with Agent Search | Company websites and Cloud Storage documents | Google-managed search engine and data stores | Internal policies, customer support FAQs, product manuals |
| Grounding with RAG Engine | Custom corpora with tunable retrieval | Configurable managed RAG service | Teams tuning chunking and Top-K Similarity |
| Web Grounding for Enterprise | Regulated web index | Compliance-oriented web grounding | Highly regulated industries needing public web checks |
| Elasticsearch or search API | Existing third-party or enterprise indexes | Customer-managed or partner index | Organizations reusing established search infrastructure |

## How it works in practice

The retail bank designs a routing plan for its advisor assistant. Before sending any query to Gemini, the application classifies the question type so each prompt hits the right grounding source and meets audit rules.

```text
Advisor query routing and verification trace

1. Internal policy question: "What is the current wire fee waiver rule for Premier accounts?"
   -> Source: Grounding with Agent Search (data store: bank-retail-policies-prod)
   -> Check: Confirm groundingMetadata returns groundingChunks and groundingSupport
   -> Output: Answer cites Policy PDF section 4.2 with clickable source link

2. Public market question: "Did the central bank change benchmark rates this week?"
   -> Source: Grounding with Google Search (temperature = 1.0, exclude_domains = [])
   -> Check: Render Search Suggestions from renderedContent unchanged beside answer
   -> Output: Current rate decision with inline web links and Search Suggestion chip

3. High-risk compliance draft: "Summarize our new fee schedule for the client letter."
   -> Source: RAG Engine corpus (Top-K Similarity = 20) + Check grounding API
   -> Check: Verify every generated claim against retrieved policy chunks
   -> Output: Release draft to advisor only after Check grounding confirms support
```

For questions that span internal rules and external news, the bank uses Grounding with Agent Search alongside Grounding with Google Search, while keeping function calling in a separate tool step because the Gemini API does not mix `googleSearch` with non-search tools in one request.

:::predict A branch adviser needs a published benchmark rate and a confidential internal discount rule. Where should each part of the answer come from?
Check a dated authoritative public source for the benchmark and retrieve the approved internal rule under the adviser's access rights. Cite each fact separately and withhold the calculation if either input is missing.
:::

```oca-lab
{
  "id": "gail-3.3-review",
  "type": "branch",
  "title": "Review a grounded answer",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Both citations open, but the benchmark page covers last quarter. What must change?",
      "choices": [
        {
          "label": "Obtain a source covering the requested date.",
          "verdict": "best",
          "outcome": "The rate can be checked against the relevant period.",
          "explain": "A working link only proves availability.",
          "next": "second"
        },
        {
          "label": "Use the first number on the page.",
          "verdict": "avoid",
          "outcome": "The answer may apply a stale rate.",
          "explain": "Search rank cannot establish an effective date."
        }
      ]
    },
    "second": {
      "prompt": "The adviser lacks access to the discount rule. What can the assistant return?",
      "choices": [
        {
          "label": "Infer the discount from another branch's example.",
          "verdict": "avoid",
          "outcome": "The result lacks an applicable rule.",
          "explain": "Another branch can have different terms."
        },
        {
          "label": "Provide the verified benchmark and explain the access requirement.",
          "verdict": "best",
          "outcome": "The public portion remains useful.",
          "explain": "The internal calculation requires an authorized source."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming Search grounding works with every tool.** Combining `googleSearch` with function calling or the RAG Engine retrieval tool in a single `generateContent` call fails in the Gemini API.
- **Hiding Google Search Suggestions.** Omitting Search Suggestions or altering their styling violates production display rules unless your use case qualifies under the Service Specific Terms and Pricing conditions.
- **Skipping the Check grounding step on sensitive output.** Simply retrieving chunks does not guarantee every sentence in a summary stayed faithful to the source; the Check grounding API adds an explicit verification pass.
- **Exceeding the 10-data-store limit.** Connecting more than 10 Agent Search data stores to one grounding request is not supported; consolidate related document collections in AI Applications.
- **Ignoring IAM permissions on data stores.** Users or service principals without `discoveryengine.servingConfigs.search` cannot retrieve grounded results from Agent Search.
:::

:::exam-lens Exam focus
- Know how grounding reduces hallucinations, anchors outputs to approved sources, and supports auditability through `groundingMetadata`.
- Differentiate first-party enterprise data (Agent Search, RAG Engine), third-party indexes (Elasticsearch, custom search APIs, Web Grounding for Enterprise), and world data (Google Search, Google Maps).
- Compare prebuilt RAG with Agent Search against configurable RAG Engine and modular APIs such as Document layout parser, Vector Search, Grounding generation API, and Check grounding API.
- Remember Google Search grounding rules: Search Suggestions display requirements, 1.0 recommended temperature, one million prompts daily limit, and tool-mixing restrictions.
:::

## Summary

- Grounding connects generative AI responses to verifiable sources to reduce hallucinations and provide source links.
- Choose Google Search for public world knowledge, Agent Search or RAG Engine for first-party documents, and Web Grounding for Enterprise or external search APIs for specialized third-party needs.
- Agent Search supports up to 10 data stores of websites or unstructured Cloud Storage files and can be paired with Google Search grounding.
- Modular RAG APIs let teams pair Document layout parser, Vector Search, Grounding generation API, and Check grounding API for stricter verification.
- Always follow production rules for Search Suggestions, IAM permissions, and Gemini API tool combinations.
