---
id: aip-l-2.5
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.5]
lang: en
title: "Application integration patterns: Step Functions, Bedrock Flows, and sessions"
summary: "Integrating Bedrock with Step Functions optimized APIs, building and deploying Bedrock Flows with versions and aliases, and persisting multi-step state with sessions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
    title: "Invoke and customize Amazon Bedrock models with Step Functions"
    checked: 2026-12-06
    expect: ["optimized integration", "CreateModelCustomizationJob for Request Response"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
    title: "Build an end-to-end generative AI workflow with Amazon Bedrock Flows"
    checked: 2026-12-06
    expect: ["immutable workflows", "working draft of the flow"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
    title: "Store and retrieve conversation history and context with session management APIs"
    checked: 2026-12-06
    expect: ["session management APIs", "BedrockSessionSaver class"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
    title: "Deploy a prompt to your application using versions in Prompt management"
    checked: 2026-12-06
    expect: ["draft version", "snapshot of your prompt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial operations team needs two distinct generative AI workflows. The first is a nightly batch pipeline that fine-tunes a custom model when new labeled filings arrive and then summarizes large multi-megabyte compliance PDFs whose inputs and outputs exceed 256 KiB. The second is an interactive client-onboarding assistant built in LangGraph that links a prompt template, a knowledge base lookup, and a Lambda function that emails calendar invites, while persisting conversation checkpoints so advisors can resume interrupted sessions up to several hours later. You must decide where AWS Step Functions optimized integrations fit, how to safely deploy and roll back Bedrock Flows and Prompt management versions, and how Amazon Bedrock session management APIs store durable workflow state without custom database infrastructure.
:::

## What you need to know

### AWS Step Functions optimized integration with Amazon Bedrock

AWS Step Functions provides optimized service integrations for two Amazon Bedrock operations: `InvokeModel` and `CreateModelCustomizationJob`. These optimized Task states let state machines orchestrate model calls and fine-tuning jobs directly without writing wrapper Lambda functions for basic invocations.

- **`InvokeModel` (`arn:aws:states:::bedrock:invokeModel`).** Runs inference for text, image, and embedding models. You must supply `ModelId` and either `Body` (up to `256 KiB`) or `Input` (`{"S3Uri": "..."}`), never both. When payloads exceed 256 KiB, pass the prompt via `Input.S3Uri`; if you omit `ContentType` when using `Input`, Step Functions adopts the content type of the S3 object. Similarly, specifying `Output.S3Uri` writes the model response to Amazon S3 and replaces the inline state output with a reference to that S3 location, keeping state history under Step Functions payload limits. Note that Step Functions does not validate the model-specific contents of `Body`.
- **`CreateModelCustomizationJob` and `CreateModelCustomizationJob.sync`.** Creates a fine-tuning job to customize a base model. Use `CreateModelCustomizationJob` for the Request Response pattern or `CreateModelCustomizationJob.sync` for the Run a Job (`.sync`) pattern so Step Functions waits automatically until training finishes.

For security, scope the state machine's IAM execution role to specific model ARNs rather than wildcards whenever model IDs are known at design time. An `InvokeModel` state needs `bedrock:InvokeModel` on the target `foundation-model` or `provisioned-model` ARN, whereas `CreateModelCustomizationJob.sync` also requires `bedrock:GetModelCustomizationJob`, `bedrock:StopModelCustomizationJob`, and `iam:PassRole` on the customization service role.

### Amazon Bedrock Flows and immutable deployment

Amazon Bedrock Flows lets developers visually or programmatically link prompts, foundation models, knowledge bases, and AWS Lambda functions into end-to-end generative AI workflows, transferring data between nodes. Examples documented in AWS guidance include querying a knowledge base for team addresses and invoking a Lambda node to send invites, troubleshooting errors from documentation and logs, aggregating sales metrics into reports, and summarizing dataset ingestion failures. Flows support asynchronous execution (`flow executions`), guardrails, conversational interactions, and cross-account Lambda invocation.

Flows follow a strict three-stage deployment lifecycle designed for safe rollouts and rollbacks:

1. **Create and prepare.** Define the flow name, description, IAM permissions, and underlying node resources (such as Lambda functions), link node outputs to downstream inputs, and prepare the working draft so changes take effect for iterative testing.
2. **Publish an immutable version.** Once tested, publish a version. A version captures an immutable snapshot of the flow definition at creation time.
3. **Deploy through an alias.** Create an alias pointing to the tested version and configure your application to call `InvokeFlow` against that alias. To upgrade to a newer version or revert to a previous one, update the alias's routing configuration without redeploying application code.

Prompt management uses a complementary versioning model: saving edits updates a mutable draft version, and publishing creates an immutable version snapshot so applications can compare configurations and switch safely between prompt versions.

### Persisting state with Amazon Bedrock session management APIs

While Bedrock Agents automatically track conversation context through `InvokeAgent`'s agent-specific `sessionId`, applications built with open-source frameworks such as LangGraph or LlamaIndex often need durable checkpoints across human-in-the-loop pauses, multi-step workflows, or failures. Amazon Bedrock session management APIs (in preview) provide managed state and context persistence without building or scaling your own database layer. Note that sessions are managed strictly through Bedrock APIs and AWS SDKs, not the AWS Management Console.

The session lifecycle uses four operations:

1. **Create a session** (`CreateSession`) when a conversation starts, receiving or specifying a session ID.
2. **Store interactions and checkpoints** by grouping related turns with `CreateInvocation` and saving fine-grained state snapshots (supporting both text and images) with `PutInvocationStep`.
3. **Retrieve context and inspect failures** using `GetSession`, `ListInvocations`, and `GetInvocationStep`.
4. **End or delete** the session with `EndSession` (which freezes writes while keeping content readable) or `DeleteSession` (which removes the session and all stored data).

For LangGraph applications, the `BedrockSessionSaver` class (from `langgraph_checkpoint_aws.saver` in `langchain-aws`) implements LangGraph's `CheckpointSaver` directly on top of these APIs. Access is controlled with IAM, and data plus metadata are encrypted by default with AWS-managed keys or optionally with a customer-managed AWS KMS key (requiring caller KMS permissions). Keep four service quotas in mind: a maximum of 1,000 invocation steps across all invocations in a session, 50 MB maximum per invocation step, a 1-hour idle session timeout (`IdleSession Timeout`), and automatic deletion after a 30-day retention period.

### Combining Flows, Step Functions, and Lambda nodes

Choosing between Step Functions and Bedrock Flows depends on the integration scope. Step Functions excels when generative AI steps sit inside broader AWS infrastructure pipelines, such as running `CreateModelCustomizationJob.sync` before post-training validation or passing >256 KiB S3 payloads to `InvokeModel`. Bedrock Flows excels when chaining prompts, knowledge bases, guardrails, and lightweight Lambda glue nodes (for example, fetching CRM records, sending invites, or updating a resource) behind versioned, alias-routed `InvokeFlow` endpoints.

## How it works in practice

For the nightly batch compliance pipeline, use a Step Functions `Task` state with the Bedrock optimized `invokeModel` integration pointing both `Input` and `Output` to Amazon S3 URIs so payloads above 256 KiB never pass through state history:

```json
{
  "Comment": "Batch compliance summarization via Bedrock S3 integration",
  "StartAt": "SummarizeFiling",
  "States": {
    "SummarizeFiling": {
      "Type": "Task",
      "Resource": "arn:aws:states:::bedrock:invokeModel",
      "Arguments": {
        "ModelId": "amazon.titan-text-express-v1",
        "ContentType": "application/json",
        "Accept": "application/json",
        "Input": {
          "S3Uri": "{% 's3://compliance-inputs-111122223333/' & $states.input.fileKey %}"
        },
        "Output": {
          "S3Uri": "{% 's3://compliance-outputs-111122223333/' & $states.input.outputKey %}"
        }
      },
      "End": true
    }
  }
}
```

Pair that state machine with a scoped IAM policy granting `bedrock:InvokeModel` on `arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-text-express-v1` (avoiding wildcards) plus S3 read/write permissions for those two buckets. For the LangGraph onboarding assistant, instantiate `BedrockSessionSaver` to persist checkpoints at each step, and invoke a Bedrock Flow alias for the knowledge-base-plus-Lambda email invitation step so prompt or flow updates roll out via alias routing changes rather than code deploys.

### Comparing integration and state options

| Mechanism | Primary use case | State or payload handling | Deployment and lifecycle |
|---|---|---|---|
| Step Functions `bedrock:invokeModel` | Infrastructure workflows and large batch payloads | `Body` up to 256 KiB or S3 via `Input`/`Output` `S3Uri` | State machine versions and IAM execution role |
| Step Functions `CreateModelCustomizationJob.sync` | Automated model fine-tuning pipelines | Waits for job completion before next state | Requires `GetModelCustomizationJob`, `StopModelCustomizationJob`, `iam:PassRole` |
| Amazon Bedrock Flows | Chaining prompts, KBs, FMs, and Lambda nodes | Data passed between linked graph nodes | Working draft -> immutable version -> alias routing (`InvokeFlow`) |
| Prompt management versions | Reusing and governing prompt templates | Mutable draft vs immutable version snapshots | Reference prompt ARN and version from apps or Flows |
| Bedrock session management APIs | Persistent state for LangGraph or LlamaIndex | Up to 1,000 steps (50 MB each), 1 hr idle, 30-day retention | API and SDK only (no console); `EndSession` freezes writes |

:::predict Evidence: a team needs a repeatable prompt workflow, but the current prompt is edited directly in the console and production behavior changed without an application release. What should the team change?
Put the prompt under version control and have the application reference an approved prompt version. Test the changed version against representative inputs before promotion, then keep the prior version available for rollback. This gives reviewers a known change boundary and separates prompt iteration from untracked console edits.
:::

```oca-lab
{
  "id": "prompt-release",
  "type": "branch",
  "title": "Review a prompt change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The support team changed a Bedrock prompt in the console. Which release step should happen before production uses it?",
      "choices": [
        {
          "label": "Compare a versioned candidate with representative support requests, then promote the approved version.",
          "verdict": "best",
          "outcome": "Reviewers can inspect the change and its results before promotion.",
          "explain": "A versioned candidate creates a clear review and rollback point.",
          "next": "second"
        },
        {
          "label": "Point production at the draft immediately and assess customer feedback.",
          "verdict": "avoid",
          "outcome": "Unreviewed behavior reaches customers first.",
          "explain": "A draft can change without a controlled release decision."
        }
      ]
    },
    "second": {
      "prompt": "A prompt candidate passed its initial review. What should the release owner do next?",
      "choices": [
        {
          "label": "Promote the reviewed version and retain the prior version for rollback.",
          "verdict": "best",
          "outcome": "The release has an approved target and a recovery path.",
          "explain": "Promotion follows review, and the prior version supports recovery.",
          "next": ""
        },
        {
          "label": "Delete the prior version before rollout.",
          "verdict": "avoid",
          "outcome": "A rollback target is no longer available.",
          "explain": "Keeping a known version helps recover from a production regression."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Passing both `Body` and `Input` to Step Functions `InvokeModel`.** The optimized integration allows one or the other, never both; use `Input.S3Uri` whenever payloads exceed 256 KiB.
- **Expecting Step Functions to validate `Body` contents.** Step Functions passes `Body` directly to Bedrock without validating model-specific parameters, so malformed payloads fail at invocation time.
- **Invoking the working draft of a Bedrock Flow in production.** Always publish an immutable version and point an alias to it so you can upgrade or roll back by switching the alias routing configuration.
- **Looking for Bedrock sessions in the AWS Management Console.** Session management APIs are available only through Bedrock APIs and AWS SDKs (or `BedrockSessionSaver`), not the console.
- **Confusing `EndSession` with `DeleteSession`.** `EndSession` prevents new writes while leaving history readable for audits or debugging, whereas `DeleteSession` removes the session and all its data.
- **Overlooking `bedrock-runtime` Step Functions wildcard policies.** Auto-generated console policies are convenient, but production state machines should scope `bedrock:InvokeModel` to explicit model ARNs.
:::

:::exam-lens Exam focus
- Know the two Step Functions optimized Bedrock integrations (`InvokeModel` with 256 KiB `Body` vs `Input`/`Output` `S3Uri`, and `CreateModelCustomizationJob` / `.sync`) and their required IAM actions.
- Know the Bedrock Flows and Prompt management lifecycle: mutable working draft, immutable published version snapshot, and alias routing for `InvokeFlow` upgrades and rollbacks.
- Know the session management API workflow (`CreateSession`, `CreateInvocation`, `PutInvocationStep`, `GetSession`, `ListInvocations`, `GetInvocationStep`, `EndSession`, `DeleteSession`) and its quotas (1,000 steps, 50 MB per step, 1-hour idle timeout, 30-day retention).
- Know `BedrockSessionSaver` for LangGraph versus automatic `sessionId` management inside Bedrock Agents (`InvokeAgent`).
:::

## Summary

- Use Step Functions optimized Bedrock integrations to orchestrate `InvokeModel` (with S3 offloading above 256 KiB) and `.sync` fine-tuning jobs inside broader AWS pipelines.
- Use Bedrock Flows to connect prompts, FMs, knowledge bases, and Lambda nodes, deploying immutable versions behind aliases for zero-code rollbacks.
- Use Prompt management drafts for iteration and immutable version snapshots for production stability.
- Use Bedrock session management APIs (or `BedrockSessionSaver` in LangGraph) to persist multi-step text and image checkpoints with IAM access control and KMS encryption.
- Respect session limits of 1,000 steps, 50 MB per step, 1-hour idle timeout, and 30-day automatic deletion.
