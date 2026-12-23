---
id: pca-l-2.5
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.5]
lang: en
title: "Prebuilt AI APIs, Gemini Enterprise features and Model Garden in solutions"
summary: "How to choose and integrate Google AI APIs (vision, speech, translation, document and search and conversation), Gemini Enterprise features such as AI agents and NotebookLM, and models from Model Garden into business workflows."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vision/docs
    title: "Cloud Vision documentation"
    checked: 2026-11-24
    expect: ["vision"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation"
    checked: 2026-11-24
    expect: ["speech"]
  - url: https://cloud.google.com/vertex-ai/generative-ai/docs/model-garden/explore-models
    title: "Model Garden overview"
    checked: 2026-11-24
    expect: ["model garden"]
  - url: https://docs.cloud.google.com/gemini/platform/models/evaluation/dataset?hl=en
    title: "Prepare your evaluation dataset (Google Cloud)"
    checked: 2026-12-23
    expect: ["prompt", "response", "reference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Support portal accelerates launch using prebuilt AI APIs and Model Garden
A property management company wants quick wins from AI within one quarter: read scanned lease documents and extract dates and rents, transcribe and summarize tenant phone calls, add a search box that answers tenants' questions from 3,000 policy documents, and give managers an assistant that drafts responses using internal knowledge. The company has two developers and no data scientists. The architect must pick prebuilt services and models that deliver value without custom model training.
:::

## Choose prebuilt APIs, foundation models, and custom training wisely

### Prebuilt AI APIs

Google Cloud offers APIs that need no ML training:

| API family | What it does | Example use |
|---|---|---|
| Vision | Labels, text (OCR), objects, faces (with policy limits), safe search in images | Read text on photos of meters |
| Document processing (Document AI) | Extract structured data from forms, invoices, contracts, with pretrained and custom extractors | Lease date and rent extraction |
| Speech-to-Text and Text-to-Speech | Transcribe audio, synthesize voice | Call transcription |
| Translation | Translate text and documents | Multilingual tenant messages |
| Video | Detect labels, shots, text in video | Inspection videos |
| Natural language | Entities, sentiment, classification | Route complaints |
| Search and conversation | Enterprise search over your content, chat experiences grounded on it | Tenant question answering |

Prebuilt APIs are billed per request or per unit (pages, minutes, characters). They are the fastest path when the task matches what they were built for.

### Gemini models and Gemini Enterprise

**Gemini models** handle text, images, audio, video and code in one model, accessed through APIs on the managed AI platform. Common patterns: summarization, extraction with structured output, classification, drafting, and multimodal understanding. **Gemini Enterprise** brings AI assistants and **AI agents** to employees, connected to company data sources (with permissions respected), and includes tools such as **NotebookLM**, which lets users ground their questions in a chosen set of documents and get answers with citations.

### Model Garden

**Model Garden** is a catalog of Google models, partner models and open models. You can test them, deploy them to endpoints, and in many cases tune them. Use it when a specific open or partner model fits better (size, license, language, cost) than the default.

### Integration patterns

- **Synchronous API call** from an application (extract fields when a user uploads a document).
- **Batch processing** with Cloud Run jobs or pipelines for large backlogs.
- **Event-driven**: a file lands in Cloud Storage, an event triggers processing, results go to BigQuery or a database.
- **Human in the loop**: low-confidence results go to a review queue.
- **Grounding**: answers built from retrieved company documents, with citations, to reduce wrong answers.

### Choosing the option

1. Does a prebuilt API solve the task directly? Use it.
2. Is it a language or multimodal task with company knowledge? Use Gemini with grounding, or enterprise search.
3. Do employees need an assistant across many sources? Gemini Enterprise agents and NotebookLM.
4. Is a specific model needed for cost, license or language? Model Garden.
5. Only then consider custom training.

### Measuring value

Before scaling an AI feature, measure whether it helps: time saved per lease processed, calls handled without escalation, tenant questions answered without a ticket, and manager time spent drafting replies. Compare a pilot group with a control group for a few weeks. A feature that costs little per call but saves no time is not worth expanding.

## Apply grounding, evaluation, and privacy boundaries for AI apps

The architect's quarter plan:

1. **Leases**: Document AI with a contract or custom extractor processes scanned leases from a Cloud Storage bucket; extracted fields with confidence scores land in BigQuery; items below 0.85 confidence go to a review screen.
2. **Calls**: Speech-to-Text transcribes recordings (with consent notices on the line); Gemini summarizes each call into a fixed JSON structure (topic, issue, requested action, urgency) stored with the ticket.
3. **Tenant search**: an enterprise search app over the 3,000 policy documents with answers that cite sources, embedded in the tenant portal.
4. **Manager assistant**: Gemini Enterprise with connectors to the document repository and ticket system; managers use NotebookLM notebooks for specific buildings' documents.

The call summary step, using structured output:

```python
from google import genai
client = genai.Client(vertexai=True, project="pm-ai", location="europe-west1")
schema = {"type": "object", "properties": {
    "topic": {"type": "string"}, "issue": {"type": "string"},
    "requested_action": {"type": "string"},
    "urgency": {"type": "string", "enum": ["low", "medium", "high"]}}}
resp = client.models.generate_content(
    model="gemini-2.5-flash", contents=[transcript_text],
    config={"response_mime_type": "application/json", "response_schema": schema})
```

No model is trained. Costs are estimated per document, per audio minute and per thousand tokens before rollout, and quality is checked on 200 sample items.

### A worked evaluation gate for the lease pilot

Use the 200 reviewed sample items as a holdout set that includes scanned pages, low-quality images, different lease layouts and unusual clauses. For each item, keep the input, the expected field values and the extracted result. Report field-level exact matches for rent and lease dates separately; an overall score can hide a failure on the one field that drives a payment or renewal decision. Treat the 0.85 confidence cutoff as a route to human review, not as proof that the value is correct.

For Gemini call summaries, prepare production-like prompts and retain the generated `response` beside a human-reviewed `reference`. The [Google Gen AI evaluation data guide](https://docs.cloud.google.com/gemini/platform/models/evaluation/dataset?hl=en) describes `prompt` and `response` as required fields for evaluating existing responses and `reference` as optional ground truth used by reference-based metrics. Set the acceptance thresholds before the pilot: for example, require valid JSON and correct urgency on every high-risk sample, then compare handling time and escalation rate with the control group. Expand only if quality, privacy review and cost per completed case all meet the team's targets.

### Governance for AI features

Even prebuilt services need rules: what data may be sent to them, in which region they run, how long inputs and outputs are kept, who reviews outputs before they reach customers, and how users report wrong answers. Apply Sensitive Data Protection to mask personal data where it is not needed, log model versions with each output, and keep a human review step for decisions with legal or financial effect, such as rent changes.

Benchmark prebuilt APIs on a representative labeled sample first, track token and API unit costs in budgets, and enforce human review for high-stakes outputs.

:::predict When should a team favor a prebuilt Google Cloud AI API over training a custom ML model from scratch?
Use prebuilt APIs when general-purpose tasks (vision, translation, speech, document extraction) meet accuracy needs without curating custom datasets.
:::

:::warning Avoid sending sensitive PII or regulated prompts without data-handling controls
- **Custom training for tasks prebuilt APIs already do.** Wastes months. Check prebuilt options first.
- **No confidence handling.** Low-quality extractions enter systems unchecked. Route low-confidence results to people.
- **Ungrounded answers to customers.** Models can be wrong. Ground in documents and show sources.
- **Ignoring permissions in assistants.** Employees could see documents they should not. Use connectors that respect source permissions.
- **No cost estimate per unit.** Usage-based pricing surprises. Estimate per page, minute or token.
- **Sending personal data without review.** Mask or minimize data and check region and retention settings.

- **Choosing a large model for every call.** Smaller, faster models often handle extraction and classification well at a fraction of the cost. Test a smaller model first and keep the larger one for hard cases.
:::

:::exam-lens Match build-versus-buy AI decisions to data readiness and time to market
- Differentiate Google AI APIs (vision, document, speech, translation, natural language, search and conversation) and pick one for a task.
- Integrate Gemini models with structured output and grounding.
- Know what Gemini Enterprise agents and NotebookLM provide.
- Use Model Garden to choose and deploy other models.
- Follow the ladder from prebuilt APIs to custom training.

Key takeaways:

- Prebuilt APIs solve common tasks without training.
- Gemini models handle language and multimodal tasks; ground them in company data.
- Gemini Enterprise and NotebookLM bring assistants and agents to employees with permissions respected.
- Model Garden offers alternative models for specific needs.
- Confidence thresholds, human review, cost estimates and data governance make AI features safe to launch.
:::
