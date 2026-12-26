---
id: aip-l-1.6c
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.6]
lang: en
title: "Prompt chains, Amazon Bedrock Flows, sessions and Step Functions"
summary: "Orchestrating multi-step generative AI workflows with Amazon Bedrock Flows and AWS Step Functions, and persisting conversation checkpoints with Bedrock session management APIs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
    title: "Build an end-to-end generative AI workflow with Amazon Bedrock Flows"
    checked: 2026-12-06
    expect: ["working draft of the flow", "routing configuration of the alias"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows-how-it-works.html
    title: "How Amazon Bedrock Flows works"
    checked: 2026-12-06
    expect: ["connecting nodes", "Node types for your flow"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
    title: "Store and retrieve conversation history and context with session management APIs"
    checked: 2026-12-06
    expect: ["PutInvocationStep API operations", "BedrockSessionSaver class"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
    title: "Invoke and customize Amazon Bedrock models with Step Functions"
    checked: 2026-12-06
    expect: ["Amazon Bedrock optimized integration", "Task state definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A travel technology company is moving beyond single-turn prompts to two complex workflows. The first workflow chains prompt generation, knowledge base lookups for approved itineraries, and an AWS Lambda function that emails confirmations, while requiring safe version rollouts and rollback without client code changes. The second workflow powers a multi-turn itinerary builder built with LangGraph that can pause mid-conversation, survive disconnects, checkpoint text and image inputs at every step, and resume without asking travelers to repeat preferences. At the same time, an operations batch pipeline already built on AWS Step Functions needs to call Amazon Bedrock with large JSON payloads exceeding 256 KiB. You must choose between Amazon Bedrock Flows, AWS Step Functions, and Amazon Bedrock session management APIs for each part of the architecture.
:::

## What you need to know

### Orchestrating prompt chains with Amazon Bedrock Flows

**Amazon Bedrock Flows** lets you link foundation models, prompts, knowledge bases, and AWS services such as AWS Lambda into end-to-end generative AI workflows using either a visual builder in the console or APIs (`CreateFlow`, `UpdateFlow`, `InvokeFlow`). Each step in a flow is a **node**, and you connect nodes by routing the output of one node into the input of the next, using **expressions** to extract the relevant part of a whole input.

A standard flow lifecycle follows three stages:

1. **Create and connect.** Define IAM permissions, prepare supporting resources such as Lambda functions, knowledge bases, and prompts, add nodes (such as prompt nodes, knowledge base nodes, and Lambda function nodes), and wire node outputs to inputs.
2. **Test the working draft.** Prepare the flow so recent edits apply to the **working draft of the flow**, then invoke it with sample inputs to verify outputs.
3. **Publish immutable versions and deploy aliases.** Publish a **version** to freeze an immutable snapshot of the flow definition, then create an **alias** pointing to that version. Applications call `InvokeFlow` against the alias; to upgrade or roll back, update the **routing configuration of the alias** rather than redeploying application code.

Flows support both synchronous invocation and asynchronous flow executions, cross-account Lambda invocation, guardrails, and conversational flows. Pricing depends on the underlying resources invoked by each node (such as foundation model usage in a prompt node).

### Orchestrating with AWS Step Functions optimized integration

When a workflow already relies on **AWS Step Functions** state machines or needs fine-tuning orchestration alongside inference, Step Functions provides an **Amazon Bedrock optimized integration** for two APIs:

- **`InvokeModel` (`arn:aws:states:::bedrock:invokeModel`).** Runs inference for text, image, and embedding models. You must pass `ModelId` and either `Body` (up to 256 KiB, passed directly without Step Functions validation) or `Input` (`S3Uri`). `Input` and `Output` (`S3Uri`) are Step Functions integration fields not present in the native Bedrock API: when payloads exceed 256 KiB, use `Input` with an `S3Uri` (if `ContentType` is omitted, Step Functions infers it from the S3 input), and specify `Output` with an `S3Uri` to write large model responses to S3 and replace the state output body with the S3 reference.
- **`CreateModelCustomizationJob` and `CreateModelCustomizationJob.sync`.** Starts a fine-tuning job using either Request Response or Run a Job (`.sync`) integration patterns with identical API fields.

For security, Step Functions generates least-privilege IAM execution roles in the console and recommends scoping IAM policies to specific foundation model, custom model, or provisioned model ARNs rather than using wildcards, plus `iam:PassRole` when launching customization jobs.

| Capability | Amazon Bedrock Flows | AWS Step Functions + Bedrock | Bedrock Session Management APIs |
|---|---|---|---|
| Primary purpose | Visual and API-based chaining of prompts, KBs, FMs, and Lambda | General AWS workflow orchestration calling `InvokeModel` or customization jobs | Persistent state and conversation checkpoints for open-source frameworks |
| Key abstractions | Nodes, expressions, working draft, immutable versions, aliases | State machine `Task` states, `Body` or `S3Uri` `Input`/`Output`, `.sync` jobs | `CreateSession`, `CreateInvocation`, `PutInvocationStep`, `BedrockSessionSaver` |
| Payload and scale limits | Dependent on connected node services and flow quotas | `Body` up to 256 KiB; larger payloads via `S3Uri` `Input` and `Output` | 1,000 invocation steps per session, 50 MB per step, 1 hour idle timeout, 30 day retention |
| Built-in versioning | Immutable versions plus `InvokeFlow` alias routing | State machine versions and aliases | Managed session lifecycle (`EndSession`, `DeleteSession`) |

### Managing conversation state with Session Management APIs

Generative AI applications built with open-source frameworks such as **LangGraph** and **LlamaIndex** often struggle with custom database persistence for multi-step conversations. Amazon Bedrock **session management APIs** (in preview) remove the need to build or scale custom state backends by storing checkpoints directly in Bedrock.

With session management APIs, your application can:

- Checkpoint workflow stages for iterative testing and human-in-the-loop workflows.
- Resume interrupted or failed multi-step conversations (including both text and images) without forcing users to re-enter context.
- Inspect session logs to debug workflow failures.

The API lifecycle uses six core operations (API/SDK only; not managed through the AWS Management Console):

1. **`CreateSession`** initializes a session ID when a conversation starts.
2. **`CreateInvocation`** groups related interactions inside the session, and **`PutInvocationStep`** stores fine-grained checkpoints (text and images) per step.
3. **`GetSession`**, **`ListInvocations`**, and **`GetInvocationStep`** retrieve metadata and checkpoint details for resumption or debugging.
4. **`EndSession`** marks a conversation complete so data remains readable but no new steps can be added, while **`DeleteSession`** deletes the session and all its data.

For LangGraph applications, use the **`BedrockSessionSaver`** class from `langgraph_checkpoint_aws.saver` (a custom implementation of LangGraph `CheckpointSaver`). Note the architectural distinction with **Amazon Bedrock Agents**: if you use Bedrock Agents, the service manages conversation history automatically using the `sessionId` parameter on `InvokeAgent`, so you do not call the standalone Session Management APIs.

### Security, encryption and quotas for sessions

Because sessions are an Amazon Bedrock resource, access is controlled with IAM policies. By default, Amazon Bedrock encrypts session data and metadata using AWS-managed keys, or you can specify a **customer managed AWS KMS key** at session creation (the creating IAM user or role must have permission to use that KMS key). Keep the documented quotas in mind when designing long-lived workflows:

- **Maximum invocation steps per session across all invocations:** 1,000 steps.
- **Maximum size per invocation step:** 50 MB.
- **IdleSession Timeout:** 1 hour.
- **Retention period:** session data is automatically deleted after 30 days.

## How it works in practice

For the operations batch pipeline calling Amazon Bedrock from AWS Step Functions with payloads larger than 256 KiB, the state machine uses the Amazon Bedrock optimized integration `Task` state with `Input` and `Output` `S3Uri` fields instead of an inline `Body`. For smaller inline prompts, the `Task` state passes `Body` directly. Below is a valid Step Functions `Task` state definition using the `Input` and `Output` S3 extensions documented for the optimized integration:

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::bedrock:invokeModel",
  "Arguments": {
    "ModelId": "cohere.command-text-v14",
    "Input": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/requests/large-prompt.json"
    },
    "Output": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/responses/large-output.json"
    },
    "Accept": "application/json"
  },
  "End": true
}
```

Meanwhile, the interactive itinerary workflow built on LangGraph uses `BedrockSessionSaver` (backed by `CreateSession`, `CreateInvocation`, and `PutInvocationStep`) to save text and image checkpoints after every destination update, while the email confirmation pipeline runs as an Amazon Bedrock Flow connecting a prompt node, a knowledge base node, and a Lambda function node behind an alias so version upgrades only adjust the alias routing configuration.

:::predict A Step Functions request body is larger than 256 KiB, while a LangGraph conversation must resume after an interrupted image checkpoint; which storage and orchestration choices fit?
Use the optimized Bedrock integration's `Input` and `Output` `S3Uri` fields for the oversized model request and response. Use Bedrock Session Management APIs with the framework's `BedrockSessionSaver` for the LangGraph checkpoint. The first requirement concerns payload transfer through a Step Functions task, where inline `Body` has a 256 KiB limit. The second concerns persistent conversation state, including image checkpoints, rather than a single inference payload. Keep the two responsibilities distinct. Review session retention and quotas before treating sessions as permanent records, and grant the creating role permission for the selected KMS key if customer managed encryption is configured. A Flow alias can manage a workflow version, but it does not replace session checkpoint storage.
:::

```oca-lab
{
  "id": "aip16c-branch-01",
  "type": "branch",
  "title": "Route a large workflow request",
  "start": "payload",
  "nodes": {
    "payload": {
      "prompt": "A Step Functions Bedrock task receives a 300 KiB prompt and must write a large response. How should the task pass the data?",
      "choices": [
        {
          "label": "Put the request and response in S3 and use Input and Output S3Uri fields.",
          "verdict": "best",
          "outcome": "The task uses the documented large payload path.",
          "explain": "The inline Body limit is 256 KiB.",
          "next": "state"
        },
        {
          "label": "Keep the full request in the inline Body field.",
          "verdict": "avoid",
          "outcome": "The task exceeds its inline payload limit.",
          "explain": "The request is larger than 256 KiB."
        }
      ]
    },
    "state": {
      "prompt": "The LangGraph conversation then stops during an image review and must resume later. What should the application use for its conversation checkpoint?",
      "choices": [
        {
          "label": "Publish another Flow version and expect it to retain conversation state.",
          "verdict": "avoid",
          "outcome": "The workflow version does not provide the requested checkpoint.",
          "explain": "Flow versioning and session persistence serve different roles."
        },
        {
          "label": "Use BedrockSessionSaver with the Session Management APIs.",
          "verdict": "best",
          "outcome": "The framework can persist and resume checkpoint state.",
          "explain": "Session steps can include text and images."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Passing payloads over 256 KiB in Step Functions `Body`.** The optimized `InvokeModel` `Body` parameter caps payloads at 256 KiB; use the `Input` `S3Uri` field for larger inputs and `Output` `S3Uri` to offload responses to S3.
- **Trying to manage Bedrock sessions in the AWS Management Console.** Session Management APIs are accessible only through Amazon Bedrock APIs and AWS SDKs, not the console.
- **Calling `PutInvocationStep` after `EndSession`.** Ending a session freezes it for read-only inspection and debugging; once ended, no additional invocations or steps can be appended.
- **Building custom Session Management calls for Amazon Bedrock Agents.** Bedrock Agents automatically store conversation context via `sessionId` in `InvokeAgent`; standalone Session Management APIs are meant for open-source frameworks such as LangGraph and LlamaIndex.
- **Overlooking KMS permissions for encrypted sessions.** Specifying a customer managed AWS KMS key during `CreateSession` fails unless the caller's IAM identity has permission to use that key.
:::

:::exam-lens Exam focus
- Distinguish when to use **Amazon Bedrock Flows** (chaining prompts, knowledge bases, FMs, and Lambda with expressions, working drafts, immutable versions, and `InvokeFlow` alias routing) versus **AWS Step Functions** optimized integration (`InvokeModel` with `Body` <= 256 KiB or `S3Uri` `Input`/`Output`, plus `CreateModelCustomizationJob.sync`).
- Know the Session Management API workflow (`CreateSession`, `CreateInvocation`, `PutInvocationStep`, `GetSession`/`ListInvocations`/`GetInvocationStep`, `EndSession`, `DeleteSession`) and `BedrockSessionSaver` for LangGraph.
- Memorize session quotas and behaviors: 1,000 steps per session, 50 MB max step size, 1 hour idle timeout, 30 day automatic retention, and AWS-managed or customer-managed KMS encryption.
- Remember that Step Functions does not validate the model-specific payload inside `Body` and that least-privilege IAM policies should name exact foundation or provisioned model ARNs rather than wildcards.
:::

## Summary

- Amazon Bedrock Flows connects prompt, knowledge base, and Lambda nodes using expressions, with immutable versions and aliases for safe rollouts via `InvokeFlow`.
- Step Functions integrates with Bedrock via `InvokeModel` (inline `Body` up to 256 KiB or S3 `Input`/`Output`) and `CreateModelCustomizationJob` (with `.sync` support).
- Session Management APIs persist multi-step text and image checkpoints for open-source agent frameworks such as LangGraph (`BedrockSessionSaver`) and LlamaIndex.
- Sessions enforce IAM access control, optional customer-managed KMS encryption, 1,000-step and 50 MB limits, a 1 hour idle timeout, and 30 day retention.
- Amazon Bedrock Agents handle conversation state automatically via `sessionId` on `InvokeAgent`, separate from standalone Session Management APIs.
