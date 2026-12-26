---
id: aip-l-5.1
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-5.1]
lang: en
title: "Evaluating models and RAG: automatic jobs, LLM-as-a-judge, and knowledge base evaluation"
summary: "Designing systematic evaluation pipelines in Amazon Bedrock using programmatic model evaluations, LLM-as-a-judge scoring, RAG evaluations, and S3 evaluation reports."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources"
    checked: 2026-12-06
    expect: ["semantic robustness", "Programmatic model evaluation jobs"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-automatic.html
    title: "Creating an automatic model evaluation job in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["automatic model evaluation job", "prompt datasets"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-judge.html
    title: "Evaluate model performance using another LLM as a judge"
    checked: 2026-12-06
    expect: ["generator model", "evaluator model"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
    title: "Evaluate the performance of RAG sources using Amazon Bedrock evaluations"
    checked: 2026-12-06
    expect: ["Retrieve only", "Retrieve and generate"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-evaluation-report.html
    title: "Review model evaluation job reports and metrics in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Model evaluation home page", "Amazon S3 bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A compliance engineering team plans to upgrade both the foundation model and the retrieval backend powering an internal policy assistant. Stakeholders are dissatisfied with ad hoc spot checks because manual demos fail to show whether wrong answers come from irrelevant retrieved passages or weak model synthesis. Furthermore, the team wants to compare an Amazon Bedrock foundation model against a customized model and an external model running outside Bedrock, then store auditable reports for governance review. You must choose the right Amazon Bedrock evaluation workflows to benchmark the models and RAG pipeline objectively.
:::

## What you need to know

### Programmatic model evaluation jobs

Amazon Bedrock evaluations provide structured workflows to assess models and Retrieval Augmented Generation (RAG) sources both inside and outside Amazon Bedrock. Programmatic (automatic) model evaluation jobs compute scores quickly across a task so you can benchmark candidates without human labeling. You can run an automatic evaluation against a built-in dataset or supply your own custom prompt dataset tailored to your domain, measuring computed properties such as semantic robustness.

Evaluation jobs in Amazon Bedrock support six model categories:

- **Foundation models** hosted on Amazon Bedrock.
- **Amazon Bedrock Marketplace models**.
- **Customized foundation models** (for example fine-tuned models).
- **Imported foundation models**.
- **Prompt routers** for intelligent routing configurations.
- **Models with Provisioned Throughput**.

Because automatic jobs compute repeatable scores over fixed prompt datasets, they fit early candidate screening, regression checks after prompt or model updates, and side-by-side multi-model comparisons on cost versus quality.

### LLM-as-a-judge evaluations

When rigid string metrics cannot judge open-ended answer quality, a model evaluation job that uses a judge model pairs a **generator model** with an **evaluator model** (a second LLM). You supply prompts in a dataset, the generator model produces responses, and the evaluator model scores each prompt-response pair and writes a natural-language explanation for the score.

Two architectural options make LLM-as-a-judge flexible across hybrid environments:

- **Evaluating external models without re-running inference.** Instead of selecting an Amazon Bedrock generator model, you can bring your own inference response data inside the prompt dataset for a non-Amazon Bedrock model. When response data is supplied, Amazon Bedrock skips the model invocation step and sends your responses directly to the evaluator model.
- **OpenAI Responses API support via CLI and API.** Generator models invoked through the OpenAI Responses API on the `bedrock-mantle` endpoint are supported in evaluation jobs through the AWS CLI and Amazon Bedrock API, though the Amazon Bedrock console does not support selecting them.

You can select from Amazon Bedrock's built-in metrics (each backed by a dedicated evaluator prompt) or define custom metrics tailored to your business rules. Supported evaluator models span Amazon Nova (for example `amazon.nova-pro-v1:0`, `amazon.nova-micro-v1:0`, `amazon.nova-premier-v1:0`, `amazon.nova-2-lite-v1:0`), Anthropic Claude (including Claude 3.5, 3.7, Haiku, Sonnet 4/4.5/4.6, and Opus 4.5/4.6/4.7/4.8), Meta Llama (`meta.llama3-1-70b-instruct-v1:0`, `meta.llama3-3-70b-instruct-v1:0`), Mistral Large (`mistral.mistral-large-2402-v1:0`, `mistral.mistral-large-2407-v1:0`), and OpenAI GPT (`openai.gpt-5.4`, `openai.gpt-5.5`), with cross-Region inference profiles also supported. Note that the built-in and custom evaluator lists differ slightly (for instance, `mistral.mistral-large-2407-v1:0` and `meta.llama3-3-70b-instruct-v1:0` appear in the custom metrics evaluator list). In the console, the metrics summary card displays a score histogram alongside explanations for the first five prompts in your dataset, while the full report is saved to S3.

### RAG evaluation: retrieve only versus retrieve and generate

Evaluating an entire RAG assistant only at the final answer hides whether failures happen during vector retrieval or during text generation. Amazon Bedrock RAG evaluations use LLMs to compute metrics for both Amazon Bedrock Knowledge Bases and external RAG sources (again by supplying your own inference response data). Your evaluation dataset supplies user queries paired with ground truth, meaning the expected retrieved texts and expected responses, so the evaluator can measure alignment against known answers.

Bedrock supports two distinct RAG evaluation modes:

- **Retrieve only.** Evaluates solely the passages returned by your Amazon Bedrock Knowledge Base or external RAG source against expected retrieved texts. Use this mode when tuning chunking, embeddings, k-NN parameters, or reranking without paying for or conflating generator FM behavior.
- **Retrieve and generate.** Evaluates both the retrieved passages and the summaries generated by the response generator model (or your external RAG response data). Use this mode before release to validate end-to-end groundedness, usefulness, and model-retrieval synergy.

### Reviewing evaluation reports and metrics

Once an evaluation job finishes and its status changes to `Ready` in the Model evaluations table on the Model evaluation home page, you can inspect scores and explanations directly in the Amazon Bedrock console or download the complete output artifacts from the Amazon S3 bucket specified at job creation. Keeping full evaluation reports in S3 enables automated quality gates, historical comparisons across model releases, and stakeholder reporting on quality, latency, and token efficiency.

| Evaluation mode | Evaluates | Key inputs required | Best used when |
|---|---|---|---|
| Programmatic automatic evaluation | Single model on built-in or custom dataset | Built-in or custom prompt dataset | Fast baseline screening and semantic robustness checks |
| LLM-as-a-judge (built-in metrics) | Generator responses scored by judge LLM | Prompt dataset (plus optional external responses) | Scoring open-ended responses with standard criteria |
| LLM-as-a-judge (custom metrics) | Generator responses against domain rubric | Prompt dataset and custom metric definition | Enforcing specialized business or compliance rubrics |
| RAG evaluation (Retrieve only) | Knowledge Base or external retriever chunks | Queries plus ground truth expected retrieved texts | Isolating retrieval quality from FM generation |
| RAG evaluation (Retrieve and generate) | Retrieved chunks plus generated summaries | Queries, ground truth texts, and expected responses | Validating full end-to-end RAG accuracy |

## How it works in practice

Before launching a Bedrock RAG and LLM-as-a-judge evaluation suite, the compliance team writes a Python script to validate their ground-truth dataset and prepare candidate generator-evaluator pairings using supported model identifiers before uploading the dataset to Amazon S3:

```python
import json

SUPPORTED_BUILT_IN_JUDGES = {
    "amazon.nova-pro-v1:0",
    "anthropic.claude-sonnet-4-20250514-v1:0",
    "meta.llama3-1-70b-instruct-v1:0",
}

def build_rag_eval_record(query, expected_contexts, expected_answer, external_response=None):
    if not query or not expected_contexts or not expected_answer:
        raise ValueError("RAG evaluation requires query, expected contexts, and expected answer.")
    record = {
        "query": query,
        "groundTruthContexts": expected_contexts,
        "groundTruthAnswer": expected_answer,
    }
    if external_response is not None:
        record["externalModelResponse"] = external_response
    return record

def validate_judge_selection(generator_id, evaluator_id):
    if generator_id == evaluator_id:
        raise ValueError("Select two different models for generator and evaluator.")
    if evaluator_id not in SUPPORTED_BUILT_IN_JUDGES:
        raise ValueError(f"Unsupported judge model: {evaluator_id}")
    return {"generator": generator_id, "evaluator": evaluator_id}

sample = build_rag_eval_record(
    query="What is the retention window for audit logs?",
    expected_contexts=["Audit logs must be retained for seven years in immutable storage."],
    expected_answer="Audit logs are retained for seven years in immutable storage.",
)
pair = validate_judge_selection(
    generator_id="amazon.nova-2-lite-v1:0",
    evaluator_id="anthropic.claude-sonnet-4-20250514-v1:0",
)
print(json.dumps({"pair": pair, "sample": sample}, indent=2))
```

The team runs a **Retrieve only** evaluation first to compare two Knowledge Base configurations and confirm retrieval alignment against `groundTruthContexts`. After locking in the higher-scoring retriever, they run a **Retrieve and generate** evaluation across their Bedrock generator candidates, and an LLM-as-a-judge job with pre-captured responses from their external model. In the console, they inspect the histogram and the first five prompt explanations on the metrics summary card, then download the full S3 reports once job status turns `Ready` to select the model with the strongest score-to-cost balance.

:::predict A RAG evaluation gives strong retrieve-only relevance scores, but the retrieve-and-generate run has weak groundedness. Which stage should the reviewer examine first?
Review the generated answers against the retrieved passages and inspect the generation configuration. Retrieval relevance indicates that useful context arrived, while weak groundedness points to how the response used that context. Keep the two evaluation stages separate when locating the regression.
:::

:::warning Common pitfalls
- **Running only end-to-end RAG evaluation when debugging bad answers.** Skipping a Retrieve-only job makes it impossible to tell whether errors stem from missing retrieved chunks or generator hallucinations.
- **Omitting ground truth from RAG evaluation datasets.** RAG evaluations require expected retrieved texts and expected responses so the evaluator can verify alignment.
- **Expecting the console to show explanations for every prompt.** The metrics summary card displays explanations only for the first five prompts in the dataset; retrieve the full results from Amazon S3.
- **Trying to select an OpenAI Responses API generator in the Bedrock console.** Models invoked via the OpenAI Responses API on `bedrock-mantle` are supported in evaluation jobs only via the AWS CLI and Bedrock API.
- **Re-invoking an external model unnecessarily.** When evaluating a non-Bedrock model, include its inference response data in the prompt dataset so Bedrock skips model invocation and evaluates directly.
:::

:::exam-lens Exam focus
- Distinguish automatic model evaluation (built-in or custom prompt datasets, metrics such as semantic robustness) from LLM-as-a-judge (two models: generator and evaluator, built-in vs custom metrics, console histogram + first 5 explanations vs full S3 report).
- Know how to evaluate non-Bedrock models and external RAG sources by bringing your own inference response data so Bedrock skips invocation.
- Know when to choose Retrieve-only versus Retrieve-and-generate RAG evaluation and the ground-truth requirement.
- Remember the six Bedrock model types supported as generator models and where the full evaluation output lives once job status is `Ready`.
:::

## Summary

- Amazon Bedrock evaluations benchmark Bedrock models, customized or imported models, prompt routers, Provisioned Throughput models, Knowledge Bases, and external models or RAG sources.
- Programmatic evaluation jobs compute metrics such as semantic robustness using built-in or custom prompt datasets.
- LLM-as-a-judge pairs a generator model (or supplied external response data) with a supported evaluator model to return scores and explanations under built-in or custom metrics.
- RAG evaluations split into **Retrieve only** (isolating chunk retrieval against expected texts) and **Retrieve and generate** (evaluating full end-to-end responses).
- Once a job reaches `Ready`, summary histograms and the first five explanations appear in the console, while the complete report resides in your Amazon S3 bucket.
