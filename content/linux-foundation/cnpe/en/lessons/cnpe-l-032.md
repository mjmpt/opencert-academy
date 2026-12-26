---
id: cnpe-l-032
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-5.1
lang: en
title: Authorize service identities and constrain east-west traffic
summary: Combine authenticated workload identities, narrow authorization rules, and network reachability controls
  for service calls.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/security/authorization/authz-http/
  title: Authorization
  checked: '2026-12-13'
  expect:
  - Authorization
  - Authorization
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/network-policy-v1/
  title: NetworkPolicy API reference (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Traffic is allowed to a pod if there are no NetworkPolicies selecting the pod
  - traffic matches at least one ingress rule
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
A healthcare platform has separate `orders`, `billing`, and `reports` services. The reports service should read billing summaries, but it must not call billing write endpoints. A recent network rule reduced exposure, yet the security review still asks how the platform identifies callers and limits access to specific operations.
:::

## What you need to know

### Identity is a policy input

A service name or IP address is not a durable identity. Pod addresses change as workloads restart or scale, and multiple services may share a node or network. A service mesh can authenticate a workload through mTLS and expose its principal to policy evaluation. In Istio, an authorization rule can match a source principal and an operation such as an HTTP method. This allows the platform to express that the `reports` workload may make a `GET` request to a billing workload while a different caller remains denied.

The identity is meaningful only if the certificate is trusted and the request arrives through the expected authentication path. Istio authorization fields such as `principals` depend on mTLS. If a workload accepts plaintext, a request may lack the authenticated peer identity required by the rule. Use strict peer authentication for workloads whose authorization depends on verified principals. During a migration, validate the actual principal string produced by the service account, namespace, and trust domain rather than guessing it from a deployment name.

### Authorization policy behavior

Istio authorization policies select workloads and define actions and rules. A policy without a selector in a namespace applies to all workloads there. A selector narrows the target set. An `ALLOW` policy permits matching requests; when a workload has applicable ALLOW policies, a request that matches none is denied. A matching `DENY` policy denies access. Keep policy selectors and names specific, because a broad policy can affect gateway or application workloads in the same namespace.

A rule can constrain the source, destination operation, or both. For HTTP traffic, a team may narrow by method and path. For example, requiring source principal and `GET` limits who can read. A method-only rule with no source restriction allows every source that can reach the workload to use that method. This distinction matters in review: a rule that looks specific because it names the operation may still be open to every caller.

### Network reachability is separate

Kubernetes NetworkPolicy selects pods and constrains ingress or egress network flows. A pod becomes ingress-isolated when a policy selects it for ingress, and egress-isolated when selected for egress. With no selecting policy, traffic is ordinarily allowed subject to the cluster's other networking behavior. Once isolated, the pod can communicate only when traffic matches the applicable rules. Policies are additive: traffic matching at least one applicable rule is allowed. The cluster network plugin must implement NetworkPolicy for the rules to have effect.

NetworkPolicy operates at the network layer. It does not evaluate an HTTP path or establish an mTLS principal. It is useful for reducing which pods and ports can exchange packets, while mesh authorization makes identity and operation decisions. These controls can complement each other. A narrow network rule reduces reachable destinations; a mesh rule limits authenticated callers and methods. Validate the combined result because a packet can be permitted by the network policy and still denied by mesh authorization, or blocked before it reaches the proxy.

### Compare policy boundaries

| Question | Appropriate control | Example decision |
|---|---|---|
| Must the peer present a trusted workload certificate? | Istio PeerAuthentication | Require strict mTLS on billing |
| Which service account may issue a request? | Istio AuthorizationPolicy | Allow reports principal to billing |
| Which HTTP operation is allowed? | Istio AuthorizationPolicy | Permit GET on a summary route |
| Which pods and ports can exchange network traffic? | Kubernetes NetworkPolicy | Permit reports pods to billing pods on the service port |

## How it works in practice

The billing service is deployed with Istio sidecars, and the platform confirms the caller identity from its service account. It first requires mTLS for billing:

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: billing-strict
  namespace: finance
spec:
  selector:
    matchLabels:
      app: billing
  mtls:
    mode: STRICT
```

Then it grants only the reports workload access to billing reads. The principal must match the trust domain, namespace, and service account used by the running caller:

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: billing-summary-reader
  namespace: finance
spec:
  selector:
    matchLabels:
      app: billing
  action: ALLOW
  rules:
  - from:
    - source:
        principals: ["cluster.local/ns/finance/sa/reports"]
    to:
    - operation:
        methods: ["GET"]
        paths: ["/api/summary"]
```

The team tests a GET request from `reports`, a POST from `reports`, and a GET from an unrelated workload. Only the first should pass. It checks the proxy's authorization logs to distinguish an identity mismatch from an application-level 404. If the service uses gRPC or raw TCP, HTTP method and path matching may not apply in the same way, so the policy must use fields supported for that protocol.

A network policy can further reduce which pods reach billing. The following example permits ingress from pods labeled `app: reports` in the `finance` namespace to the billing pods on TCP port 8443:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: billing-from-reports
  namespace: finance
spec:
  podSelector:
    matchLabels:
      app: billing
  policyTypes:
  - Ingress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: reports
    ports:
    - protocol: TCP
      port: 8443
```

Here the peer namespace is implicit because `namespaceSelector` is absent, so the pod selector matches in the same namespace. The administrator checks the Service and pod port mapping before using 8443. The network policy does not prove that the request is encrypted, and the Istio policy does not replace network segmentation. Both layers must match the intended design. The team also verifies that the installed network plugin enforces NetworkPolicy and that DNS, health checks, and required control-plane traffic remain available.

For incident response, inspect the path in layers. First confirm DNS resolution and pod reachability. Next inspect network policy selection and plugin enforcement. Then check whether TLS negotiation succeeds and the expected peer identity appears. Finally inspect authorization decisions and application logs. This order prevents a blocked packet from being mistaken for a bad permission rule. Record the source workload, destination workload, protocol, port, method, and policy revision in the ticket.

### Diagnostic follow-up

A `GET /api/summary` from reports times out. The destination proxy records no authorization denial, while billing Pods are ingress-isolated. A developer proposes removing the mesh policy because the route is unreachable. The evidence points to the network boundary first: inspect selected billing Pods, namespace selectors, port mapping, and CNI enforcement. If the packet reaches the proxy after a narrow network correction but is denied, compare authenticated source principal, method, and path against the AuthorizationPolicy. Keep the two findings separate. A network allow makes a path reachable; it does not permit the operation. An authorization allow cannot repair a packet dropped before the proxy.

:::predict Billing has no proxy authorization decision for a reports GET, and selected destination Pods are ingress-isolated. What evidence should be checked first, and what follows if the request later reaches the proxy but is denied?
Inspect NetworkPolicy selection, matching ingress rules, port mapping, and CNI enforcement first. If the proxy then records a denial, compare authenticated principal, method, and path with AuthorizationPolicy. Reachability and identity authorization are independent decisions.
:::

```oca-lab
{
  "id": "cnpe-l-032-first",
  "type": "branch",
  "title": "Trace the billing request across policy layers",
  "prompt": "Follow evidence from network reachability to authenticated operation authorization.",
  "trademark": "Illustrative Kubernetes platform administration exercise based on public project documentation. OpenCert Academy is independent of the projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A reports GET times out. Billing Pods are ingress-isolated, and no authorization decision appears in proxy logs. What comes first?",
      "choices": [
        {
          "label": "Inspect selected Pods, NetworkPolicy ingress rules, port mapping, and CNI enforcement.",
          "verdict": "best",
          "outcome": "The check targets the evidenced network boundary.",
          "explain": "No proxy decision suggests the request may not have reached mesh authorization.",
          "next": "second"
        },
        {
          "label": "Remove every AuthorizationPolicy in finance.",
          "verdict": "avoid",
          "outcome": "Operation controls are removed without fixing reachability.",
          "explain": "Preserve authorization rules while tracing the path."
        },
        {
          "label": "Allow all ingress ports from every namespace.",
          "verdict": "avoid",
          "outcome": "Exposure expands beyond the reports path.",
          "explain": "Use only the source and port supported by the design."
        }
      ]
    },
    "second": {
      "prompt": "The narrow network path now reaches the billing proxy, which denies the request. What evidence comes next?",
      "choices": [
        {
          "label": "Compare authenticated reports principal, GET method, path, selector, and applicable ALLOW rules.",
          "verdict": "best",
          "outcome": "The review follows request identity and operation against target policy.",
          "explain": "Correct only the evidenced mismatch, then test intended GET and a denied case."
        },
        {
          "label": "Make the service public to avoid mesh authorization.",
          "verdict": "avoid",
          "outcome": "The workaround bypasses intended controls.",
          "explain": "Keep the service private and diagnose the policy decision."
        },
        {
          "label": "Assume the billing application is down.",
          "verdict": "avoid",
          "outcome": "Authorization denial is not an application health result.",
          "explain": "Use proxy evidence to distinguish policy from application failure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using IP addresses as caller identity.** Pod addresses are not stable identities. Match a verified workload principal.
- **Writing an operation-only ALLOW rule.** Without a source condition, any reachable source may match it. Add the intended principal.
- **Expecting NetworkPolicy to restrict URL paths.** It filters network flows, not HTTP routes. Use an application-aware policy for methods and paths.
- **Assuming policy enforcement without checking the CNI.** A NetworkPolicy object has no effect if the network implementation does not enforce it.
- **Forgetting additive rules.** Another matching NetworkPolicy can permit traffic. Review all policies selecting the pod.
- **Testing only the happy path.** Exercise wrong identity, wrong method, and blocked network cases to find which layer makes each decision.
:::

:::exam-lens Exam focus
- Select mTLS when a policy needs authenticated service identity.
- Restrict a workload by principal and operation rather than by network location alone.
- Explain why NetworkPolicy cannot replace service identity authorization.
- Diagnose the difference between a network block, TLS failure, authorization denial, and application error.
:::

## Summary

- Workload identities are more stable policy inputs than pod IP addresses.
- mTLS authenticates peers; authorization policies decide whether a caller may perform an operation.
- NetworkPolicy constrains pod-level ingress and egress when the network plugin enforces it.
- Applicable NetworkPolicy rules are additive, so review every policy selecting a workload.
- Test expected access and deliberate denials across each control layer.
