---
id: kcsa-l-015
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.9
lang: en
title: Restricting pod traffic with network policy
summary: Use network policy to constrain pod communication and verify that the cluster
  network enforces the intended rules.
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
  - NetworkPolicy is generally also implemented by the pod network implementation
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Default network policies within each namespace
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
A regional online retailer finds that a compromised reporting pod can connect to application and database pods across several namespaces. The platform team needs to limit routine east-west traffic while preserving the web-to-api and api-to-database paths. They also need a safe rollout that will reveal unsupported enforcement or missing DNS access before a production outage.
:::

## What you need to know

### The Kubernetes networking model

Kubernetes gives each Pod a network identity and expects Pods to communicate across nodes without manual port mapping. Kubernetes defines networking APIs, but a network implementation supplies much of the packet handling. On Linux, container runtimes commonly use the Container Networking Interface, or CNI, to connect Pods to that implementation. The implementation may also provide service proxying and NetworkPolicy enforcement. These responsibilities can be combined in one product or split across components.

The API server can accept a NetworkPolicy object even when the network implementation does not enforce it. A successful `kubectl apply` confirms API acceptance, not packet filtering. Identify the implementation, confirm policy support, and test permitted and denied connections before relying on the policy.

### Isolation and additive allow rules

NetworkPolicy selects destination Pods for ingress controls, source Pods for egress controls, or both. Each direction is independent. A Pod is non-isolated for ingress by default, so traffic to it is allowed unless a policy selects it for ingress isolation. Egress starts with the same default. Once a matching policy isolates a direction, only traffic allowed by matching rules in that direction is permitted. Responses to an allowed connection are implicitly allowed.

Policies add permissions together. If two policies select a Pod for ingress, the allowed traffic is the union of their ingress rules. A restrictive policy does not cancel a broad allow rule. A Pod-to-Pod connection must pass the source's egress policy when isolated and the destination's ingress policy when isolated. Debug both ends.

Selectors have precise scope. A `podSelector` by itself in a peer rule selects Pods in the policy's namespace. A `namespaceSelector` selects namespaces. Both selectors in one peer entry mean Pods with the requested labels inside matching namespaces. Separate list entries mean alternatives. Control who can change labels used as security boundaries.

### Scope and limits

The built-in API primarily controls layer 3 and layer 4 traffic. It can express peers using Pod labels, namespace labels, or IP ranges, and rules can constrain ports and protocols. It does not identify a service by DNS name, inspect HTTP paths, enforce TLS, or provide a portable rule that forces traffic through a gateway. Use an ingress controller, service mesh, firewall, or another layer-specific control where those features are required. The exact options depend on the cluster network implementation.

An `ipBlock` is generally intended for external IP ranges because Pod addresses change. Service or load-balancer address rewriting can affect policy evaluation, so test the actual path. Treatment of host-networked Pods is implementation-dependent. NetworkPolicy does not replace protection for nodes, the API server, or cloud metadata endpoints.

### Designing a least-privilege baseline

A default-deny policy selects all Pods in one namespace and isolates ingress, egress, or both without an allow rule. It does not automatically cover future namespaces. Apply and monitor the baseline for each relevant namespace. Inventory required flows such as DNS, telemetry, external APIs, and health checks, then validate narrow exceptions in a test namespace.

Default-deny egress commonly surprises operators because it blocks DNS queries unless DNS is explicitly allowed. A namespace may also depend on an external identity provider or package endpoint that was not in the original application diagram. Record the destination, protocol, port, owner, and business reason for each exception. Revisit exceptions when services move or labels change. Broad CIDRs are easy to write but often recreate the reachability the baseline was meant to remove.

| Control | What it decides | What it does not establish |
|---|---|---|
| NetworkPolicy | Which selected Pods may exchange supported IP and port traffic | Application identity, URL path, or encryption by itself |
| Service | A stable virtual address and backend selection | A traffic authorization boundary |
| Ingress or Gateway controller | How external requests reach cluster services | General Pod-to-Pod segmentation |
| Service mesh | Depending on implementation, service identity and encrypted service traffic | Node protection or universal enforcement of every packet |

## How it works in practice

The retailer labels the `store` namespace as a production application space and the `web`, `api`, and `db` Pods by role. First, the platform team checks that its CNI implementation supports NetworkPolicy and that policy enforcement is enabled in the installed configuration. They apply a deny baseline to a staging namespace, then test name resolution and each required application path. They do not infer packet behavior from API object status alone.

The following baseline isolates both directions for every Pod in the namespace:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny
  namespace: store
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
```

An ingress rule on the API Pods can admit the web Pods on the application port. In this example the namespace selector and Pod selector are in one peer entry, so both label conditions must match. The port shown is an application-specific example and must match the service configuration.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: web-to-api
  namespace: store
spec:
  podSelector:
    matchLabels:
      role: api
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: store
          podSelector:
            matchLabels:
              role: web
      ports:
        - protocol: TCP
          port: 8080
```

Apply the files through the normal reviewed change path, then inspect the stored resources:

```sh
kubectl apply --dry-run=server -f default-deny.yaml
kubectl apply --dry-run=server -f web-to-api.yaml
kubectl apply -f default-deny.yaml
kubectl apply -f web-to-api.yaml
kubectl -n store get networkpolicy
kubectl -n store describe networkpolicy web-to-api
```

Server-side dry run checks API validation without creating the policy. It does not validate network behavior. After application, run a connection test from a web Pod to the API service and a negative test from a reporting Pod. Confirm the test reaches the intended backend and that the denied path fails. Use the network plugin's supported observability tools to investigate drops. Avoid using a failed request alone as proof of policy enforcement, since an application crash, DNS issue, or routing failure can produce the same symptom.

For default-deny egress, add DNS access using the actual DNS Pod labels and service port for the cluster. Those details are deployment-specific. Also check whether the plugin evaluates traffic before or after service address translation. A policy based on an external CIDR may behave differently along a load-balanced path. Test from the workload namespace, capture the outcome, and keep a rollback policy ready for the change window.

## Worked incident: evidence before change

A product team reports that its checkout Pod cannot call the inventory Service after a default-deny policy was introduced. The checkout Pod is Ready, DNS returns the Service name, and the inventory Service has ready endpoints. A request from a permitted operations Pod succeeds, while the checkout request times out. The team first checks whether the policy selects the checkout Pod and whether an egress rule permits the destination and required port. It separately checks whether the inventory side permits ingress from the checkout labels. This avoids treating DNS success as proof of allowed data traffic. A second ticket says an unrelated namespace can still reach a public endpoint. The administrator verifies the selector labels and policy enforcement support in the network plugin before changing rules. Evidence shows that the default-deny policy selects checkout, but no egress allow rule covers inventory; the inventory ingress policy does permit checkout. The other namespace has a differently labeled Pod not selected by the intended restriction. The resolution adds a narrowly scoped egress allowance for the inventory destination and corrects the selector after validating the namespace labels. Tests include the intended checkout-to-inventory flow and a blocked unrelated destination. The team does not add a broad all-ports rule or assume that a NetworkPolicy object alone proves enforcement. It records both source and destination selectors, protocol and port, plugin behavior, and test results. This turns two superficially similar reachability complaints into separate policy-selection and missing-egress findings.

:::predict Checkout resolves inventory and the Service has ready endpoints. Inventory ingress allows checkout, but checkout's selected default-deny policy has no egress allowance for inventory. Which policy change restores only the required flow?
Add an egress rule selecting checkout and allowing the inventory destination on the documented application port, then test that flow and a denied unrelated destination. DNS and ready endpoints already work; a broad allow rule would exceed the evidence.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-015-case-branch",
  "type": "branch",
  "title": "Diagnose a denied service flow",
  "prompt": "Checkout resolves the inventory Service and ready endpoints exist. The inventory ingress policy allows checkout. A default-deny policy selects checkout, but its egress rules do not allow inventory. A separate unrelated namespace has a label that does not match the intended selector. Choose the first correction.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Checkout resolves the inventory Service and ready endpoints exist. The inventory ingress policy allows checkout. A default-deny policy selects checkout, but its egress rules do not allow inventory. A separate unrelated namespace has a label that does not match the intended selector. Choose the first correction.",
      "choices": [
        {
          "label": "Add a narrowly scoped checkout egress allowance for inventory on the application port, then test allowed and denied flows.",
          "verdict": "best",
          "outcome": "Evidence-based first decision",
          "explain": "The missing egress rule explains the timeout while ingress and endpoints are already confirmed.",
          "next": "validate"
        },
        {
          "label": "Allow all egress from every namespace so DNS and application traffic cannot be blocked.",
          "verdict": "avoid",
          "outcome": "Unsafe broad response",
          "explain": "The evidence identifies one missing destination rule. A cluster-wide allowance removes unrelated boundaries."
        }
      ]
    },
    "validate": {
      "prompt": "The intended flow succeeds, but the unrelated namespace remains outside the policy selector. What follows?",
      "choices": [
        {
          "label": "Correct and verify the selector labels against the intended workload, then test that workload and a nonselected workload.",
          "verdict": "best",
          "outcome": "Evidence-based resolution",
          "explain": "The separate evidence is a selector mismatch, not a port or endpoint issue. Confirm actual labels before changing policy scope."
        },
        {
          "label": "Add another inventory ingress rule because all policy failures are caused by destination ingress.",
          "verdict": "avoid",
          "outcome": "Unsupported response",
          "explain": "Inventory ingress already allows checkout. The unrelated Pod is not selected by the intended restriction."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::warning Common pitfalls
- **Assuming the API object enforces itself.** Confirm NetworkPolicy support and test actual packet outcomes with the installed network implementation.
- **Writing a deny policy to cancel a broad allow.** Matching NetworkPolicies combine allowed traffic additively. Remove or narrow the broad permission.
- **Isolating egress without preserving DNS.** Add a narrowly scoped DNS rule and validate name resolution before promoting the baseline.
- **Confusing selector logic.** Put namespace and Pod selectors in one peer entry when both must match. Separate list entries represent alternatives.
- **Treating a Service as an authorization control.** A stable Service address helps discovery and load balancing. It does not replace policy.
- **Trusting a wide IP block indefinitely.** Prefer stable labels for in-cluster workloads and review external ranges as dependencies change.
:::

:::exam-lens Exam focus
- Identify which component implements NetworkPolicy enforcement in a cluster.
- Determine when a Pod is isolated for ingress or egress and how multiple policies combine.
- Read peer selectors accurately, including namespace and Pod selector scope.
- Recognize the effects of default-deny egress on DNS and other dependencies.
- Distinguish layer 3 and layer 4 policy from TLS, HTTP, service identity, and node security controls.
:::

## Summary

- Kubernetes defines the NetworkPolicy API, while the network implementation enforces it.
- Ingress and egress isolation are separate, and allowed rules combine additively.
- A connection can depend on both source egress and destination ingress policy.
- Default-deny egress can block DNS unless a suitable rule is added.
- NetworkPolicy has limits; use appropriate controls for TLS, application identity, and layer 7 decisions.
- Verify behavior with representative permitted and denied traffic tests.
