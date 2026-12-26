---
id: aip-l-1.6b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.6]
lang: en
title: "Prompt Management, versioning, guardrails and CloudTrail auditing"
summary: "Creating parameterized prompts with variants, testing with Converse and Flows, deploying immutable snapshots with versions, and auditing usage and guardrails in CloudTrail."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management.html
    title: "Construct and store reusable prompts with Prompt management in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Prompt variant", "Prompt builder"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
    title: "Test a prompt using Prompt management"
    checked: 2026-12-06
    expect: ["promptVariables field", "guardrailConfig field"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
    title: "Deploy a prompt to your application using versions in Prompt management"
    checked: 2026-12-06
    expect: ["draft version", "snapshot of your prompt"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
    title: "Monitor Amazon Bedrock API calls using CloudTrail"
    checked: 2026-12-06
    expect: ["advanced event selectors", "stream-completion event"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software platform team currently hardcodes system instructions and model settings inside six microservice repositories. Every time a product manager asks to adjust tone, switch to a newer model, or tighten safety filtering, engineers must edit code, rebuild containers, and redeploy all six services. Meanwhile, security auditors asked for proof of which prompt version ran in production, which IAM principal invoked it, and whether Amazon Bedrock Guardrails intervened during streaming calls. You must centralize prompts using Amazon Bedrock Prompt management, separate draft testing from versioned production releases, attach guardrails consistently, and configure AWS CloudTrail logging so auditors get accurate invocation and guardrail records.
:::

## What you need to know

### Centralizing prompts, variables and variants

Amazon Bedrock **Prompt management** lets teams create, edit, store, and reuse prompts across workflows without embedding prompt text in application code. When authoring a prompt in the **Prompt builder** visual interface (or via API), you select a model, inference profile, or agent, configure inference parameters, and insert **variables** as runtime placeholders.

Key building blocks in Prompt management include:

- **Variable.** A placeholder embedded in the prompt template so callers can supply different runtime values across use cases without duplicating templates.
- **Prompt variant.** An alternative configuration of the same prompt that varies the message text, the target model, or the inference configurations. You can run variants side by side during testing and save the variant that performs best.
- **Integration paths.** Once saved, you can invoke a managed prompt directly during model inference (`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, or `ConverseStream`) by passing its ARN in `modelId`, or attach it inside an Amazon Bedrock Flow using a `PromptNode`.

### Testing prompts and attaching guardrails

During development, you iterate on a prompt in Prompt builder by picking a model in the Configurations pane, entering temporary values in the Test variables pane, and clicking Run. Note that test variable values entered in the console are temporary and are not saved when you save the prompt.

When testing or invoking a managed prompt through the Amazon Bedrock runtime API (`Converse`, `ConverseStream`, `InvokeModel`, or `InvokeModelWithResponseStream`), pass the prompt ARN (including the version) in the `modelId` parameter and supply variable values in `promptVariables`. Because the template already defines the system instructions and base messages, specific restrictions apply when calling `Converse` or `ConverseStream` with a managed prompt:

- You cannot pass `additionalModelRequestFields`, `inferenceConfig`, `system`, or `toolConfig` in the runtime call, because those belong to the managed prompt configuration.
- If you include a `messages` field in the request, those messages are appended after the messages stored in the managed prompt.
- If you include the `guardrailConfig` field, the guardrail evaluates the entire prompt; if you instead include `guardContent` blocks inside `ContentBlock`, the guardrail evaluates only those marked blocks.

You can also test prompts inside a flow (`CreateFlow` or `UpdateFlow` with a `PromptNode` specifying `promptArn`, followed by `InvokeFlow`) or import a prompt when testing an agent (`InvokeAgent` with `inputText`).

### Versioning and deployment lifecycle

Saving a prompt creates or updates a **draft version** (working draft) where authors can freely modify prompt messages, variants, and inference settings. When a configuration meets quality criteria, you create a **version**, which captures an immutable snapshot of your prompt at that point in time.

| Artifact | Mutability | Typical use | Operational benefit |
|---|---|---|---|
| Draft version | Mutable working copy | Authoring prompts, comparing variants, testing temporary variables | Safe iteration without affecting live applications |
| Prompt version | Immutable snapshot | Production `Converse` or `InvokeModel` calls via versioned ARN | Reproducible behavior and fast switching between snapshots |
| Prompt variant | Alternative config within prompt | Side-by-side comparison of text, model, or parameters | Data-driven selection before publishing a version |

Creating numbered versions lets you compare versions side by side, point different application environments at specific version ARNs, switch quickly between known-good configurations, and delete obsolete versions without touching the active draft.

### Auditing usage and guardrails with CloudTrail

AWS CloudTrail captures Amazon Bedrock API activity from both the console and SDKs, showing who made each call (`userIdentity`, including root, IAM user, temporary role credentials, or an AWS service), the source IP, timestamp, request parameters, and Region. By default, CloudTrail records **management events** (control plane actions plus `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, and `ListAsyncInvokes`) and keeps recent activity in Event history. Creating a trail delivers ongoing logs to Amazon S3 across Regions.

Because **data events** are high-volume data plane calls, CloudTrail does not log them by default. You must enable **advanced event selectors** (`eventCategory` = `Data`) for specific `resources.type` values (additional charges apply):

- **`AWS::Bedrock::Prompt`** records `RenderPrompt`, a permission-only action triggered when managed prompts are rendered for `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, or `ConverseStream`.
- **`AWS::Bedrock::FlowAlias`** records `InvokeFlow` calls for prompts deployed inside flows.
- **`AWS::Bedrock::Guardrail`** records `ApplyGuardrail` events, including guardrail evaluations performed during model invocations. If an organization enforces a guardrail and the caller did not supply one, `guardrailIdentifier` and `guardrailVersion` appear as the marker `ENFORCED`.
- **`AWS::Bedrock::AgentAlias`** and **`AWS::Bedrock::KnowledgeBase`** record agent and retrieval data events.

Two CloudTrail subtleties matter for audits and dashboards:

1. **Multi-guardrail attribution.** When multiple guardrails evaluate one invocation, `assessments` contains one entry per guardrail in an unguaranteed order with no per-assessment identifier, while `action` reports the combined result and `resources` lists all in-scope guardrails. Use guardrail trace output when you need guardrail-specific assessment attribution.
2. **Streaming completion events.** Calling `ConverseStream` or `InvokeModelWithResponseStream` generates an `AwsApiCall` event plus a second **`AwsServiceEvent`** stream-completion event (linked via `serviceEventDetails.parentRequestId`) once the stream finishes, carrying `inputTokens`, `outputTokens`, and `inferenceRegion` inside `serviceEventDetails.AdditionalEventData.additionalEntries`. Always filter by `eventType = "AwsApiCall"` when counting invocations or checking IAM/SCP enforcement, because `AwsServiceEvent` is not an authorized API call and would double-count streaming traffic.

Amazon GuardDuty also monitors CloudTrail logs automatically when enabled, alerting on suspicious Bedrock actions such as disabling guardrails from an unfamiliar location.

## How it works in practice

After publishing version `1` of the triage prompt in Prompt management, the microservice invokes it through `bedrock-runtime` using `converse`, passing the versioned prompt ARN in `modelId`, runtime inputs in `promptVariables`, and a safety guardrail in `guardrailConfig`.

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

response = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:1",
    promptVariables={
        "ticket_text": {"text": "Customer requests refund for duplicate invoice 9041."}
    },
    guardrailConfig={
        "guardrailIdentifier": "abcd1234efgh",
        "guardrailVersion": "1"
    }
)

print(response)
```

To audit every managed prompt render, flow execution, and guardrail evaluation in CloudTrail, the security team configures advanced data event selectors using the AWS CLI (`aws cloudtrail put-event-selectors`), setting `eventCategory` to `Data` and selecting `AWS::Bedrock::Prompt`, `AWS::Bedrock::FlowAlias`, and `AWS::Bedrock::Guardrail` resource types. In CloudTrail queries, they filter `eventType = "AwsApiCall"` for accurate invocation counts and join `AwsServiceEvent` records on `serviceEventDetails.parentRequestId` to reconcile streaming `inputTokens` and `outputTokens`.

:::predict The incident team edited a managed triage prompt in the builder, but production continues to return the prior wording; CloudTrail also shows stream completion records being counted as separate calls. What should the owner check?
Confirm that production references the newly published immutable prompt version, then update the production configuration to that versioned ARN if the change is approved. A mutable draft does not change the version already used by the service. For invocation totals, count `AwsApiCall` records and correlate the related `AwsServiceEvent` by `serviceEventDetails.parentRequestId` when reconciling token usage. The completion record is useful audit evidence, but it is not another authorized API invocation. If the team also needs prompt render and guardrail audit details, verify that the relevant advanced data event selectors are enabled. These checks distinguish deployment selection from audit query logic without changing the prompt content blindly.
:::

:::warning Common pitfalls
- **Passing `system` or `inferenceConfig` alongside a managed prompt ARN in `Converse`.** Amazon Bedrock rejects `additionalModelRequestFields`, `inferenceConfig`, `system`, and `toolConfig` when `modelId` references a managed prompt, because those settings are governed by the prompt version itself.
- **Pointing production workloads at the draft version.** Drafts change whenever someone edits in Prompt builder; always publish an immutable version snapshot and reference its versioned ARN in production.
- **Expecting console test variables to persist.** Values typed in the Test variables pane in Prompt builder are temporary and are not saved with the prompt.
- **Double-counting streaming calls in CloudTrail.** `ConverseStream` and `InvokeModelWithResponseStream` produce both an `AwsApiCall` and an `AwsServiceEvent`; counting both overstates call volume and misreads policy enforcement.
- **Assuming `assessments` order matches `resources` order in CloudTrail.** When multiple guardrails evaluate a call, CloudTrail does not identify which guardrail produced which entry in `assessments`; inspect guardrail trace details instead.
:::

:::exam-lens Exam focus
- Know how Prompt management separates prompt templates, `promptVariables`, prompt variants (testing multiple models/parameters), mutable drafts, and immutable snapshots (versions).
- Remember the `Converse` / `ConverseStream` restrictions with managed prompts: `system`, `inferenceConfig`, `toolConfig`, and `additionalModelRequestFields` are disallowed; `messages` appends after prompt messages; `guardrailConfig` applies to the whole prompt unless `guardContent` blocks narrow the scope.
- Know which CloudTrail events are management events by default (`InvokeModel`, `Converse`, control plane APIs) versus data events requiring advanced event selectors (`RenderPrompt` on `AWS::Bedrock::Prompt`, `InvokeFlow` on `AWS::Bedrock::FlowAlias`, `ApplyGuardrail` on `AWS::Bedrock::Guardrail`).
- Remember how `AwsServiceEvent` stream-completion events work (`serviceEventDetails.parentRequestId`, `AdditionalEventData` capitalization, `inputTokens`, `outputTokens`, `inferenceRegion`) and why queries must filter `eventType = "AwsApiCall"` for invocation counts and IAM/SCP checks.
:::

## Summary

- Prompt management centralizes templates, model selections, inference settings, and variables outside application code.
- Prompt variants let you test and compare alternative messages, models, and parameters before locking in a version snapshot.
- Invoking a managed prompt via `Converse` or `InvokeModel` passes the prompt ARN in `modelId` and runtime inputs in `promptVariables`, with optional `guardrailConfig` protection.
- Immutable prompt versions enable safe production deployment, side-by-side comparison, and clean switching between configurations.
- CloudTrail logs management events by default and captures `RenderPrompt`, `InvokeFlow`, and `ApplyGuardrail` when data event selectors are enabled, while `AwsServiceEvent` records deliver post-stream token usage.
