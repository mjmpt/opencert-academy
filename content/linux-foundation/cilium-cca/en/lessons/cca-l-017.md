---
id: cca-l-017
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-network-observability-1
lang: en
title: Trace a service request with Hubble flows
summary: Use Hubble flow records to locate where a Kubernetes service request succeeds or is dropped.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/observability/hubble/
  title: Network Observability with Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - visibility at the node level, cluster level or even across clusters
  - service map
- url: https://docs.cilium.io/en/stable/observability/hubble/hubble-cli/
  title: Inspecting Network Flows with the CLI (Cilium)
  checked: '2026-12-13'
  expect:
  - hubble observe --pod deathstar --protocol http
  - Policy denied DROPPED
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
A regional payment company reports intermittent failures when its checkout pods call an internal pricing service. The deployment team needs to distinguish an application error from a network policy drop without changing traffic controls. They use Hubble to inspect observed flows around a controlled reproduction.
:::

## What you need to know

### What a Hubble flow represents

Hubble presents network activity observed by Cilium. A flow record can identify endpoints, direction, protocol, verdict, and other metadata available at the observation point. This turns a vague report such as “the service is slow” into evidence about which workload communicated, which destination it reached, and how the datapath handled the traffic. Hubble is an observation tool. Reading a flow does not itself permit or deny a connection.

Cilium agents observe traffic on their nodes and expose a local Hubble API. By default, that API covers the local node. A CLI connected only to one agent cannot be assumed to show every flow in a cluster. Hubble Relay provides a cluster-level view by gathering access to the agents’ flow information. The Hubble CLI can query Relay, while the Hubble UI can show a service dependency map and individual recent flow events. This distinction matters during incident response: a missing flow may mean the request never occurred, the wrong observation scope was queried, or the relevant agent data is not accessible.

### Reading verdicts and layers

At Layer 3 and Layer 4, flow metadata helps answer which endpoints exchanged packets and whether traffic was forwarded or dropped. A dropped flow is evidence that the observed packet did not proceed through the datapath as an allowed flow. It does not by itself identify every organizational reason for the policy decision. Correlate the endpoint labels and policy configuration before changing a rule.

Layer 7 visibility adds protocol-aware details when the protocol is supported and the relevant visibility is enabled. For HTTP, an event may include a request method, URL, response code, or direction-specific event. This can separate “TCP connected but the application returned an error” from “the policy dropped the request.” It can also reveal sensitive metadata, such as URL paths. Access to observability data should follow the same least-privilege and retention expectations as logs.

Do not treat Hubble as a packet capture of every byte. Flow events are structured observations, not a substitute for application logs, metrics, or a full packet trace. Encryption also limits what can be understood at higher layers unless the datapath has the information needed to classify it. A useful diagnosis combines the flow with the request timestamp, workload identity, application response, and the policy that matched.

### Scope and service maps

The service map summarizes observed dependencies. It is built from flows, so it reflects communication that Hubble has observed in its available scope and time window. A line between two services is evidence of observed communication, not proof that all paths work or that a dependency is required. Likewise, an absent line does not prove that communication is impossible. The workloads may not have generated traffic during the observation period, or the viewer may be looking at a namespace or cluster outside its scope.

Use the map to find likely callers and destinations, then inspect individual flow records to validate the detail. A map is useful for orientation during an outage or migration. A filtered flow query is better for confirming a precise source, verdict, protocol, and time window.

| View | Best use | Important limit |
|---|---|---|
| Node-local Hubble API | Inspect traffic observed by one agent | Does not automatically represent the whole cluster |
| Hubble CLI through Relay | Filter cluster flows with repeatable commands | Requires Relay and API access to be working |
| Hubble UI service map | Explore observed service dependencies | Shows observed activity, not every possible path |
| Application logs | Explain application-level processing and errors | May not explain a network policy drop before the app |

## How it works in practice

The on-call engineer first checks that the observability path is available. The Cilium documentation recommends checking Cilium and Hubble status and confirming that the API can be reached. The exact commands depend on how the CLI and Relay are installed, but a common starting point is:

```sh
cilium status
hubble status
```

If the team expects cluster-wide visibility, it confirms that the CLI is connected through Hubble Relay rather than relying on a single node’s local API. It then reproduces one request with a known source and destination, recording the timestamp and namespace. A narrow query reduces noise:

```sh
hubble observe --pod pricing-api --protocol http
```

The query can be adapted with documented filters for the actual workload and verdict. Before concluding that the request did not occur, verify the pod name, namespace, and observation scope. The CLI examples in the Cilium guide show HTTP requests and responses with forwarded or dropped verdicts, and demonstrate filtering dropped traffic.

Suppose the output contains a request from `checkout-7f6d` to `pricing-api-5b9c` marked `DROPPED`. The engineer checks whether the source identity and destination correspond to the ticket. Next, they inspect the relevant Cilium policy and compare its selectors and allowed ports or protocols with the observed flow. They do not broaden the policy just because a drop is visible. The policy owner confirms whether the attempted connection should be allowed, then makes any approved policy change through the normal review process.

If the record instead shows a forwarded HTTP request and a response with an application error code, network policy is less likely to be the immediate cause. The team follows the request ID into application logs and checks service health. If the flow is visible only on a node-local query, they repeat the investigation through Relay to assess whether other callers or destinations are involved. A missing event remains inconclusive until the engineer validates that the request was generated and the right scope is being observed.

For a visual overview, an operator can enable the Hubble UI using the supported Cilium CLI workflow, then open it through the CLI-managed local port forward. The map helps identify candidate dependencies. The engineer selects the relevant namespace and inspects recent events rather than treating the graph as a complete architecture diagram. The port forward should remain limited to the operator’s local administrative session and should be stopped when the investigation ends.

### A disciplined incident sequence

1. Confirm the affected time window and reproduce one request with a known workload.
2. Verify Cilium, Hubble, and the Hubble API. Establish whether the query is node-local or Relay-backed.
3. Filter flows by source, destination, protocol, and verdict where supported.
4. Compare flow metadata with policy selectors and application logs.
5. Record whether the evidence indicates a network drop, a forwarded request, or an observation gap.
6. Make configuration changes only after validating the intended access and obtaining normal review.

This process avoids a common operational mistake: changing policy while the evidence actually points to application behavior or an incomplete observation path.

### Worked diagnostic: distinguish a missing flow from a dropped flow

A query that returns no events is not equivalent to a `DROPPED` verdict. First confirm the request was generated, then verify the exact pod, namespace, protocol, and time window. Determine whether the CLI is querying one node's agent or Hubble Relay. If the source and destination are on different nodes and the local agent does not observe the source, repeat the query through Relay before changing policy. Also confirm that the relevant agent data and API access are available.

When a flow is present, compare its source and destination identity, direction, protocol, and verdict with the ticket. A dropped record narrows the issue to a datapath decision but does not state the organizational reason by itself. A forwarded record shifts attention toward the service or application response. Correlate timestamps with application logs and record the observation scope. This preserves the distinction between an actual policy drop and an incomplete view of the cluster.

:::predict A checkout request is known to have run from a pod on node A to `pricing-api` on node B. A node-local Hubble query on node A returns no matching event, and there is no `DROPPED` record. Should you loosen the Cilium policy because Hubble found no flow?
No. An empty local query is not evidence of a policy drop or a cluster-wide absence. Confirm the pod, namespace, protocol, and time window, then query through Hubble Relay and verify the observation path. Change policy only if a flow and the intended access requirement support that action.
:::

:::warning Common pitfalls
- **Assuming the local API covers every node.** Establish whether the CLI reaches a local agent or Relay before drawing cluster-wide conclusions.
- **Treating a missing flow as proof of a blocked flow.** Confirm the request was generated and query scope, namespace, and time range.
- **Equating a dropped event with a complete root cause.** Inspect the matching policy and endpoint identities before changing controls.
- **Reading a service map as a full dependency specification.** It summarizes observed traffic and depends on activity and available scope.
- **Expecting full application detail for every protocol.** Layer 7 visibility depends on protocol support and configuration, and encryption can limit what is visible.
- **Sharing flow details without considering sensitivity.** Request paths and workload names can expose operational data, so use approved access and handling practices.
:::

:::exam-lens Exam focus
- Explain that Hubble observes communication and behavior across node, cluster, and multi-cluster scopes.
- Distinguish the default node-level API from cluster visibility provided through Relay.
- Interpret a flow verdict alongside endpoint and protocol metadata.
- Describe how Layer 7 observations add protocol-aware information such as HTTP details.
- Explain why a service map reflects observed dependencies rather than every possible network path.
:::

## Summary

- Hubble provides structured visibility into traffic observed by Cilium.
- A local agent API has node scope; Relay supports a wider cluster view.
- Flow verdicts help distinguish forwarded traffic from observed drops.
- Layer 7 data can add HTTP details when visibility is available.
- A service map is an investigative aid based on observed flows, not a complete topology guarantee.
- Correlate Hubble evidence with policy and application data before changing production controls.
