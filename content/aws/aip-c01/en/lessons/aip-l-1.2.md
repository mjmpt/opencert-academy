---
id: aip-l-1.2
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.2]
lang: en
title: "Selecting foundation models, lifecycle planning, evaluation, and prompt routing"
summary: "Choosing and comparing Amazon Bedrock foundation models using lifecycle states, evaluation jobs, and intelligent prompt routing for quality and cost optimization."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-lifecycle.html
    title: "Model lifecycle"
    checked: 2026-12-06
    expect: ["GetFoundationModel", "15 days of inactivity"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
    title: "Understanding intelligent prompt routing in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["response quality difference", "CreatePromptRouter"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources"
    checked: 2026-12-06
    expect: ["judge model", "built-in dataset"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/models-supported.html
    title: "Supported foundation models in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["models at a glance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software-as-a-service team operates a document triage pipeline that currently sends every prompt to a single flagship foundation model in `us-east-1`. Last quarter, an older model version entered deprecation with little lead time for the product team, and monthly inference bills doubled as simple classification traffic grew. The lead architect must establish a formal selection process that tracks Regional and feature availability, automates lifecycle checks, evaluates candidate models rigorously, and routes simpler prompts to lower-cost models without sacrificing answer quality.
:::

## What you need to know

### Checking model support, features, and Region availability

Before selecting a foundation model, verify three baseline constraints: supported Regions, supported modalities, and feature compatibility (such as streaming, customization, or prompt routing). In Amazon Bedrock documentation, details on model IDs, supported Regions, modalities, inference parameters, and feature support are consolidated in the models at a glance reference.

Programmatically, you can inspect available models and metadata using the `ListFoundationModels` and `GetFoundationModel` APIs. Always check model cards for provider-specific capabilities and lifecycle commitments before locking a model ID into production configuration.

### Model lifecycle states and migration planning

Every foundation model launched on Amazon Bedrock on or after September 7, 2026 follows a three-state lifecycle exposed in the console and in the `modelLifecycle` field returned by `GetFoundationModel` and `ListFoundationModels`:

- **Active.** The provider actively supports this version. Use Active models for all new workloads.
- **Legacy.** The model is scheduled for retirement. Model cards specify an "EOL no sooner than date" and a Legacy notice period of either 6 months (most models) or 45 days. Once Legacy begins, new customers cannot adopt the model, existing customers may lose access after 15 days of inactivity, and you cannot create new Provisioned Throughput endpoints or new fine-tuning jobs on that model. If you customized the model before it entered Legacy, you can still use existing on-demand or Provisioned Throughput endpoints and create a new custom model deployment for on-demand inference.
- **End-of-Life (EOL).** The model is removed from all AWS Regions and requests fail unless you have a private arrangement with the provider. Migration does not happen automatically.

Bedrock lifecycle dates are specific to AWS and can differ from dates published directly by providers such as Anthropic or Cohere; only the dates on the Amazon Bedrock model card govern Bedrock usage. Note also that GPT-6.1 Sol follows OpenAI's first-party deprecation notice periods and lifecycle terms without a separate Bedrock minimum-availability date.

### Comparing models with Amazon Bedrock evaluations

Selecting between candidate models requires empirical testing on your tasks rather than guesswork. Amazon Bedrock provides four evaluation modes covering foundation models, Marketplace models, customized FMs, imported FMs, prompt routers, and models with Provisioned Throughput:

- **Programmatic automatic evaluations.** Compute metrics such as semantic robustness using either an available built-in dataset or your own custom prompt dataset tailored to the task.
- **Judge model evaluations.** Use a second LLM as a judge model to score responses quickly and provide a written explanation for each score.
- **Human-worker evaluations.** Route outputs to internal employees or industry subject-matter experts to collect ratings and preferences when nuance or domain judgment matters.
- **RAG evaluations using LLMs.** Measure both retrieval relevance and response generation quality for a knowledge base or external RAG source by supplying queries paired with ground truth expected passages and answers.

| Evaluation or selection tool | Primary purpose | Inputs required | Best use case |
|---|---|---|---|
| Programmatic evaluation | Computed accuracy and robustness scores | Built-in dataset or custom prompt dataset | Fast regression checks across candidate FMs |
| LLM-as-a-judge evaluation | Automated quality scoring with explanations | Prompt dataset and judge model | Scaling qualitative grading without human bottlenecks |
| Human-worker evaluation | Domain expert ratings and preferences | Prompts and workforce team | Tone, safety, and high-stakes domain nuance |
| RAG evaluation | Retrieval and generation alignment | Queries plus ground truth texts and answers | Validating knowledge base end-to-end quality |
| Intelligent prompt routing | Dynamic per-request quality/cost routing | Exactly two models in the same family | Mixed simple and complex English prompts |

### Intelligent prompt routing for quality and cost

When incoming traffic mixes easy and hard requests, calling one expensive model for everything wastes budget. Amazon Bedrock intelligent prompt routing provides a single serverless endpoint that predicts response quality for each request and routes between two foundation models within the same model family.

You can start with out-of-the-box default prompt routers (which use select Amazon Nova and Meta Llama models depending on the Region) or build configured prompt routers using `CreatePromptRouter`, `GetPromptRouter`, `ListPromptRouters`, and `DeletePromptRouter`. A configured router requires exactly two models from the same family: a reliable baseline **fallback model** and a second model to improve accuracy or cut cost. You define a routing criterion called the **response quality difference**. For example, if Amazon Nova Lite is the fallback model and you set a 10% response quality difference, the router sends the prompt to Amazon Nova Pro only when Nova Pro's predicted quality exceeds Nova Lite's by more than 10%.

Prompt routers support both single-Region model ARNs and cross-Region inference profile prefixes (such as `us.` or `apac`). However, note three documented limitations: intelligent prompt routing is optimized only for English prompts, it cannot adjust routing decisions based on your application-specific performance data, and routing effectiveness depends on the initial training data, so specialized domains should always be tested in the playground and evaluated before production rollout.

## How it works in practice

The SaaS team implements two controls: checking `modelLifecycle` before adopting any model, and creating a configured prompt router in `us-east-1` that pairs Amazon Nova Lite (`amazon.nova-lite-v1:0`) as the fallback model with Amazon Nova Pro (`amazon.nova-pro-v1:0`) for complex triage prompts.

First, inspect model lifecycle status with the AWS CLI:

```bash
aws bedrock list-foundation-models \
  --region us-east-1 \
  --query "modelSummaries[*].{id:modelId,lifecycle:modelLifecycle.status}"
```

Next, create a configured prompt router using the `create-prompt-router` CLI command, setting `responseQualityDifference` and specifying both models in the Amazon Nova family:

```bash
aws bedrock create-prompt-router \
  --region us-east-1 \
  --prompt-router-name saas-triage-router \
  --models '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0"}]' \
  --fallback-model '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-lite-v1:0"}]' \
  --routing-criteria '{"responseQualityDifference": 0.5}'
```

After creating the router, test sample triage prompts in the playground and submit the prompt router itself as the target in a Bedrock model evaluation job. The inference response metadata reports which model handled each prompt so the team can tune `responseQualityDifference` based on measured quality and cost.

:::predict Two candidate models meet latency targets, but one has stronger evaluation results on the team reviewed support cases. What should the team do before routing traffic?
Confirm that the evaluation cases represent the workload and required response behavior, then compare cost and quality under the same conditions. Configure routing only if its supported model choices and observed quality difference meet the application acceptance criteria, and document a tested fallback.
:::

The evaluation set should represent the decisions the application must make, not just prompts that favor one candidate. For each case, preserve the input, expected behavior, scoring rubric, and any safety or formatting requirement. Compare the candidate models on the same set. A lower average cost is not a win if the model misses a required answer condition, and a higher score on a small set does not establish performance for unrepresented requests. Have subject matter reviewers resolve ambiguous scoring criteria before using results to choose a model.

Lifecycle planning belongs beside evaluation. Record the model identifier and lifecycle state that the application depends on, then set an owner to review notices and test a replacement path. Prompt routing can send requests among supported models based on the configured routing behavior, but the team still needs to measure whether the quality difference and cost behavior fit its own workload. Keep fallback behavior explicit. If a routed model cannot serve the request, the application should report a controlled failure or use a reviewed alternative rather than silently changing the expected response contract.

:::warning Common pitfalls
- **Assuming Amazon Bedrock automatically migrates EOL models.** Once a model passes its EOL date, it is removed from all AWS Regions and API calls fail until you update your workload to an Active model.
- **Relying on external provider deprecation calendars.** Provider announcements can differ from Amazon Bedrock model cards; track the Bedrock model card and `modelLifecycle` field.
- **Attempting new fine-tuning or Provisioned Throughput on Legacy models.** Both are blocked once a model enters Legacy, and inactive accounts risk losing access after 15 days.
- **Using intelligent prompt routing for non-English or highly specialized traffic without testing.** Prompt routing is optimized only for English prompts and cannot adapt dynamically from your application telemetry.
- **Mixing models from different families in a prompt router.** A configured prompt router requires exactly two models within the same model family.
:::

:::exam-lens Exam focus
- Know the three `modelLifecycle` states (`Active`, `Legacy`, `EOL`), the 6-month and 45-day Legacy periods, the 15-day inactivity rule, and what remains allowed for previously customized Legacy models.
- Match evaluation modes to requirements: built-in or custom datasets for programmatic metrics, a second LLM as a judge model for scored explanations, human workers for expert judgment, and ground truth datasets for RAG evaluation.
- Understand `CreatePromptRouter` mechanics: fallback model baseline, `responseQualityDifference` threshold, single-Region vs cross-Region profile support, and the two-model same-family rule.
- Remember that `GetFoundationModel` and `ListFoundationModels` expose lifecycle status programmatically, while models at a glance lists Region, modality, and feature support.
:::

## Summary

- Verify Regional availability, modalities, and feature support in models at a glance and via `GetFoundationModel` or `ListFoundationModels` before selecting a model.
- Monitor the `modelLifecycle` field and model cards to migrate off Legacy models before their EOL date and avoid the 15-day inactivity cutoff.
- Compare candidate models and prompt routers objectively using Amazon Bedrock programmatic, LLM-as-a-judge, human-worker, and RAG evaluations.
- Use default or configured intelligent prompt routers (`CreatePromptRouter`) to route English requests dynamically within a model family using a fallback model and `responseQualityDifference`.
