---
id: cca-l-006
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-1
lang: en
title: Roll out policy intent without losing required traffic
summary: Evaluate policy scope and direction before enforcing a workload access boundary.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/policy/intro/
  title: Policy Enforcement Modes (Cilium)
  checked: '2026-12-13'
  expect:
  - This state is per-direction and can be adjusted on a per-policy basis
  - When an endpoint is selected by a network policy, it transitions to a default-deny state
- url: https://docs.cilium.io/en/stable/security/policy/
  title: Overview of Network Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - Overview of Network Policy
  - Overview of Network Policy
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Network policies do not conflict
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

A software company is tightening access to its `payments` service after an internal review. The proposed policy should admit requests from the checkout workload, permit the service to query a named database tier, and preserve the cluster’s required name resolution. The change window is short, so the operator needs a reliable way to predict scope and test both directions.

## What you need to know

### Policy intent is a flow description

Translate the ticket into flows before writing YAML. For each flow, identify the source workload, destination workload, direction at the selected endpoint, protocol, and port. “Checkout can use payments” is incomplete until the team identifies which endpoint receives traffic and which transport port is required. “Payments can reach the database” is a different flow and requires an egress rule on the payments pods, or an ingress rule at the database, depending on the intended enforcement boundary.

This flow table also exposes dependencies such as DNS and health checks. Name resolution is usually a separate flow from the application request. If egress becomes restricted, a workload may resolve nothing even though its intended application port is allowed. Check the actual DNS architecture and whether policy permits the resolver over the required transport. Do not copy a generic DNS exception without confirming the cluster’s resolver labels and paths.

### Enforcement changes can be directional

Cilium’s default mode begins with unrestricted endpoint access until policy selects an endpoint. A selected ingress section enables default-deny ingress; a selected egress section enables default-deny egress. This is per endpoint and direction. Therefore, a policy that defines ingress to `payments` may block unexpected inbound sources while leaving its egress open. A separate egress policy can then restrict database and DNS access, but it can also interrupt telemetry or other dependencies.

Policy enforcement mode affects the whole interpretation. In `always`, enforcement is enabled on endpoints even if specific rules do not select them. In `never`, enforcement is disabled even if rules select endpoints. Review the agent configuration and the policy resource together. A manifest alone cannot establish that the expected enforcement behavior is active.

A policy can also be constructed to observe or intercept selected traffic without enabling default deny in certain cases through `enableDefaultDeny`. The Cilium documentation warns that this setting does not exempt Layer 7 policy behavior. Avoid using it as a blanket assumption that a policy cannot block traffic. For an ordinary allow-list rollout, make the direction and expected default-deny transition explicit in the change plan.

### Rule combination and scope

Treat policies as a set of allow permissions. Matching allows combine as a union, so one narrow policy does not cancel an older broad rule. Cilium’s policy overview states that if rules overlap, matching traffic allowed by either rule remains allowed. To narrow access, inspect and revise the broad rule that grants excess access; adding another restrictive-looking rule does not subtract its permission.

Scope is equally important. A namespaced CiliumNetworkPolicy is associated with a namespace, while CiliumClusterwideNetworkPolicy can apply across namespaces. A cluster-wide object should be reserved for a truly cluster-wide requirement and reviewed for system endpoints. For application segmentation, start with the narrowest namespace and endpoint selector that matches the service. Selector labels must be stable and controlled. A label that developers can freely add can accidentally expand an access boundary.

| Review question | Evidence to inspect | Why it matters |
|---|---|---|
| Which pods are selected? | Namespace and workload labels | A mismatch can leave the service open or select unrelated pods |
| Which direction is isolated? | Presence of ingress and egress sections | The first policy changes enforcement per direction |
| Which flows remain allowed? | All matching policy rules | Permissions combine instead of subtracting |
| Which dependencies exist? | DNS, probes, telemetry, database calls | Egress restriction can break non-user traffic |
| Is enforcement active? | Cilium agent mode and endpoint state | `never` disables enforcement despite policy objects |

## How it works in practice

The operator turns the ticket into a flow inventory before producing policy:

| Source | Destination | Direction to model | Protocol and port |
|---|---|---|---|
| Checkout pods | Payments pods | Payments ingress | TCP 9443, confirmed by service owner |
| Payments pods | Database pods | Payments egress | TCP 5432, confirmed by database owner |
| Payments pods | Cluster DNS endpoints | Payments egress | UDP and TCP 53, confirm resolver behavior |

They inspect labels and existing rules, then stage two directional permissions on the payments endpoints. This example uses illustrative labels; replace them with verified cluster labels. The policy below is not a complete production policy until every required flow has been inventoried.

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: payments-workload-flows
  namespace: commerce
spec:
  endpointSelector:
    matchLabels:
      app: payments
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: checkout
            io.kubernetes.pod.namespace: commerce
      toPorts:
        - ports:
            - port: "9443"
              protocol: TCP
  egress:
    - toEndpoints:
        - matchLabels:
            app: ledger-db
            io.kubernetes.pod.namespace: data
      toPorts:
        - ports:
            - port: "5432"
              protocol: TCP
```

Because this policy selects payments endpoints and defines both directions, those endpoints become default deny for ingress and egress in default mode. Checkout to payments and payments to the database are permitted as written. DNS is not included in this snippet. If payments must perform name resolution, add a verified DNS allowance or use the organization’s approved resolver pattern. Similarly, a rule permitting database access does not permit the database to initiate new connections to payments.

Before applying, inspect the agent policy mode and check for other policies selecting these endpoints. Then compare the actual source labels in Cilium with the selectors. Apply first in a representative test namespace or a controlled canary, and run application-level requests from checkout, a denied peer, and payments to each required dependency. Observe DNS separately from the TCP database and API flows. A successful connection from a node shell does not prove a pod identity matches the selector.

Use Cilium verdict observations to separate policy drops from service routing problems. If checkout fails, verify that the destination pods are selected and that the ingress peer selector matches the observed source. If database access fails, verify the payments egress selector, destination labels, port, and any competing infrastructure constraint. If the application reports name lookup failure, inspect resolver traffic independently. Change one policy dimension at a time and preserve rollback instructions that restore the prior known-good policy set.

For broader policy reviews, record the expected allowed and denied flows in the change request. The test matrix should include both positive and negative checks. Positive checks prove intended access remains. Negative checks prove a newly scoped boundary is active. Neither is sufficient alone: a policy can allow the desired flow while also matching an accidental broad peer, or deny an unapproved test while also breaking a required probe.

## Common pitfalls

- **Expecting a new rule to cancel old access.** Find and edit the broad allow because matching allows combine.
- **Forgetting DNS during egress isolation.** Confirm the resolver and test name resolution as its own flow.
- **Assuming ingress controls the application’s outgoing calls.** Model the policy from the selected endpoint’s perspective.
- **Applying a cluster-wide policy for one application.** Use narrowly scoped namespace and endpoint selectors when the requirement is local.
- **Testing only from a node.** Validate from pods whose identities and labels match the production path.
- **Ignoring enforcement configuration.** Confirm the Cilium mode and endpoint state before concluding a rule is active.

## Exam focus

- Convert a service requirement into selected endpoint, direction, peer, and port.
- Predict the default-deny impact of ingress and egress sections independently.
- Explain why overlapping allow rules do not act as explicit deny rules.
- Identify dependencies that may fail when egress becomes restricted.
- Distinguish policy configuration from the agent enforcement mode.

## Summary

- Build a flow inventory before writing policy.
- A policy changes enforcement for selected endpoints and the directions it defines.
- Cilium allow permissions combine, so broad existing permissions must be found and addressed.
- DNS and operational dependencies need deliberate treatment during egress restriction.
- Validate labels, mode, positive flows, and negative flows during rollout.
