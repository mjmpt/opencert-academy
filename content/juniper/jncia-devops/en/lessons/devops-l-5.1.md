---
id: devops-l-5.1
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-5.1]
lang: en
title: "Use the Junos REST API and REST API Explorer"
summary: "Understand REST API setup, HTTP methods, RPC calls, response formats, and cURL experiments."
scenario: "A service team needs to retrieve software version data from Junos using an existing HTTP-based automation platform."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["supports GET and POST requests", "retrieve configuration information in XML, ASCII"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/example/rest-api-explorer-example.html
    title: "Example: Using the REST API Explorer"
    checked: 2026-12-19
    expect: ["GET or POST", "equivalent cURL request"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A service operations group already uses an HTTP client for inventory reporting. It needs to query software version information from Junos devices without writing a full Python client. An engineer wants to enable the REST API on every router and send requests from the shared platform. Before rollout, the team must understand the interface, the request methods, the response data, and the security implications of adding a remote management service.
:::

## What you need to know

### REST exposes device operations over HTTP

The Junos REST API is a REST interface that lets a client connect to a Junos OS device and execute remote procedure calls. The service is configured under the `[edit system services rest]` hierarchy. Once enabled and reachable, clients can submit RPC operations and retrieve data. REST does not replace the RPC model. It provides an HTTP-based way to request Junos operations.

The API supports GET and POST requests. Juniper documents GET for submitting RPC commands. POST can submit information through an RPC command. For some requests, either method can retrieve information; POST is required when the client needs to execute multiple RPCs or include XML in the request body. Choose the method based on the operation and request payload, not on a general assumption that POST always means configuration change.

Responses can use XML, plain ASCII text, or JSON, depending on the operation and requested format. JSON is useful when the client already parses JSON, but the availability of a format does not change the meaning of the underlying Junos operation. A client must still check the response status, parse the result, handle device errors, and validate that the expected fields are present.

### REST API Explorer is a diagnostic tool

The REST API Explorer provides a graphical way to experiment with one or more RPC calls. It lets an operator choose an HTTP method and output format, enter the RPC URL, specify input data for a POST request, and inspect request and response headers and bodies. It can also show the equivalent cURL request. This makes it useful for discovering the shape of an operation and translating a successful manual experiment into a reproducible script.

The Explorer is not a substitute for testing the client. A command that works interactively may fail in scheduled automation because of different credentials, network paths, TLS settings, timeouts, or permissions. Do not copy credentials into a shared shell history or paste a sensitive request into a ticket. Use the Explorer to understand the request, then put the approved authentication and error handling into the managed client.

### cURL can reproduce an HTTP request

cURL is a command-line tool for making URL requests. It is useful for a controlled API check because it exposes the method, URL, headers, body, and returned status. Juniper's REST API Explorer can produce an equivalent cURL request. The command should be treated as an example to review, not as a ready-made production script. Check whether it contains a username or password, whether it disables certificate verification, and whether the request body is appropriate.

An operational read request and a configuration operation have different impacts. A read-only version query is useful for inventory. A request that changes configuration needs the same review, authorization, candidate validation, and change control expected for a CLI or NETCONF change. Transporting a command over HTTP does not reduce its impact.

| Component | Purpose | Check before automation |
|---|---|---|
| REST service | Accepts HTTP requests on Junos | Enable only where required and protect the management path |
| HTTP method | Describes request interaction | Use the method Juniper documents for the RPC and payload |
| RPC URL | Identifies the operation | Confirm it corresponds to the intended Junos operation |
| Request body | Supplies operation input where needed | Validate XML or text and avoid unintended configuration data |
| Response format | Represents returned data | Parse expected fields and report errors distinctly |
| cURL | Reproduces an HTTP request from a shell | Remove secrets and insecure options before reuse |

## How it works in practice

For a version inventory, first verify that the REST service is configured and reachable on a lab device. Use REST API Explorer to select the software-information RPC, choose an output format, and inspect the response. Confirm the reported fields match the device's software information through a second approved method. Use the Explorer's cURL output to identify the request shape.

The automation then reads targets from approved inventory, retrieves credentials securely, and requests only the required operation. It checks the HTTP result and Junos response for an error, parses the version field, and writes a timestamped record. A timeout is recorded as unknown. It should not be converted to an empty version string that looks like valid inventory.

If the job later needs an operation with a request body, use POST and validate that the body matches the expected input format. Test the request against a lab device before using production inventory. For configuration-changing requests, generate and review the intended change, use a limited account, and verify device state afterward. Keep production credentials out of the cURL command itself whenever the client supports a secure credential mechanism.

Keep transport status, API result, and operational meaning as separate checks. A connection can fail before the device receives a request. An HTTP response can arrive while the Junos operation reports an error in its body. A successful RPC can return a value that does not meet the service requirement. The client should record which layer failed and avoid collapsing all failures into `request failed`. This makes it possible to distinguish a network path problem from an authorization problem or a real device-state finding.

REST access expands the device's management surface. Limit which systems can reach the service, use appropriate authentication, and avoid exposing it on an untrusted interface. A request that reads configuration can reveal sensitive topology or security policy. A request that changes configuration can alter production behavior. The API should receive the same access review and monitoring as other device management paths.

When generating cURL for a test, remove literal passwords before saving the command. Do not turn off certificate validation simply to silence a trust error. Fix the trust configuration or use an approved lab certificate. Keep test commands in a protected engineering environment, and rotate any credential that was accidentally placed in shell history or a shared terminal recording.

:::warning Common pitfalls
- Assuming REST is enabled by default on every device. Verify service configuration and reachability.
- Treating HTTP 200 as proof the requested Junos operation succeeded. Inspect the response payload.
- Using GET for an operation that needs a body or multiple RPCs. Follow the documented method behavior.
- Reusing a copied cURL command with an embedded password or disabled certificate checks.
- Treating REST as a lower-risk channel for a configuration change. Apply normal change review and verification.
:::

:::exam-lens Exam focus
- Identify Junos REST API as an HTTP interface for RPC operations.
- Distinguish GET and POST behavior, especially when request data or multiple RPCs are involved.
- Describe the formats the REST API can return.
- Explain how the REST API Explorer supports testing and generates equivalent cURL.
:::

:::predict The REST API Explorer returns HTTP success for a software-information request, but the response body contains an RPC error and no version field. Is the device inventory check successful?
No. HTTP success confirms that the HTTP exchange completed, but the body reports that the Junos RPC failed. Record the transport and HTTP result separately from the RPC outcome, inspect the operation name and response details, then correct the request or account permission before accepting inventory data. A missing version field alone is not proof of a healthy device.
:::

## Summary

- The REST API exposes Junos RPC operations through HTTP.
- Configure the service under the Junos REST services hierarchy and protect access.
- GET and POST have different uses; choose based on the operation and payload.
- REST API Explorer helps inspect requests and responses and produces cURL examples.
- Validate the Junos result, not only the HTTP transport status.
