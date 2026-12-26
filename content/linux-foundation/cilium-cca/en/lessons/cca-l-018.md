---
id: cca-l-018
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-network-observability-1
lang: en
title: Use Layer 7 visibility to investigate HTTP behavior
summary: Interpret Hubble HTTP flow details and decide what they can establish during a service incident.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/observability/hubble/hubble-cli/
  title: Inspecting Network Flows with the CLI (Cilium)
  checked: '2026-12-13'
  expect:
  - --protocol http
  - HTTP/1.1 POST
- url: https://docs.cilium.io/en/stable/observability/hubble/
  title: Network Observability with Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - L3/L4 and even L7 layer
  - service map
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
A healthcare scheduling platform sees failed requests from its appointment frontend to a backend API after a policy rollout. TCP checks appear healthy, but users receive inconsistent results. The operations team needs to determine whether HTTP requests are being forwarded, rejected by policy, or answered by the application, while avoiding a broad policy rollback.
:::

## What you need to know

### From packet flow to application flow

Network visibility can answer different questions at different layers. Layer 3 and Layer 4 observations describe IP and transport-level communication, such as endpoints and TCP behavior. Layer 7 visibility can identify protocol-aware events, such as an HTTP request method and response status, when Cilium can observe and classify that traffic. These observations help an operator separate a transport connection problem from an application response problem.

Hubble records flow events from the Cilium datapath. The Hubble CLI can filter observed traffic by protocol and endpoint. In the official examples, an HTTP request appears with its method and URL and a verdict such as `FORWARDED` or `DROPPED`. This makes a targeted query useful during an incident: the engineer can ask whether a particular workload’s HTTP request reached the policy decision point and what happened to it.

Layer 7 evidence is not a guarantee that every request field will be visible in every environment. The protocol must be supported, and the relevant Cilium visibility or policy configuration must be in place. Encrypted traffic can constrain what is observable unless the datapath has access to the information needed for classification. Do not promise operators that Hubble will expose arbitrary application payloads. Treat the flow representation as structured telemetry with defined limits.

### Interpret request and response events carefully

An HTTP request and its response are separate observations. A forwarded request means the datapath permitted that observed request to proceed. It does not prove that the backend completed all business logic successfully. A response event can provide additional evidence, such as an HTTP status code, but an application can return an error after the network path has worked correctly.

A dropped request is different. It indicates that the observed flow was denied or dropped at the datapath. The operator should examine the endpoints, direction, protocol, and policy context. A TCP SYN repeatedly dropped can point to an identity or policy mismatch before an HTTP exchange exists. If no HTTP event appears, the absence may result from the request failing earlier, from insufficient visibility, or from querying the wrong scope. The operator must not infer the cause solely from an empty result.

Hubble can show a service map at Layer 3/4 and, where available, Layer 7. The graph provides a useful view of observed dependencies. Individual events provide the detail needed to validate a specific request. Neither is equivalent to application tracing: tracing can connect work across process boundaries and code spans, while Hubble focuses on network flows observed by Cilium.

| Evidence source | What it helps establish | What it does not establish alone |
|---|---|---|
| L3/L4 Hubble flow | Observed endpoints, protocol, and network verdict | The application’s business result |
| L7 HTTP flow | Observed HTTP request or response details and verdict | Every payload field or the complete user transaction |
| Service map | Dependencies seen in the selected observation scope | Every possible or inactive dependency |
| Application log or trace | Application processing, errors, or request spans | Whether the network policy allowed the connection |

### Visibility and data handling

Observability can expose operationally sensitive information. An HTTP path may contain identifiers or values that should not be broadly distributed. A namespace and workload name can reveal internal architecture. Teams should control who can query Hubble APIs and who can access UI views, and should avoid copying sensitive flow data into public tickets or chat rooms.

Use the smallest useful query. Filter by workload, protocol, and verdict when possible. Keep the incident record focused on the evidence required to decide the next action. If the flow has sensitive fields, refer to a secured log location rather than reproducing the value. Observability should help restore service without creating a second data exposure incident.

## How it works in practice

The scheduling platform’s operator first confirms Cilium and Hubble are running and checks access to the Hubble API. For cluster-wide investigation, the operator verifies that the CLI is using Hubble Relay. A node-local connection can be useful for a known pod, but it does not establish that the same behavior is occurring across every node.

The operator then filters for the backend pod and HTTP traffic. A representative command based on the Cilium guide is:

```sh
hubble observe --pod appointment-api --protocol http
```

The operator records the request timestamp and source identity, then compares it with a controlled request from the frontend. A result showing an HTTP request marked `FORWARDED` and a response with an application error status points toward backend behavior or request handling. The networking team preserves the flow evidence and asks the service owner to inspect the matching application request. It does not loosen a policy that already forwarded the request.

If the flow is marked `DROPPED`, the team checks the namespace, source identity, destination identity, and protocol in the record. It compares those values with the selectors and allowed L7 rules in the active Cilium policy. A policy rollout may have changed an identity selector or HTTP method/path allowance. The team tests the intended request and validates the smallest policy correction in a controlled change. It avoids allowing all traffic to the backend as a diagnostic shortcut.

If no HTTP request appears but L3/L4 events show repeated dropped TCP connection attempts, the failure likely occurs before an HTTP request can be observed. The engineer examines the policy decision and endpoint identity. If neither layer has matching events, the operator verifies the source pod, query scope, observation period, Relay connectivity, and whether L7 visibility is enabled for the traffic. That sequence separates “no matching evidence” from “evidence of an allowed request.”

For a broader view, the operator opens the Hubble UI through the Cilium CLI local port-forward workflow and selects the application namespace. The service map can show whether the frontend has recently communicated with the API. The operator then inspects individual recent flow events to confirm the direction and verdict. The map helps find the relevant relationship; the event is the stronger evidence for the specific failure.

### Example decision record

The team writes a short incident note with the scope, reproduction, and result. For example: “At 14:32 UTC, frontend pod `web-6b8` sent an HTTP POST to `appointment-api-4c2`; Hubble Relay recorded a forwarded request and an HTTP 503 response. No policy change is indicated by this flow. The API owner is reviewing backend health.” This statement describes what the observation supports and leaves the application root cause open until logs confirm it.

For a policy drop, the note should identify the observed source and destination, the protocol event, and the policy under review. It should not include unnecessary request parameters or patient data. This keeps the investigation reproducible while limiting exposure.

### Worked diagnostic: follow the request and response separately

For the scheduling incident, capture one controlled request with a timestamp and known source workload. Query Hubble for HTTP traffic and compare the request and response events. If the request is `FORWARDED` and the response carries an application error status, the datapath permitted the observed request; correlate the timestamp with the API's application logs instead of broadening policy. If the request is `DROPPED`, inspect the endpoint identities, direction, and active L7 rule before proposing a narrowly scoped policy change.

If only TCP drops appear, the connection may fail before an HTTP request exists. If no event appears, verify Relay or node-local scope, workload identity, time window, and visibility configuration. Keep request paths and other sensitive values in a restricted incident record. The useful conclusion states exactly what the flow proves and what remains unknown, such as backend health or business completion.

```oca-lab
{
  "id": "cca-l-018-http-flow-triage",
  "type": "branch",
  "title": "Interpret an HTTP flow without overclaiming",
  "prompt": "Use the request verdict and response evidence to choose the next diagnostic step and handle sensitive details safely.",
  "start": "flow",
  "nodes": {
    "flow": {
      "prompt": "Hubble Relay records a frontend HTTP POST as `FORWARDED` and a response with status 503. Users report failure. What is the best next step?",
      "choices": [
        {
          "label": "Broaden the Cilium policy to allow every method and destination, then see whether the error disappears.",
          "verdict": "avoid",
          "outcome": "A forwarded request is misread as a policy denial",
          "explain": "The flow shows the request was forwarded and an application error response followed. Broadening policy is unsupported by this evidence and would increase access."
        },
        {
          "label": "Record the timestamp and workload identities, correlate the 503 with the API application logs, and leave the policy unchanged unless separate evidence shows a drop.",
          "next": "handling",
          "verdict": "best",
          "outcome": "Network and application evidence are separated",
          "explain": "A forwarded request and 503 response point toward application handling for the next check. Application logs can establish backend behavior that Hubble alone cannot prove."
        }
      ]
    },
    "handling": {
      "prompt": "The flow URL contains a customer identifier. How should the operator record and share the evidence?",
      "choices": [
        {
          "label": "Keep the necessary flow details in an access-controlled incident record and share a reference to it with the approved team.",
          "verdict": "best",
          "outcome": "The diagnosis remains useful while limiting data exposure",
          "explain": "Hubble paths and workload names can be sensitive. Store only needed evidence in an approved restricted record rather than copying the identifier into broad channels."
        },
        {
          "label": "Paste the complete URL and flow output into a public team chat so all responders can inspect it.",
          "verdict": "avoid",
          "outcome": "Sensitive request data is exposed beyond the required audience",
          "explain": "Broad sharing can create a second data exposure. Use the approved access-controlled record and include only details needed for the investigation."
        }
      ]
    }
  },
  "trademark": "Illustrative Hubble investigation exercise based on public Cilium documentation. Cilium is referenced for educational identification; OpenCert Academy is not affiliated with or endorsed by the Cilium project."
}
```

:::predict Hubble Relay records a frontend HTTP POST as `FORWARDED` and a response with status 503. The request reached the datapath's forwarding decision, but users still report failure. Should you relax the policy or correlate this event with the API logs first?
Correlate the timestamp and workload identities with the API logs first. `FORWARDED` shows that this observed request proceeded through the datapath; the 503 is an application response, not proof of a policy denial. Keep the policy unchanged unless separate flow evidence shows a drop, and limit any sensitive URL details to an approved incident record.
:::

:::warning Common pitfalls
- **Treating a forwarded request as a successful transaction.** Check response details and application logs for the result after network forwarding.
- **Treating a dropped TCP packet as an HTTP rejection.** A connection can be blocked before any Layer 7 request exists.
- **Assuming all HTTP metadata is always available.** Verify protocol visibility, encryption context, and the selected observation scope.
- **Using an empty query as proof that no traffic occurred.** Verify endpoints, Relay connectivity, time window, and visibility configuration.
- **Using the service map as a transaction trace.** Inspect the individual flow and use application tracing for code-level execution.
- **Copying sensitive paths into broad incident channels.** Share only the fields needed and use access-controlled records for details.
:::

:::exam-lens Exam focus
- Distinguish L3/L4 flow information from Layer 7 protocol-aware information.
- Interpret HTTP request and response events with their flow verdicts.
- Recognize that forwarded network traffic can still receive an application error.
- Explain why dropped transport traffic may prevent an HTTP event from appearing.
- Describe the roles of the service map and individual Hubble flow records.
- Identify visibility scope and data handling as part of a sound observation workflow.
:::

## Summary

- Hubble can provide protocol-aware Layer 7 events when traffic visibility is available.
- HTTP request and response events help distinguish network decisions from application outcomes.
- A forwarded request is not proof of a successful user transaction.
- Missing Layer 7 records require checking scope, configuration, and earlier transport events.
- Service maps orient investigation; individual flows validate specific observations.
- Limit access and avoid spreading sensitive flow fields during incident response.
