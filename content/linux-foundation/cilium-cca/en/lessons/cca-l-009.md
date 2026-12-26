---
id: cca-l-009
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-3
lang: en
title: Reading Cilium policy rule structure
summary: Trace a Cilium policy from its selected endpoints through peer, port, and protocol constraints.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/policy/
  title: Overview of Network Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - CiliumNetworkPolicy
  - Rule Basics
- url: https://docs.cilium.io/en/stable/security/policy/kubernetes/
  title: Using Kubernetes Constructs In Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - endpointSelector
  - fromEndpoints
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

:::brief Scenario
A regional online retailer has a payment namespace with an API and a PostgreSQL service. A security ticket says only the API pods may reach the database, on its database port, and only the database pods should accept that traffic. An engineer has drafted a Cilium policy, but the reviewer needs to confirm which endpoints it selects and whether the peer and port constraints express the ticket.
:::

## What you need to know

### Read the rule from the outside inward

A Cilium policy is easier to review when you follow its structure in order. The Kubernetes object identifies the policy type and its namespace. The policy specification then selects destination endpoints with `endpointSelector`. Directional sections such as `ingress` and `egress` contain rules. Each rule describes peers and may add port or Layer 7 constraints. This sequence answers four separate questions: where does the policy apply, which local workloads does it govern, which direction is being controlled, and what traffic is permitted?

The selector at the top is not a source filter. In an ingress policy, `endpointSelector` identifies destination pods whose inbound traffic is evaluated. A peer selector under `fromEndpoints` identifies source pods. For egress, the local selected pods are the sources and a peer under `toEndpoints` identifies destinations. Mixing these roles is a common reason for a policy that appears precise but protects the wrong workload.

Kubernetes labels give the policy stable workload attributes to match. Labels such as `app: payments-api` are useful when they are applied consistently by a Deployment or other controller. Selectors can constrain multiple labels together. A pod must satisfy every required key/value constraint in a single selector. Avoid labels that are incidental, change with releases, or are shared by unrelated workloads. ### Namespace and policy object scope

A namespaced `CiliumNetworkPolicy` applies to endpoints in the namespace named by its metadata. Its `endpointSelector` cannot use a namespace label to escape that boundary. The peer selector can identify endpoints in another namespace by using the Kubernetes namespace label, commonly `k8s:io.kubernetes.pod.namespace`. This distinction lets a payment policy select a local database while identifying a client in a separate application namespace.

`CiliumClusterwideNetworkPolicy` has cluster scope and can select endpoints across namespaces. That broader scope is useful for carefully controlled shared requirements, but it raises the cost of a selector mistake. Use a namespaced policy when the rule is owned and bounded by one namespace. For cluster scope, make the workload and namespace constraints explicit, review the complete selected set, and document who owns changes to the labels.

### Peers, ports, and protocol

An ingress rule can describe peer endpoints, entities, CIDR ranges, or other supported sources. An egress rule can describe destination endpoints and other supported destinations. A rule may contain more than one peer clause. Within a clause, selector requirements narrow the matching endpoints. Separate clauses commonly express alternatives. Review the rendered YAML carefully instead of relying on indentation intuition, because a misplaced list item can change a conjunction into a broader alternative.

`toPorts` constrains traffic by transport port and protocol. A port restriction belongs to the rule’s traffic, and it does not by itself identify the intended application. If a database service listens on TCP 5432, specifying that port and TCP is narrower than allowing every port from the API pods. Confirm the workload’s actual service behavior and whether traffic reaches the pod at the expected port. A Kubernetes Service port and a container target port can differ, so validate the datapath value relevant to policy enforcement.

Cilium can add Layer 7 constraints for supported protocols, such as HTTP method and path rules. These require the appropriate proxy-based handling and protocol visibility. Use Layer 7 rules only when the operational requirement needs application-aware filtering and the cluster is configured for it. A port allow alone is not equivalent to an HTTP method allow. Conversely, do not add Layer 7 policy to a database protocol unless the policy feature and protocol support match the actual traffic.

### Allow rules and enforcement implications

An allow rule should express the narrow access relationship required by the ticket. Policy enforcement changes how endpoint traffic is treated once policy selects an endpoint. Before rollout, identify whether other policies select the same endpoint and inspect the combined result. A new allow rule is not always an isolated firewall entry; the endpoint’s effective policy depends on all applicable rules and the enforcement mode. Test both the intended connection and representative connections that should remain blocked.

Do not assume that writing a policy object means every packet will be rejected by the rule as expected. Check that Cilium recognizes the resource, that labels match live pods, and that policy status and flow observation confirm the effect. A selector matching zero endpoints can produce a valid object that protects nothing. A selector matching too many endpoints can create an outage. ## How it works in practice

For the retailer ticket, the database owns ingress control. The policy is created in the `payments` namespace and selects the database workload. The peer selector uses the source API’s namespace and label. This sample allows TCP 5432 from that source. The example assumes the database pods carry the stated labels and that the policy CRD is installed.

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: database-from-api
  namespace: payments
spec:
  endpointSelector:
    matchLabels:
      app: ledger-db
  ingress:
    - fromEndpoints:
        - matchLabels:
            k8s:io.kubernetes.pod.namespace: checkout
            app: payment-api
      toPorts:
        - ports:
            - port: "5432"
              protocol: TCP
```

The reviewer checks the YAML in a fixed sequence. First, metadata places the policy in `payments`. Next, the endpoint selector targets `ledger-db` pods there. Since the rule is under `ingress`, it controls inbound traffic to those selected pods. The source selector requires both the `checkout` namespace and `payment-api` label. The port rule limits the allowed connection to TCP 5432. If the ticket also requires the API to contact only the database on egress, that is a distinct source-side requirement and needs an egress rule on the API endpoints.

Before applying the manifest, inspect real labels. The following commands show pods with labels and the policy objects. Review commands are read-only and help catch a typo before the change window.

```sh
kubectl -n payments get pods --show-labels
kubectl -n checkout get pods --show-labels
kubectl -n payments get ciliumnetworkpolicies
```

After submission, verify that the policy is accepted and check its status with the Cilium tools available in the cluster. Then exercise the application path from an API pod, and test a different source that should not connect. Test a second source that should remain blocked, then record the observed flow with the change ticket.

The same selector review applies to a deny investigation. If the API label was moved from `payment-api` to `payments-api`, the policy may stop matching it. If a rule accidentally puts the namespace label in the local `endpointSelector`, it does not select cross-namespace destinations; that selector remains bound to the policy namespace. Check the policy’s target and peer independently before changing enforcement.

### Selector review checklist

| Policy element | Question for the reviewer | Retailer example |
|---|---|---|
| Metadata namespace | Which namespace owns this namespaced policy? | `payments` |
| `endpointSelector` | Which local pods are governed? | `app: ledger-db` |
| Direction | Is traffic inbound or outbound at those pods? | `ingress` to database |
| Peer selector | Which remote workload is allowed? | API in `checkout` |
| Port constraint | Which transport endpoint is allowed? | TCP 5432 |

## How it works in practice

1. Confirm the affected endpoint and policy labels.
2. Inspect the policy with `kubectl get ciliumnetworkpolicy -A -o yaml`.
3. Compare the selected endpoint and direction with the rule, then test only the intended flow.

| Check | What it establishes |
|---|---|
| Endpoint selector | Which workloads are selected |
| Ingress or egress section | Which direction can become restricted |
| Allow rule | Which matching traffic remains permitted |

### Diagnostic follow-up: read a rule from selector to peer and port

A policy in `commerce` selects `orders-db` endpoints. Its ingress peer requires both the `orders-worker` application label and the `commerce` namespace label, and its port rule allows TCP 5432. When a worker cannot connect, inspect these elements in sequence: confirm the selected database labels, confirm the worker labels and namespace, confirm the destination port and protocol, then review the observed flow verdict. This sequence tests the policy contract without changing addresses or adding a wider peer.

If the worker is selected correctly but the actual source is in another namespace, the namespace condition intentionally prevents a match. Confirm with the workload owner whether that source is approved before editing the peer. If the labels match but the flow is denied, inspect the direction, applicable policies and service mapping. If the policy allows the flow but the connection still fails, investigate routing, endpoint readiness and whether the application is listening. The rule structure narrows the question; it does not establish that the full application path is healthy.

For the negative check, use a test workload that is not an approved peer and confirm it remains blocked. Record its namespace, labels, port and verdict. This verifies the boundary alongside the worker's successful path and helps detect an accidental broad selector.

:::predict A worker in another namespace uses the same `app=orders-worker` label, but the policy requires the `commerce` namespace. Should the technician add the worker label alone to the policy, and what must be confirmed first?
No. Confirm with the workload owner that the other namespace is an approved peer and inspect its identity, required port, and direction. Preserve the namespace boundary unless the documented dependency and evidence justify a scoped change.
:::

:::warning Common pitfalls
- **Treating `endpointSelector` as the source.** It selects the local endpoints governed by the policy. For ingress, use a peer selector to identify the source.
- **Ignoring namespace scope.** A namespaced policy’s endpoint selector is local to its resource namespace. Put namespace identity in a peer selector when selecting a cross-namespace workload.
- **Allowing a whole workload on every port.** Add a port constraint when the ticket names a service port, and verify whether the policy sees the Service or pod port.
- **Assuming the manifest proves endpoint coverage.** Compare selectors with live labels and confirm selected endpoints after the resource is accepted.
:::

:::exam-lens Exam focus
- Identify the endpoints governed by `endpointSelector` and distinguish them from rule peers.
- Read ingress and egress rules from the perspective of the selected endpoint.
- Interpret namespace labels, endpoint labels, and port constraints together.
- Explain when a namespaced Cilium policy and a clusterwide policy differ in scope.
- Recognize that label verification and observed behavior are part of policy validation.
:::

## Summary

- Begin with resource scope, then the local endpoint selector, direction, peers, and ports.
- A namespaced policy selects local endpoints, while peer selectors can identify workloads across namespaces.
- Ingress peers are sources; egress peers are destinations.
- Labels and port constraints should correspond to observed workload identity and actual traffic.
- Validate policy acceptance, endpoint coverage, expected access, and expected denial after rollout.
