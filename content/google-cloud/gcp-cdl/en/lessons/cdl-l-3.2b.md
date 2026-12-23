---
id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: en
title: "Building with your own data: Gemini Enterprise Agent Platform, Agent Studio, AutoML and BigQuery ML"
summary: "What Gemini Enterprise Agent Platform does, how Agent Studio and AutoML let teams build models and agents on their own data, and how BigQuery ML runs machine learning with SQL."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Gemini Enterprise Agent Platform", "AutoML"]
  - url: https://cloud.google.com/vertex-ai/docs/beginner/beginners-guide
    title: "Beginner's guide to AutoML (Gemini Enterprise Agent Platform documentation)"
    checked: 2026-11-24
    expect: ["AutoML"]
  - url: https://cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to AI and ML in BigQuery (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["SQL", "BigQuery ML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retaining gym members with existing SQL skills
A regional chain of fitness clubs loses members every January following New Year sign-up spikes. Every member visit, class booking, payment, and complaint already sits cleanly inside **BigQuery**, managed by business analysts fluent in SQL yet unfamiliar with Python ML frameworks. Separately, marketing wants a website assistant answering member questions strictly from official club policies and class schedules. The operations director sets one firm constraint: deliver both capabilities quickly without hiring a brand-new data science team.
:::

## Gemini Enterprise Agent Platform and Agent Studio

**Gemini Enterprise Agent Platform** unifies Google Cloud's full AI and ML lifecycle inside one governed environment rather than stitching together disconnected point tools:

- **Model access (Model Garden)**: choose from Gemini, partner foundation models, and open-weight models through one consistent API.
- **Agents and generative applications**: design prompts, ground answers in corporate documents or databases, attach tool integrations, and test behavior safely.
- **Custom training**: build predictive models using low-code **AutoML** or full custom training code in PyTorch/TensorFlow.
- **Deployment and serving**: expose scalable managed prediction endpoints behind IAM and VPC controls.
- **MLOps lifecycle**: automate pipelines, model registry versioning, drift monitoring, and governance.

Within the platform, **Agent Studio** offers a visual workspace where developers, analysts, and product managers collaboratively prototype prompts, compare model responses side by side, connect corporate knowledge sources for **grounding**, and run evaluation checks before releasing customer-facing assistants.

## AutoML versus BigQuery ML

Two accessible paths help organizations without large ML engineering teams build custom predictive models directly on proprietary data:

| Capability | **Agent Studio (Gemini)** | **AutoML** | **BigQuery ML** | **Custom training** |
|---|---|---|---|---|
| Primary builder | Developers, product teams | Analysts, developers | **SQL analysts** | ML engineers |
| Where data lives | Connected docs & databases | Agent Platform datasets | Directly inside **BigQuery** | Any storage source |
| Best suited for | Knowledge assistants & agents | Image/tabular low-code ML | Fast churn/forecasting via SQL | Novel custom architectures |
| Coding required | Low (visual + prompts) | Very low (UI / API) | Standard SQL only | Full Python / frameworks |

**AutoML** automates feature engineering, algorithm selection, and hyperparameter tuning across three core objectives: **classification** (category labels such as "will cancel" vs. "will stay"), **regression** (continuous numbers like next month's spend), and **forecasting** (future time series such as weekly class demand). Clean, labeled training data still dictates final quality.

**BigQuery ML** eliminates unnecessary data movement by letting analysts create, evaluate, and run ML models right inside the warehouse using familiar **SQL** statements (`CREATE MODEL`, `ML.PREDICT`). Sensitive customer tables never leave BigQuery's governance boundary, accelerating experimentation from weeks to afternoons while reducing compliance risk. Teams can even invoke **Gemini** directly from SQL to summarize text feedback columns in bulk.

## Why MLOps matters after launch day

A predictive model is never "finished" once initial training finishes. Seasonal patterns, pricing shifts, and competitor launches slowly degrade accuracy (**model drift**). **MLOps** applies production engineering discipline to AI: versioning datasets and model artifacts, automating scheduled retraining pipelines, monitoring live prediction quality, and rolling back degrading models cleanly. Every production model needs one named owner accountable for ongoing accuracy and cost.

## Scoring gym cancellations right inside BigQuery

The fitness chain's SQL analysts train and score a logistic-regression churn model without exporting a single CSV:

```sql
-- Train churn classifier directly inside BigQuery
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current active members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

Each morning, high-risk member IDs feed a call list for club managers, while a Looker dashboard tracks retention impact. In parallel, marketing uses **Agent Studio** to connect Gemini to official club policy PDFs and class schedules, testing fifty realistic member questions (and confirming clean human handoff for billing disputes) before publishing the assistant publicly. Later, if facilities teams want to classify uploaded photos of broken treadmills, **AutoML** image classification handles unstructured photos better than SQL tables.

## Governance, security, and evaluation inside Agent Platform

Enterprise leaders must evaluate AI platforms for **data privacy, access control, and auditability**, not just model demos. Inside **Gemini Enterprise Agent Platform**, customer data stays governed inside your Google Cloud project boundaries under **IAM least privilege**, **VPC Service Controls**, and **Cloud Audit Logs**. Every model endpoint, grounded knowledge connector, and agent tool call inherits standard enterprise security controls rather than creating shadow APIs outside IT oversight.

When teams prototype inside **Agent Studio**, require structured **pre-launch evaluation suites** covering four dimensions:

- **Factual grounding**: verify answers cite verified policy documents and refuse to invent nonexistent membership rules or discounts.
- **Safety and policy compliance**: test jailbreak attempts, offensive inputs, and personal-data extraction prompts before go-live.
- **Latency and cost budgets**: measure median response time and token usage per conversation so high-traffic campaigns stay affordable.
- **Graceful human handoff**: define clear triggers (billing disputes, cancellation threats, angry sentiment) that route conversations straight to trained staff with a concise summary attached.

## Connecting MLOps to measurable business outcomes

Assign every deployed model a simple **business KPI scorecard** reviewed monthly alongside engineering accuracy metrics. For the fitness chain, predicting cancellations means little unless outreach calls actually save memberships. Pairing **BigQuery ML** predictions with **Looker** retention tracking proves whether outreach pays back its labor cost and signals immediately when seasonal churn shifts require retraining.

## Operationalizing agent handoffs and continuous data feedback

Building durable enterprise AI means treating prompts, grounding indexes, and model definitions like **production software**: store prompt templates and SQL queries inside Git, require peer review before updating customer-facing instructions, version every dataset snapshot, and maintain one-click rollback endpoints whenever accuracy dips. Whenever a **BigQuery ML** churn model flags false positives or an **Agent Studio** assistant escalates unfamiliar member questions, capture those edge cases into a curated evaluation set so each monthly release becomes measurably smarter, safer, and better aligned with business goals. Assigning clear model owners alongside automated accuracy and latency alerts guarantees **BigQuery ML**, **AutoML**, and **Agent Studio** investments deliver compounding operational returns quarter after quarter without silently degrading as customer habits evolve.

Whenever new teams ask whether to train custom neural networks from scratch, revisit the simplest rung first: SQL inside **BigQuery ML**, low-code **AutoML**, or grounded prompts inside **Agent Studio**. Most enterprise requirements resolve cleanly at those faster, easier-to-govern tiers.

:::predict A data analyst wants to forecast next quarter's gym revenue from clean historical tables already stored in BigQuery, without learning Python or moving customer PII out of the warehouse. Which tool fits best?
**BigQuery ML.** Analysts train, evaluate, and predict directly inside BigQuery using standard **SQL**, eliminating data export overhead and keeping governance policies intact.
:::

:::warning AutoML and Agent Studio reduce code, not evaluation responsibility
Low-code tooling never excuses poor training labels or skipped testing. Always run structured evaluation suites covering edge cases, safety policies, and clear **human handoff rules** before exposing generative agents to paying customers.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-3.2b
Explain how **Gemini Enterprise Agent Platform** unifies models, agents, training, serving, and **MLOps**. Contrast **Agent Studio** (visual prompt/agent grounding), **AutoML** (low-code classification, regression, forecasting), **BigQuery ML** (SQL inside the warehouse with zero export), and **custom training**.
:::
