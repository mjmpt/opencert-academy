---
id: pca-l-1.3d
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: en
title: "Designing AI, ML and data processing solutions"
summary: "How to choose Google Cloud AI and data processing options: Gemini models and Gemini Enterprise Agent Platform, Model Garden, AI Hypercomputer with GPUs and TPUs, and data processing with Pub/Sub, Dataflow, BigQuery and Dataproc-style Spark."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/generative-ai/docs/model-garden/explore-models
    title: "Model Garden overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["model garden"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation"
    checked: 2026-11-24
    expect: ["ai hypercomputer"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU"
    checked: 2026-11-24
    expect: ["tpu"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview"
    checked: 2026-11-24
    expect: ["dataflow"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview"
    checked: 2026-11-24
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A publishing house wants three AI features: a chat assistant that answers customer questions from its back catalog, automatic tagging of 20 million archived articles, and a recommendation engine for readers. It also wants real-time analytics of reading behavior. The data team is small, and the CFO is worried about GPU bills. The architect must choose between using foundation models, training custom models, and the data processing services that feed them.

## What you need to know

### The AI decision ladder

Start with the least custom option that meets the need:

1. **Prebuilt APIs** (vision, speech, translation, document processing): no ML expertise needed.
2. **Foundation models** such as Gemini, used through prompts, with **grounding** in company data (retrieval-augmented generation) and possibly lightweight tuning.
3. **Open and third-party models from Model Garden**, deployed and possibly tuned on managed infrastructure.
4. **Custom training** of your own models when the problem is specific and you have data and skills.

Moving down the ladder adds cost, time and expertise. Exam scenarios usually reward the simplest option that meets the requirement.

### Gemini Enterprise Agent Platform and Model Garden

Google's managed AI platform (Gemini Enterprise Agent Platform, which builds on what was earlier documented as Vertex AI) provides access to Gemini models, tools to build agents, evaluation, tuning, pipelines and model serving. **Model Garden** is a catalog of Google, partner and open models that you can deploy or try. Agent-building tools combine models with company data and tools (APIs, search) to create assistants that act on behalf of users. Responsible AI controls and **Model Armor** (screening prompts and responses) help protect deployed models.

### AI Hypercomputer, GPUs and TPUs

**AI Hypercomputer** is Google's integrated system of accelerators (GPUs and TPUs), networking, storage and software for training and serving large models. **Cloud TPUs** are Google's custom accelerators for machine learning, well suited to large training and inference workloads; GPUs suit a wide range of frameworks. Consumption models (on-demand, Spot, committed or reserved capacity) change the price significantly. Large training runs need capacity planning in advance.

### Data processing

| Need | Service |
|---|---|
| Ingest events at scale, decouple producers and consumers | Pub/Sub |
| Stream and batch transformation with autoscaling (Apache Beam) | Dataflow |
| SQL analytics, BI and in-database ML | BigQuery (including BigQuery ML) |
| Existing Spark or Hadoop jobs | Managed Service for Apache Spark (formerly Dataproc) |
| Change data capture from databases | Datastream |
| Orchestration of data pipelines | Cloud Composer (Apache Airflow) or workflows |

### Evaluating AI solutions before launch

AI features need acceptance tests like any other feature, but the tests look different:

- **Quality**: build an evaluation set of real questions or documents with expected answers, and measure accuracy, relevance and groundedness before and after each prompt or model change.
- **Safety**: test harmful, off-topic and prompt-injection inputs, and confirm that Model Armor and content filters block them.
- **Privacy**: check that personal or confidential data is not sent where it should not go, using Sensitive Data Protection to find and mask it.
- **Cost**: measure tokens or compute per request and multiply by expected volume; set budgets and alerts.
- **Latency**: measure end-to-end response time, including retrieval, under realistic load.

Keep a human review step for high-impact outputs, such as published tags or customer-facing answers in regulated areas. Record the model and prompt version used for each output, so a later problem can be traced and fixed.

## How it works in practice

The architect's recommendations:

1. **Customer chat assistant**: a Gemini model with **grounding** on the back catalog stored in Cloud Storage and indexed for search, built as an agent on Gemini Enterprise Agent Platform. No custom training. Model Armor screens prompts and responses, and answers cite the source article.
2. **Article tagging**: a batch job that sends article text to a Gemini model with a structured prompt and a fixed tag taxonomy, run as Cloud Run jobs in parallel. A sample of 1,000 articles is reviewed by editors before the full run. Cost is estimated per million tokens before approval.
3. **Recommendations**: start with **BigQuery ML** matrix factorization on reading history, because the data is already in BigQuery and the team knows SQL. Move to a custom model on GPUs only if results are not good enough.
4. **Reading analytics**: the app publishes reading events to Pub/Sub; Dataflow streams them into BigQuery partitioned tables; dashboards query BigQuery.

A BigQuery ML model, trained where the data lives:

```sql
CREATE OR REPLACE MODEL `pub.reco_mf`
OPTIONS (model_type = 'matrix_factorization',
         user_col = 'reader_id', item_col = 'article_id',
         rating_col = 'engagement_score', feedback_type = 'implicit') AS
SELECT reader_id, article_id, engagement_score
FROM `pub.reading_events_agg`
WHERE event_date >= DATE_SUB(CURRENT_DATE(), INTERVAL 180 DAY);
```

GPU spending stays near zero for the first phase, which answers the CFO's concern.

## Common pitfalls

- **Training custom models when a foundation model with grounding works.** It costs months and specialist skills.
- **Generative AI without grounding.** Answers can be wrong or made up. Ground responses in your data and show sources.
- **No safety controls on AI apps.** Use Model Armor, data protection and evaluation before release.
- **Moving data out of BigQuery to train simple models.** BigQuery ML trains where the data lives.
- **Unplanned accelerator capacity.** Large GPU or TPU needs require reservations or planning.
- **Spark clusters for simple SQL transformations.** BigQuery or Dataflow is less work to operate.

- **No owner for model behavior after launch.** Prompts, models and data change over time and answers drift. Assign an owner, re-run the evaluation set on every change, and watch user feedback.
- **Sending confidential data to models without checking terms and settings.** Confirm data handling, regions and logging settings for the AI services in use, and mask sensitive fields first.

## Exam focus

- Choose between prebuilt APIs, foundation models with grounding, Model Garden models and custom training.
- Know the role of Gemini Enterprise Agent Platform, Model Garden, Model Armor and AI Hypercomputer.
- Choose GPUs or TPUs and consumption models for ML workloads.
- Select data processing services: Pub/Sub, Dataflow, BigQuery, managed Spark, Datastream, Composer.

## Summary

- Prefer the least custom AI option that meets the requirement.
- Gemini models with grounding power assistants and agents; Model Garden offers more models.
- AI Hypercomputer, GPUs and TPUs serve heavy training and inference, with planned capacity.
- Pub/Sub, Dataflow and BigQuery form the common streaming analytics path.
- Add safety controls and cost estimates to every AI design.
- Evaluate quality, safety, privacy, cost and latency with a fixed test set before every AI release.
