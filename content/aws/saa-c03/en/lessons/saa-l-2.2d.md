---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Immutable infrastructure, automation, quotas and monitoring for reliability"
summary: "Release a reproducible fleet and verify the replacement, the standby Region's capacity and the application's health."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nobody can reproduce the production checkout fleet
Engineers patched three checkout servers independently and left them running different library versions. A release rolls back only after two hours because the team has to reconstruct old package versions. In a separate exercise, the standby Region cannot launch the planned replacement fleet. The next change must prove a repeatable deployment, an achievable standby capacity and a checkout alarm that detects customer impact.
:::

## Make instances replaceable and capture the change

Build an Amazon Machine Image (AMI) from a versioned recipe, test it and record its image ID and build manifest. EC2 Image Builder can manage the image build. For an Auto Scaling group, point a numbered launch template version at that AMI. Separate application configuration and durable data from the instance image. A replacement should discover the correct environment settings without inheriting a forgotten local edit. A previous healthy launch template and its AMI let the team reconstruct that release. A database schema change needs its own rollback plan because replacing application instances does not revert transactions or schema changes.

Put the network, load balancer, group and alarms in CloudFormation so reviewers can compare the declared stack with the change request. Use a change set to see whether a resource is added, modified, deleted or requires replacement before executing the update. A replacement for a database or network component deserves a separate operational check for downtime and data handling. A change set previews resource changes. The update can still fail if a resource cannot be created or the service rejects a change. Check stack events and application health during execution.

Use drift detection to identify supported resource properties that differ from expected values. Set properties that matter explicitly and check the coverage of the specific resource. A status of `NOT_CHECKED` means the check did not establish the current configuration for that resource. OS packages are a separate layer. Compare the instance's actual version or manifest with the approved image. After an emergency manual fix, update the source definition and build a replacement, preserving the approved change in the next release.

## Set a stop condition for replacement

An EC2 Auto Scaling instance refresh replaces instances in a series. A desired configuration can pin a new launch template version. Minimum and maximum healthy percentages govern how much capacity the refresh keeps or adds. Instance warmup gives a new target time to stabilize before continuing. Choose it from observations such as registration, application startup and cache loading time. Attach a meaningful CloudWatch alarm and verify it sees fresh data. Auto rollback requires a compatible desired configuration and a supported launch template version. The [instance refresh procedure](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) describes the configuration and prerequisites.

For example, the team has ten targets and can safely serve peak traffic with nine when all nine are warm. A minimum healthy percentage of 90 represents nine of ten at this group size. That leaves no spare capacity at the stated peak if a separate instance fails during the change. Plan a lower-risk change window or provision headroom first. Check how the maximum healthy percentage affects extra instance launches and whether the subnet has available addresses. Test a new version on a small set of instances and compare a representative checkout request before rolling forward.

Keep ALB target health and the business alarm separate. Target health decides whether a particular target should receive new requests. A checkout canary decides whether an external client can complete sign-in, add a training item and record its order. A successful health path with failing checkouts points to a dependency or behavior that the smoke check does not exercise. Use a dedicated test identity and sandbox data to avoid placing customer orders.

## Read the applied quota in the standby Region

The [AWS CLI Service Quotas example](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) uses `get-service-quota` with the EC2 Standard On-Demand quota code. Run this read-only adaptation in the recovery account and recovery Region. The training Region is Ireland. If using a different instance category or purchase option, find the relevant quota before using a code.

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

The example below illustrates a projected sandbox result. The quota counts vCPUs. The CLI's `Value` is the applied quota, while current use is a separate measurement.

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

Suppose existing instances consume 40 vCPUs and the exercise requires eight additional four-vCPU instances in this quota category. The plan needs 32 vCPUs and the remaining quota is 24. Record the shortfall of eight vCPUs and include extra headroom for refresh surges or a second workload. An approved service quota increase changes the allowed usage. If the plan needs guaranteed EC2 capacity in a specific AZ, assess an appropriate capacity reservation and verify the instance attributes and capacity separately. Also check related constraints such as free subnet IPs, load balancer quotas and dependency capacity.

Repeat the quota check with the same account and Region immediately before the exercise. The primary environment may have consumed years of quota increases that do not exist in a newer recovery environment. If the release can keep old and new targets running together, include both sets in the peak capacity calculation. Record the request ID for any planned quota change and keep the status open until you verify the applied value. If your application uses both Standard and another instance quota category, calculate the demand and headroom for each category separately.

## Work from the alarm to the dependency

* Use Amazon CloudWatch metrics and alarms to detect rising checkout errors, latency or missing successful transactions. Include the dimensions that distinguish the production service and Region.
* Use CloudWatch Logs Insights and distributed traces to find the operation contributing to the delay. New instrumentation can send traces to AWS X-Ray with OpenTelemetry. The X-Ray SDKs and daemon entered maintenance mode in February 2026, so new instrumentation should use the supported migration path described by AWS.
* Use AWS CloudTrail API activity and CloudFormation stack events to identify changes near the alarm time. Use AWS Health events to check for relevant AWS service events or account-specific scheduled changes.
* For quota throttling during normal traffic, use measured backoff with jitter and cap retry time at the business deadline. Spread independent worker requests through a queue where the application can process them asynchronously.

A legacy application that permits only one active server can still launch a replacement from a known image with an Auto Scaling group sized to one. Expect a wait for launch and readiness. Supported EC2 instances can also use automatic recovery for an underlying hardware impairment. AWS distinguishes simplified automatic recovery from recovery configured as a CloudWatch action. Both address an instance-level failure. Recovering a zonal workload after losing the AZ still requires usable capacity and data elsewhere. During the drill, measure the alarm time, replacement time and first successful checkout separately.

In the release record, store the image ID, launch template version, timestamps and the synthetic order ID. Test the rollback with that record in hand. A successful instance refresh and an alarm that stays healthy are stronger release evidence when a checkout actually succeeds after the replacement.

:::exam-lens Tie each tool to the evidence it produces
Use a change set to inspect planned CloudFormation changes, drift detection to compare supported deployed properties, and a repeatable image to replace application nodes. Check the applied quota and actual utilization in the target Region before a recovery exercise. Use a customer workflow metric to prove recovery and trace or event evidence to explain the timing.
:::
