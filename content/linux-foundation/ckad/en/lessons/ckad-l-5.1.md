---
id: "ckad-l-5.1"
exam: "ckad"
exam_version: "CKAD curriculum v1.37; exam environment Kubernetes v1.37"
objective_ids: ["ckad-5.1"]
lang: "en"
title: "Control pod traffic with NetworkPolicy"
summary: "Select pods, isolate ingress or egress, and reason about additive NetworkPolicy rules."
origin: "ai-draft"
sources: [{"url":"https://kubernetes.io/docs/concepts/services-networking/network-policies/","title":"Network Policies (Kubernetes)","checked":"2026-12-12","expect":["NetworkPolicies allow you to specify rules for traffic flow"]},{"url":"https://kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/","title":"Declare Network Policies (Kubernetes)","checked":"2026-12-12","expect":["declare network policies that govern how pods communicate"]}]
review: {"expert":{"by":"","date":""},"second":{"by":"","date":""}}
status: "draft"
---

:::brief Scenario
A small payment company runs a public web tier and an internal API in the same Kubernetes cluster. A security review finds that any pod can currently open a connection to the API port. The platform team must limit API ingress to the web tier while retaining DNS and required monitoring traffic. They need a policy that selects the intended pods and can be verified without assuming that every cluster network enforces policy.
:::

## What you need to know

### NetworkPolicy is a namespaced API rule

A NetworkPolicy describes allowed connections for selected pods. Its `podSelector` selects destination pods for ingress rules and source pods for egress rules. The policy itself lives in one namespace, and its pod selectors only select pods in that namespace. An empty selector `{}` selects every pod in that namespace. A policy does not move pods or assign addresses. It expresses an intent that a network plugin may enforce.

The distinction between policy object and enforcement matters during incident response. Kubernetes accepts a valid object even when the cluster network implementation does not enforce it. A successful `kubectl apply` proves API admission, not packet filtering. Before promising isolation, identify the installed network plugin and confirm that it supports NetworkPolicy. In a lab, a blocked connection is meaningful only if the network implementation supports the resource.

A policy selects pods and then defines ingress, egress, or both. A policy that selects a pod for ingress isolation makes that pod ingress-isolated. A policy that selects it for egress isolation makes it egress-isolated. When an isolated pod has no rule allowing a particular direction, traffic in that direction is denied, subject to the network plugin's enforcement. Pods not selected by any policy for a direction remain non-isolated for that direction.

### Isolation and allowed traffic

The first policy selecting a pod for a direction changes the default for that direction from unrestricted to denied, then its rules describe allowed traffic. This is a useful mental model for a change review: first list the selected pods, then list each permitted peer and port, then account for required dependencies. A policy with `policyTypes: [Ingress]` concerns inbound connections. `Egress` concerns connections initiated by selected pods. If `policyTypes` is omitted, Kubernetes infers it from the presence of egress rules, while ingress is included; explicit types make intent easier to review.

Allowed traffic is additive across all policies selecting a pod. A second policy does not override or subtract an allow from the first. For ingress, an allowed connection must satisfy a rule in at least one policy selecting the destination. For a connection between two isolated pods, both the destination's ingress rules and the source's egress rules must allow it. This explains why a frontend-to-API flow can fail even when the API ingress rule looks correct: the frontend may also be egress-isolated.

Rules combine peers and ports. Within one rule, the peer list and port list describe the allowed combinations. A peer can be identified by pod selector, namespace selector, or IP block. An empty peer item `{}` means all sources for that rule. A namespace selector identifies namespaces by labels; it is not a namespace name field. To select a pod in a particular labeled namespace, put both `namespaceSelector` and `podSelector` in the same peer item. Separate peer items are alternatives, so separating them can widen access unexpectedly.

### Selectors define the trust boundary

Labels are the policy's actual boundary. If the intended web pods have `app: web`, select that label and verify that the running pods carry it. A typo or an outdated label can select no pods, leaving the application exposed because the policy isolates nothing. Conversely, `{}` can isolate all pods in the namespace, a broad change that may disrupt unrelated workloads.

A namespace selector and pod selector placed together in one peer match pods with the pod labels in namespaces matching the namespace labels. For example, select the `app: web` pods from namespaces labeled `team: storefront`. A peer containing only the namespace selector allows all pods in matching namespaces. Use the narrowest selector that matches the actual architecture, and inspect namespace labels as well as pod labels before applying the policy.

`ipBlock` is appropriate for external CIDR ranges. It should not be used as a substitute for pod identity when traffic is from cluster pods, because pod addressing and network behavior can change. `except` narrows an IP block by excluding CIDRs within it. Cluster-specific routing and address translation can affect which address a plugin evaluates, so test external ranges in the actual networking implementation.

### Direction, protocols, and ports

A port entry can specify a protocol and a numeric or named port. TCP is the default protocol when omitted. Named ports are resolved against the selected pod's container port declarations. A port range uses `endPort` with a numeric starting port and a numeric end; do not assume every plugin supports every newer feature without checking its documentation. A rule with no `ports` list allows all ports for its matched peers. A rule with no `from` list for ingress or no `to` list for egress applies to all peers in that direction, which can create a much wider allowance than intended.

Ingress controls connections entering selected pods, while egress controls connections leaving them. Replies to an allowed connection are generally treated as part of that connection by the network policy model. This does not mean arbitrary new connections in the reverse direction are allowed. The practical review should distinguish a response packet from a separately initiated connection.

## How it works in practice

The API pods use `app: payments-api`. The web pods use `app: web`. Permit web pods in the same namespace to reach API TCP port 8080, while selecting only the API pods as ingress-isolated.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: payments-api-ingress
  namespace: payments
spec:
  podSelector:
    matchLabels:
      app: payments-api
  policyTypes:
    - Ingress
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: web
      ports:
        - protocol: TCP
          port: 8080
```

First inspect the namespace and pod labels. Then apply the policy and verify its stored shape. Test from an authorized web pod and from an unrelated pod using the cluster's supported diagnostic tools. Keep a note of which network plugin performs enforcement.

```bash
kubectl get namespace payments --show-labels
kubectl get pods -n payments --show-labels
kubectl apply -f payments-api-ingress.yaml
kubectl describe networkpolicy payments-api-ingress -n payments
kubectl get networkpolicy -n payments -o yaml
```

The commands confirm object state and selector inputs. They do not prove packet behavior by themselves. A real verification tests both permitted and denied paths and checks plugin support. If DNS resolution stops after adding egress isolation, add the required DNS allowance deliberately; do not broaden all egress as a quick fix. DNS endpoint labels and service routing details can vary by cluster, so inspect the actual DNS pods and namespace labels first.

| Requirement | Selector or rule choice | Operational effect |
|---|---|---|
| Isolate only API pods | `podSelector` matches `app: payments-api` | Other namespace pods are not selected |
| Permit web tier | Ingress peer has `app: web` | Matching web pods may initiate the allowed flow |
| Limit service port | TCP port 8080 | Other ports are not included by this rule |
| Isolate all namespace pods | `podSelector: {}` | Broad default deny applies to selected direction |
| Permit a labeled namespace | `namespaceSelector` | Every matching pod may be a peer unless narrowed |

:::warning Common pitfalls
- **Treating apply success as enforcement.** Check the network plugin and test packet paths. API storage alone does not filter traffic.
- **Selecting the wrong label.** Compare policy selectors with live pod labels before relying on isolation.
- **Putting selectors in separate peer items.** Separate items mean alternatives and can grant broader access. Combine namespace and pod selectors in one item when both must match.
- **Assuming a second policy denies traffic allowed by the first.** Allows are additive. Review every policy selecting the pods.
- **Forgetting the other direction.** Isolated source egress and destination ingress must both permit a pod-to-pod flow.
- **Leaving peers or ports empty by accident.** Missing peer or port constraints can allow all peers or ports for that rule.
:::

:::exam-lens Exam focus
- Identify the pods selected by a policy and determine which direction becomes isolated.
- Work out the combined effect of multiple policies, remembering that allows accumulate.
- Read peer selectors correctly, including namespace and pod selectors in one peer.
- Determine whether a connection needs both source egress and destination ingress permission.
- Recognize that enforcement depends on a supporting network plugin.
:::

## Summary

- NetworkPolicy is namespaced and selects pods by labels.
- A selected direction becomes isolated, with traffic allowed by matching rules.
- Policies add allowed traffic; they do not cancel another policy's allowance.
- Both ends' policies matter when source egress and destination ingress are isolated.
- Verify selectors, plugin support, and actual traffic in the cluster.

:::predict A NetworkPolicy selecting `api` Pods allows ingress from `web` Pods on TCP 8080. The policy is accepted, labels match, and API calls still succeed from an unrelated namespace. What competing explanation must be resolved before changing the selector?

Confirm that the cluster network plugin enforces NetworkPolicy. API acceptance and matching labels do not prove packet filtering. Identify the installed implementation and its enforcement support, then test from controlled source Pods while checking policy selection and plugin behavior.
:::
