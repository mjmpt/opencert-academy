---
id: ica-l-023
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-1
lang: en
title: AuthorizationPolicy as a workload access boundary
summary: Use AuthorizationPolicy to define which principals may reach which workload
  operations, then validate the effective policy before expanding its scope.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/security/authorization-policy/
  title: Authorization Policy Reference (Istio)
  checked: '2026-12-13'
  expect:
  - AuthorizationPolicy
- url: https://istio.io/latest/docs/tasks/security/authorization/authz-http/
  title: Authorization for HTTP traffic (Istio)
  checked: '2026-12-13'
  expect:
  - AuthorizationPolicy
  - principals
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
A regional payments company has moved its checkout API behind an Istio ingress gateway. A security review finds that any authenticated service account in the cluster can call the administrative refund endpoint. The team needs a workload scoped rule that permits the billing identity to read and update refunds while preserving a narrow path for the health probe.
:::

## What you need to know

### Authentication and authorization answer different questions

Authentication establishes properties of a request, such as a workload identity established by mutual TLS or claims carried by a validated JSON Web Token. Authorization evaluates those properties against a policy and decides whether a particular action may reach a selected workload. A policy cannot create an identity that the request does not have. If a rule refers to a principal that the data plane cannot establish, matching will fail and access will be denied where an allow policy governs the workload.

Istio expresses workload access control with the `AuthorizationPolicy` resource. Its selector identifies workloads in the policy's namespace by pod labels. A policy with a selector is therefore sensitive to both namespace placement and label accuracy. A namespace scoped policy without a selector applies to workloads in that namespace. A mesh wide policy is placed in the root namespace and has no workload selector. Start narrow: a misplaced broad policy can affect many services, while an overly narrow selector may leave intended workloads outside the rule.

### Actions and policy evaluation

The supported actions include `ALLOW`, `DENY`, `AUDIT`, and `CUSTOM`. `ALLOW` policies define permitted requests when allow policies exist for the workload. If at least one allow policy applies, a request must match an allow rule. If none matches, it is denied. `DENY` policies reject matching requests, and a matching deny takes precedence over an allow. `AUDIT` marks matching requests for auditing where the proxy and audit provider support it; it does not itself grant or reject access. `CUSTOM` delegates a decision to an external authorization provider configured in the mesh.

When a workload has no applicable allow or deny policy, Istio's default is to allow traffic. Introducing the first `ALLOW` policy changes that workload's posture: requests not covered by an allow rule are rejected. This is a frequent rollout hazard. Inventory callers, health checks, telemetry paths, and gateway traffic before applying a restrictive rule. A policy that looks like an extra permission may instead activate default deny for every unmatched request to the selected workload.

### Match fields and request attributes

Rules can match source attributes, request operation attributes, and conditions. Source fields include principals and namespaces. Operation fields include HTTP methods, paths, and hosts where those attributes are available. Conditions can compare additional request properties such as JWT claims. An absent attribute does not magically match a value. For example, HTTP method and path matching requires the request to be understood as HTTP by the proxy. For opaque TCP traffic, HTTP attributes do not exist, so design policy using attributes available for that protocol.

A rule is a combination of `from`, `to`, and `when` constraints. Constraints within the same list are generally alternatives, while the sections in one rule combine. Multiple rules in a policy are alternatives. Be precise when editing lists: adding a second `from` item may broaden who can access a resource rather than require both identities. Use separate rules when the desired permissions are separate alternatives, and combine source and operation constraints in the same rule when both must be satisfied.

The `action` affects how empty or omitted rule content behaves, so avoid relying on implicit intent. Explicitly state the action and use a deliberate selector. Namespace and label scoping are part of the security decision, not just organizational metadata.

### Denials and troubleshooting

Authorization denials are visible at the proxy, not necessarily as an application log entry. A client may see HTTP 403 while the application never receives the request. Check which workload labels the policy selects, confirm the request protocol, and inspect proxy configuration and logs. `istioctl analyze` can detect some configuration problems, but a syntactically valid policy can still express the wrong business rule. Test both a permitted request and a request that must be rejected.

Use a staged rollout. First apply an audit-oriented rule where appropriate, inspect observed callers, then introduce the narrow allow policy in a controlled environment. Include a rollback command and a list of expected identities in the change record. Treat wildcard principals, broad paths, and namespace-wide policies as high-impact changes that need explicit review.

## How it works in practice

The billing team labels its API pods `app: checkout` in namespace `payments`. A service account named `billing-api` in namespace `ledger` calls the refund endpoint. The policy below permits only that principal to use GET or PATCH under `/v1/refunds`. It separately permits the kubelet health request only if the probe actually reaches the selected workload through the matching HTTP path. In a real cluster, confirm the probe's source and path before retaining that rule.

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: checkout-refunds
  namespace: payments
spec:
  selector:
    matchLabels:
      app: checkout
  action: ALLOW
  rules:
  - from:
    - source:
        principals:
        - cluster.local/ns/ledger/sa/billing-api
    to:
    - operation:
        methods: [GET, PATCH]
        paths: ["/v1/refunds", "/v1/refunds/*"]
```

The operator applies the manifest in a test namespace first, then checks the target labels and policy:

```sh
kubectl apply -f checkout-refunds.yaml
kubectl get authorizationpolicy -n payments
istioctl analyze -n payments
kubectl logs deploy/checkout -n payments
```

A successful `apply` only confirms that Kubernetes accepted the object. It does not show that the intended pods were selected or that callers were correctly identified. Use a test client that runs as the billing service account. Verify a permitted GET and PATCH, then try the same path from an unrelated principal and verify denial. Also test a different path and method. Record response status and relevant proxy logs. If a legitimate caller is denied, compare its actual principal string, namespace, service account, HTTP method, and path with the rule rather than broadening the selector immediately.

For an emergency rollback, remove or revert the policy through the same deployment process. Because adding an allow policy can deny unmatched traffic, rollback planning is part of the change. Avoid temporary cluster-wide allow rules as a shortcut. They can conceal a bad match and expose unrelated workloads.

### Policy scope comparison

| Scope | Selection | Typical use | Main risk |
|---|---|---|---|
| Workload policy | Labels in one namespace | Protect one service | Label mismatch leaves the intended service unprotected |
| Namespace policy | All workloads in its namespace | Shared baseline | Unplanned services may inherit the rule |
| Root namespace policy | Mesh wide when selector is absent | Organization wide guardrails | A mistake affects many teams |

```oca-lab
{
  "id": "ica-l-023-authz-scope-branch",
  "type": "branch",
  "title": "Verify checkout policy scope",
  "prompt": "Use the policy and proxy evidence to resolve the denial without expanding permissions.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "An active ALLOW grants only billing GET. A second ALLOW for billing PATCH selects app=checkout, but live pods use app=checkout-api. PATCH returns 403. What should change?",
      "choices": [
        {
          "label": "Inspect namespace, live labels, and selected workloads, then correct the selector in the reviewed policy and test allowed and denied callers.",
          "verdict": "best",
          "outcome": "The policy is scoped to the intended pods.",
          "explain": "A label mismatch explains why the rule does not govern the target. A narrow selector correction preserves the access boundary.",
          "next": "verify"
        },
        {
          "label": "Add an allow rule for every principal in the payments namespace so the billing request succeeds.",
          "verdict": "avoid",
          "outcome": "Unrelated callers may gain access.",
          "explain": "The billing identity already matches. A broad grant bypasses the intended caller restriction while leaving the selector error in place."
        }
      ]
    },
    "verify": {
      "prompt": "The corrected policy selects the checkout pods. What evidence should close the change?",
      "choices": [
        {
          "label": "Test billing GET and PATCH, then test an unrelated principal and confirm it is denied. Record the selected pod labels and policy revision.",
          "verdict": "best",
          "outcome": "Allowed and prohibited paths are both verified.",
          "explain": "Positive and negative requests establish that the policy grants the intended operation without silently widening access."
        },
        {
          "label": "Treat the successful billing PATCH as sufficient evidence and skip the negative test.",
          "verdict": "avoid",
          "outcome": "An unintended grant could go unnoticed.",
          "explain": "A successful PATCH only tests billing. Repeat it with an unrelated identity and confirm rejection."
        }
      ]
    }
  },
  "trademark": "Istio is a trademark of the Linux Foundation. OpenCert Academy is not affiliated with or endorsed by the Linux Foundation."
}
```

:::warning Common pitfalls
- **Assuming policy creates identity.** Configure mTLS or JWT validation separately, then match the resulting identity.
- **Adding an ALLOW rule without inventory.** Unmatched requests become denied for workloads governed by allow policies.
- **Using HTTP fields for opaque TCP.** Select attributes that exist for the protocol the proxy observes.
- **Confusing alternatives with conjunctions.** Multiple rules grant alternatives; combine required constraints in one rule.
- **Trusting a successful apply.** Exercise both positive and negative requests against the selected workload.
:::

:::exam-lens Exam focus
- Select `AuthorizationPolicy` when a task asks to permit or deny workload requests.
- Distinguish workload, namespace, and mesh scope.
- Predict the effect of introducing the first `ALLOW` policy.
- Match principals and operations using attributes available to the proxy.
:::

:::predict In payments, one active ALLOW grants only billing GET. Another grants GET and PATCH /v1/refunds to cluster.local/ns/ledger/sa/billing-api but selects app=checkout. Live pods use app=checkout-api. Logs confirm this principal and path. GET succeeds and PATCH returns 403. Which policy boundary explains the difference?
The selector mismatch is the leading cause. The logged principal and request operation match the intended rule, but the policy selects no checkout pods because the deployed label is app=checkout-api. Confirm the live pod labels and policy namespace, then correct the selector through the reviewed change and test both allowed and denied principals. Do not add a namespace-wide allow rule. The 403 could otherwise suggest an identity mismatch, but the exact principal and operation evidence makes scope the distinguishing fact.
:::

## Summary

- AuthorizationPolicy evaluates request attributes against access rules.
- Authentication supplies identity; authorization decides what that identity may do.
- A selector scopes a policy by workload labels in its namespace.
- With applicable allow policies, unmatched requests are denied.
- Test permitted and rejected traffic before widening a policy.
