---
id: kcsa-l-023
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.6
lang: en
title: Segmenting tenant workloads with NetworkPolicy
summary: Use namespace and Pod labels with additive NetworkPolicy rules to isolate
  tenant traffic, while verifying the network plugin enforces them.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - networking solution which supports NetworkPolicy
- url: https://kubernetes.io/docs/concepts/security/multi-tenancy/
  title: Multi-tenancy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - By default, all pods in a Kubernetes cluster are allowed to communicate with each
    other
  - starting with a default policy that denies communication between pods is recommended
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
A regional software company runs a shared Kubernetes cluster for its billing and analytics teams. A security review finds that a test Pod in analytics can connect directly to a billing database Pod, even though no Service exposes that database. The platform team needs a baseline that blocks unrequested cross-namespace traffic, then a narrow path for the billing API to reach its database.
:::

## What you need to know

### Isolation is a property of traffic direction

Kubernetes NetworkPolicy controls selected Pod network connections at IP and port level. It does not create a complete tenant boundary by itself. A Pod has separate ingress and egress isolation states. A policy that selects a Pod for ingress says nothing automatically about that Pod's outbound connections. Likewise, an egress policy does not block inbound connections. For a connection between two Pods, the destination's ingress rules and the source's egress rules can both matter.

Without a policy selecting a Pod in a given direction, Kubernetes networking allows that direction by default. Once one or more policies select a Pod for ingress, the allowed inbound set is the union of the ingress rules from all applicable policies. The same additive rule applies to egress. A second policy cannot negate an allowance from another policy. This is why a default-deny baseline is a starting point for adding explicit paths, not a firewall rule that later policies override.

Policy scope is defined by a `podSelector` within the namespace that contains the NetworkPolicy. An empty selector, `{}`, selects all Pods in that namespace. In a peer rule, `podSelector` alone refers to Pods in the policy's own namespace. A `namespaceSelector` chooses namespaces by labels. Put both selectors in the same peer entry when the intent is selected Pods inside selected namespaces. Separate list entries mean alternatives, so a separate broad namespace entry can accidentally admit every Pod in matching namespaces.

### Build a tenant boundary from layers

Namespaces are useful organizational and policy scopes, but they do not automatically prevent Pod-to-Pod traffic. NetworkPolicy can limit communication among Pods, namespaces, and IP blocks. A multi-tenant design usually starts by ensuring each namespace has controlled labels, applies ingress and egress defaults, then grants the specific service paths its workloads require. DNS is a common necessary exception. If egress isolation blocks DNS, name lookup can fail even while direct Pod IP connectivity appears correctly restricted.

NetworkPolicy is enforced by the cluster network plugin, commonly called the CNI implementation. The API server can accept and store an object even when the data plane does not enforce it. Confirm the selected plugin supports NetworkPolicy, then test both allowed and denied flows from representative Pods. Also check the platform's handling of external traffic, node traffic, load balancers, and host-network workloads. Standard policy behavior has defined limits; host-network Pod behavior is implementation dependent.

NetworkPolicy expresses layer 3 and layer 4 controls. It does not provide application identity, HTTP path matching, or encryption. A service mesh can add workload identity and layer 7 policy, and may provide mutual TLS, but it introduces additional components and operational complexity. Use the narrowest mechanism that meets the requirement, and do not assume a mesh policy substitutes for a required Kubernetes NetworkPolicy baseline.

### Selectors are part of the security model

Labels are inputs to access control when policies select them. A workload owner who can change labels may affect which policy applies. Namespace labels used to distinguish tenants therefore need controlled write permissions. Verify actual labels on namespaces and Pods, and avoid reusing a label key for unrelated meanings. A policy selecting `app: api` is only as stable as the process that assigns and governs that label.

Rules within a policy also have logical structure. Multiple peers in one `from` list are alternatives. Ports constrain the traffic allowed by a rule. An omitted port list allows all ports for the matching peer and direction. An omitted `policyTypes` field is inferred from rule sections, so an egress-only policy should explicitly set `policyTypes: ["Egress"]`; otherwise the default ingress behavior can surprise the author. A policy with only `policyTypes: ["Ingress"]` and no ingress rules isolates selected Pods from ingress.

## How it works in practice

The team labels the billing namespace and its API and database Pods using its normal deployment process. Labels should be reviewed as part of the deployment because the policies depend on them. The cluster administrator first applies a default deny for both directions in the billing namespace. A separate policy allows DNS egress, and another permits only the API Pods to connect to the database port. The examples below assume the CNI implements standard NetworkPolicy and that DNS Pods carry the `k8s-app: kube-dns` label in `kube-system`; inspect the actual cluster labels before using that selector.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: tenant-default-deny
  namespace: billing
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  - Egress
```

This selects all billing Pods and isolates them in both directions. It has no allow rules, so the intended result is no ordinary Pod ingress or egress. The baseline does not provide a complete network perimeter. The network plugin's behavior around node traffic and other special paths must be understood separately.

The team next allows DNS queries to the cluster DNS Pods on UDP and TCP port 53. DNS service labels and namespace labels are installation-specific, so the platform team verifies them with `kubectl get pods -n kube-system --show-labels` before applying this example.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-dns-egress
  namespace: billing
spec:
  podSelector: {}
  policyTypes:
  - Egress
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: kube-system
      podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
    - protocol: TCP
      port: 53
```

Because this policy and the baseline both select all billing Pods for egress, the allowed DNS path is added to the union of egress allowances. Next, the database Pods receive the label `app: billing-db`, and the API Pods carry `app: billing-api`. The API Pods are selected as the egress source. The policy's own namespace is billing, so its peer `podSelector` means only those database Pods in billing.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: billing-api-to-db
  namespace: billing
spec:
  podSelector:
    matchLabels:
      app: billing-api
  policyTypes:
  - Egress
  egress:
  - to:
    - podSelector:
        matchLabels:
          app: billing-db
    ports:
    - protocol: TCP
      port: 5432
```

The database also needs an ingress allowance because its default-deny policy isolates inbound traffic. Create a corresponding NetworkPolicy selecting `app: billing-db`, with an ingress peer selecting `app: billing-api` and TCP port 5432. Then test from a billing API Pod that the database connection works, and from an unrelated analytics Pod that it fails. Verify DNS resolution, an allowed connection, and at least one denied path. `kubectl get networkpolicy -n billing` confirms objects exist, but packet-level tests are what demonstrate enforcement.

The team applies policy through its reviewed configuration repository and observes rollout behavior. Network plugins may need time to process a new policy. The Kubernetes API does not expose a universal signal that enforcement is complete. During a rollout, a Pod can briefly see restricted or inconsistent connectivity. Applications should handle transient connection failures, and rollout checks should test the path before declaring a change complete.

### Compare controls by boundary

| Control | What it can constrain | What it does not establish |
|---|---|---|
| Namespace separation | Scopes names and many policy objects | Automatic network denial between namespaces |
| NetworkPolicy | Pod traffic by selector, IP block, and port | HTTP paths, encryption, or identity beyond labels and addresses |
| Service mesh policy | Often workload identity and layer 7 requests | Standard CNI enforcement unless separately configured |
| Node isolation | Workloads onto separate nodes or pools | Fine-grained service-to-service policy by itself |

## Case review

The change request contains a direct Pod-to-Pod path, labels for the billing API and database, and a stated CNI capability. Before adding a broad namespace rule, verify which database Pods the selector matches and whether an existing policy permits the analytics peer. Then define the intended exception from billing API to database on the documented application port and validate both that connection and a prohibited analytics connection. Confirm DNS separately if egress is isolated. The policy object is only one part of the proof: selected labels, direction, peer logic, port, and actual data-plane behavior must agree.

:::predict Evidence: the analytics Pod connects to a billing database Pod by IP. The billing namespace has an ingress default-deny policy, but the database still accepts the connection. The CNI is documented to enforce NetworkPolicy. Which explanation should be tested first?
Check whether the database Pod is selected by the ingress policy and whether another applicable policy allows the source. A default deny only isolates selected Pods in its direction, and allows from applicable policies are additive. Also verify the actual labels and source identity. The CNI support evidence makes absent enforcement less likely, but does not prove that this specific policy selects the database Pod.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-023-case-branch",
  "type": "branch",
  "title": "Tenant traffic review",
  "prompt": "A billing ingress default deny exists. Analytics still connects to a billing database Pod. CNI support is confirmed; database labels and other policies have not yet been checked.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Choose the next investigation step.",
      "choices": [
        {
          "label": "Check database labels, policy selectors, direction, and every applicable allow rule before changing the baseline.",
          "verdict": "best",
          "outcome": "Evidence-based containment",
          "explain": "The existing evidence points to selection or an additive allowance as live possibilities.",
          "next": "resolution"
        },
        {
          "label": "Add another default deny policy and assume it overrides every existing allowance.",
          "verdict": "avoid",
          "outcome": "Risk remains",
          "explain": "Applicable policies add allowed traffic; another policy cannot subtract an existing permission."
        }
      ]
    },
    "resolution": {
      "prompt": "Labels show only the billing API should reach the database on TCP 5432. DNS is separately required.",
      "choices": [
        {
          "label": "Allow all Pods in namespaces carrying the billing label to all database ports.",
          "verdict": "avoid",
          "outcome": "Risk remains",
          "explain": "That broadens both the peer population and port access beyond the evidence."
        },
        {
          "label": "Add the narrowly selected API to database TCP 5432 allowance, retain DNS\u2019s verified path, then test both approved and analytics flows.",
          "verdict": "best",
          "outcome": "Evidence-based containment",
          "explain": "The exception matches the stated application dependency and tests its boundary."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::warning Common pitfalls
- **Creating a policy without checking the CNI.** The object can exist while traffic remains unrestricted. Confirm plugin support and run connectivity tests.
- **Assuming policy order gives deny precedence.** Standard NetworkPolicy allowances combine additively. Review every policy selecting the Pod and direction.
- **Mixing selector logic accidentally.** A standalone namespace peer and a Pod peer are alternatives. Combine selectors in one peer when both conditions must match.
- **Forgetting DNS when isolating egress.** Name lookups fail unless the required DNS path is allowed. Confirm the actual DNS namespace and labels.
- **Treating a namespace as a network firewall.** Namespace boundaries alone do not block Pod traffic. Apply and test network policy explicitly.
- **Leaving selector labels writable by untrusted tenants.** Labels can influence policy membership. Restrict changes to security-relevant namespace and Pod labels.
:::

:::exam-lens Exam focus
- Distinguish ingress isolation from egress isolation and determine which endpoint policies affect a flow.
- Explain why default-deny policies are paired with narrow DNS and application allowances.
- Read a peer containing namespace and Pod selectors as an intersection, and separate peers as alternatives.
- Recognize that applicable NetworkPolicy rules are additive and that a compatible CNI is required for enforcement.
- Compare network-layer policy with namespace organization and service-mesh controls.
:::

## Summary

- NetworkPolicy applies to selected Pods and controls ingress or egress independently.
- Traffic begins allowed in a direction until a policy selects the Pod in that direction.
- Applicable allow rules combine additively, so review the whole policy set.
- Namespace and Pod selectors depend on accurate, governed labels.
- The network plugin must enforce policies, and operational connectivity tests confirm the result.
- A default-deny baseline needs explicit exceptions for required traffic such as DNS.
