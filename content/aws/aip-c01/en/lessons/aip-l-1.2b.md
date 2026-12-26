---
id: aip-l-1.2b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.2]
lang: en
title: "Flexible model switching, cross-Region inference, and resilient workflows"
summary: "Decoupling model selection with AWS AppConfig and inference profiles, scaling across Regions with cross-Region inference, and building resilient Step Functions error handling."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
    title: "What is AWS AppConfig?"
    checked: 2026-12-06
    expect: ["AI model invocation configurations", "StartConfigurationSession"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
    title: "Route model inference requests across AWS Regions with cross-Region inference"
    checked: 2026-12-06
    expect: ["Global cross-Region inference", "additionalEventData.inferenceRegion"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/geographic-cross-region-inference.html
    title: "Geographic cross-Region inference"
    checked: 2026-12-06
    expect: ["bedrock:InferenceProfileArn", "CreateModelInvocationJob"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
    title: "Set up a model invocation resource using inference profiles"
    checked: 2026-12-06
    expect: ["Application inference profiles", "system-defined"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-06
    expect: ["JitterStrategy", "States.TaskFailed"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A global customer support platform suffered two incidents last month. First, an inference traffic surge hit Regional capacity limits in `us-east-1`, and hardcoded model IDs prevented operations from shifting traffic without a full CI/CD code deployment. Second, when the model endpoint timed out, the orchestration workflow crashed immediately instead of retrying with jitter or failing over to a lighter fallback path. You need to redesign model access so teams can switch models dynamically without redeploying code, distribute inference across Regions within compliance rules, and handle failures gracefully in AWS Step Functions.
:::

## What you need to know

### Decoupling model configuration with AWS AppConfig

Hardcoding model identifiers and inference settings inside application code slows incident response. AWS AppConfig lets you update application behavior in production without redeploying code, including feature flags, free-form configurations, AI model invocation configurations (storing model identifier, inference parameters, messages, and custom parameters as strongly typed data), and AI prompt configurations (managed as independent, versioned artifacts).

AWS AppConfig pairs flexibility with built-in safety controls:

- **Validators and deployment strategies.** Syntactic and semantic validators check payloads before rollout, and deployment strategies expose changes gradually.
- **Automatic rollback.** AppConfig integrates with Amazon CloudWatch, Datadog, New Relic, and other observability tools to roll back a configuration automatically if an alarm fires.
- **Fast retrieval.** Applications running on EC2, Lambda, ECS, or EKS retrieve cached configuration from a local endpoint exposed by the AWS AppConfig Agent, or directly via `StartConfigurationSession` and `GetLatestConfiguration`.
- **Experimentation.** Teams can run A/B tests and gradual rollouts using feature flag treatments while exporting assignment data to Amazon Redshift, Snowflake, or Databricks.

### Inference profiles for routing and cost tracking

Instead of calling a single-Region foundation model ARN directly, your AppConfig configuration can reference an Amazon Bedrock inference profile. An inference profile defines a model and one or more AWS Regions to which requests can be routed. Amazon Bedrock supports two types:

- **Cross-Region (system-defined) inference profiles.** Predefined by AWS to distribute requests across multiple Regions for a model.
- **Application inference profiles.** Created by you to track usage metrics in CloudWatch and allocate on-demand costs via tags. An application inference profile can point either to a foundation model in one Region or to a system-defined cross-Region inference profile across multiple Regions.

You can pass an inference profile to `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, batch jobs (`CreateModelInvocationJob`), agents (`CreateAgent` `foundationModel`), knowledge bases, model evaluations, Prompt management, and Bedrock Flows. Pricing is always calculated based on the Region from which you make the API call, with no extra routing fee. Note that inference profiles currently do not support Provisioned Throughput.

### Geographic vs Global cross-Region inference

When choosing a system-defined cross-Region inference profile, you decide between Geographic and Global routing based on compliance and cost priorities:

| Feature | Geographic cross-Region inference | Global cross-Region inference |
|---|---|---|
| Data residency | Within geographic boundaries (such as US, EU, APAC) | Any supported AWS commercial Region worldwide |
| Routing scope | AWS Regions defined in the geographic profile | All supported AWS commercial Regions |
| Cost | Standard pricing in calling Region | Approximately 10% savings |
| SCP configuration | Allow all destination Regions or add `bedrock:InferenceProfileArn` exception | Allow `"aws:RequestedRegion": "unspecified"` |
| Best fit | Data residency and compliance workloads | Cost optimization without geographic bounds |

For both options, traffic stays on the AWS network, is encrypted in transit, and does not require manual enablement of destination Regions in your account. CloudTrail logs every request in your source Region with `additionalEventData.inferenceRegion` showing where inference actually executed. For models subject to abuse detection storage, prompts and outputs are stored in the destination Region.

Pay close attention to IAM and AWS Organizations Service Control Policies (SCPs) for Geographic cross-Region inference. An IAM policy must grant `bedrock:InvokeModel` on the geography-prefixed inference profile ARN (such as `us.`) AND on the foundation model ARN in the source Region and every candidate destination Region, optionally constrained with the `bedrock:InferenceProfileArn` condition key. Because `bedrock:InferenceProfileArn` is populated on the foundation model evaluations (though not on the inference profile evaluation itself), a Region-deny SCP can exempt cross-Region routing via `bedrock:InferenceProfileArn` without opening destination Regions to all other AWS services.

### Resilient orchestration with Step Functions Retry and Catch

Even with cross-Region inference, AWS recommends adding bounded retries and multi-Region or multi-model fallback in your application to hit availability targets. In AWS Step Functions, `Task`, `Parallel`, and `Map` states support `Retry` and `Catch` arrays to implement resilient error handling and workflow circuit breakers:

- **Bounded retries with jitter.** Each retrier specifies `ErrorEquals`, `IntervalSeconds`, `MaxAttempts`, `BackoffRate`, optional `MaxDelaySeconds` (capping exponential growth), and `JitterStrategy` (`FULL` or `NONE`). Setting `JitterStrategy` to `FULL` randomizes wait times between 0 and the computed interval to prevent synchronized retry storms.
- **Fallback via Catch.** After retries exhaust or when no retrier matches, Step Functions scans `Catch` entries in order and transitions to the `Next` fallback state (for example, invoking a backup model or returning a graceful cached message). Use `ResultPath` to preserve the original state input alongside the error `Cause` object instead of overwriting input with `$`.
- **Error matching rules.** Match `States.TaskFailed` (all task errors except `States.Timeout`), `States.Timeout`, `Lambda.ServiceException`, `Lambda.SdkClientException`, `Lambda.TooManyRequestsException`, or `Sandbox.Timedout`. Reserve `States.ALL` as a standalone last entry, and remember that `States.ALL` never catches `States.Runtime` or `States.DataLimitExceeded` (though `States.DataLimitExceeded` can be named explicitly).

## How it works in practice

The support platform stores the active model identifier (for example, a Geographic US inference profile ID) and inference parameters in an AWS AppConfig AI model invocation configuration. A Lambda worker reads the configuration from the local AWS AppConfig Agent and invokes Bedrock inside a Step Functions state machine.

To guard against throttling or timeouts, the Step Functions `Task` state defines bounded exponential backoff with full jitter and a `Catch` transition that degrades gracefully to a secondary fallback state:

```json
{
  "Comment": "Resilient model invocation with Retry and Catch fallback",
  "StartAt": "InvokePrimaryModel",
  "States": {
    "InvokePrimaryModel": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:us-east-1:111122223333:function:InvokeBedrock",
      "TimeoutSeconds": 10,
      "Retry": [
        {
          "ErrorEquals": [
            "Lambda.TooManyRequestsException",
            "Lambda.ServiceException",
            "States.Timeout"
          ],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2.0,
          "MaxDelaySeconds": 8,
          "JitterStrategy": "FULL"
        }
      ],
      "Catch": [
        {
          "ErrorEquals": [
            "States.TaskFailed",
            "States.Timeout"
          ],
          "ResultPath": "$.errorInfo",
          "Next": "FallbackModelOrStaticReply"
        }
      ],
      "End": true
    },
    "FallbackModelOrStaticReply": {
      "Type": "Pass",
      "Result": "Our assistant is experiencing high demand. Please retry shortly.",
      "End": true
    }
  }
}
```

If `InvokeBedrock` hits transient throttling, Step Functions retries up to three times with `FULL` jitter capped at eight seconds. If failures persist or the 10-second `TimeoutSeconds` limit expires, the `Catch` block preserves the input under `$.errorInfo` and routes cleanly to `FallbackModelOrStaticReply`, while AppConfig validators and CloudWatch alarms protect model swaps from bad deployments.

:::predict The configured model is throttled during a scheduled workload. A cross-Region profile is available, but the request contains regulated customer data. Should the workflow immediately retry through it?
First verify that the profile and destination Regions are approved for this data and workload. If they are, use the designed bounded retry and record the inference Region. Otherwise stop with a visible, actionable failure and route the issue to the service owner.
:::

Treat a model switch as a configuration change with a defined contract. The application should read a validated configuration, record which model and inference profile handled a request, and keep the previous known-good configuration available for rollback. AWS AppConfig can distribute configuration, but it does not prove that a new model produces acceptable answers. Run the same reviewed examples against the proposed target before changing the setting. The change record should identify the owner, validation evidence, expected impact, and rollback trigger.

Cross-Region inference can help route requests across supported Regions, but the design review must consider the model profile, data handling requirements, and the Region actually used. Use request metadata and service records to understand routing behavior after a trial. In a Step Functions workflow, classify errors before retrying. A transient service failure may justify a bounded retry with backoff; invalid input or a permission failure needs correction, not repeated calls. Give the workflow a terminal path that records the failed stage and lets an operator act. This keeps resilience observable and prevents retries from hiding a broken configuration.

```oca-lab
{
  "id": "aip12b-branch-01",
  "type": "branch",
  "title": "Review the operational decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A model change is proposed through AppConfig. What must happen before the new setting serves requests?",
      "choices": [
        {
          "label": "Validate the candidate model against the reviewed workload and define rollback.",
          "verdict": "best",
          "outcome": "The configuration change has evidence and a recovery path.",
          "explain": "Distribution tooling does not validate model behavior.",
          "next": "second"
        },
        {
          "label": "Change the model identifier and rely on the first live request.",
          "verdict": "avoid",
          "outcome": "Users become the first evaluation set.",
          "explain": "A configuration rollout needs prior validation."
        }
      ]
    },
    "second": {
      "prompt": "A request receives a transient throttling error on an approved cross-Region profile. What should the workflow do?",
      "choices": [
        {
          "label": "Retry indefinitely without recording attempts.",
          "verdict": "avoid",
          "outcome": "The workflow can amplify failure and obscure routing.",
          "explain": "Retries need bounds and operational evidence."
        },
        {
          "label": "Apply the bounded retry policy and record the selected inference Region.",
          "verdict": "best",
          "outcome": "The retry remains controlled and traceable.",
          "explain": "Transient errors can use designed retries when destination use is approved."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Allowing only the source Region in IAM or SCPs for Geographic profiles.** Cross-Region inference fails unless IAM policies and SCPs permit the destination Regions or include a `bedrock:InferenceProfileArn` exception.
- **Trying to attach Provisioned Throughput to an inference profile.** Inference profiles do not support Provisioned Throughput.
- **Omitting `JitterStrategy: "FULL"` in Step Functions retries.** Unjittered exponential retries synchronize across concurrent executions and worsen throttling.
- **Assuming `States.ALL` catches every error.** `States.ALL` cannot catch `States.Runtime` or `States.DataLimitExceeded`, and `States.TaskFailed` excludes `States.Timeout`.
- **Using Global cross-Region inference under strict data residency rules.** Global profiles route to any supported commercial Region worldwide; choose Geographic profiles when processing must stay inside US, EU, or APAC boundaries.
:::

:::exam-lens Exam focus
- Know when to use AWS AppConfig AI model invocation and prompt configurations (dynamic model/prompt updates without code redeployment, validators, automatic alarm-based rollback, local Agent vs `StartConfigurationSession` and `GetLatestConfiguration`).
- Contrast Geographic cross-Region inference (residency boundaries, standard pricing, destination Region or `bedrock:InferenceProfileArn` SCP rules) with Global cross-Region inference (worldwide commercial Regions, ~10% savings, `"aws:RequestedRegion": "unspecified"` SCP).
- Know that CloudTrail records cross-Region requests in the source Region with `additionalEventData.inferenceRegion` identifying where processing occurred, and that application inference profiles wrap single-Region or system-defined cross-Region profiles for tagged cost tracking.
- Understand Step Functions `Retry` (`BackoffRate`, `MaxDelaySeconds`, `JitterStrategy`) and `Catch` (`ResultPath`, `States.TaskFailed`, `States.Timeout`) execution order (retries run before catchers).
:::

## Summary

- Decouple model identifiers, inference parameters, and prompts from application code using AWS AppConfig with validators, gradual rollouts, and alarm-triggered rollbacks.
- Use system-defined cross-Region inference profiles for multi-Region throughput and resilience, and wrap them in application inference profiles when you need tag-based cost allocation.
- Select Geographic cross-Region inference for regional compliance boundaries or Global cross-Region inference for approximately 10% lower cost worldwide, ensuring IAM and SCP rules match.
- Implement bounded retries with `FULL` jitter and `Catch` fallback states in Step Functions to degrade gracefully during timeouts or downstream errors.
