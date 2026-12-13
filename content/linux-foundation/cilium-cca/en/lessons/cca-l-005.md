---
id: cca-l-005
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-1
lang: en
title: Read a policy as an access contract
summary: Trace a Cilium policy from selected endpoints through allowed traffic and default-deny effects.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/policy/
  title: Overview of Network Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - Security policies can be specified and imported via the following mechanisms
  - Network Policies
- url: https://docs.cilium.io/en/stable/security/policy/intro/
  title: Policy Enforcement Modes (Cilium)
  checked: '2026-12-13'
  expect:
  - endpoints have unrestricted network access until selected by policy
  - Network Policies
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Network Policies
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

A regional health provider runs an API in the `records` namespace and a user interface in `portal`. A security review finds that any pod can reach the API on its application port. The platform team needs to express a narrow access contract and predict which traffic the change will affect before applying it.

## What you need to know

### Start with the selected endpoint

A policy describes permitted communication for endpoints selected by labels. In a Cilium policy, `endpointSelector` identifies the destination endpoints whose behavior is governed. The selector does not name a source. This distinction matters when you read ingress and egress rules: ingress describes traffic entering selected endpoints, while egress describes traffic leaving selected endpoints. A rule may contain either direction or both.

Selectors use Kubernetes labels. A selector such as `app: records-api` matches endpoints with that label, and adding the namespace label can constrain the selection further. Check actual pod labels and namespace placement before treating a policy as effective. A policy can be syntactically valid yet select no endpoints, or select more endpoints than intended. Use `kubectl get pods -n records --show-labels` and inspect the policy status or Cilium endpoint view during review.

### Understand the direction and the peer

For ingress, the selected endpoint is the receiving side. A peer entry such as `fromEndpoints` describes which endpoints may initiate traffic to it. For egress, the selected endpoint is the sending side, and `toEndpoints` describes destinations. Port rules narrow the permitted flow at Layer 4. A rule that permits the UI to contact the API does not automatically permit the API to contact a database. The latter is a separate egress decision evaluated at the API endpoint.

Cilium rules are allow rules. Multiple matching rules contribute their allowed traffic together. A broad allow can therefore defeat the practical purpose of a narrow rule even if the narrow rule appears correct by itself. When troubleshooting, enumerate every policy selecting the endpoint, then combine the applicable permissions. Do not infer a deny from the absence of an allow rule unless the endpoint is in an enforced direction.

### Predict default-deny per direction

In the default enforcement mode, endpoints initially have unrestricted access. When an endpoint is selected by a policy with an ingress section, ingress moves to default deny for that endpoint. An egress section independently moves egress to default deny. The two directions are independent. If the selected API has an ingress-only rule, its incoming traffic is restricted while its outgoing traffic retains its prior behavior unless another policy selects it for egress.

After default deny applies, only traffic allowed by matching policy rules is permitted. A policy with only an endpoint selector and no ingress or egress section has no effect. This is a useful check when reviewing a manifest that looks restrictive but contains no actual direction rule. Also distinguish enforcement mode `never`, which disables policy enforcement, from the normal `default` behavior. A rule cannot protect an endpoint when enforcement is disabled globally.

### Relate Cilium policy to Kubernetes NetworkPolicy

Kubernetes NetworkPolicy provides pod and namespace selection with ingress and egress rules. It is portable across conformant network plugins, but the platform must implement enforcement. Cilium adds policy constructs and selectors that can express Cilium-specific behavior. Both should be read by checking selected pods, direction, peers, and ports rather than relying on resource names or annotations.

Avoid assuming that two resources with similar names have identical capabilities. A namespace-scoped CiliumNetworkPolicy and a cluster-wide policy have different scope. The cluster-wide kind can use node selection where supported, while ordinary endpoint policies focus on workload endpoints. For a narrowly scoped application rule, use the resource and selector that express the intended boundary, then verify the exact labels and namespace.

| Policy element | Question to ask | Example interpretation |
|---|---|---|
| `endpointSelector` | Which endpoints are governed? | API pods carrying `app=records-api` |
| `ingress` | What may enter them? | UI endpoints may connect to the API port |
| `egress` | Where may they connect? | API endpoints may reach an approved database |
| peer selector | Which source or destination is allowed? | Pods labeled `app=portal` in `portal` namespace |
| port rule | Which transport service is allowed? | TCP on the application listener |

## How it works in practice

The API owner confirms the labels and port with the deployment team. They stage a namespaced CiliumNetworkPolicy that selects only the API and allows ingress from the UI namespace and UI application label. This example is illustrative: confirm the port and labels against the actual workload before applying it.

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: records-api-from-portal
  namespace: records
spec:
  endpointSelector:
    matchLabels:
      app: records-api
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: portal
            io.kubernetes.pod.namespace: portal
      toPorts:
        - ports:
            - port: "8443"
              protocol: TCP
```

Read the manifest in this order. First, the resource lives in `records`. Next, the endpoint selector chooses API pods labeled `app=records-api`. Then the ingress peer requires both the portal application label and the portal namespace label. Finally, the port rule permits TCP destination port 8443. Because this policy selects the API and has ingress, that selected endpoint enters default-deny for ingress in the default enforcement mode. The exception is the specified flow; other ingress flows need their own matching allow rule.

Before rollout, compare this intent with the service’s real call graph. Confirm whether a load balancer, monitoring probe, or administrative client also reaches the API. A service object does not itself become the identity of a workload peer. Ensure that policy selection applies to backend pods and that the observed source endpoint has the expected labels. Check whether a separate policy already allows broad ingress; overlapping allows are additive.

A safe change process includes a manifest diff, selection review, and a connectivity check from both permitted and unpermitted test clients. In a non-production namespace, apply the policy and verify that the UI request succeeds while a deliberately unauthorized test source is blocked. Observe Cilium policy verdicts or Hubble flows to distinguish policy drops from DNS, routing, or application failures. A test from one source proves only that source and path, so include relevant replicas and node placements.

Do not start with a cluster-wide selector to save typing. A selector that matches every endpoint can change enforcement across system workloads and create an outage. Keep the scope tied to the ticket, use labels owned by the application team, and record why each allowed peer exists. If a necessary peer is not known, investigate the traffic first rather than adding an unrestricted allow as a temporary fix.

## Common pitfalls

- **Reading the peer as the selected endpoint.** The top-level selector chooses governed endpoints. In ingress, peers are sources; in egress, peers are destinations.
- **Assuming policy means deny by default everywhere.** In default mode, the first policy changes only the directions it defines for selected endpoints.
- **Forgetting additive allows.** Review every policy that selects the endpoint because a broader matching rule also grants access.
- **Using labels that do not exist.** Compare selectors with live workload labels and namespace identity before rollout.
- **Treating a Service as a peer identity.** Select the actual endpoints and validate the source identities seen by Cilium.

## Exam focus

- Determine which endpoints a selector governs from its labels and namespace scope.
- Interpret ingress as traffic entering selected endpoints and egress as traffic leaving them.
- Predict which direction enters default deny when a policy selects an endpoint.
- Combine overlapping allow rules instead of treating each policy as an isolated firewall list.

## Summary

- A policy’s endpoint selector identifies the governed endpoints.
- Ingress and egress are independent directions with independent enforcement effects.
- Cilium policy rules allow matching traffic, and overlapping allows combine.
- Under default enforcement, selected directions become default deny and need explicit allows.
- Validate labels, peers, ports, and existing policies before rollout.
