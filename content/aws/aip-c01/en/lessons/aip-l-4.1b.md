---
id: aip-l-4.1b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.1]
lang: en
title: "Tracking and allocating cost: inference profiles, Provisioned Throughput, and service tiers"
summary: "Attributing Bedrock spend with application inference profiles and cost allocation tags, enforcing tagging best practices, sizing Provisioned Throughput, and selecting service tiers."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-application-inference-profiles.html
    title: "Application inference profiles"
    checked: 2026-12-06
    expect: ["cost allocation tags", "aggregated billed dollars"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-best-practices.html
    title: "Best practices for cost attribution"
    checked: 2026-12-06
    expect: ["low-cardinality keys", "shared client wrapper"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
    title: "Set up a model invocation resource using inference profiles"
    checked: 2026-12-06
    expect: ["predefined in Amazon Bedrock", "Application inference profiles"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
    title: "Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Model Units", "commitment term"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
    title: "Service tiers for optimizing performance and cost"
    checked: 2026-12-06
    expect: ["Reserved Tier", "where ResolvedServiceTier shows the actual tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise platform group hosts shared generative AI services on Amazon Bedrock for finance, legal, and customer support teams. Finance complains that monthly Bedrock invoices show one undifferentiated total, making chargeback impossible. Meanwhile, teams inconsistently tag requests, one developer accidentally placed customer email addresses in session tags, and the platform architect needs to decide when to reserve fixed capacity with Provisioned Throughput or Reserved service tier versus routing background jobs to Flex tier. You must implement accurate cost allocation, centralized tagging governance, and workload-aligned capacity tiers.
:::

## What you need to know

### System-defined versus application inference profiles

An inference profile in Amazon Bedrock defines a foundation model and one or more AWS Regions to which requests can be routed. Bedrock provides two types:

- **Cross Region (system-defined) inference profiles.** Predefined profiles maintained by AWS that span multiple Regions for capacity and availability.
- **Application inference profiles (AIPs).** User-created resources built specifically to track costs and usage metrics for a model in one Region (referencing the regional foundation model) or across multiple Regions (referencing a system-defined cross-Region inference profile).

You can pass an inference profile ARN in `modelId` for `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, Knowledge Base generation and parsing, Model Evaluation jobs, Prompt Management, and Bedrock Flows. Billing is always calculated using the price of the model in the Region from which you call the inference profile.

### Cost allocation with application inference profiles

Application inference profiles let you attach AWS cost allocation tags to `bedrock-runtime` workloads (`InvokeModel`, `Converse`, and `Chat Completions`) so billed dollars flow to AWS Cost Explorer and AWS Cost and Usage Reports (classic CUR and CUR 2.0) at a daily, per-usage-type grain. Once you create and tag an AIP, you must activate those tag keys under Cost allocation tags in the AWS Billing and Cost Management console. Activation is not retroactive and can take up to 24 hours before tags appear in reports.

Watch two important architectural constraints on AIPs:

- **API compatibility.** Application inference profiles are not supported by the `Responses` and `Chat Completions` APIs on either endpoint (`bedrock-runtime` or `bedrock-mantle`); passing an AIP to those APIs fails with an HTTP 400 error. Use Projects on `bedrock-mantle`, or use IAM principal attribution and per-request metadata tagging instead. System, geographic, and global inference profiles work normally across those APIs.
- **Profile proliferation.** Each AIP binds to one specific model, meaning every unique combination of model, team, and tag set requires its own profile. As new model versions launch, profile counts multiply. AWS recommends Projects for flexibility, tagging AIPs at the team or cost center level rather than per user, and pairing AIPs with IAM principal attribution for user-level billing or request metadata for per-prompt token counts.

### Best practices for cost attribution

Accurate chargeback across many teams requires matching each mechanism to the right question and enforcing tags centrally:

- **Pick the right signal.** Use IAM principal attribution for per-user or per-team dollars on the bill, AIPs (on `bedrock-runtime`) or Projects and Workspaces (on `bedrock-mantle`) for per-application dollars, and per-request metadata tagging with model invocation logs for per-prompt token counts. Combine native billing tags with invocation log metadata and reconcile log-based rate estimates against CUR periodically.
- **Design low-cardinality tags.** Reserve resource and IAM principal tags for stable, controlled-vocabulary keys such as `team`, `environment` (`production`, `staging`, `development`), `feature`, `application`, or `costCenter`. Put high-cardinality values such as session ID, trace ID, or experiment ID only in `requestMetadata` so they do not bloat cost allocation tag space.
- **Enforce tags in a shared gateway.** Because `requestMetadata` and session tags are opt-in and Bedrock never rejects untagged calls, inject them inside a shared client wrapper or LLM gateway. Lock down direct Bedrock access using SCPs or IAM policies so all traffic passes through the gateway. If the gateway re-assumes an IAM role per user or tenant with `RoleSessionName` or session tags, cache the STS credentials for the session lifetime to avoid hitting AWS STS rate quotas.
- **Protect sensitive data and respect limits.** Never place PII (such as email addresses), credentials, or regulated data in `requestMetadata` (which lands in invocation logs) or session tags (which surface in CUR 2.0); use hashed internal user IDs instead. Stay within limits: 16 entries per request for `requestMetadata` (256 characters per key and value) and up to 50 tags on IAM principals.

### Provisioned Throughput versus on-demand capacity

Provisioned Throughput reserves dedicated model capacity measured in Model Units (MUs), where each MU guarantees a specific input-tokens-per-minute and output-tokens-per-minute throughput rate for a chosen model. You are billed hourly based on the model, the number of MUs, and your commitment term:

- **No commitment.** Delete the Provisioned Throughput at any time, paying the highest hourly rate.
- **1 month or 6 months.** Cannot be deleted until the commitment term expires, offering progressively larger hourly discounts.

Billing continues continuously until the Provisioned Throughput resource is deleted. Unlike base models where Provisioned Throughput is optional for capacity guarantees, customized models require Provisioned Throughput to run inference (with hourly pricing matching the base model they were customized from). Note also that inference profiles do not support Provisioned Throughput. Financially, Provisioned Throughput beats on-demand only when sustained, steady token utilization keeps MUs busy enough that the discounted fixed hourly charge falls below equivalent per-token on-demand spend; bursty or low-duty workloads lose money on idle MUs.

### Optimizing cost and availability with Bedrock service tiers

Amazon Bedrock offers four service tiers controlled via the optional `service_tier` (`serviceTier` in `Converse`) request parameter:

- **Reserved Tier.** Reserves separate prioritized capacity targeting 99.5% uptime for mission-critical workloads with zero tolerance for throttling, billed monthly per 1K TPM over 1-month or 3-month commitments (minimum 100,000 input TPM and 10,000 output TPM; contact your AWS account team to enroll or delete). Traffic above the reserved ceiling overflows automatically to the Standard tier. When prompt caching is active, size Reserved input TPM by summing CloudWatch `InputTokenCount` and `CacheWriteInputTokens`.
- **Priority Tier.** Delivers the fastest response times at a price premium over standard on-demand with no advance reservation, prioritizing requests ahead of Standard and Flex.
- **Standard Tier (`default`).** Provides consistent everyday performance and serves requests when `service_tier` is omitted or set to `"default"`.
- **Flex Tier.** Offers a pricing discount for workloads tolerant of longer processing times, such as model evaluations, document summarization, and asynchronous agentic workflows.

Requests using `priority`, `default`, and `flex` share your model's on-demand quota, whereas `reserved` capacity has its own separate allocation. API responses, CloudTrail events, and CloudWatch metrics (`ModelId`, `ServiceTier`, and `ResolvedServiceTier`) reveal which tier actually served each request.

## How it works in practice

A centralized gateway wrapper enforces consistent team attribution on `bedrock-runtime` by targeting a tagged application inference profile ARN, stamping low-cardinality and high-cardinality `requestMetadata` (without PII), and selecting `serviceTier` per workload class:

```python
import boto3

AIP_ARN = "arn:aws:bedrock:us-east-1:111122223333:inference-profile/my-team-profile"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def invoke_governed(prompt_text, team_name, trace_id, workload_priority="default"):
    # Valid serviceTier values: reserved, priority, default, flex
    response = bedrock_runtime.converse(
        modelId=AIP_ARN,
        messages=[{"role": "user", "content": [{"text": prompt_text}]}],
        serviceTier={"type": workload_priority},
        requestMetadata={
            "team": team_name,
            "environment": "production",
            "trace_id": trace_id,
        },
    )
    return {
        "text": response["output"]["message"]["content"][0]["text"],
        "usage": response["usage"],
        "served_tier": response.get("serviceTier"),
    }


summary = invoke_governed(
    prompt_text="Summarize quarterly compliance ticket trends.",
    team_name="risk-analytics",
    trace_id="trace-88412",
    workload_priority="flex",
)
print(summary["usage"], summary["served_tier"])
```

The application inference profile delivers daily billed dollars per team to Cost Explorer and CUR 2.0, while `requestMetadata` sends `trace_id` to invocation logs for per-call debugging and cost modeling without polluting Cost Explorer tag cardinality.

### Comparing Bedrock capacity and cost attribution options

| Option | Billing and commitment | Quota behavior | Best suited for |
|---|---|---|---|
| Standard tier (`default`) | Pay per token, no commitment | Shares on-demand quota | Everyday interactive and routine tasks |
| Flex tier (`flex`) | Discounted per-token pricing, no commitment | Shares on-demand quota | Latency-tolerant summaries, evaluations, agents |
| Priority tier (`priority`) | Premium per-token pricing, no commitment | Shares on-demand quota | Customer-facing bursts needing top priority |
| Reserved tier (`reserved`) | Monthly per 1K TPM, 1 or 3 months | Separate reservation; overflows to Standard | Mission-critical apps needing 99.5% uptime target |
| Provisioned Throughput | Hourly per Model Unit, none / 1 / 6 months | Dedicated fixed MU capacity | Sustained high-utilization traffic or custom models |

:::predict A team’s monthly report shows a sudden cost increase after enabling a cost allocation tag, but the tag was activated yesterday and the report covers the prior month. Should the team expect the tag to reclassify those earlier charges?
No. Tag activation is not retroactive and can take up to 24 hours to appear in Cost Explorer and CUR. Keep the prior period intact, verify the tag is active, and assess tagged usage after the reporting delay before drawing a cost conclusion.
:::

:::warning Common pitfalls
- **Passing an application inference profile ARN to `Responses` or `Chat Completions`.** Both APIs reject AIPs with HTTP 400 on either endpoint; use Projects on `bedrock-mantle` or IAM principal attribution instead.
- **Waiting for historical costs to show up after activating cost allocation tags.** Tag activation is never retroactive and takes up to 24 hours to surface in Cost Explorer and CUR.
- **Putting user emails or high-cardinality trace IDs into resource or session tags.** Email addresses leak PII into CUR 2.0 and invocation logs, and high-cardinality tags degrade billing analytics; use hashed IDs and keep trace IDs in `requestMetadata`.
- **Under-sizing Reserved tier TPM when prompt caching is enabled.** Because token quota burn includes both `InputTokenCount` and `CacheWriteInputTokens`, you must sum both CloudWatch metrics before sizing a reservation.
- **Assuming Provisioned Throughput works with cross-Region inference profiles.** Inference profiles do not support Provisioned Throughput, and Provisioned Throughput continues billing hourly until explicitly deleted.
:::

:::exam-lens Exam focus
- Distinguish application inference profiles (model-specific cost allocation tags for `InvokeModel` and `Converse`, daily CUR/Cost Explorer dollar grain) from `requestMetadata` (per-call token grain in invocation logs, 16-key limit).
- Know gateway attribution best practices: enforce tags in a shared wrapper blocked behind SCP/IAM controls, and cache STS assumed-role credentials per user to avoid STS throttling.
- Compare Provisioned Throughput (hourly MU billing, no/1/6-month commitments, mandatory for custom models) with Reserved service tier (monthly TPM billing, 100K input / 10K output minimum, 1/3-month commitments, automatic overflow to Standard).
- Understand `service_tier` options (`reserved`, `priority`, `default`, `flex`) and how `ResolvedServiceTier` in CloudWatch tracks actual execution tier.
:::

## Summary

- Application inference profiles attach cost allocation tags to single-Region or cross-Region models for `InvokeModel` and `Converse`, delivering daily aggregated dollars to Cost Explorer and CUR 2.0.
- Effective governance combines low-cardinality billing tags with high-cardinality `requestMetadata` stamped centrally in a shared wrapper or gateway without PII.
- Provisioned Throughput guarantees Model Unit capacity for steady workloads and custom models, billing hourly until deleted.
- Service tiers let workloads trade price for prioritization (`priority`, `default`, `flex`) on shared on-demand quota or reserve dedicated TPM (`reserved`) with automatic Standard overflow.
