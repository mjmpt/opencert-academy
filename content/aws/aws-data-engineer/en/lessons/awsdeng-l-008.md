---
id: awsdeng-l-008
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-4
lang: en
title: Using Python SDK pagination and bounded processing
summary: Retrieve large result sets completely and process them with explicit checkpoints and failure handling.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - 'Task 1.4: Apply programming concepts.'
- url: https://docs.aws.amazon.com/boto3/latest/guide/paginators.html
  title: Paginators in Boto3
  checked: '2026-12-13'
  expect:
  - Paginators are a feature of boto3 that act as an abstraction over the process of iterating over an entire result
    set of a truncated API operation.
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-retries.html
  title: Understanding retry behavior in Lambda Event Functions
  checked: '2026-12-13'
  expect:
  - retry behavior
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
A data platform team writes a Python maintenance task that lists objects under thousands of customer prefixes and schedules missing partitions for repair. The first version calls an AWS API once and reports a clean run, but it silently ignores items beyond the first response page. When the task times out midway, a manual rerun repeats some repairs. The team needs complete pagination, bounded work, and a checkpoint strategy.
:::

## What you need to know

### API responses may be paginated

Many AWS APIs limit the number of records returned in one response. The response can include a continuation token that indicates more results are available. Code that reads only the first response can appear correct on small test data and fail as production volume grows. Boto3 paginators provide an iterator over the pages for supported operations. Check the service and operation documentation to confirm paginator support and available pagination configuration.

A paginator handles continuation mechanics. It does not decide which records are safe to repair, how to handle throttling, or when work is complete. The caller should still validate each item and record progress at a useful unit, such as a customer prefix or partition date. Avoid collecting every page into one giant Python list when the result set can be processed incrementally. Streaming the pages through a bounded loop limits memory use and makes progress easier to observe.

### Bound concurrency and side effects

An asynchronous API client or thread pool can improve throughput, but unbounded concurrency can exhaust memory, exceed service quotas, or amplify throttling. Start with sequential processing or a small explicit concurrency limit. Measure latency and error rates before increasing it. Keep each repair operation idempotent, for example by checking whether the target partition is already complete and recording the repair request under a stable key.

A checkpoint should mean that the work before it reached a durable and verified state. Saving a page token before finishing that page can skip records after a crash. Saving it only after all side effects complete can cause records on the page to be revisited. This is safe only when repeated work is idempotent. A robust design often records individual item outcomes and uses pagination as a retrieval mechanism, not the sole source of truth for processing progress.

### Distinguish application retries from event retries

SDKs can retry some service requests according to client configuration. The application may also retry a failed item, and Lambda or another event source may retry an invocation. These retry layers can overlap. A request can succeed at the service but lose its response, leaving the caller unsure whether the side effect happened. Use idempotent operations, service-supported conditional writes, or a deduplication record to make retries safe.

Do not treat every error as transient. Access denied, invalid parameters, and malformed records require correction rather than repeated calls. Classify errors, keep retry counts bounded, and emit a failure with enough context for investigation. For lengthy scans, split work into resumable units that fit the runtime and use durable progress records. A timeout should not be the only mechanism controlling task size.

| Technique | Purpose | Limitation |
|---|---|---|
| Boto3 paginator | Iterate through supported API result pages | Does not checkpoint business processing by itself |
| Small bounded batches | Limit memory and concurrent requests | Requires a deliberate throughput setting |
| Idempotency key | Make repeated side effects converge safely | Must be stored durably and checked atomically |
| Durable checkpoint | Resume after interruption | Must be written only after its work unit is verified |

## How it works in practice

The maintenance task uses a paginator for an operation that supports it, then processes one page at a time. The example uses an illustrative API operation and focuses on the iteration pattern. The exact paginator name and response keys must match the selected client operation.

```python
import boto3


def scan_prefixes(client, bucket, checkpoint_store):
    paginator = client.get_paginator("list_objects_v2")
    page_iterator = paginator.paginate(
        Bucket=bucket,
        Prefix="customer-data/",
        PaginationConfig={"PageSize": 500},
    )

    for page in page_iterator:
        for item in page.get("Contents", []):
            key = item["Key"]
            if not needs_repair(key):
                continue
            repair_partition_idempotently(key)
        checkpoint_store.record_completed_page(bucket, page.get("NextContinuationToken"))


s3 = boto3.client("s3")
```

This abbreviated code assumes helper functions that validate keys and persist progress. Before using a continuation token as a restart point, verify the token semantics for the operation and checkpoint only after all records in the page are complete. If an exception occurs partway through, rerunning the page may repeat earlier repairs. That is why `repair_partition_idempotently` must either detect a completed partition or write through an atomic conditional operation.

In production, add structured logs for the bucket, work unit, page count, and outcome. Do not log full object contents. Track counts for examined, skipped, repaired, and failed items; alert when failures exceed the agreed threshold or the scan misses its completion window. Test against a dataset large enough to produce multiple pages, and inject a failure during a page to verify that restart behavior neither loses nor corrupts work.

The `PageSize` configuration is a request hint where supported. The service can return fewer items. Correct code follows the paginator rather than assuming a particular number of results in every page. Similarly, a continuation token is opaque. Pass it through the supported paginator interface rather than constructing or editing it. If the task is distributed across workers, assign disjoint prefixes or partitions to avoid two workers repairing the same unit concurrently.

Finally, verify the result independently. Compare the expected set of partitions with the set marked complete, and inspect a sample of repaired outputs. An API call returning without an exception does not prove that the business objective was achieved. A meaningful success condition is that every eligible work unit has a recorded outcome, with failures visible and replayable.

:::predict A Python task lists a prefix in pages. The process stops after writing half a page, but the saved checkpoint points to the next page. What will a restart miss?
It can skip the unwritten half. Advance the checkpoint only after the page is durably handled, or maintain a reliable record of completed items. Test a failure between the last write and the checkpoint update as well. In that case the same page can return, so repeated processing must be safe.
:::

```oca-lab
{
  "id": "awsdeng-008-review",
  "type": "branch",
  "title": "Resume a paginated scan",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The job has two seconds left and another full page is available. It cannot safely finish that page. What should it save?",
      "choices": [
        {
          "label": "Save the position after the new page.",
          "verdict": "avoid",
          "outcome": "The next run can skip pending objects.",
          "explain": "The checkpoint would claim unfinished work."
        },
        {
          "label": "Keep the last confirmed continuation position.",
          "verdict": "best",
          "outcome": "The next run can fetch the unprocessed page.",
          "explain": "Fetching a page does not commit its contents.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A retry sees objects already recorded in the destination. What should determine whether to write again?",
      "choices": [
        {
          "label": "Discard the entire page on the first match.",
          "verdict": "avoid",
          "outcome": "Unwritten items may be lost.",
          "explain": "One match proves only that one item completed."
        },
        {
          "label": "Compare each immutable item identity with committed results.",
          "verdict": "best",
          "outcome": "Completed items can be recognized individually.",
          "explain": "A partially handled page contains mixed states."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reading only one response.** Use a paginator or explicit continuation loop for supported operations.
- **Assuming the requested page size is guaranteed.** Iterate until the paginator is exhausted.
- **Keeping all results in memory.** Process each page with a bounded working set.
- **Checkpointing before side effects finish.** Record progress only after the work unit is durable.
- **Retrying non-transient errors indefinitely.** Classify failures and bound retries.
- **Increasing concurrency without measurement.** Watch throttling, latency, memory, and downstream capacity.
:::

:::exam-lens Exam focus
- Recognize truncated API results and use pagination to process the full set.
- Keep processing bounded when data volume exceeds memory or runtime limits.
- Separate pagination progress from durable business completion.
- Design retried work to be idempotent and distinguish transient from permanent errors.
- Verify outcomes with counts and a downstream data check.
:::

## Summary

- One API response may not represent the complete result set.
- Boto3 paginators simplify supported continuation patterns.
- Process pages incrementally and checkpoint verified work units.
- Make retries safe with durable idempotency and bounded error handling.
- Measure concurrency and validate the resulting data, not only the API call.
