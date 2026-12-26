---
id: awsdop-l-023
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-1
lang: en
title: Collect and route logs and metrics across accounts
summary: Design CloudWatch collection, centralization, retention, and export around the signal operators need.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Configure the collection, aggregation, and storage of logs and metrics.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs?
  checked: '2026-12-13'
  expect:
  - centralize the logs from all of your systems
  - Log retention
  - Centralize logs across accounts and regions
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Install-CloudWatch-Agent.html
  title: Collect metrics, logs, and traces using the CloudWatch agent
  checked: '2026-12-13'
  expect:
  - collects metrics, logs, and traces
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch-Metric-Streams.html
  title: Use metric streams
  checked: '2026-12-13'
  expect:
  - continually stream CloudWatch metrics
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health services company runs patient scheduling across twelve AWS accounts. After a release, support sees intermittent 5xx responses, but the application logs stay on individual EC2 instances and the platform team has no shared view. The change ticket asks for searchable central logs, host memory metrics, and a retention policy that supports incident review without collecting unnecessary data.
:::

## What you need to know

### Collection starts with a signal and its owner

Monitoring design begins by naming what operators need to see, where that signal originates, and who can read it. AWS services publish many standard metrics to CloudWatch automatically. An EC2 instance's basic metrics do not include every operating-system detail. Memory use, disk consumption, process state, and application log files require an agent or application instrumentation. The CloudWatch agent gathers metrics, logs, and traces from EC2 instances, on-premises servers, and containerized applications. Choose and test its configuration model, then provide the IAM permissions and network path required for delivery.

A useful collection record identifies the account, Region, resource or application, signal name, unit, interval, and destination. Metrics have a namespace and dimensions that identify the measured series. A metric named `RequestLatency` with a `Service=booking` dimension is a different series from the same name with `Service=claims`. Dimensions improve diagnostic grouping, but unbounded values such as request IDs or customer IDs create too many unique series. Put high-cardinality detail in logs or traces instead. Keep dimensions stable and meaningful to responders.

### Logs need a deliberate grouping and lifecycle

CloudWatch Logs organizes events into log groups and streams. A group commonly represents an application component or workload, while streams distinguish sources such as instances or containers. Centralization lets responders search multiple sources using one service. It does not remove the need to identify the originating account, Region, application, and host. Include those values in structured events or use available centralized log system fields so that an alert can be traced to its owner.

Log group retention is indefinite by default. A team must select a retention period that matches operational and compliance requirements instead of assuming data will expire. Deletion protection can add a safeguard against accidental group removal, but it is not enabled by default. Restrict access with IAM, decide whether sensitive fields should be masked, and avoid logging credentials or unnecessary personal data. Encryption in transit and at rest is supported; customer managed KMS keys may be selected where key ownership and policy requirements call for them. Key permissions become part of the ingestion and read path, so test the full flow before enforcing a key policy.

### Aggregation and storage paths serve different jobs

CloudWatch Logs centralization can replicate logs across accounts and Regions into a central account and Region. This is useful when a security or operations team must investigate workloads without assuming access to every application account. Log subscriptions deliver matching events to supported downstream services such as Kinesis Data Streams, Lambda, Firehose, or OpenSearch Service. A subscription is a streaming integration, so plan destination permissions, throughput, retries, and monitoring. It is not the same as a long-term archive policy.

Metric filters turn matching log events into numerical CloudWatch metrics. These metrics can feed graphs and alarms. Filters work on events arriving after creation, so they do not backfill history. Metric streams continuously deliver CloudWatch metrics to a selected destination, including Firehose or S3. Use a metric stream when a downstream analytics platform needs a continuing metric feed. Use a log subscription when consumers need log events. Use retention and exports when the requirement is durable historical log access. Choose based on the data type and operator workflow, not on the fact that all three can move data elsewhere.

### Separate collection from observation

An ingestion pipeline can be healthy while the signal is poor. Validate timestamps, units, dimensions, missing intervals, and representative event samples. A dashboard should answer operational questions rather than merely display every collected value. For example, a service owner may need request rate, error rate, latency, queue depth, and a deployment marker together. A central team may need account and Region dimensions for comparison. Document ownership and alarm routing with the signal definition so a metric does not become an unexplained number after its author leaves.

## How it works in practice

For the scheduling service, the platform team first divides collection into application logs, host metrics, and service metrics. The application emits JSON events with a timestamp, service name, severity, request route, and response code. The team removes patient identifiers before ingestion. The CloudWatch agent collects the application file and selected operating-system measurements. The instance profile grants only the required delivery actions, and the agent configuration is distributed through the organization's approved configuration process.

The central account receives copies from workload accounts through CloudWatch Logs centralization. The team standardizes group names by environment and service, then applies explicit retention settings. A sample naming convention is `/prod/scheduling/api`; each stream still identifies its source. Access policies permit the on-call role to query production groups and permit the audit role to read the longer-lived archive. The operator validates that a denied read is intentional and that the application role cannot delete the central group.

A simplified agent configuration fragment illustrates the source mapping. The complete configuration also needs agent-specific metrics and credentials setup, which the team validates in a test instance before fleet rollout.

```json
{
  "logs": {
    "logs_collected": {
      "files": {
        "collect_list": [
          {
            "file_path": "/var/log/scheduling/app.json",
            "log_group_name": "/prod/scheduling/api",
            "log_stream_name": "{instance_id}"
          }
        ]
      }
    }
  }
}
```

The team tests one instance and confirms new events arrive with correct timestamps and source identity. It checks the agent's own status and CloudWatch delivery metrics, then queries a known deployment event. Only after this evidence is recorded does the team roll configuration across the fleet. If the event volume rises sharply, responders inspect both the source and ingestion path rather than assuming the service itself is failing.

For trend analysis, the team creates a metric filter for a stable structured field such as `status = 500`, and publishes a count metric in a service namespace. A filter test uses recent sample events because filters are not retroactive. The team can then alarm on the metric and compare it with request volume. It avoids putting `customerId` into a dimension because that would create a new metric series per customer. For continuous external analysis, it streams selected metrics through Firehose to an S3 data lake. Logs that require event-by-event processing instead use a subscription filter with a separately sized destination.

| Requirement | Suitable mechanism | Operational check |
|---|---|---|
| Host memory and disk data | CloudWatch agent | Confirm permissions, config rollout, and expected metric dimensions |
| Searchable application events | CloudWatch Logs groups and Insights | Confirm fields, timestamps, access, and retention |
| Numeric count derived from events | Metric filter | Test against new matching events and inspect emitted metric |
| Ongoing metric export | CloudWatch metric stream | Validate destination delivery and included metric selection |
| Event processing or routing | Logs subscription filter | Size and monitor destination, role, retries, and throttling |

:::predict A central dashboard shows application errors from all twelve accounts, but the EC2 memory series is absent for two accounts and logs expire before the incident review window. What should the operator verify first?
Check CloudWatch agent deployment and permissions in the two source accounts, then verify the central account access path. Set log retention to the approved review period and confirm it on the source groups. The dashboard cannot compensate for missing collection or short retention.
:::

:::warning Common pitfalls
- **Assuming basic EC2 metrics include memory.** Install and configure the agent when operating-system metrics are required.
- **Leaving log retention at its default.** Choose and verify a period that meets the documented need.
- **Using a log subscription as an archive plan.** Design retention and durable storage separately from event processing.
- **Adding unique identifiers as metric dimensions.** Keep dimensions bounded and move per-request detail into logs or traces.
- **Expecting a new metric filter to analyze old events.** Validate with new arrivals or use a query against retained logs for historical analysis.
- **Centralizing without source identity.** Preserve account, Region, service, and environment context so an alert has an actionable owner.
:::

:::exam-lens Exam focus
- Select the CloudWatch agent when detailed host measurements or file collection are needed.
- Distinguish metric filters, metric streams, and log subscriptions by the data they produce or deliver.
- Plan CloudWatch Logs group retention and access instead of assuming a default lifecycle.
- Identify account and Region aggregation needs in multi-account monitoring designs.
:::

## Summary

- CloudWatch receives many service metrics automatically, while agent collection adds host and file data.
- Log groups organize events and require explicit access and retention decisions.
- Centralization improves cross-account investigation when source context is retained.
- Metric filters create numerical metrics from matching log events and do not backfill.
- Metric streams export metrics continuously; subscriptions route log events to processors or destinations.
- Verify permissions, timestamps, dimensions, and delivery before broad rollout.
