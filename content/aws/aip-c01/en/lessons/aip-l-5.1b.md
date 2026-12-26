---
id: aip-l-5.1b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-5.1]
lang: en
title: "Human evaluation, prompt testing, and online A/B testing with production variants"
summary: "Validating GenAI changes across human-based evaluation jobs, Prompt management version testing, and SageMaker AI multi-variant A/B testing with controlled traffic shifts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
    title: "Creating a model evaluation job that use human workers in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["human workers", "Manage a work team"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
    title: "Test a prompt using Prompt management"
    checked: 2026-12-06
    expect: ["promptVariables field", "Create version"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-ab-testing.html
    title: "Testing models with production variants"
    checked: 2026-12-06
    expect: ["TargetVariant parameter", "production variants"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial advisory team is preparing two updates: a revised customer-facing prompt template in Amazon Bedrock Prompt management and a newly fine-tuned model deployed on Amazon SageMaker AI. Automatic evaluation jobs showed promising scores, yet product reviewers flagged subtle tone and formatting regressions that automated evaluators missed. At the same time, platform reliability engineers refuse to switch 100 percent of live traffic to the new SageMaker model at once without verifying production latency and accuracy first. You need to combine human evaluation, repeatable prompt testing, and controlled multi-variant A/B testing to validate both updates safely.
:::

## What you need to know

### Human-based model evaluation jobs

Automatic metrics and LLM judges accelerate screening, but they cannot always capture domain nuance, brand voice, or subtle compliance expectations. Amazon Bedrock supports model evaluation jobs that use human workers, allowing either your own company employees or industry subject-matter experts to review outputs and provide ratings and preferences.

Setting up a human-based evaluation job in Amazon Bedrock involves three operational pieces:

- **Work team management.** You create and manage a work team of human evaluators inside Amazon Bedrock before assigning tasks.
- **Custom prompt dataset.** Human evaluation jobs use a custom prompt dataset tailored to the prompts and scenarios your reviewers must judge.
- **Job lifecycle operations.** Once created, you can list running or completed human evaluation jobs, stop a job early if needed, delete obsolete jobs, and review finished results in the Amazon Bedrock console or in Amazon S3.

### Testing prompts in Amazon Bedrock Prompt management

Before promoting prompt edits toward production, Amazon Bedrock Prompt management lets you test both the mutable `Prompt draft` and immutable `Versions` from the console or via API. In the console Prompt builder, you select a model in the `Configurations` pane, enter values in `Test variables`, and choose `Run` in the `Test window` pane. Note that test variable values are temporary and are not saved when you save the prompt. When a draft behaves as expected, choose `Create version` to produce an immutable snapshot for production use.

You can also test a managed prompt across three runtime integration paths:

- **Direct runtime API calls.** Pass the prompt's ARN (including version) in the `modelId` parameter of `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, or `ConverseStream`, and supply variable values in `promptVariables` (`{"variable_name": {"text": "value"}}`). Because `messages` and `system` live inside the prompt template, you omit them when invoking the prompt directly.
- **Prompt management restrictions on `Converse` and `ConverseStream`.** You cannot pass `additionalModelRequestFields`, `inferenceConfig`, `system`, or `toolConfig` alongside a managed prompt ARN. Any `messages` you include are appended after the messages already defined in the prompt. If you pass `guardrailConfig`, the guardrail evaluates the entire prompt, unless you use `guardContent` blocks inside `ContentBlock` to restrict guardrail evaluation strictly to those blocks.
- **Flows and agents.** Inside a flow, include a `PromptNode` referencing `promptArn` via `CreateFlow` or `UpdateFlow` and test with `InvokeFlow`. With an agent, import the prompt and version in the console test window or pass the prompt text into `inputText` on `InvokeAgent`.

### Online A/B testing with SageMaker AI production variants

Offline tests cannot measure real production traffic patterns, latency under live payloads, or user behavior. When hosting models on Amazon SageMaker AI, multi-variant endpoints let you deploy multiple `production_variant` configurations behind a single endpoint, each referencing its own model artifact, container image, instance type, and initial instance count.

SageMaker AI supports two ways to route requests during validation:

- **Weighted traffic distribution.** Assign `initial_weight` to each variant in the endpoint configuration (`create_endpoint_config` or `endpoint_from_production_variants`). Setting `initial_weight=1` on both `Variant1` and `Variant2` splits incoming requests 50/50 (`1/2` each).
- **Direct variant targeting.** Specify `TargetVariant` in an `InvokeEndpoint` call to force that request onto a specific variant, overriding the random traffic split. This lets QA suites or internal canary clients test `Variant2` before exposing general users to it.

Each inference response identifies the variant that served it, and SageMaker AI emits CloudWatch metrics such as `Latency` and `Invocations` per variant. After comparing business and ML metrics (such as accuracy, precision, recall, F1 score, and ROC/AUC) between `Variant1` and `Variant2`, you shift traffic incrementally using `UpdateEndpointWeightsAndCapacities` (for example from 50/50 to 25/75, and finally 0/100) without re-creating or interrupting the endpoint. Once `Variant2` handles 100 percent of traffic cleanly, you can safely update the endpoint and delete `Variant1`.

### Regression testing and quality gates across versions

Production GenAI pipelines should pair immutable artifacts with repeatable checks before promotion. By freezing prompt edits with `Create version`, running automated test suites over fixed `promptVariables` against `Converse`, routing subtle edge cases through human-based evaluation work teams, and gating live SageMaker rollouts behind `TargetVariant` smoke tests and weighted `UpdateEndpointWeightsAndCapacities` shifts, teams enforce consistent quality gates across every release.

| Validation mechanism | Target artifact | Traffic or dataset | Key control parameter or operation |
|---|---|---|---|
| Prompt management console test | `Prompt draft` or `Versions` | Temporary `Test variables` | `Create version` after `Run` passes |
| Prompt management `Converse` test | Managed prompt ARN (`prompt/ID:VERSION`) | Automated `promptVariables` suite | `modelId` set to prompt ARN, `promptVariables` |
| Human-based model evaluation | Model outputs on domain tasks | Custom prompt dataset with work team | Manage work team, create/list/stop/delete job |
| SageMaker `TargetVariant` routing | Specific model variant on live endpoint | Isolated test or canary requests | `TargetVariant` in `InvokeEndpoint` |
| SageMaker weighted A/B rollout | Multiple `production_variant` candidates | Live production traffic percentage | `UpdateEndpointWeightsAndCapacities` |

## How it works in practice

The release workflow validates the versioned prompt first using `bedrock-runtime`, then verifies the new SageMaker model variant directly with `TargetVariant` before shifting live production weights with `update_endpoint_weights_and_capacities`:

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")
sm_runtime = boto3.client("sagemaker-runtime", region_name="us-east-1")
sm = boto3.client("sagemaker", region_name="us-east-1")

prompt_resp = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:VERSION",
    promptVariables={
        "customer_tier": {"text": "enterprise"},
        "topic": {"text": "portfolio rebalance"},
    },
)
print("Prompt test output:", prompt_resp["output"]["message"]["content"][0]["text"])

endpoint_name = "advisory-model-ab-endpoint"
variant_resp = sm_runtime.invoke_endpoint(
    EndpointName=endpoint_name,
    ContentType="text/csv",
    Body="0.42,1.18,3.05",
    TargetVariant="Variant2",
)
print("Targeted variant:", variant_resp["InvokedProductionVariant"])

sm.update_endpoint_weights_and_capacities(
    EndpointName=endpoint_name,
    DesiredWeightsAndCapacities=[
        {"VariantName": "Variant1", "DesiredWeight": 25},
        {"VariantName": "Variant2", "DesiredWeight": 75},
    ],
)
```

Before executing the weight update, the team checks per-variant `Invocations` and `Latency` in CloudWatch alongside their accuracy and F1 metrics. When `Variant2` outperforms `Variant1` at 75 percent traffic, they call `update_endpoint_weights_and_capacities` once more with weights `0` and `1` to route 100 percent of requests to `Variant2` before removing `Variant1`.

:::predict A new production variant improves a prompt evaluation score, but reviewers report worse answers on a recurring support case. What should the release owner do before shifting traffic?
Run the same representative support cases against the current and candidate versions, review the human ratings and the failure examples, and hold the traffic shift until the regression is understood. An aggregate score does not establish that the specific case remains acceptable.
:::

```oca-lab
{
  "id": "aip-c01-eval-review-001",
  "type": "branch",
  "title": "Review an evaluation regression",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A retrieve-only run finds relevant support passages, but generated answers have weak groundedness. What should the reviewer inspect next?",
      "choices": [
        {
          "label": "Compare generated answers with the retrieved passages and inspect generation settings.",
          "verdict": "best",
          "outcome": "The review focuses on the stage showing the regression.",
          "explain": "Relevant retrieval results make answer use of context the next useful check.",
          "next": "second"
        },
        {
          "label": "Increase the retrieval result count without reviewing the answers.",
          "verdict": "avoid",
          "outcome": "The weak groundedness remains unexplained.",
          "explain": "The evidence already shows relevant passages were retrieved."
        }
      ]
    },
    "second": {
      "prompt": "A candidate version scores higher overall, but human reviewers find a recurring support case got worse. What is the safe release decision?",
      "choices": [
        {
          "label": "Shift traffic because the aggregate score improved.",
          "verdict": "avoid",
          "outcome": "A case-specific regression may reach users.",
          "explain": "An aggregate score does not resolve a known recurring failure."
        },
        {
          "label": "Hold the shift and compare both versions on the support case.",
          "verdict": "best",
          "outcome": "The release decision uses evidence for the reported regression.",
          "explain": "Review representative cases and human ratings before changing traffic."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming console `Test variables` are saved with the prompt.** Test variable values in Prompt management are temporary and vanish when saving; store regression inputs in your test suite code.
- **Passing `inferenceConfig` or `system` alongside a managed prompt ARN in `Converse`.** Amazon Bedrock rejects `additionalModelRequestFields`, `inferenceConfig`, `system`, and `toolConfig` when `modelId` is a Prompt management ARN.
- **Misunderstanding `guardrailConfig` scope on managed prompts.** Supplying `guardrailConfig` applies the guardrail to the entire prompt unless `guardContent` blocks narrow it to specific `ContentBlock` entries.
- **Modifying endpoint configuration instead of weights during an A/B shift.** Use `UpdateEndpointWeightsAndCapacities` to adjust traffic percentages live without recreating the endpoint.
- **Assuming `TargetVariant` follows the endpoint weight split.** Passing `TargetVariant` on `InvokeEndpoint` overrides random traffic distribution and routes that call solely to the named variant.
:::

:::exam-lens Exam focus
- Know when human-based model evaluation jobs complement automated metrics, and that they require a managed work team and a custom prompt dataset.
- Remember how to invoke a Prompt management prompt via `Converse` (`modelId` set to prompt ARN, `promptVariables` map) and the four forbidden request fields (`additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`).
- Understand SageMaker AI multi-variant A/B testing: equal `initial_weight` splits traffic evenly, `TargetVariant` overrides weighted routing for direct invocation, and `UpdateEndpointWeightsAndCapacities` shifts traffic live (e.g., 50/50 to 25/75 to 0/100) without endpoint downtime.
- Know how CloudWatch per-variant `Latency` and `Invocations` confirm traffic distribution and performance before retiring an older variant.
:::

## Summary

- Human-based model evaluation jobs in Amazon Bedrock use managed work teams and custom prompt datasets when expert human judgment is needed.
- Prompt management lets you test drafts with temporary variables, snapshot immutable versions with `Create version`, and invoke versions via `Converse`, Flows (`PromptNode`), or `InvokeAgent`.
- Invoking a managed prompt in `Converse` requires omitting `system`, `inferenceConfig`, `toolConfig`, and `additionalModelRequestFields`, while appending any extra `messages`.
- SageMaker AI production variants enable zero-downtime A/B testing via initial traffic weights, `TargetVariant` overrides, CloudWatch per-variant metrics, and live `UpdateEndpointWeightsAndCapacities` shifts.
