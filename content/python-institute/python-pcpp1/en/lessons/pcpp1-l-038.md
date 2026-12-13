---
id: pcpp1-l-038
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-4.4
lang: en
title: Build a REST client that handles responses
summary: Send HTTP requests with urllib, select CRUD methods, and analyze status and response data.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/urllib.request.html
  title: urllib.request, Extensible library for opening URLs
  checked: '2026-12-13'
  expect:
  - The urllib.request module defines functions and classes which help in opening URLs
  - The optional timeout parameter specifies a timeout in seconds
- url: https://docs.python.org/3/library/urllib.error.html
  title: urllib.error, Exception classes raised by urllib.request
  checked: '2026-12-13'
  expect:
  - The base exception class is URLError
  - an HTTPError can also function as a non-exceptional file-like return value
- url: https://docs.python.org/3/library/json.html
  title: json, JSON encoder and decoder
  checked: '2026-12-13'
  expect:
  - Serialize obj as a JSON formatted stream
  - Decoding JSON
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A service desk automation team must update a maintenance window through an internal REST API. A script currently sends a request and assumes that any response means success. During a test, the server returns a conflict for a stale record, but the job reports that the change completed. The client needs explicit method selection, bounded waits, response checks, and safe handling of errors.

## What you need to know

### REST uses resources and HTTP semantics

A REST API exposes resources through URLs and uses HTTP methods to express the requested operation. A client often reads a resource with `GET`, creates one with `POST`, replaces or updates a resource with `PUT` or `PATCH` according to the API contract, and removes one with `DELETE`. These method names do not guarantee that every API implements the same request body or behavior. Read the API documentation for the resource path, accepted fields, authentication, and method semantics.

### Construct and send a request

Python's `urllib.request.Request` can carry the URL, body, headers, and method. The method may be supplied explicitly, which makes the intended operation clear. A JSON request body starts as a Python object, is serialized with `json.dumps`, and is encoded to bytes before sending. Set the request content type to `application/json` when that matches the API. An `Accept` header can state which response format the client expects.

`urlopen` performs the operation and returns a response object that can be used as a context manager. Its `status`, `headers`, and final `url` help the client inspect what happened. Pass a timeout for blocking network operations so a stalled service does not hold a worker indefinitely. The timeout is a transport bound, not a retry policy. A retry policy needs separate limits and must account for whether repeating the operation can create duplicates or repeat side effects.

### Analyze status before decoding the body

The response status is part of the result. A successful response may have no body, particularly for operations where the API indicates completion through the status alone. Do not call `json.loads` on an empty body. Some responses may be an error representation in JSON, plain text, or no body at all. Check the status and content type before selecting a parser.

`urllib.request.urlopen` raises `urllib.error.HTTPError` for HTTP error responses under the default handler. `HTTPError` is also file-like and carries the status code and headers, so a client can inspect a structured error body when useful. `URLError` represents problems opening the resource, such as a connection-level failure, and exposes a reason. Other exceptions may also arise while reading or parsing the response. Catch specific failures where the code can make a meaningful decision.

An HTTP error and a transport error are not equivalent. A `404` says the server returned a response that the resource was not found. A timeout says the client did not receive a result in time. If a timeout occurs after sending a `POST`, the server may have completed the operation even though the client did not see the response. Repeating that request can create a duplicate unless the API provides an idempotency key or another safe mechanism.

### CRUD decisions must account for state

`GET` should not be used to change server state. Use the documented update method and include the resource identifier and required concurrency information. A conditional update can prevent overwriting a change another operator made after the client read the record. When an API returns an entity tag, its documentation may define how to send it back in an `If-Match` header. A precondition failure or conflict should lead to a fresh read and a deliberate merge, not blind repetition.

| Operation | Common method | Client decision | Response handling |
|---|---|---|---|
| Read a resource | `GET` | Use documented resource URL and query parameters | Parse only if a body is present and expected |
| Create a resource | `POST` | Check duplicate and retry semantics | Validate returned identifier and status |
| Replace or update | `PUT` or `PATCH` | Follow the API's field and concurrency rules | Treat conflict or precondition failure distinctly |
| Delete a resource | `DELETE` | Verify exact resource identity | Accept a documented no-content success |

### Keep credentials and data controlled

Use TLS endpoints and the approved authentication mechanism. Keep tokens out of source code and logs, and do not disable certificate checks to bypass a connection problem. Log operational details such as method, status, duration, and correlation ID. Avoid retaining full bodies by default because they may contain credentials or personal data.

## How it works in practice

This example updates a maintenance window in a test API. The URL and field names are illustrative, so the real endpoint and concurrency behavior must come from the service's documentation. The sample uses a placeholder token read from an environment variable and never prints it.

```python
import json
import os
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

API_ROOT = "https://api.example.invalid/v1"

def request_json(path, method="GET", payload=None, timeout=8):
    token = os.environ["SERVICE_API_TOKEN"]
    body = None if payload is None else json.dumps(payload).encode("utf-8")
    headers = {
        "Accept": "application/json",
        "Authorization": f"Bearer {token}",
    }
    if body is not None:
        headers["Content-Type"] = "application/json"
    request = Request(
        API_ROOT + path,
        data=body,
        headers=headers,
        method=method,
    )
    try:
        with urlopen(request, timeout=timeout) as response:
            raw = response.read()
            if not raw:
                return response.status, None
            content_type = response.headers.get_content_type()
            if content_type != "application/json":
                raise ValueError(f"unexpected response type: {content_type}")
            return response.status, json.loads(raw.decode("utf-8"))
    except HTTPError as exc:
        detail = exc.read(4096).decode("utf-8", errors="replace")
        raise RuntimeError(f"API returned HTTP {exc.code}: {detail}") from exc
    except URLError as exc:
        raise RuntimeError(f"API transport failed: {exc.reason}") from exc

status, current = request_json("/windows/842")
if status == 200 and isinstance(current, dict):
    updated = {
        "starts_at": "2026-12-20T22:00:00Z",
        "ends_at": "2026-12-20T23:30:00Z",
    }
    status, result = request_json("/windows/842", "PATCH", updated)
    if status not in (200, 204):
        raise RuntimeError(f"unexpected update status: {status}")
```

The helper sets JSON headers only when sending a body, chooses the method explicitly, and uses a finite timeout. It distinguishes an empty response and checks media type before parsing. The error handler reads a bounded body fragment; production logging should record status and correlation details without sensitive content.

The example's `PATCH` body is illustrative. A real API may require `PUT`, different field names, or an entity tag from the initial `GET`. Follow the endpoint contract. For a conflict or failed precondition, fetch the current record and resolve the change rather than resending stale values.

For `POST`, a timeout may follow successful server processing. Retry only with documented idempotency support or after checking for the resource. Cap transient `GET` retries.

Match parsing to the response. A no-content success has nothing to decode. Preserve status and relevant headers so operators can distinguish authorization, validation, conflict, and availability failures.

| Failure or outcome | Evidence in Python | Next action |
|---|---|---|
| Successful response with JSON | Status and JSON content type | Validate fields before using them |
| Successful no-content response | Success status and empty body | Return success without JSON decoding |
| HTTP error response | `HTTPError.code` and headers | Classify status and inspect bounded error detail |
| Connection or timeout issue | `URLError` or timeout exception | Apply operation-aware bounded retry policy |
| Invalid JSON response | `json.JSONDecodeError` | Report malformed service response, do not treat as success |

## Common pitfalls

- Assuming a method from generic CRUD shorthand is supported by every service. Follow that endpoint's contract.
- Treating any response body as a success. Check status and validate the representation.
- Parsing JSON after a no-content response. Handle an empty body before decoding.
- Catching only `HTTPError` and assuming all failures are HTTP responses. Handle transport and parsing errors separately.
- Retrying a timed-out create operation without checking whether the server already processed it. Use documented idempotency support or reconcile first.
- Logging tokens or complete payloads while debugging. Keep credentials out of logs and minimize retained data.

## Exam focus

- Match `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` to the API's documented CRUD behavior.
- Construct requests with explicit body encoding, headers, method, and timeout.
- Inspect status and headers before parsing an optional response body.
- Distinguish HTTP response errors from URL or transport errors.
- Choose retries based on operation semantics and possible server-side completion.

## Summary

- REST clients use HTTP methods against documented resource URLs.
- `Request` carries method, headers, and an optional byte body; `urlopen` performs the request.
- A timeout bounds waiting but does not define whether a server completed a mutation.
- `HTTPError` contains HTTP status information and can expose a body; `URLError` describes opening failures.
- Analyze status, content type, and body presence before decoding JSON.
- Retry only with an understanding of the operation's side effects and idempotency.
