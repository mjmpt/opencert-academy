---
id: pcd-l-4.2b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.2]
lang: en
title: "Batch and paginate API reads without losing records"
summary: "Use server pagination, bounded batches, and response tokens to process large result sets reliably."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects/list
    title: "Cloud Storage Objects list API"
    checked: 2026-12-19
    expect: ["pageToken", "nextPageToken"]
  - url: https://cloud.google.com/apis/docs/client-libraries-explained
    title: "Client libraries explained"
    checked: 2026-12-19
    expect: ["client libraries", "API"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A property management service lists thousands of tenant records through a Google Cloud API. The first implementation requests a very large page and times out, while another implementation fetches only the first page and silently misses older records. The API owner adds paginated iteration, bounds each batch, and stores progress so an interrupted job can resume.
:::

## What you need to know

### Pagination divides a large result into pages

Many APIs return a limited page of results with a continuation token such as `nextPageToken`. The client sends that token in the next request, often as `pageToken`, until no continuation token remains. The page size is generally a requested limit and the server may return fewer results. Always follow the token contract rather than assuming one response contains all records.

Use the client library's pager or iterator where available. It can fetch pages as the caller iterates. If calling REST directly, preserve the token exactly and stop only when the API indicates completion. Do not construct page tokens or increment an offset unless the API explicitly supports that model. Tokens are opaque continuation state.

Page tokens can expire or become invalid if the underlying collection changes, depending on the API. For long-running exports, decide whether to restart, resume from a durable checkpoint, or use a snapshot/export feature. Record the last processed stable resource ID or timestamp in addition to the token when the service supports safe resumption.

### Batching improves efficiency but has limits

Batching combines multiple operations into fewer requests, reducing network overhead. APIs impose request size, item count, or rate limits. A batch that is too large can fail entirely or exceed latency limits. Use bounded batches and handle partial failures according to the response schema. Do not assume every item succeeded because the outer request returned successfully.

Batch requests should be idempotent or carry stable operation identifiers when retries are possible. If a batch partially succeeds and the client retries all operations, duplicate effects can occur. Parse per-item status and retry only eligible failures. For read operations, split requests when the service returns a size or quota error.

### Pagination and batching interact with consistency

When a collection changes while the client scans pages, an API may return a consistent snapshot or a moving view. Check the service's guarantee. If the job requires a complete point-in-time export, use a snapshot or export mechanism when offered. For a live inventory sync, use updated timestamps and periodic reconciliation to detect changes that occurred during pagination.

Set a deadline per request and an overall job deadline. A small page reduces memory but may increase API calls; a large page reduces round trips but increases response size and retry cost. Choose page size based on latency, memory, quota, and API limits. Log progress and token state securely. Tokens are operational state, not user data, but should not be exposed if they encode sensitive context.

| Technique | Benefit | Risk to handle |
|---|---|---|
| Server page token | Retrieves subsequent result sets | Token lifecycle and changing source data |
| Larger page size | Fewer round trips | Larger responses, timeout, and memory use |
| Batch request | Lower request overhead | Partial success and per-item retry |
| Durable checkpoint | Resume after job failure | Checkpoint can become stale or inconsistent |
| Snapshot export | Stable point-in-time dataset | Export setup and freshness delay |

## How it works in practice

The export worker calls the API with a bounded page size. It writes each page to a staging table using a stable resource identifier. After a successful page write, it stores the continuation token and a checkpoint. If the job restarts, it resumes from the latest checkpoint when the API guarantees token validity. A reconciliation job catches updates missed during long scans.

```python
token = None
while True:
    page = client.list_resources(page_size=200, page_token=token)
    persist_idempotently(page.items)
    token = page.next_page_token
    save_checkpoint(token)
    if not token:
        break
```

The pseudocode illustrates a continuation loop. The actual field names and behavior depend on the API client. The function `persist_idempotently` keys records by stable resource ID and handles updates without creating duplicates. A real job also applies request deadlines, retry limits, and metrics for pages processed and records written.

For updates, the team groups a small number of independent operations into a batch. It parses every per-item result. If one item fails with a transient error, it retries only that item with bounded backoff. If the failure is invalid input, it writes the item to a reject table with a reason rather than repeating the entire batch.

Pagination loops should handle empty pages that still return a continuation token if the API allows that behavior. They should also detect repeated tokens to avoid an infinite loop if the client or service returns malformed state. Report total pages, records, duration, and retries so operators can distinguish a slow but progressing export from a stalled one. Write checkpoints only after the page data is durable.

If the job needs to export a large stable dataset, evaluate a managed export or snapshot instead of issuing millions of interactive list calls. A bulk export can provide a consistent view and lower request overhead, though it may have a freshness delay. The consumer should record which export time or snapshot it read. Choose the simplest mechanism that meets both freshness and completeness requirements.

If the API's data can change during pagination, use a high-water mark where the API supports it. For example, record an upper timestamp at job start and read only resources up to that boundary, then process later changes in a subsequent run. This does not create snapshot consistency unless the API guarantees it, but it can make incremental synchronization more manageable. Periodic full reconciliation remains useful for detecting missed updates or deletions.

## Case evidence: Pagination gap

A data export contains the first 500 records and then silently stops. The API response included a nextPageToken, but the scheduled worker marked the job complete after the first response. A separate hypothesis is that the query filter matched only 500 records, so inspect the returned count and filter independently. If the token is present and the worker never requests it, pagination handling is the leading cause. Follow the API’s documented token sequence; do not synthesize offsets unless the API defines them. Log page count, records processed, and completion state without logging record contents. Test an empty final page, a one-page response, and a multi-page response. The job should report incomplete when a page fetch fails and resume according to its checkpoint policy. A total count from a separate query can help validate completeness but does not replace correct token handling.

:::predict The first response returns 500 records and a nextPageToken; the worker exits successfully without another request. Is the filter the leading cause?
No. The token and missing follow-up request directly support a pagination control-flow defect. Verify the filter separately, then test token progression and final-page completion with a bounded dataset.
:::

:::warning Common pitfalls
- **Reading only the first page.** Continue until the API returns no next-page token.
- **Treating a token as an offset.** Pass opaque tokens back unchanged.
- **Assuming a requested page size is always returned.** Process the actual response and continuation token.
- **Retrying every batch operation after partial success.** Inspect per-item results and retry safely.
- **Assuming a long scan is a snapshot.** Check consistency guarantees or use an export snapshot.
- **Keeping progress only in memory.** Persist checkpoints for resumable jobs.
:::

:::exam-lens Exam focus
- Explain how `nextPageToken` and `pageToken` support pagination.
- Choose page sizes based on latency, quotas, and memory.
- Distinguish batch-level and per-item success.
- Make paginated exports resumable and idempotent.
- Account for source changes during long-running scans.
:::

## Summary

- API results may span multiple pages; follow continuation tokens to completion.
- Page size is a balance among calls, memory, latency, and quotas.
- Batch APIs can have partial success and per-item retry requirements.
- Use stable IDs and durable checkpoints for safe resumption.
- Verify whether a scan is snapshot-consistent or needs reconciliation.
