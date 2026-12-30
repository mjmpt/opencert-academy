---
id: mla2-l-2.3b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.3]
lang: en
title: "Evaluating FMs and RAG systems with Amazon Bedrock Evaluations and Clarify"
summary: "Assess generative AI and RAG pipelines using NLP metrics, LLM-as-a-judge, Amazon Bedrock Evaluations, human-in-the-loop reviews, and SageMaker Clarify explainability."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Bedrock evaluations"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-fairness-and-explainability.html
    title: "Amazon SageMaker Clarify Fairness and Explainability (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker AI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Silent RAG degradation after prompt rewrite
An enterprise legal-research team tweaks their system prompt and swaps their chunking size on an Amazon Bedrock Knowledge Base. Unit tests checking JSON formatting still pass, yet customer satisfaction drops because responses cite irrelevant paragraphs and subtly drop statutory caveats. Traditional exact-match accuracy cannot catch open-ended semantic drift or retrieval failures. Implementing **Amazon Bedrock Evaluations** (combining retrieval metrics, LLM-as-a-judge, and targeted human evaluation) restores visibility before every release.
:::

## Evaluating traditional NLP vs generative AI models

Evaluating generative AI systems requires separating **surface text overlap**, **semantic equivalence**, **grounding/faithfulness**, and **retrieval precision**.

Classic NLP reference metrics measure lexical overlap against a written golden answer:

- **BLEU (Bilingual Evaluation Understudy)**: Precision-oriented n-gram overlap originally designed for machine translation. Penalizes valid paraphrases that use synonyms instead of reference wording.
- **ROUGE (Recall-Oriented Understudy for Gisting Evaluation)**: Recall-oriented n-gram (`ROUGE-1`, `ROUGE-2`) and longest common subsequence (`ROUGE-L`) overlap widely used for summarization tasks. Like BLEU, ROUGE misses semantic equivalence when wording differs.
- **BERTScore**: Computes cosine similarity between contextual token embeddings from a pre-trained transformer rather than exact word matches, capturing paraphrased meaning while remaining deterministic and automated.
- **Semantic similarity and exact/regex code checks**: Combine embedding cosine similarity with deterministic Python/JSON schema checks for structured fields, IDs, and citations.

When outputs are open-ended reasoning, helpfulness, or tone, lexical metrics fall short. **LLM-as-a-judge** uses a strong evaluator FM (distinct from or larger than the candidate model, using strict scoring rubrics and chain-of-thought justification) to grade candidate responses across dimensions such as correctness, completeness, helpfulness, toxicity, and instruction adherence.

## Amazon Bedrock Evaluations for models and RAG

**Amazon Bedrock Evaluations** provides managed automated and human-in-the-loop evaluation jobs for foundation models (both inside and outside Amazon Bedrock via bring-your-own inference responses) and **Amazon Bedrock Knowledge Bases** / external RAG sources.

Bedrock Evaluations splits generative AI assessment into three core modes:

1. **Automated model evaluation (algorithmic metrics)**: Computes **accuracy**, **toxicity**, and **semantic robustness** (whether minor typos, capitalization shifts, or whitespace perturbations break model consistency) across built-in benchmark datasets or your custom JSONL prompt datasets.
2. **LLM-as-a-judge model evaluation**: Uses a configurable Bedrock judge model to score custom prompt-response pairs against rubric metrics including **Correctness**, **Completeness**, **Faithfulness**, **Helpfulness**, **Relevance**, **Harmfulness**, and **Stereotyping**.
3. **RAG and Knowledge Base evaluation**: Evaluates the **retrieval stage** independently from the **generation stage** (critical because bad answers often come from bad chunk retrieval rather than a weak LLM):
   - **Retrieval-only metrics**: **Context Relevance** (are retrieved chunks actually relevant to the user question?) and **Context Coverage** (do retrieved chunks contain all facts needed to match the ground-truth answer?).
   - **Retrieve-and-generate metrics**: **Faithfulness** (does the generated answer invent claims outside retrieved chunks, causing hallucinations?), **Citation Accuracy / Precision**, **Answer Relevance**, and **Correctness**.

| Evaluation method | Speed and cost | Best measured quality | Key limitation |
|---|---|---|---|
| **BLEU / ROUGE** | Very fast, negligible cost | Translation and extractive summary overlap | Punishes valid paraphrases; blind to factual hallucinations |
| **BERTScore / Semantic Similarity** | Fast automated scoring | Paraphrase similarity to golden reference | Cannot verify factual grounding against retrieved chunks |
| **LLM-as-a-judge (Bedrock Evaluations)** | Moderate cost, scales to thousands | Faithfulness, completeness, correctness, helpfulness, tone | Sensitive to judge rubric design and verbosity bias |
| **Human-in-the-loop (HITL)** | Slowest, highest cost | Subjective brand voice, high-risk medical/legal nuance | Limited throughput; requires inter-annotator agreement |

:::exam-lens Separating RAG retrieval failures from generation failures
On MLA-C02, when a RAG assistant produces wrong answers, you must isolate **retrieval** vs **generation**. Low **Context Relevance** or **Context Coverage** means your chunking, embedding model, hybrid search, or metadata filters failed to fetch the right source text. High Context Coverage paired with low **Faithfulness** means the retriever found the right chunks, yet the FM ignored them or hallucinated extra claims.
:::

## Human-in-the-loop evaluation and continuous RAG monitoring

Automated judges accelerate CI/CD regression gates, yet high-stakes domains (legal contracts, clinical triage, regulatory disclosures) still require **integrated human evaluation frameworks**:

- **Amazon Bedrock Human Evaluation**: Routes sampled prompt-response pairs (or side-by-side Model A vs Model B comparisons) to a **private workforce** of domain SMEs using built-in Likert rating, thumbs up/down, and ranking templates.
- **SageMaker Ground Truth / A2I (Amazon Augmented AI)**: Integrates human review directly into production workflows whenever automated confidence or guardrail risk scores fall below threshold, feeding verified corrections back into golden evaluation datasets.

For **continuous RAG system monitoring**, capture query-retrieval-response traces, track retrieval latency, monitor empty-retrieval rates (zero chunks passing similarity thresholds), run scheduled nightly Bedrock Evaluation jobs over sampled production traces, and alert via CloudWatch when **Faithfulness** or **Context Relevance** drops below release baselines.

## Explaining model outputs with Amazon SageMaker Clarify

While Bedrock Evaluations grades text quality and RAG faithfulness, **Amazon SageMaker Clarify** explains *why* traditional ML and natural language models made individual predictions and measures **post-training fairness**:

- **SHAP (SHapley Additive exPlanations)**: Computes KernelSHAP (model-agnostic for tabular, text, or image inputs) and TreeSHAP (fast exact explanations for XGBoost/LightGBM) showing both **global feature importance** across an evaluation dataset and **local per-prediction attributions** (for example, explaining exactly how `debt_to_income` and `late_payments` pushed one loan application toward rejection).
- **Text and image explainability**: For NLP classifiers, Clarify masks tokens/sentences to highlight which phrases drove sentiment or classification; for vision models, it applies perturbation-based saliency masks over image superpixels.
- **Post-training bias metrics**: Evaluates trained model outputs across protected facets (`Disparate Impact (DI)`, `Difference in Positive Proportions in Predicted Labels (DPPL)`, `Equal Opportunity Difference`, and `Counterfactual Fliptest`) to verify bias mitigation held after training.

```bash
# Create an Amazon Bedrock automated LLM-as-a-judge evaluation job for a Knowledge Base
aws bedrock create-evaluation-job \
  --job-name legal-rag-nightly-eval-v4 \
  --role-arn arn:aws:iam::111122223333:role/BedrockEvalRole \
  --application-type RagEvaluation \
  --evaluation-config '{
    "automated": {
      "datasetMetricConfigs": [{
        "taskType": "QuestionAndAnswer",
        "dataset": {
          "name": "legal-golden-200",
          "datasetLocation": {"s3Uri": "s3://legal-eval-us-east-1/golden/legal_200.jsonl"}
        },
        "metricNames": [
          "Builtin.Faithfulness",
          "Builtin.Correctness",
          "Builtin.ContextRelevance",
          "Builtin.ContextCoverage"
        ]
      }],
      "evaluatorModelConfig": {
        "bedrockEvaluatorModels": [{"modelIdentifier": "anthropic.claude-sonnet-4-20250514-v1:0"}]
      }
    }
  }' \
  --inference-config '{"ragConfigs":[{"knowledgeBaseConfig":{"retrieveAndGenerateConfig":{"type":"KNOWLEDGE_BASE","knowledgeBaseConfiguration":{"knowledgeBaseId":"KBLEGAL99","modelArn":"arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0"}}}}]}' \
  --output-data-config '{"s3Uri":"s3://legal-eval-us-east-1/reports/"}'
```

And to log reproducible evaluation experiments alongside prompt versions, tag every evaluation run with its exact **Bedrock Prompt Management** version ARN and Knowledge Base configuration ID in MLflow on SageMaker AI.

:::warning Judge model circularity and verbosity bias
Avoid using the exact same small candidate model to judge itself. Use a stronger independent judge model on Bedrock Evaluations, keep a deterministic golden dataset of 150 to 300 expert-verified questions for regression checks, and periodically calibrate LLM-as-a-judge scores against blind human SME ratings.
:::

:::predict Predict before checking: after changing chunk size in a Bedrock Knowledge Base, your evaluation report shows `ContextCoverage` dropped from `0.91` to `0.58`, while `Faithfulness` remained `0.95`. Where is the bug, and what should you tune?
The **retrieval stage** broke, not the LLM generator. The model stayed faithful to whatever chunks it received (`0.95`), yet the retriever failed to include key statutory caveats (`ContextCoverage = 0.58`). Increase `numberOfResults`, switch to **hierarchical chunking** or add a **reranker**, and verify metadata filters.
:::

## Fixing the legal assistant release gate

Putting **Amazon Bedrock Evaluations** ahead of production promotion prevents silent regressions:

- **Golden RAG suite**: Maintain a 200-question SME-curated JSONL evaluation dataset containing queries, expected statutory facts, and reference answers.
- **Automated CI/CD gate**: Run Bedrock `RagEvaluation` with `Builtin.ContextRelevance`, `Builtin.ContextCoverage`, `Builtin.Faithfulness`, and `Builtin.Correctness` on every prompt or chunking change, blocking promotion whenever retrieval coverage or faithfulness regresses.
- **SME calibration**: Schedule monthly **human-in-the-loop** reviews on 50 sampled production interactions to catch nuanced legal phrasing errors early.
