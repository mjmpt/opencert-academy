---
id: awsdeng-l-021
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-3
lang: en
title: Operate data pipelines through observable signals
summary: Use run status, service metrics, logs, and freshness signals to detect pipeline failures and guide a safe
  recovery.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/monitor-profile-glue-job-cloudwatch-metrics.html
  title: Job monitoring and debugging (AWS Glue)
  checked: '2026-12-13'
  expect:
  - You can collect metrics about AWS Glue jobs and visualize them on the AWS Glue and Amazon CloudWatch consoles to identify and fix issues
  - Narrow down the root cause using the identified metric
- url: https://docs.aws.amazon.com/firehose/latest/dev/monitoring-with-cloudwatch-metrics.html
  title: Monitor Amazon Data Firehose with CloudWatch metrics
  checked: '2026-12-13'
  expect:
  - monitor the IncomingBytes and IncomingRecords metrics to keep track of data ingested into Amazon Data Firehose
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
A regional food distributor receives order files in Amazon S3, transforms them with AWS Glue, and delivers a curated feed to an analytics bucket. On Monday, the dashboard shows yesterday’s partition, although the Glue job reports success. The data operations engineer must determine whether ingestion stopped, processing lagged, or delivery failed, then restore service without concealing the missing interval.
:::

## What you need to know

### Observe the pipeline as separate stages

A pipeline is a sequence of state transitions. Data arrives, becomes eligible for processing, is transformed, and is delivered to a consumer. A successful status for one stage proves only that stage reached its service-defined completion state. It does not prove that the expected source records arrived, that the output is complete, or that a downstream consumer read it.

Track signals at each boundary. For a scheduled Glue job, inspect the run status, start and end times, run identifier, arguments, and error details. Compare its duration and input and output measures with prior successful runs. Glue job metrics can help identify abnormal driver or executor behavior. Enable the relevant job metrics and observability metrics, then inspect the Glue run monitoring page, job details, or CloudWatch. Logs from the driver or a specific executor help test a hypothesis suggested by a metric.

For streaming delivery, distinguish producer activity from destination delivery. Firehose publishes metrics such as `IncomingRecords` and `IncomingBytes`, while destination-specific metrics describe delivery and freshness. A nonzero input signal with old destination data suggests a different failure point from a quiet producer. Firehose publishes CloudWatch metrics at one-minute intervals; brief bursts may not be fully visible in those aggregates. Do not treat an absent short-lived spike as proof that no records arrived.

### Define useful operational signals

Choose signals that answer a question and identify an owner. A pipeline dashboard might include last successful completion, age of the newest expected partition, run duration, input row or byte count, output count, and failed-record count. Metrics need dimensions that separate production from test runs and one pipeline from another. A total across all jobs can hide the one failing feed.

Freshness is often more meaningful than service uptime. Define the expected arrival cadence and an acceptable delay with the data owner. If a daily file is due by 06:00, alert on the missing arrival or late output after an agreed grace period. A freshness check should use the timestamp or partition that represents business data, not merely the object modification time if upstream systems can rewrite old files.

An alarm is an attention mechanism, not a diagnosis. Use a threshold tied to a known operational boundary, evaluate it over a period appropriate to the cadence, and route it to a team that can act. Pair a failure alarm with run logs and a runbook. Avoid alarming on every small metric fluctuation. For Firehose, AWS documentation specifically recommends alarms for destination metrics and describes freshness and throttling as useful signals. Tune alarm behavior to the stream’s volume and destination.

### Separate symptoms, causes, and recovery

A late partition may result from no source data, an upstream delivery delay, a failed job, a slow transformation, a permission change, or a destination write problem. Start with the earliest boundary that lacks evidence. Compare the expected input with actual input, then follow the run identifier through logs and output locations. This sequence narrows the search while preserving evidence.

Recovery must account for idempotency and duplicates. Determine whether the job can safely process the same partition again, whether it overwrites or appends, and whether bookmarks or checkpoints affect replay. Inspect the target partition before retrying. If a prior run partially wrote output, use the pipeline’s documented cleanup or overwrite behavior rather than improvising a broad deletion. Preserve run IDs, timestamps, and error messages in the incident record.

| Signal | What it can establish | What it cannot establish alone |
| --- | --- | --- |
| Glue run status | Whether that run reached a reported terminal state | Whether its input was complete or output met business rules |
| Glue metrics and logs | Where resource or execution behavior changed | Whether the business result is correct |
| Firehose incoming metrics | Whether the stream reported incoming volume | Whether the destination received every expected record |
| Output freshness check | Whether a consumer-facing result is recent enough | Why the result is late |

## How it works in practice

A team runs a Glue Spark job each morning. The consumer expects a partition for the previous UTC date by 06:30. The job status is `SUCCEEDED`, but the partition is absent. The engineer records the run ID and checks the job’s input and output metrics. Input bytes are close to normal, but the output object count is zero. The job log shows that the source prefix matched no files for one date, so the transformation completed over an empty input.

The engineer next checks the upstream S3 arrival record and sees that the producer delivered the file under a changed date prefix. The response is to correct the input mapping and replay only the missing date, after confirming the job’s write mode for that partition. They verify the output row count and freshness check before marking the incident recovered. The alert remains tied to the missing business partition, so the next run will still detect a recurrence.

For Glue profiling, the operational sequence is straightforward:

1. Enable Job metrics and, where useful, Glue Observability metrics in the job definition.
2. Confirm that the script initializes `GlueContext` when using the documented profiling workflow.
3. Run the job and select the specific run, rather than looking only at an account-wide chart.
4. Compare the abnormal metric with the driver or executor log stream for that run.
5. Record the finding and update the runbook if the same failure mode recurs.

For Firehose, open CloudWatch Metrics, choose the Firehose namespace, and select the stream or destination metrics. Review incoming volume alongside destination delivery and freshness metrics. A stream with incoming records but rising delivery freshness needs destination-side investigation. A stream with no incoming records requires checking the producer or source. A sustained `ThrottledRecords` increase calls for checking configured throughput and the actual stream pattern before changing capacity.

:::predict All transformation jobs are green. The newest order visible to dispatch is six hours old. Which signal should page the operator?
Compare the latest published business timestamp with the delivery target. Trace arrival, transformation and publication for that interval. Job status alone misses an upstream gap or a stale published pointer.
:::

:::warning Common pitfalls
- **Treating a green job as a complete data product.** Check business freshness, expected partitions, and meaningful output measures.
- **Using aggregate metrics for a single incident.** Filter by job name, run ID, stream, and destination so unrelated traffic does not obscure the failure.
- **Alerting on a metric without an action.** State who responds, what evidence they inspect, and the safe recovery path.
- **Assuming a short traffic burst must appear in a one-minute graph.** Check source records or logs when metric aggregation can hide a brief interval.
- **Retrying before checking partial output.** Understand overwrite, append, bookmark, and checkpoint behavior before replay.
- **Deleting evidence during cleanup.** Preserve run history, logs, timestamps, and affected partitions for diagnosis and audit.
:::

:::exam-lens Exam focus
- Distinguish pipeline service status from data freshness and completeness.
- Select metrics and logs that isolate a Glue run or Firehose destination.
- Use producer and delivery signals to locate the failed pipeline boundary.
- Choose an alert that corresponds to a clear operational response.
- Plan a replay only after checking how the pipeline handles duplicate or partial output.
:::

## Summary

- Monitor each pipeline boundary because one successful stage does not prove end-to-end delivery.
- Pair run status with freshness, volume, duration, and output checks.
- Use Glue metrics to narrow a run-level issue, then use its logs to confirm the cause.
- Compare Firehose input and destination signals to locate delivery problems.
- Preserve evidence and validate replay behavior before recovery.
