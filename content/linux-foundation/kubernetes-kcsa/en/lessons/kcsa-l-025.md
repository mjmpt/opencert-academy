---
id: kcsa-l-025
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.8
lang: en
title: Build and verify a least-privilege NetworkPolicy
summary: Isolate application Pods, allow required flows, and verify that the cluster
  actually enforces the policy.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - networking solution which supports NetworkPolicy
- url: https://kubernetes.io/docs/concepts/services-networking/
  title: Services, Load Balancing, and Networking (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Services
  - Load Balancing
  - and Networking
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
A regional clinic runs a patient portal in a Kubernetes cluster. A change review finds that any Pod in the application namespace can connect to the billing database, and a compromised reporting Pod could make outbound connections to arbitrary destinations. The platform team must constrain traffic while preserving the portal-to-API and API-to-database flows, then prove that the selected network plugin enforces the rules.
:::

## What you need to know

### What a NetworkPolicy controls

A Kubernetes NetworkPolicy describes allowed Layer 3 and Layer 4 traffic for selected Pods. Its rules can govern ingress, egress, or both. It is an API object interpreted by the cluster networking implementation, not a firewall process that Kubernetes starts by itself. A policy can be accepted by the API even if no component enforces it. The team must identify the installed network plugin and confirm its NetworkPolicy support before treating a manifest as a security control.

Policies select Pods in one namespace through `spec.podSelector`. An empty selector `{}` selects every Pod in that policy's namespace. A policy with a non-empty selector applies only to matching Pods. This distinction matters during rollout: a selector such as `app: api` leaves a newly deployed Pod with a misspelled or missing label outside that policy. Review labels on the workload template and live Pods, not only the policy file.

### Isolation and additive allow rules

Pods begin non-isolated in both directions. Once at least one policy selects a Pod for ingress or egress, that Pod is isolated in the applicable direction. It can then receive or initiate only traffic allowed by rules from policies that select it in that direction. Multiple policies combine their allowed traffic. Adding a narrow allow rule does not override a broader allow from another applicable policy. Kubernetes NetworkPolicy provides an allow model for selected flows, not a priority-ordered deny rule language.

Ingress and egress isolation are independent. If a Pod is isolated for ingress but not egress, inbound flows are restricted while its outbound connections remain unrestricted. A policy with `policyTypes: [Ingress]` does not restrict egress. For a database-bound API, write down both directions: the API initiates a connection to the database, and the database receives that connection. Return packets for an established connection do not imply a separate database-initiated application flow.

Each ingress or egress rule has peer and port conditions. A peer can refer to Pods, namespaces, or an IP block. `podSelector` alone matches Pods in the policy's own namespace. A `namespaceSelector` identifies namespaces by labels. When a peer entry contains both selectors, both conditions must match the same peer. Separate peer entries are alternatives. Ports constrain destination ports for the direction under policy. These details often explain why a policy unexpectedly permits too much or blocks a needed service.

### Boundaries and limitations

NetworkPolicy works at the Pod traffic boundary. It does not grant or revoke Kubernetes API permissions, control a user's `kubectl` access, or replace RBAC. It is not a Layer 7 rule set for URL paths or HTTP identities. It cannot require all internal traffic to pass through a shared gateway, and the API does not provide general logging of every allowed or blocked flow. Use an ingress controller, service mesh, network observability product, or external firewall where those capabilities are required.

The API defines behavior for TCP, UDP, and optionally SCTP, subject to plugin support. Treatment of protocols such as ICMP can vary. Traffic involving a Pod's resident node has special allowances, and behavior for `hostNetwork` Pods is not fully portable. Do not rely on a portable NetworkPolicy to isolate host-level traffic. Document such exceptions and use node and host controls where the threat model requires them.

`ipBlock` is useful for external address ranges, but addresses can change behind a cloud service or load balancer. Service address translation and policy evaluation order may depend on the plugin and environment. For in-cluster workloads, stable namespace and Pod labels usually express intent more reliably than an IP copied from a service lookup. Test the actual path that production uses.

### Comparison

| Control | Selects or governs | Best use | Limitation to remember |
|---|---|---|---|
| NetworkPolicy | Pod traffic by labels, namespace labels, IP blocks and ports | Restrict workload ingress and egress | Requires enforcing plugin; Layer 3/4 semantics |
| RBAC | API requests by subject, verb, resource and scope | Limit who can read or change cluster objects | Does not filter application packets |
| Service or Ingress | Stable service exposure and routing | Publish an application endpoint | Exposure alone is not a complete traffic policy |
| Host or cloud firewall | Node or network interfaces and address ranges | Protect node and external network boundaries | Does not express all workload identity relationships |

## How it works in practice

The clinic has `portal` Pods, `api` Pods, and a managed database outside the cluster at `10.42.8.15`. The API listens on TCP 8443. The application namespace is `clinic-app`, and the database team reserves that address. First, confirm that the network plugin is enabled for policy enforcement and that namespace and Pod labels are controlled. Then define ingress to the API and egress from API destinations.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: api-traffic
  namespace: clinic-app
spec:
  podSelector:
    matchLabels:
      app: api
  policyTypes: [Ingress, Egress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: portal
      ports:
        - protocol: TCP
          port: 8443
  egress:
    - to:
        - ipBlock:
            cidr: 10.42.8.15/32
      ports:
        - protocol: TCP
          port: 5432
```

This policy isolates API Pods for ingress and egress. It does not isolate portal Pods. To limit portal egress, add a separate policy selecting `app: portal` and list its required destinations, such as API Pods on TCP 8443. Confirm that the managed database address is stable and that the plugin handles the cloud route as expected before relying on the `/32` peer.

Before applying, inspect live labels and workload selectors:

```sh
kubectl -n clinic-app get pods --show-labels
kubectl -n clinic-app get deploy api portal -o yaml
kubectl -n clinic-app get networkpolicy
```

Apply through the team's reviewed change process, then inspect the object returned by the API:

```sh
kubectl apply --dry-run=server -f api-traffic.yaml
kubectl apply -f api-traffic.yaml
kubectl -n clinic-app describe networkpolicy api-traffic
```

The dry run validates the API request; it does not prove packet filtering. Test from a representative Pod using a controlled diagnostic image already approved for the cluster. Check that the portal reaches API TCP 8443, the API reaches the database TCP 5432, and an unrelated destination is blocked. Run positive and negative tests. Correlate results with plugin-specific policy status and flow telemetry where available. Kubernetes does not expose a universal status field saying every rule has been installed on every node.

Roll out a default-deny policy only with an inventory of required DNS, telemetry, control dependencies, and application flows. A default-deny egress rule can prevent name resolution and make an application appear down even when its service policy is correct. Add explicit required allows and test in a staging namespace before production. Keep rollback steps ready, since reverting a policy may restore broad connectivity.

## Case review

The operator’s flow record identifies source Pod labels, destination, direction, protocol, and port. Those fields should be matched against the policy, rather than treating a policy name as proof of coverage. Evaluate the selected Pods and direction first, then each peer and port condition. Multiple allowed policies contribute to the allowed set, so a new narrow policy cannot subtract an existing broad allowance. If the required destination is represented by a changing set of Pods, use governed labels and validate them. Compare one known good flow with one prohibited flow after rollout and record the plugin’s observed behavior.

:::predict Evidence: a policy selects the web Pods for ingress and allows the gateway on TCP 8443. A suspicious connection is outbound from a web Pod to an unapproved peer. Does this ingress rule contain that flow?
No. The observed connection is egress from the web Pod. An ingress policy does not isolate outbound traffic. Confirm whether an egress policy selects the web Pod, identify applicable additive allowances, and test the intended destination restriction in a supported CNI. Preserve required DNS and service paths explicitly.
:::

:::warning Common pitfalls
- **Assuming the API object enforces itself.** Confirm the network plugin supports NetworkPolicy and verify behavior with traffic tests.
- **Selecting the wrong Pods.** Compare policy selectors with workload template labels and live labels after deployment.
- **Forgetting direction.** Ingress and egress isolation are separate; specify both when both boundaries matter.
- **Expecting deny precedence.** Applicable policy allows are additive. Remove broad allows and inspect every policy that selects the Pod.
- **Using policy as an API permission control.** Use RBAC for Kubernetes API actions and NetworkPolicy for Pod network flows.
- **Applying default deny without dependency mapping.** Account for DNS, monitoring, and required external services, then validate from a test Pod.
:::

:::exam-lens Exam focus
- Determine which Pods a policy selects and which direction it isolates.
- Trace ingress and egress rules through peer selectors, namespace labels, ports, and IP blocks.
- Explain why policy enforcement depends on the network plugin.
- Distinguish workload traffic controls from RBAC and Layer 7 controls.
- Identify non-portable assumptions involving host networking, node traffic, and address translation.
:::

## Summary

- A NetworkPolicy is an API description that the network plugin must enforce.
- Pods are initially non-isolated; selecting policies isolate ingress or egress independently.
- Applicable allow rules add together, so selectors and other policies must be reviewed as a set.
- Use Pod and namespace labels for stable workload relationships and test external IP rules in context.
- Validate permitted and denied paths after applying a reviewed policy.
- Use RBAC, service mesh, and node controls for boundaries NetworkPolicy does not cover.
