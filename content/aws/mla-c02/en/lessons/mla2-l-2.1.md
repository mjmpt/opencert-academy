---
id: mla2-l-2.1
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.1]
lang: en
title: "Selecting traditional ML algorithms vs managed AI services vs FMs on Amazon Bedrock"
summary: "Evaluate business requirements, data structure, interpretability, latency, and engineering overhead to choose between AWS managed AI services, custom SageMaker ML models, and Amazon Bedrock foundation models."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "Overview of Amazon Bedrock (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Bedrock is a fully managed service"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker AI is a fully managed machine learning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture committee escalation
A healthcare insurer wants to automate four workflows: extracting structured fields from scanned PDF claim forms, routing incoming customer emails by sentiment and entity tags, predicting 30-day hospital readmission risk from 45 tabular clinical metrics with strict auditability, and summarizing 40-page medical necessity appeals in natural language. One architect proposes using a single large foundation model for all four tasks. Doing so drives up latency, cost, and hallucination risk on tasks better solved by purpose-built AI services or tabular ML.
:::

## Three tiers of AWS ML and AI modeling

AWS separates machine learning and generative AI capabilities into three architectural tiers. On MLA-C02, picking the simplest tier that satisfies accuracy, latency, interpretability, and compliance constraints is a primary design skill:

1. **Managed AWS AI services (purpose-built APIs)**: Pre-trained, zero-ML-training APIs for well-defined perception and language tasks. Key services include **Amazon Textract** (extracting text, forms, tables, and signatures from PDFs and scanned documents), **Amazon Rekognition** (image/video object detection, face comparison, content moderation, custom labels), **Amazon Comprehend** (sentiment, named entities, PII detection, custom document classification), **Amazon Transcribe** (speech-to-text with custom vocabularies and call analytics), **Amazon Translate** (neural machine translation), **Amazon Polly** (text-to-speech), and **Amazon Personalize** (managed real-time product/content recommendations).
2. **Custom traditional ML on Amazon SageMaker AI**: Built-in algorithms (**XGBoost**, **LightGBM**, **CatBoost**, **Linear Learner**, **DeepAR**, **Random Cut Forest**, **K-Means**) and custom frameworks (scikit-learn, PyTorch, TensorFlow) trained on your proprietary structured, time-series, or domain-specific labeled datasets.
3. **Foundation models (FMs) on Amazon Bedrock (or SageMaker JumpStart)**: Large multi-purpose models (such as Anthropic Claude, Amazon Nova, Meta Llama, Mistral, Cohere) accessed via serverless APIs (`bedrock-runtime` Converse / InvokeModel) or customized for open-ended generation, multi-step reasoning, summarization, and Retrieval Augmented Generation (RAG).

| Criterion | Managed AWS AI services | Custom traditional ML (SageMaker AI) | Foundation models (Amazon Bedrock) |
|---|---|---|---|
| **Best input data** | Standard documents, audio, video, general text | Structured tabular tables, numeric time series, anomaly streams | Unstructured prose, code, multi-document reasoning, multimodal synthesis |
| **Training effort** | Zero ML training (or lightweight Custom Labels) | Full training, feature engineering, hyperparameter tuning | Zero-shot/few-shot prompting, RAG, or targeted fine-tuning |
| **Interpretability** | Confidence scores and bounding boxes | High (SHAP values, tree feature importance, linear weights) | Low to moderate (black-box weights; requires citations/evals) |
| **Inference latency** | Tens to hundreds of milliseconds | Single-digit to tens of milliseconds (real-time endpoints) | Hundreds of milliseconds to seconds (token streaming) |
| **Cost profile** | Pay per page, minute, or API unit | Pay per endpoint instance hour or serverless compute | Pay per input/output token or Provisioned Throughput |

:::exam-lens Do not use an LLM where a deterministic AI service or tabular tree wins
On MLA-C02 scenarios, **never default to an LLM** when a specialized service or tabular model fits better. Use **Amazon Textract** for structured OCR/table extraction from invoices or claims, **Amazon Comprehend** for high-volume sentiment/PII extraction, **Amazon Transcribe** for audio transcription, and **XGBoost / LightGBM / Linear Learner** on SageMaker AI for tabular classification/regression where sub-20 ms latency and SHAP auditability matter.
:::

## Choosing traditional ML algorithms on SageMaker AI

Even within traditional ML, matching the algorithm to dataset geometry and operational constraints avoids slow or brittle models:

- **Tabular classification and regression**: **XGBoost** and **LightGBM** dominate mixed numeric/categorical tabular datasets, handle missing values natively, and achieve top accuracy quickly without GPU clusters. Choose **Linear Learner** when strict linearity, tiny model footprints, or millions of sparse high-dimensional one-hot features are required.
- **Time-series forecasting**: Use **DeepAR** (or **Amazon SageMaker Canvas / Chronos** time-series models) when forecasting hundreds of related time series simultaneously (such as store-SKU demand) that share seasonal patterns and covariates.
- **Unsupervised anomaly detection**: Use **Random Cut Forest (RCF)** for streaming numeric anomaly scoring (spike detection in CPU, sensor voltage, or request latency) without labeled anomalies, or **IP Insights** for anomalous IP-login behavior.
- **Clustering and dimensionality reduction**: Use **K-Means** for customer segmentation and **Principal Component Analysis (PCA)** or **Factorization Machines** for sparse high-dimensional recommendation matrices.

When interpretability is mandatory (such as regulated credit denials or clinical risk scores), gradient boosted trees paired with **SHAP (SHapley Additive exPlanations)** via SageMaker Clarify or linear/logistic models give clear per-feature attribution that generative FMs cannot provide reliably.

## Selecting foundation models on Amazon Bedrock

When the task genuinely demands language understanding, synthesis, reasoning across unstructured text, or code generation, evaluate candidate FMs on **Amazon Bedrock** across four concrete dimensions rather than automatically choosing the largest flagship model:

- **Task complexity vs model tier**: Reserve frontier reasoning models for complex multi-step synthesis, agentic tool calling, or subtle legal analysis. Use compact, low-latency models (such as Nova Micro/Lite or Claude Haiku) for fast classification, extraction, and high-QPS chat routing where cost per million tokens and time-to-first-token (TTFT) matter most.
- **Context window and modality**: Match input document lengths (for example, 100K+ tokens for full codebases or medical appeals) and native modality support (text, image, document PDF, video understanding).
- **Determinism and structured output**: Prefer models supporting strict tool-use schemas or JSON output constraints when downstream APIs parse model responses programmatically.
- **Cross-Region inference profiles and hosting**: Check whether regional capacity needs **cross-Region inference** (routing dynamically across approved Regions for higher throughput resilience) or **Provisioned Throughput** (reserved model units for predictable high-volume latency SLAs or hosting custom fine-tuned Bedrock models).

:::warning Managed AI service vs Bedrock multimodal FM for OCR
Standard scanned invoices, W-2 tax forms, and multi-column tables are still extracted more reliably and deterministically with **Amazon Textract** (`AnalyzeDocument` with `FORMS` and `TABLES` or `AnalyzeExpense`), returning exact cell coordinates and confidence scores without prompt drift. Reserve multimodal FMs for unstructured visual reasoning (such as explaining defects shown in a field technician's photo).
:::

## Testing Bedrock models and managed AI APIs via CLI

Before committing to custom training, run quick baseline checks against AWS managed AI APIs and Bedrock `converse` to measure latency, cost, and accuracy on 50 representative samples:

```bash
# Extract key-value forms and tables from a scanned claim stored in S3 using Amazon Textract
aws textract analyze-document \
  --document '{"S3Object":{"Bucket":"claims-intake-us-east-1","Name":"scans/claim-4421.pdf"}}' \
  --feature-types '["FORMS","TABLES"]'

# Run sentiment and entity detection on a customer support email with Amazon Comprehend
aws comprehend detect-sentiment \
  --text "My surgery pre-authorization has been stuck for three weeks without any update." \
  --language-code en

# Invoke an Amazon Bedrock foundation model through the unified Converse API
aws bedrock-runtime converse \
  --model-id amazon.nova-lite-v1:0 \
  --messages '[{"role":"user","content":[{"text":"Summarize the primary clinical denial reason in 2 sentences."}]}]' \
  --inference-config '{"maxTokens":150,"temperature":0.1}'
```

Notice the **Converse API** (`aws bedrock-runtime converse`). Converse provides a uniform request/response schema across different model providers on Amazon Bedrock, allowing engineers to swap model IDs and compare latency, token usage, and quality without rewriting provider-specific JSON prompt wrappers.

:::predict Predict before checking: a fraud scoring team wants to replace an XGBoost endpoint (scoring 4,000 tabular transactions per second at 8 ms p99 latency) with a prompt sent to a large foundation model on Amazon Bedrock. What breaks first?
**Latency, throughput cost, and calibration.** A large autoregressive FM takes hundreds of milliseconds per call, costs orders of magnitude more per 4,000 TPS, and lacks deterministic feature-importance auditability compared to a sub-10 ms XGBoost model trained on tabular numeric features.
:::

## Interactive decision lab: choosing the right AWS modeling tier

Step through the constraints below to assign each workload to a managed AI service, SageMaker traditional ML, or an Amazon Bedrock FM.

```oca-lab
{
  "id": "mla2-2-1-model-selection-branch",
  "type": "branch",
  "title": "Select the right AWS ML or AI modeling tier",
  "prompt": "Match the workload's data structure, latency, interpretability, and customization needs to the optimal AWS service.",
  "trademark": "Amazon Web Services, Amazon SageMaker AI, Amazon Bedrock, Amazon Textract, and Amazon Comprehend are trademarks of Amazon.com, Inc. or its affiliates.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "What type of input data drives the prediction?",
      "choices": [
        {
          "label": "45 structured numeric and categorical tabular columns requiring sub-20 ms latency and SHAP auditability",
          "next": "q_tab"
        },
        {
          "label": "Scanned claim PDFs, forms, and tables requiring exact coordinate extraction",
          "verdict": "best",
          "outcome": "Correct: Amazon Textract (Managed AI Service)",
          "explain": "Amazon Textract extracts structured key-value forms, tables, and bounding-box confidence scores out of the box with zero training."
        },
        {
          "label": "40-page unstructured medical appeal documents needing prose summarization",
          "verdict": "best",
          "outcome": "Correct: Foundation Model on Amazon Bedrock",
          "explain": "Long-context unstructured summarization and synthesis fit Amazon Bedrock foundation models via the Converse API."
        }
      ]
    },
    "q_tab": {
      "prompt": "Which SageMaker AI modeling option handles 45 mixed tabular clinical columns with strong accuracy and SHAP support?",
      "choices": [
        {
          "label": "SageMaker XGBoost or LightGBM with Clarify SHAP explainability",
          "verdict": "best",
          "outcome": "Correct: XGBoost or LightGBM on SageMaker AI",
          "explain": "Gradient boosted trees excel on mixed tabular clinical features, serve in single-digit milliseconds, and pair natively with TreeSHAP in SageMaker Clarify."
        },
        {
          "label": "Fine-tuned 70B parameter LLM via Bedrock",
          "verdict": "avoid",
          "outcome": "Over-engineered and too slow",
          "explain": "Large language models perform poorly on dense tabular math relative to XGBoost and cannot meet sub-20 ms real-time latency cheaply."
        }
      ]
    }
  }
}
```

## Resolving the healthcare insurer architecture

Routing each of the insurer's four tasks to its proper tier optimizes cost, latency, and auditability:

- **Scanned PDF claim forms**: **Amazon Textract** (`FORMS` and `TABLES`) extracts structured claim fields without training custom OCR models.
- **Email sentiment and entity routing**: **Amazon Comprehend** classifies sentiment and extracts policy/provider entities at low per-unit cost.
- **30-day readmission risk**: **SageMaker XGBoost** trained on the 45 tabular clinical metrics delivers millisecond predictions paired with SHAP audit trails.
- **40-page appeal summaries**: An **Amazon Bedrock** foundation model accessed through the Converse API summarizes lengthy prose with low temperature and grounded citations.
