---
id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: en
title: "\"Building with your own data: Gemini Enterprise Agent Platform, Agent Studio, AutoML and BigQuery ML\""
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

## Scenario

A chain of fitness clubs loses members every January. The membership team keeps all member data in BigQuery: visits, classes, payments and complaints. Analysts there know SQL well but have never trained a model. The marketing team separately wants an assistant that answers member questions about class schedules and membership rules, using the club's own policy documents. The operations director opens a project request: "Predict who will cancel so we can call them first, and give members an assistant that knows our rules. No new data science team."

## What you need to know

### Gemini Enterprise Agent Platform

**Gemini Enterprise Agent Platform** is Google Cloud's unified platform for building, deploying and managing machine learning models, generative AI applications and AI agents. Instead of separate tools for each step, one platform covers the whole lifecycle:

- **Access to models**: Gemini and many other Google, partner and open models, available through Model Garden.
- **Building agents and generative apps**: design prompts, ground answers in company data, connect tools and test agents.
- **Training custom models**: with low-code AutoML or with custom code in popular frameworks.
- **Deploying and serving**: run models behind endpoints that scale.
- **Operations (MLOps)**: pipelines, monitoring, evaluation and governance for models in production.

Business use cases include customer service agents, document processing, personalized recommendations, demand forecasting, fraud detection and internal knowledge assistants.

### Agent Studio

**Agent Studio** on Agent Platform is the workspace where teams design, test and refine prompts, models and agents. A team can try different models, give an agent instructions, connect it to company data sources so its answers are grounded in the club's own documents, and evaluate the results before release. Because it is largely visual and prompt-based, product and business teams can take part, not only engineers.

### AutoML

**AutoML** on Agent Platform trains custom models on your own labeled data with little or no code. You provide a dataset and the target you want to predict; AutoML handles feature engineering, model selection and tuning. Common objectives include:

- **Classification**: predict a category, such as "will cancel" or "will stay".
- **Regression**: predict a number, such as next month's spend.
- **Forecasting**: predict a series of future values, such as daily demand for three months.

AutoML suits teams with good data and a clear target but limited ML expertise. The quality of the result still depends on the quality and size of the training data.

### BigQuery ML

**BigQuery ML** lets users create, train and run machine learning models inside BigQuery using standard **SQL**. Data does not have to be exported to another tool, which saves time and reduces data movement and its governance risk. Analysts who know SQL can:

- Train models such as linear and logistic regression, clustering, boosted trees and time series forecasting.
- Evaluate models and make predictions with SQL functions.
- Call Gemini and other models from SQL for tasks such as summarizing text in a column.

The flexibility to experiment is a key benefit: an analyst can try a model in an afternoon, compare it with another, and keep iterating without moving data.

| Option | Who uses it | Where data lives | Best for |
|---|---|---|---|
| Gemini with grounding (Agent Studio) | Developers, business teams | Your documents and databases | Assistants and agents on company knowledge |
| AutoML | Analysts, developers | Agent Platform datasets | Custom prediction with little code |
| BigQuery ML | SQL analysts | BigQuery | Fast ML on warehouse data, no export |
| Custom training | ML engineers | Any | Full control, unique model designs |

### MLOps in plain words

A model is not finished when it is trained. Customer behavior changes, so a churn model trained last year slowly gets worse. MLOps is the practice of running models in production like any other system: versioning data and models, retraining on a schedule, monitoring prediction quality, and rolling back a bad model. Agent Platform includes pipelines, a model registry and monitoring for this. For the fitness chain, a monthly retraining pipeline and a dashboard of prediction accuracy are enough to keep the model useful. Business leaders should ask who owns the model after launch, just as they ask who owns an application.

## How it works in practice

The analysts build the cancellation model in BigQuery ML.

```sql
-- Train a model that predicts cancellation
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

### Turning the score into action

Each morning, members with a high predicted probability appear on a call list for the club manager. A Looker dashboard tracks how many called members stay. The model is retrained monthly as new data arrives.

### Building the member assistant

The marketing team uses Agent Studio. They pick a Gemini model, write instructions ("answer only from club policies, be friendly, hand off billing disputes to staff"), connect the policy documents and the class schedule as data sources, and test fifty common questions. After review by legal, the assistant goes live on the club website.

### When they would choose AutoML instead

If the operations team later wants to classify photos of broken gym equipment from members, SQL is not the right tool. AutoML image classification, trained on labeled photos, would fit better.

## Common pitfalls

- **Exporting warehouse data just to train a simple model.** BigQuery ML trains where the data already is.
- **Assuming AutoML needs no good data.** It reduces code, not the need for clean, labeled, representative data.
- **Fine-tuning or training when grounding is enough.** For answers from company documents, grounding a foundation model is usually faster and easier to keep current.
- **Releasing an agent without evaluation.** Test common and tricky questions and define handoffs to people.
- **Treating the platform as only for data scientists.** Agent Platform serves developers, analysts and business teams too.

## Exam focus

- Describe what Gemini Enterprise Agent Platform does across the AI lifecycle and name use cases.
- Explain how Agent Studio and AutoML help build models and agents on company data.
- Explain how BigQuery ML trains and runs models with standard SQL in BigQuery.
- Choose between grounding a foundation model, AutoML, BigQuery ML and custom training.

## Summary

- Gemini Enterprise Agent Platform unifies models, agents, training, serving and MLOps.
- Agent Studio is where teams design, ground and test prompts and agents.
- AutoML trains custom models on your data with little code.
- BigQuery ML creates and runs models with SQL where the data lives.
- Pick the option that matches your skills, data location and how unique the need is.
