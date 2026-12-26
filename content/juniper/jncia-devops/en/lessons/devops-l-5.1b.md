---
id: devops-l-5.1b
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-5.1]
lang: en
title: "Reproduce Junos REST API requests with cURL"
summary: "Turn a REST API Explorer experiment into a controlled cURL check and separate transport from RPC outcomes."
scenario: "An on-call engineer needs to reproduce a failed Junos RPC from a management host without exposing credentials."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/example/rest-api-explorer-example.html
    title: "Example: Using the REST API Explorer"
    checked: 2026-12-19
    expect: ["equivalent cURL request", "request header", "response body"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["supports GET and POST requests", "REST-based interface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An on-call engineer receives an alert that a software inventory request failed on a Junos device. The REST API Explorer works from an operator's browser, but the scheduled integration times out from a Linux management host. The team needs to reproduce the request from that host while preserving the original method, body, and response format. Credentials must not appear in the ticket or shell history.
:::

## What you need to know

### cURL sends URL requests from a command line

cURL is a client tool for making URL requests. The Junos REST API Explorer can display the equivalent cURL request after an RPC experiment. This is useful for understanding the HTTP method, URL, request headers, request body, response headers, and response body. The command can be adapted for a controlled diagnostic run, then implemented in a maintained application.

A cURL command is not a Junos protocol or configuration method. It is the client that sends an HTTP request to the REST API. The REST API exposes Junos RPC operations over HTTP. The RPC defines the Junos operation; the request method and body carry the inputs; the response carries the result. Keep these layers distinct when troubleshooting.

### Match the request to the Explorer result

When reproducing the request, use the same device, RPC URL, method, input data, and output format. If the operation requires an XML body or multiple RPCs, use POST as Juniper documents. A single RPC can use GET or POST depending on the operation, but the method shown by the Explorer should be checked against the documentation and the body that the request needs.

The output format controls how the returned data is represented. Junos REST API operations can return XML, plain ASCII text, or JSON where supported. The chosen format should match the client parser. Changing the response format will not fix an authentication or network path failure. Likewise, a successful HTTP response does not prove that the Junos RPC succeeded. Inspect the response body for operation errors and expected fields.

### Reproduce failures without leaking secrets

Explorer-generated cURL commands can include authentication details or values that should not be copied into a shared ticket. Use the organization's approved credential method. Avoid placing literal passwords in command arguments because process listings, shell history, terminal recordings, or job logs may preserve them. When possible, use a protected credential store or prompt mechanism, and restrict access to the management host.

Do not disable certificate validation to make a request work. A trust error indicates that the client cannot validate the server identity. Fix the trust configuration or use an approved lab certificate. An insecure flag may conceal a man-in-the-middle risk and can become permanent if copied into production automation.

| Observation | Likely layer to inspect | Next diagnostic step |
|---|---|---|
| Name cannot resolve | DNS or target address | Confirm the management hostname and resolver path |
| Connection times out | Network path or service reachability | Test routing, firewall rules, and REST service reachability |
| Connection is refused | Service listener or destination port | Confirm REST service configuration and target address |
| HTTP authentication error | Client identity | Confirm credential source and account status |
| HTTP response contains Junos RPC error | Operation or permissions | Inspect body, RPC name, input, and account rights |
| HTTP and RPC succeed, field missing | Response selection or device state | Check output format and returned structure |

### Treat a diagnostic as an experiment

Change one variable at a time. First reproduce the Explorer request from the management host with the intended identity. If it fails, compare the network path and authentication before changing the RPC. If the request reaches Junos, compare status, headers, and payload. A diagnostic command should be small and should not change configuration unless the task explicitly tests a change operation.

Record the device, time, RPC, method, and sanitized error. Do not retain raw credentials or unrelated response data. If a configuration operation is being tested, use a lab or approved change window, review the candidate state, and verify afterward. cURL makes a request easier to reproduce; it does not make the request safe by itself.

## How it works in practice

The engineer starts with the RPC and output format that worked in REST API Explorer. The equivalent cURL request is copied to a private terminal, and any embedded authentication data is removed. The engineer then supplies credentials through the approved method and runs the request from the same management host used by the scheduled integration.

A read-only request might look like this after replacing the host and RPC path with values from the supported operation:

```sh
curl --silent --show-error \
  --user "$JUNOS_USER" \
  --header 'Accept: application/json' \
  'https://router.example.net/rpc/get-software-information'
```

This example deliberately gets the username from the process environment and does not place a password in the command. Use the organization's approved secret mechanism for authentication. Confirm the RPC path and authentication options against the supported Junos REST API setup. Do not copy this example as a ready-to-run production command without checking the device's TLS certificate and service configuration.

The response is inspected in sequence. First, confirm that the network connection succeeded. Next, inspect the HTTP status and response headers. Then inspect the body for a Junos operation error. Finally, parse the expected software version field and compare it with a read-only device inspection. Each step narrows the cause without changing several variables at once.

If the command succeeds from the shell but the scheduled job fails, compare the job's runtime identity, environment variables, certificate trust, timeout, proxy configuration, and network route. Do not assume the REST endpoint is faulty when two clients use different execution environments. The Explorer is a manual aid; the production client still needs its own error handling and validation.

When the team updates the integration, it implements the same request in a maintained HTTP library or job framework. It removes secrets from code, parses the response structure, classifies transport and RPC errors separately, and records only required fields. The cURL command remains a useful reproduction case but not the only evidence for runtime correctness.

:::warning Common pitfalls
- Copying an Explorer command with a literal password into a ticket or script. Remove secrets and use approved credential handling.
- Assuming an HTTP success code means the RPC operation succeeded. Inspect the Junos response body.
- Changing the method or body while reproducing a failure. Match the original request first.
- Disabling certificate verification to bypass a trust error. Fix certificate trust instead.
- Treating a successful shell command as proof that the scheduled job has the same environment.
:::

:::exam-lens Exam focus
- Identify cURL as a command-line client for URL requests.
- Explain that the REST API Explorer can display equivalent cURL.
- Distinguish HTTP transport outcome from the RPC result in the response body.
- Recognize the security and troubleshooting risks of copying commands with credentials.
:::

:::predict The Explorer request succeeds in a browser, but cURL from the scheduled job host times out. The job host uses a different route and proxy, while the RPC, method, and device are unchanged. What is the next diagnostic comparison?
Compare the management host’s route, firewall path, proxy settings, DNS result, timeout, and REST service reachability with the browser environment. Preserve the RPC, method, and payload while isolating the path difference. Do not change certificate validation or rewrite the RPC to address a connection timeout. Keep credentials out of the ticket and record only sanitized request and error details.
:::

```oca-lab
{
  "id": "jncia-devops-51b-curl-isolation",
  "type": "branch",
  "title": "Reproduce a REST request safely",
  "prompt": "Use the Explorer trace and management-host evidence to isolate the failure.",
  "start": "protect-request",
  "nodes": {
    "protect-request": {
      "prompt": "The Explorer generated cURL with a password embedded in its command. The request is read-only and must be reproduced for a ticket. What should the engineer do first?",
      "choices": [
        {
          "label": "Remove the literal secret, use the approved protected credential method, and preserve the documented method, RPC, and response format.",
          "next": "compare-path",
          "verdict": "best",
          "outcome": "The reproduction retains useful evidence without copying a credential into records",
          "explain": "The command should preserve request semantics while moving authentication to the approved secret handling path. Sanitized evidence can then be attached to the incident."
        },
        {
          "label": "Paste the Explorer command into the ticket so another engineer can run it exactly as shown.",
          "verdict": "avoid",
          "outcome": "The incident record would retain a credential",
          "explain": "Ticket access and retention can expose command text beyond the intended operator. Remove the secret before sharing the reproduction."
        }
      ]
    },
    "compare-path": {
      "prompt": "The sanitized command still times out only from the job host. A browser on the operator workstation succeeds. The RPC and method match. What evidence should be compared next?",
      "choices": [
        {
          "label": "Compare job-host DNS, route, firewall, proxy, and REST service reachability while keeping the request unchanged.",
          "verdict": "best",
          "outcome": "The investigation tests the execution-path difference",
          "explain": "The timeout is specific to one client environment. Comparing its network and proxy path isolates that evidence without changing the known request."
        },
        {
          "label": "Disable TLS certificate validation and change the RPC until one request returns a response.",
          "verdict": "avoid",
          "outcome": "Unrelated changes would obscure the cause and weaken identity checks",
          "explain": "A timeout does not establish a certificate problem or an incorrect RPC. Keep certificate validation enabled and investigate the differing path first."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos REST API exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

## Summary

- REST API Explorer can help construct a reproducible cURL request.
- Match method, RPC, request body, and output format when diagnosing a failure.
- Check transport, HTTP status, Junos operation result, and returned fields separately.
- Protect credentials and certificate validation during command-line tests.
- A successful manual command does not prove that the scheduled integration shares its environment.
