---
id: awsdeng-l-007
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-4
lang: en
title: Writing reliable Python handlers for data events
summary: Parse event records, validate inputs, and make Python ingestion handlers safe to retry.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - Apply programming concepts.
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-handler.html
  title: Defining Lambda function handlers in Python
  checked: '2026-12-13'
  expect:
  - 'handler function Parameters: event: Dict containing the Lambda function event data context'
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
  title: Using Lambda with Amazon S3
  checked: '2026-12-13'
  expect:
  - Amazon S3 can send an event to a Lambda Event Function when an object is created or deleted.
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
A media company receives partner exports in an S3 landing bucket. A small Lambda function validates each new object and writes a record to a processing queue. A handler that assumes every event has one record fails on batched notifications, while an unhandled duplicate can enqueue the same object twice. The team needs code that validates the event shape and treats repeated delivery as normal.
:::

## What you need to know

### The handler contract

A Python Lambda handler receives an event object and a context object. The event describes the invocation, and the context provides invocation metadata. The shape of the event depends on the invoking service. An S3 notification includes a collection of records, and each record carries object and bucket information. Do not treat every event as if it were a custom dictionary with a single `key` field.

Read the service's event structure, validate required fields, and reject unsupported shapes explicitly. A malformed record should produce a useful error without logging sensitive payload contents. Object keys in S3 event records are URL encoded. Decode them according to the event format before using them as keys. Preserve the bucket and decoded key as a pair; the key alone is not globally unique.

The handler should stay small. It can validate metadata and dispatch work, while a Glue job or another fit-for-purpose processor handles large files. Lambda invocation duration and memory are bounded by configuration, so loading a large dataset entirely into memory may be a poor design. Stream or delegate the data processing where practical. The exam objective asks you to apply programming concepts in a data engineering context, including choosing a safe way to process event input.

### Make event processing idempotent

Event-driven systems can deliver duplicates or retry failed invocations. Design the processing action so the same logical input does not create multiple independent results. A simple idempotency key can combine bucket, object key, and version identifier when versioning is in use. Store the key in a durable deduplication mechanism with a conditional write or equivalent atomic operation. A local Python set is not sufficient because separate Lambda execution environments do not share reliable memory.

If the function only places work on a queue, consider whether duplicate messages are acceptable downstream. If not, deduplicate before dispatch or make the consumer idempotent as well. A successful response should mean the intended durable action occurred. Returning success before persisting the work can lose data if the runtime then shuts down. Conversely, performing an external side effect and then failing before acknowledging the invocation can cause the side effect to repeat. This is why the idempotency boundary must include the durable action, not just parsing.

### Validate, log, and fail deliberately

Validate that the record names an allowed bucket and expected prefix before dispatching it. Use clear exceptions for invalid configuration or malformed input. Avoid catching every exception and returning a success-shaped response; that hides errors from the invoking service and monitoring. Also avoid logging full customer records, signed URLs, or secrets. Log safe identifiers and a correlation value so an operator can find related processing attempts.

A Lambda function's execution role controls access to AWS resources. Keep permissions scoped to the bucket and downstream resource that the function needs. Application code should not contain access keys. Configuration values belong in approved environment configuration or a managed secret mechanism, according to their sensitivity. Least privilege limits the effect of an implementation bug or an unexpected event.

| Coding choice | Better pattern | Risk reduced |
|---|---|---|
| Event parsing | Validate required fields and support the documented record list | Crashes or silent omission on valid batched events |
| Duplicate handling | Durable idempotency key around the side effect | Duplicate queue messages or writes |
| Error handling | Raise or report failures that need retry or investigation | False success and lost work |
| Data movement | Pass object references to a processing service | High memory use and large invocation payloads |

## How it works in practice

A handler can iterate through the S3 records and extract safe metadata. This illustration does not implement a deduplication store; production code should make the check-and-record operation atomic. It also omits the queue client details so the event contract remains the focus.

```python
from urllib.parse import unquote_plus


def lambda_handler(event, context):
    records = event.get("Records")
    if not isinstance(records, list) or not records:
        raise ValueError("Expected one or more S3 records")

    work_items = []
    for record in records:
        try:
            bucket = record["s3"]["bucket"]["name"]
            encoded_key = record["s3"]["object"]["key"]
        except (KeyError, TypeError) as exc:
            raise ValueError("Malformed S3 record") from exc

        key = unquote_plus(encoded_key)
        if bucket != "partner-landing" or not key.startswith("incoming/"):
            raise ValueError("Object outside approved intake location")

        work_items.append({"bucket": bucket, "key": key})

    # Persist or dispatch each item with a durable idempotency key.
    return {"accepted": len(work_items)}
```

The function validates all records before reporting acceptance. In a real implementation, decide whether the batch should be all-or-nothing or whether valid records can proceed when one record is malformed. The invocation source's retry semantics matter: failing the entire batch can cause valid records to be presented again. A durable per-record idempotency key makes that replay manageable. For S3 object notifications, consider object version information where available, since a new object version is distinct work from a repeated notification about the same version.

Test with one record, multiple records, a missing field, an encoded key containing spaces, an unexpected bucket, and a repeated event. Confirm that the function rejects unauthorized prefixes, creates one durable work item for duplicate delivery, and emits no sensitive object contents to logs. Monitor errors and throttling as operational signals, and alert on age of unprocessed objects so accepted events do not disappear into a stalled downstream queue.

:::predict A partner uploads a correction under yesterday's object key. The handler ignores it because that key is marked complete. How should the team distinguish a retry from a new delivery?
Define the delivery identity with the partner. If the bucket preserves versions, use the bucket, key and object version to identify the exact input. Otherwise require an immutable delivery reference that changes with each correction. Record completion only after durable output is available. Test by sending the original notification twice and then a correction with the same key. The first pair should produce one result. The correction should enter the agreed replacement process, with a record of which earlier result it supersedes.
:::

:::warning Common pitfalls
- **Assuming the event has one record.** Iterate over the documented list and test multiple-record input.
- **Using the encoded S3 key directly.** Decode the event key before looking up the object.
- **Using process memory for deduplication.** Use durable storage with an atomic idempotency operation.
- **Catching all errors and returning success.** Let retryable or actionable failures remain visible.
- **Reading an entire large file into memory.** Pass the object reference to a service designed for the workload.
- **Logging the complete event.** Log safe identifiers and correlation data only.
:::

:::exam-lens Exam focus
- Match code assumptions to the event source's documented schema.
- Validate input before triggering downstream processing.
- Account for retries and duplicates with durable idempotency.
- Keep large data processing separate from lightweight event coordination.
- Use execution roles and safe logs to protect data access.
:::

## Summary

- Lambda receives an event and context, but event structure depends on the source.
- Validate records, decode object keys, and check allowed locations.
- Treat duplicate delivery as an expected condition and protect durable side effects.
- Keep handlers focused on coordination when files are too large for in-memory processing.
- Surface failures clearly and log only safe operational metadata.
