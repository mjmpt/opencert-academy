---
id: ccnaauto-l-2.9
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.9]
title: "Build a Python REST client with requests"
summary: "An operator needs a repeatable script that lists devices from a controller, applies a safe filter, and reports useful errors without leaking credentials or declaring an incomplete response successful."
scenario: "An operator needs a repeatable script that lists devices from a controller, applies a safe filter, and reports useful errors without leaking credentials or declaring an incomplete response successful."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/2-3-7-7/api-quick-start/
    title: "API Quick Start, Cisco Catalyst Center"
    checked: 2026-12-19
    expect: ["requests", "GET requests are in JSON format"]
  - url: https://developer.cisco.com/docs/catalyst-center/authentication/
    title: "Authentication, Cisco Catalyst Center API"
    checked: 2026-12-19
    expect: ["X-Auth-Token", "token-based authentication"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An operations engineer replaces a manual inventory export with a Python script. The first version works from a laptop, but a scheduled run later fails because it uses the wrong controller URL, sends an expired token, or parses an unexpected response as if it were a device list. The team needs a client with explicit configuration, bounded network waits, response validation, and safe diagnostics.
:::

## What you need to know
### A REST client combines an HTTP request with an API contract
The Python `requests` library sends HTTP requests and exposes responses. It does not know the meaning of a Cisco operation. The API reference defines the base URL, version, method, path, authentication scheme, parameters, headers, body, response schema, and errors. The script translates that contract into a request and validates the returned representation. Avoid coding from a remembered example for a different product release.

Use a stable base URL and join paths carefully. A trailing slash can create doubled separators; blindly stripping a path component can remove a meaningful base path. Keep the controller origin and endpoint path separate. Confirm that a development script cannot accidentally target production when an environment variable is missing. Fail clearly when required configuration is absent instead of silently constructing a default host.

### Build parameters as data
Use `params` for query parameters rather than concatenating an unescaped string onto the URL. The client library encodes reserved characters and repeated values in a consistent way. Use a dictionary for a simple query, and confirm whether the API expects a string, integer, boolean, or list. A value that looks like a device name may need URL encoding, exact case, or a specific identifier form.

For a JSON request body, pass a Python object through `json=` so the library serializes it and sets the content type. Do not mix `json=` and `data=` without understanding their different behavior. Use `data=` only when the endpoint expects a specific encoded body, such as a form or raw bytes. Set required `Accept` and custom authentication headers according to the API documentation. Avoid putting credentials in query parameters.

### Separate authentication from resource calls
Catalyst Center authentication uses a token-based flow. An initial request authenticates to the documented token endpoint, then subsequent API requests carry the token in `X-Auth-Token`. A Python client can use a `Session` to reuse connection settings and common headers. Do not assume the same header is used by Webex, Meraki, ThousandEyes, or another Cisco platform. Each API has its own instructions and possibly a distinct base URL.

Read credentials from an approved runtime source, such as environment variables injected by a secret manager. Check that the values exist without printing them. Keep TLS certificate verification enabled. A private certificate authority can be configured explicitly when required by the environment. Turning verification off makes an encrypted connection vulnerable to interception and can expose credentials.

### Set timeouts and inspect the response
Always provide a timeout appropriate to the operation. Without one, a process can wait indefinitely on a stalled connection. `requests` accepts a single timeout or connect and read timeout values. A timeout is a client-side bound, not proof that the server abandoned the operation. For a write request, query the documented status or resource before repeating an operation whose result is uncertain.

Inspect the HTTP status before treating the body as a successful result. `raise_for_status()` raises for 4xx and 5xx responses, but it does not validate the application schema. A 200 response could still contain an error object, an empty collection, or a response wrapper the script does not expect. For a no-content response, do not call `.json()`. Check `Content-Type` when the API can return several formats. Catch JSON decoding errors separately from HTTP errors so the diagnostic identifies what failed.

Validate the schema the script depends on. Confirm the top-level object contains the expected collection, each entry has required fields, and pagination has been handled. An empty list can be valid if the filter matched no devices. A missing `response` field is different from an empty `response` list. Avoid silently substituting an empty list for malformed data, because downstream change logic might then interpret every device as absent.

### Handle pagination, rate limits, and retries deliberately
An API can return only part of a collection. The reference may define page numbers, offsets, cursors, or a next-page link. Follow that mechanism exactly and include a termination condition. Avoid assuming that a response has every record because it was syntactically valid JSON. Store only the fields needed for the task and protect sensitive configuration data.

Rate limits can apply per user, organization, endpoint, or token. If an API returns 429 or supplies retry guidance, reduce request pace and respect the documented delay. A retry policy should be bounded and should distinguish transient errors from invalid requests and denied permissions. Retrying a GET is often safer than repeating a POST that creates or changes state, but confirm the operation's semantics. Use an idempotency key or task lookup when the API supports it.

### Keep the client observable and safe
Useful logs include operation name, target environment, elapsed time, status, and a request identifier. They should omit passwords, tokens, authorization headers, and sensitive response bodies. Raise errors with enough context to identify the failed stage, such as token acquisition, HTTP status, JSON decoding, schema validation, or pagination. Do not put a full response in an exception that will be sent to a centralized logger.

For testing, isolate request construction from network I/O where practical. Unit tests can verify that the client builds the expected method, URL, headers, parameters, and body. A test can also simulate 401, 429, 500, malformed JSON, and an empty collection. Integration tests should use a Cisco sandbox or a designated lab, not a production controller. Do not invent credentials or depend on a live network for every unit test.

| Client concern | `requests` feature or check | Failure prevented |
| --- | --- | --- |
| Query encoding | `params=` | Malformed filters and reserved characters |
| JSON body | `json=` | Incorrect serialization and missing JSON content type |
| Connection reuse | `requests.Session()` | Repeated connection setup |
| Bounded waits | `timeout=` | An indefinitely stalled process |
| HTTP failure | `raise_for_status()` | Processing an error response as normal data |
| Representation | `Content-Type` and schema checks | Parsing the wrong media type or shape |
| Secret protection | Runtime credential source and redacted logs | Credential disclosure |
| Large result set | Documented pagination | Missing records in an incomplete collection |

## How it works in practice
This example retrieves one page of device results. The endpoint and field names must match the controller version's API reference. The code fails explicitly when the expected wrapper is absent and does not print the token or raw response.

```python
import os
import requests

base = os.environ["CATALYST_CENTER_URL"].rstrip("/")
token = os.environ["CATALYST_CENTER_TOKEN"]
session = requests.Session()
session.headers.update({
    "X-Auth-Token": token,
    "Accept": "application/json",
})
response = session.get(
    f"{base}/dna/intent/api/v1/network-device",
    params={"hostname": "edge-01"},
    timeout=(5, 25),
)
response.raise_for_status()
payload = response.json()
devices = payload.get("response")
if not isinstance(devices, list):
    raise ValueError("device response has an unexpected schema")
for device in devices:
    if not isinstance(device, dict) or "hostname" not in device:
        raise ValueError("device entry is missing hostname")
    print(device["hostname"])
```

The example's `print` emits only a hostname. If operational policy treats hostnames as sensitive, replace it with an approved inventory sink. For multiple pages, use the documented cursor or page fields and stop only when the API indicates completion. For production, handle token acquisition and expiry, 429 backoff, request identifiers, and structured exceptions in reusable functions rather than adding ad hoc code to every operation.

### Evidence-driven client troubleshooting

A scheduled inventory job reports zero devices even though the controller interface shows several. The first explanation offered is that the controller has no inventory. The evidence does not support that conclusion yet. Check the HTTP status, response content type, JSON shape, and request parameters before interpreting the result. A successful response may wrap records inside a `response` property, while a script that expects a top-level list can accidentally report an empty result. A filter may also be valid syntactically but select no records because the script uses a display name where the API expects an identifier.

Record the method, path, query parameters, status code, request ID, and a redacted response summary. Do not log the token or full authorization header. If the response is 401, investigate token acquisition, expiry, and header placement. If it is 403, authentication may have succeeded but the account may lack permission for the operation. Treating both outcomes as “no devices” destroys useful evidence and can trigger an unsafe downstream action. A 429 calls for honoring rate-limit guidance and bounded backoff. A timeout produces an unknown outcome, especially for writes, and requires a state check before retry.

Pagination is a common source of false completeness. One page of valid records does not establish that the collection is complete. Follow the documented page or cursor fields and stop only when the service indicates there are no more results. Maintain a maximum page count or deadline, detect a repeated cursor, and report partial results separately. If a later page fails, do not label the first page as a full inventory. This distinction matters when a maintenance script uses inventory to decide which devices are in scope.

Use a session with explicit TLS verification and a finite connect and read timeout. Obtain credentials from the approved runtime secret source. Keep base URL, token, and API version in configuration rather than scattering literals through request code. Validate required fields before using a response: a record without the expected device identifier should be rejected or quarantined, not turned into a guessed target. For a state-changing request, use the smallest documented payload and inspect the resulting task or resource state.

A useful client separates transport from decision logic. One function performs a request and returns status, headers needed for pagination, and parsed data. Another validates the expected schema. A third applies the operational policy. This makes it possible to distinguish network failure, authentication failure, schema change, empty inventory, and legitimate partial output. Error messages shown to operators should name the failed operation and request ID while omitting credentials and sensitive device data.

:::predict The controller inventory page shows 18 devices. A Python job receives HTTP 200, parses a JSON object containing a `response` array of 10 records plus a documented next-page cursor, then prints “10 devices, complete.” A teammate suggests that the missing eight prove the API is inconsistent. What should the job do before reporting inventory complete?
Follow the documented cursor and retrieve subsequent pages until the API indicates there is no next page. Validate the response wrapper and required device identifiers on every page, detect a repeated cursor, and apply a bounded deadline. Report partial inventory if a later request fails. HTTP 200 for the first page proves only that this page request succeeded.
:::

```oca-lab
{
  "id": "ccnaauto-2-9-inventory-cursor-branch",
  "type": "branch",
  "title": "Resolve an incomplete controller inventory",
  "start": "shape",
  "nodes": {
    "shape": {
      "prompt": "The controller shows 18 devices. The Python client got HTTP 200 with a response array of 10 records and a next-page cursor, then logged 10 as complete. Which action is justified?",
      "choices": [
        {
          "label": "Treat the first page as partial, validate each record, follow the cursor under a deadline, and report complete only when no cursor remains.",
          "next": "failure",
          "verdict": "best",
          "outcome": "Pagination is handled as part of the collection contract",
          "explain": "The cursor is direct evidence that more results exist. Validate identifiers on each page, detect a repeated cursor, and preserve partial status if a later request fails."
        },
        {
          "label": "Remove the cursor handling and accept the ten returned devices because the HTTP status was 200.",
          "verdict": "avoid",
          "outcome": "A successful page is mislabeled as a complete inventory",
          "explain": "HTTP 200 confirms this page request succeeded. The next-page cursor means the collection is not complete, so dependent targeting would omit devices."
        }
      ]
    },
    "failure": {
      "prompt": "The next page returns HTTP 429. What should the scheduled job report and do next?",
      "choices": [
        {
          "label": "Keep the inventory marked partial, apply documented bounded rate handling to the failed page, and block writes that require the complete list.",
          "verdict": "best",
          "outcome": "The dependency remains visible and safely gated",
          "explain": "The saved cursor identifies unfinished work. Bounded retry respects service limits, and dependent writes wait until the target set is complete."
        },
        {
          "label": "Retry the full workflow immediately, including any earlier writes, until the endpoint responds.",
          "verdict": "avoid",
          "outcome": "Rate pressure and duplicate writes may increase",
          "explain": "An inventory rate limit does not justify replaying completed state changes. Keep the collection partial and follow the documented rate policy."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Omitting a timeout and leaving a scheduled process stuck indefinitely.
- Building query strings by concatenating raw input values.
- Assuming `raise_for_status()` proves a successful response has the expected schema.
- Parsing a 204 or HTML response as JSON.
- Treating an empty result as malformed or treating malformed data as an empty result.
- Repeating an uncertain write after a timeout without checking server state.
- Logging tokens, authorization headers, or full device configuration bodies.
- Ignoring pagination and reporting only the first page as the full inventory.
:::

:::exam-lens Exam focus
- Map API documentation to the `requests` method, URL, headers, parameters, and body.
- Use a session and timeouts for reliable client behavior.
- Interpret status codes and validate response content separately.
- Recognize JSON serialization, pagination, rate limiting, and retry concerns.
- Protect credentials and avoid unsafe assumptions after a timeout.
:::

## Summary
- `requests` implements HTTP; the Cisco API reference defines what the request means.
- Build query and JSON data with library features and use the exact documented headers.
- Use runtime secrets, certificate verification, and bounded timeouts.
- Check HTTP status, media type, schema, and pagination as separate concerns.
- Retry according to the operation's semantics and protect credentials in logs.
