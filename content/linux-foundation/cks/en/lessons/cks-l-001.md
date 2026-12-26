---
id: cks-l-001
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.1
lang: en
title: Establishing workload network boundaries
summary: Select sensitive Pods precisely, isolate the required direction, and verify that the cluster network plugin
  enforces the policy.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Creating a NetworkPolicy resource without a controller that implements it will have no effect
  - Network policies do not conflict; they are additive
- url: https://kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
  title: Declare Network Policy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - network policy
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
A regional health provider runs a billing API and a reporting job in separate Kubernetes namespaces. An audit finds that any Pod in the cluster can initiate connections to the billing Pods, and the operations team is unsure whether the installed network plugin enforces Kubernetes NetworkPolicy. The platform administrator must first establish a working boundary and prove which Pods it covers before narrowing individual application flows.
:::

## What you need to know

### NetworkPolicy is a Pod traffic control

A Kubernetes NetworkPolicy is an API object that describes allowed connections involving selected Pods. It is application-centric: the policy applies to traffic with a selected Pod at one or both ends. It does not act as a general firewall for every connection in the cluster. A rule can identify peer Pods, namespaces, or IP ranges, and can restrict protocols and ports. This makes policy useful for reducing lateral movement between application tiers, but it does not replace node firewalls, identity controls, or application authorization.

The API object alone does not enforce packets. The cluster network plugin must implement NetworkPolicy. If the plugin lacks support, the object can be accepted by the API server while traffic remains unchanged. This distinction matters during incident response. A successful `kubectl apply` proves that the object was stored, not that a packet was dropped. Before an enforcement rollout, identify the network plugin and its documented support, then run a controlled connectivity test from representative Pods.

### Isolation is directional and opt-in

Pods begin non-isolated for ingress and egress. In that default state, Kubernetes NetworkPolicy does not restrict traffic in that direction. A Pod becomes isolated in a direction when a policy selects it and includes that direction in `policyTypes`. For example, an ingress-only policy makes inbound connections subject to its ingress allow list while leaving egress behavior governed independently. An egress policy does not automatically isolate ingress.

Once isolated, a Pod can communicate only through the rules allowed by policies applying in that direction, subject to the documented node-traffic behavior. Replies to an allowed connection are implicitly permitted. This is connection filtering, not a requirement to write a reverse rule for every response packet. For Pod-to-Pod traffic, however, both ends matter: source egress must allow the connection if the source is egress-isolated, and destination ingress must allow it if the destination is ingress-isolated.

Policies add permissions together. If several policies select the same Pod for ingress, the effective allowed ingress is the union of their rules. A second policy cannot subtract an existing permission. This makes small additive rules easy to delegate, but it means an overly broad policy remains effective until removed or corrected. Review every policy selecting a workload when investigating an unexpected allowed path.

### Selectors define the boundary

The top-level `podSelector` identifies the Pods protected by a policy. An empty selector selects every Pod in that policy's namespace. A selector with `matchLabels` selects Pods carrying all listed label pairs. Labels therefore become part of the security boundary. A deployment that omits a required label may be left outside the policy, while a broad label shared by unrelated workloads may pull them into it.

Policies are namespaced objects. A `podSelector` in a peer rule refers to Pods in the policy's own namespace unless combined with a `namespaceSelector`. A `namespaceSelector` identifies peer namespaces by labels. When both selectors appear in the same peer item, they identify Pods matching the Pod selector in namespaces matching the namespace selector. Separate peer items are alternatives, so putting selectors into separate list entries can accidentally widen access. Read indentation and list structure as access logic, not cosmetic YAML.

| Design choice | Effect | Operational check |
|---|---|---|
| Empty top-level `podSelector` | Selects all Pods in that policy namespace | Confirm that every current and future Pod should share the boundary |
| Narrow `matchLabels` | Selects a named workload class | Verify labels on live Pods and workload templates |
| `namespaceSelector` peer | Allows peers from labeled namespaces | Verify the namespace label source and change permissions |
| Multiple policies selecting one Pod | Adds the allowed peers and ports | Inventory all matching policies before expecting a deny |

## How it works in practice

The health provider first checks whether the chosen plugin enforces the standard. The cluster administrator confirms the plugin configuration and uses a test namespace with disposable Pods. The baseline policy below isolates ingress to Pods labeled `app: billing-api`. Its single ingress rule allows TCP port 8443 from Pods in namespaces carrying `purpose: billing-client`. This example leaves egress outside the policy's scope, so a separate egress design is required if the API should have outbound restrictions.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: billing-ingress
  namespace: billing
spec:
  podSelector:
    matchLabels:
      app: billing-api
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          purpose: billing-client
    ports:
    - protocol: TCP
      port: 8443
```

The sequence is deliberate. First inspect the target labels with `kubectl get pods -n billing --show-labels`. Then inspect namespace labels with `kubectl get namespaces --show-labels`. Confirm that only approved client namespaces carry the selected value. Store the manifest in the controlled configuration repository and review the selector, namespace, direction, protocol, and port as a single access statement. Apply it in the test namespace or a planned change window, then inspect the stored resource with `kubectl describe networkpolicy billing-ingress -n billing`.

Test both a permitted and a denied path. Run a temporary client Pod with the approved namespace label and confirm its connection to the billing endpoint on 8443. Repeat from a namespace without the label. Also test a different port, because an accidentally omitted `ports` section would allow every port from a matched peer. Confirm the test reaches the intended Pod rather than a proxy or alternate endpoint that follows different policy behavior. Record the source Pod labels, destination Pod labels, result, and plugin version in the change record.

If a test unexpectedly succeeds, list all policies selecting the destination and check whether an additional policy grants that source or port. Also verify the network plugin, the actual labels, and whether traffic is Pod traffic or node traffic. If a test unexpectedly fails, verify that both sides' policies allow the connection and that the plugin has processed the new object. DNS lookups can fail after egress isolation if the workload has no rule for its DNS resolver; troubleshoot name resolution separately from the application port.

:::warning Common pitfalls
- **Assuming the API server enforces the policy.** Confirm NetworkPolicy support in the active network plugin and test actual packet behavior.
- **Treating a policy as a deny list.** It establishes isolation for selected directions, then names allowed connections. Begin with the intended selector and explicit directions.
- **Assuming policies override one another.** Applicable rules combine additively. Find every policy matching the Pod before concluding that a path is denied.
- **Using labels that teams can freely change.** Protect security-relevant labels through deployment review and admission controls appropriate to the environment.
- **Confusing namespace and Pod selectors.** Check YAML list structure. Combined selectors within one peer item have different meaning from two alternative peer items.
:::

:::exam-lens Exam focus
- Decide whether a NetworkPolicy object is effective in the cluster by checking plugin support.
- Determine which Pods a top-level selector isolates and in which direction.
- Evaluate additive policies and the requirement for source egress and destination ingress permission.
- Distinguish an API object being accepted from network behavior being enforced.
:::

## Case evidence and resolution

A useful incident record separates the observed symptom from the suspected cause. In the provider's ticket, the failed test came from a reporting Pod in the analytics namespace, while a second test from a billing Pod succeeded. That difference makes a namespace selector and Pod labels worth checking before changing the plugin. Capture the source Pod name, namespace, labels, destination Pod IP, port, time, and exact result. Then inspect the policy's selected Pods and policy types. If the intended billing Pods are not selected, the rule cannot protect them. If the selector is correct, compare a permitted and denied flow from otherwise equivalent test Pods. Finally verify enforcement with the network team's documented plugin procedure. An API object and a successful apply are configuration evidence, not packet-path evidence.

:::predict A policy applies to the billing Pods, but a reporting Pod still connects to port 8443. The plugin team confirms policy support. What evidence should you compare first?
Compare the reporting Pod namespace and labels with the policy peer selectors, then inspect every policy selecting the billing Pods because allowed rules are additive. Validate the specific source, destination, port, and direction with a controlled test. Do not infer enforcement from the apply result alone.
:::

## Summary

- NetworkPolicy controls connections involving selected Pods, not every cluster connection.
- Ingress and egress isolation are independent and are enabled by matching policies.
- A supported network plugin is required to enforce the API object.
- Multiple applicable policies add their allowed traffic, so broad grants must be removed directly.
- Verify selectors, both traffic directions, and observed connectivity during rollout.
