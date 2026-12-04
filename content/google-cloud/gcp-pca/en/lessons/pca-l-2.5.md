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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A property management company wants quick wins from AI within one quarter: read scanned lease documents and extract dates and rents, transcribe and summarize tenant phone calls, add a search box that answers tenants' questions from 3,000 policy documents, and give managers an assistant that drafts responses using internal knowledge. The company has two developers and no data scientists. The architect must pick prebuilt services and models that deliver value without custom model training.

## What you need to know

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

## How it works in practice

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

### Governance for AI features

Even prebuilt services need rules: what data may be sent to them, in which region they run, how long inputs and outputs are kept, who reviews outputs before they reach customers, and how users report wrong answers. Apply Sensitive Data Protection to mask personal data where it is not needed, log model versions with each output, and keep a human review step for decisions with legal or financial effect, such as rent changes.

## Common pitfalls

- **Custom training for tasks prebuilt APIs already do.** Wastes months. Check prebuilt options first.
- **No confidence handling.** Low-quality extractions enter systems unchecked. Route low-confidence results to people.
- **Ungrounded answers to customers.** Models can be wrong. Ground in documents and show sources.
- **Ignoring permissions in assistants.** Employees could see documents they should not. Use connectors that respect source permissions.
- **No cost estimate per unit.** Usage-based pricing surprises. Estimate per page, minute or token.
- **Sending personal data without review.** Mask or minimize data and check region and retention settings.

- **Choosing a large model for every call.** Smaller, faster models often handle extraction and classification well at a fraction of the cost. Test a smaller model first and keep the larger one for hard cases.

## Exam focus

- Differentiate Google AI APIs (vision, document, speech, translation, natural language, search and conversation) and pick one for a task.
- Integrate Gemini models with structured output and grounding.
- Know what Gemini Enterprise agents and NotebookLM provide.
- Use Model Garden to choose and deploy other models.
- Follow the ladder from prebuilt APIs to custom training.

## Summary

- Prebuilt APIs solve common tasks without training.
- Gemini models handle language and multimodal tasks; ground them in company data.
- Gemini Enterprise and NotebookLM bring assistants and agents to employees with permissions respected.
- Model Garden offers alternative models for specific needs.
- Confidence thresholds, human review, cost estimates and data governance make AI features safe to launch.
