---
id: cca-l-019
exam: cilium-cca
objective_ids:
- cilium-cca-network-observability-2
lang: en
title: Trace a reported connection with Hubble CLI
summary: Use Hubble status and targeted flow filters to turn a connectivity report into evidence about observed
  traffic.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/observability/hubble/hubble-cli/
  title: Inspecting Network Flows with the CLI
  checked: '2026-12-13'
  expect:
  - Hubble CLI
  - hubble observe --pod deathstar --protocol http
- url: https://docs.cilium.io/en/stable/observability/hubble/
  title: Network Observability with Hubble
  checked: '2026-12-13'
  expect:
  - Hubble API operates within the scope of the individual node
  - Upon deploying Hubble Relay, network visibility is provided for the entire cluster
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

## Scenario

A regional online retailer receives a ticket that checkout requests from the payment namespace time out after a policy change. The service owner says only some client pods are affected, while the dashboard reports that the payment deployment is healthy. The platform operator needs to determine whether Cilium observed allowed, dropped, or unanswered flows before anyone changes policy.

## What you need to know

### Hubble observes flows through Cilium

Hubble is the observability layer associated with Cilium. It exposes network flow records collected as traffic passes through Cilium-managed networking. An operator can use those records to see endpoints, direction, protocol details when available, and a verdict such as forwarded or dropped. That evidence helps separate a network enforcement problem from an application error, but it does not prove that the application completed its business operation.

The unit of observation matters. By default, the Hubble API is served in the scope of an individual node by the Cilium agent on that node. A query against a local agent therefore reflects traffic that agent observed. A missing event from one node does not prove that the flow never existed elsewhere in the cluster. Hubble Relay provides a way to query a broader cluster view by aggregating access across agents. A multi-cluster view requires the appropriate Cluster Mesh arrangement as well.

When choosing a scope, match it to the incident question. To confirm that a particular node observed a packet, a node-local view can be sufficient. To compare behavior across replicas scheduled on different nodes, use a Relay-backed query. Keep the scope in incident notes so another operator can reproduce the observation. Two outputs collected through different scopes should not be compared as if they were identical samples.

### Establish access before interpreting an empty result

An empty result can mean several things: no matching traffic occurred during the observation window, the filters excluded the relevant flow, the selected API scope did not include the source or destination node, or the Hubble API was not reachable. Confirm the deployment and API access first. The official CLI guide recommends checking Cilium and Hubble status, then checking Hubble API connectivity. The exact context of the CLI matters too. A `hubble` binary inside an agent pod may use the local socket, while an operator's workstation generally needs a client configured to reach Relay or another accessible API endpoint.

For investigations, reduce ambiguity in stages. Start with a broad view for the relevant namespace or endpoint, then narrow by pod, protocol, verdict, direction, or time as supported by the installed CLI. Avoid combining many filters before confirming that each filter matches the actual names and labels in the cluster. A namespace typo can look exactly like a quiet network.

### Layer 7 visibility depends on what is observable

Hubble can show Layer 7 information for supported and visible protocols when the Cilium configuration provides that visibility. For HTTP, flow output can include method, path, and response details. A TCP flow record alone does not imply that HTTP fields will be available. Encryption also affects what an observer can see at higher layers. The CLI documentation includes filters for encrypted and unencrypted traffic, which can help explain why two otherwise similar flows present different detail.

Treat flow output as evidence of what Cilium observed, not a universal packet capture. It is not a replacement for application logs, DNS checks, or an endpoint health probe. A forwarded request may still fail in the application, and a dropped flow says where to investigate policy or routing, not that a policy should immediately be relaxed.

## How it works in practice

The on-call operator first checks that the cluster components and API are available. They then query the cluster through the configured Relay context. The following commands illustrate a focused investigation; names and context settings must match the real environment.

```sh
cilium status
hubble status

# Inspect HTTP flows involving the payment endpoint.
hubble observe --pod checkout-api-7c9f --protocol http

# Narrow the same endpoint view to denied traffic.
hubble observe --pod checkout-api-7c9f --verdict DROPPED
```

The operator sees forwarded HTTP requests from one client and dropped traffic from another. That pattern supports a policy or identity investigation. Before editing policy, the operator records the client and server identities, namespace, timestamp, protocol, and observed verdict. They compare those details with the change request and policy selector intent. If no events appear, they remove filters one at a time and verify that the Relay context points at the expected cluster.

An example record might contain a source endpoint, destination endpoint, destination port, protocol metadata, and a verdict. The operator correlates its timestamp with the application ticket and policy rollout. They do not infer that a dropped record means every request was blocked, because a flow view is bounded by the query scope and the retention available in the active setup. Repeating the request under controlled conditions can produce fresh evidence, provided the test is authorized and does not create harmful load.

| Investigation question | Hubble view to use | What the result supports | What it does not prove |
|---|---|---|---|
| Did this endpoint have observed HTTP exchanges? | Filter by pod and HTTP protocol | Cilium observed matching Layer 7 events | The application completed its transaction correctly |
| Did Cilium record policy drops? | Filter by endpoint and `DROPPED` verdict | Matching traffic was dropped in the observed scope | Every client or node has the same outcome |
| Is the API queryable? | `hubble status` | The current client can communicate with its selected API | The selected API covers every cluster node |
| Is a broader cluster view needed? | Query through Hubble Relay | Relay-backed cluster visibility is available | A local agent API has cluster-wide scope |

The team saves a small evidence extract with timestamps and the query context. Sensitive payloads or unnecessary endpoint details should not be copied into an incident ticket. The purpose is to document the observed network behavior and guide the next diagnostic step, not to collect unrelated traffic.

For a longer investigation, repeat the same narrow query after a controlled request and compare the results. Record whether the request came from the affected client identity, because a healthy peer may follow a different policy path. If events differ by node, compare the affected pods' placement and labels before changing enforcement. This keeps the investigation tied to a testable hypothesis and gives the change reviewer a concise reason for the next action.

## Common pitfalls

- **Treating a local API as a cluster-wide view.** Confirm whether the query is local to one agent or routed through Relay.
- **Interpreting no matching output as proof of no traffic.** Check API access, time window, names, filters, and scope before drawing a conclusion.
- **Reading a forwarded flow as proof that the service worked.** Correlate with application response logs and a service-level check.
- **Assuming Layer 7 fields exist for every flow.** Check protocol visibility and encryption context before expecting HTTP details.
- **Changing a policy as soon as a dropped event appears.** Record the endpoints and intent, then determine whether the drop matches the approved security design.

## Exam focus

- Verify Hubble and its API path before trusting a query result.
- Distinguish node-level observation from Relay-backed cluster visibility.
- Select CLI filters that isolate an endpoint, protocol, or verdict.
- Interpret flow evidence without overstating what it proves about application health.

## Summary

- Hubble exposes flow evidence collected by Cilium.
- The default API scope is the individual node running the Cilium agent.
- Hubble Relay supports broader cluster visibility.
- Use status checks before troubleshooting an empty query.
- Filters help isolate relevant endpoints, protocols, and verdicts.
- Flow records support diagnosis but do not replace application checks.
