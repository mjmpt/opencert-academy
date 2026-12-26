---
id: cca-l-007
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-2
lang: en
title: Select workloads by identity, not address
summary: Use Cilium security identities and endpoint labels to preserve policy intent as pods are replaced and addresses
  change.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium & Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - Cilium assigns a security identity
  - security policies are enforced based on identity, not IP address
- url: https://docs.cilium.io/en/stable/security/policy/intro/
  title: Policy Enforcement Modes (Cilium)
  checked: '2026-12-13'
  expect:
  - endpointSelector selects all endpoints
  - each rule is split into an ingress section and an egress section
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
A regional online retailer runs an API, a worker service, and a database in Kubernetes. During a rollout, worker pods receive new IP addresses, and a firewall rule tied to the old worker subnet briefly blocks order processing. The platform team needs the database to accept connections from the approved worker workload regardless of pod replacement, while keeping unrelated pods out.
:::

## What you need to know

### A workload identity represents policy-relevant attributes

Cilium assigns security identities to groups of application containers that share the same security policy. The identity is associated with traffic so the receiving node can make a policy decision. In Kubernetes, labels provide the attributes used by endpoint selectors. A policy can therefore describe a relationship such as “pods labeled app=orders-worker in namespace commerce may reach pods labeled app=orders-db on the database port.” The rule describes workload roles rather than the current IP of a replica.

An identity is not a user login, service account token, or cryptographic certificate. It is a network identity used by Cilium to enforce policy. Kubernetes labels are inputs to workload selection. They should be managed through trusted workload manifests and admission controls because any actor who can freely assign security-relevant labels may affect which policy applies. A label is useful only when the organization controls its meaning and who can set it.

### Why identity helps with changing endpoints

Pods are disposable. A Deployment can replace a pod after a node failure, scale event, or rollout. Its replacement may use another address, yet it can keep the same relevant labels. Identity-aware policy follows the selected workload group as endpoints come and go. This reduces the need to update network rules every time a pod address changes.

This does not make addresses irrelevant everywhere. Routing still delivers packets to destinations, and policy can also use CIDR rules for external systems or other address-oriented requirements. Identity-based selection is strongest for dynamic workload-to-workload access within the cluster. If a policy targets an external appliance by a fixed network range, an IP or CIDR expression may be more appropriate.

### Identity formation and operational consequences

Cilium derives security identity from labels associated with an endpoint. Endpoints with the same relevant label set can share an identity. As labels change, the endpoint’s effective identity and policy result may change. The operational question is not simply “what is this pod’s IP?” but “which labels define its role, and which rules select those labels?”

Keep role labels narrow and stable. Avoid selecting a broad label such as `team=commerce` if it is shared by front ends, batch jobs, and databases that need different access. A role label such as `app=orders-worker` gives policy a clearer boundary. Namespace context is also valuable because common labels such as `app=api` can appear in many namespaces. Use both namespace and workload labels when the boundary requires both.

### Direction is part of the decision

Ingress means traffic entering the selected endpoint. Egress means traffic leaving the selected endpoint. A database protection rule normally selects the database as its endpoint and describes permitted ingress from the worker identity. An egress rule on the worker can separately restrict what the worker may contact. These are distinct controls. Do not assume a rule written on one endpoint automatically selects the peer endpoint in the opposite direction.

In Cilium policy, rules allow matching traffic. Multiple allow rules combine, so a narrow allow does not cancel a broader allow that also applies. Inspect every policy selecting the endpoint before concluding that a connection is denied. A rule’s endpoint selector identifies the subject endpoints. Its ingress or egress section defines the allowed peer and traffic details.

## How it works in practice

Assume the database listens on TCP port 5432. The namespace is `commerce`, and the worker and database Deployments use distinct labels. A Cilium policy can select the database and allow ingress from only the worker role:

```yaml
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata:
  name: orders-db-from-worker
  namespace: commerce
spec:
  endpointSelector:
    matchLabels:
      app: orders-db
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: orders-worker
            io.kubernetes.pod.namespace: commerce
      toPorts:
        - ports:
            - port: "5432"
              protocol: TCP
```

This is an illustrative Cilium policy resource. Check the installed Cilium version and API schema before applying it to a production cluster. The endpoint selector names the destination workload. `fromEndpoints` names the source workload. The namespace label prevents an identically named worker in another namespace from matching. The port rule limits the allowed destination service port.

Before rollout, compare the policy labels with the labels actually rendered on pods. A Deployment selector, pod template labels, namespace name, and policy expressions must agree. A typo in `app: orders-worker` can leave the database unreachable once enforcement is active. Conversely, a selector that is too broad can grant a second workload access unintentionally. Validate policy in a test namespace or controlled change window, and keep a rollback path.

The operator should reason through the packet path in order. First, identify the source pod and its namespace. Second, identify the destination pod selected by the database endpoint selector. Third, confirm the protocol and destination port. Fourth, inspect all policies selecting either endpoint and determine whether ingress or egress is enforced. Finally, observe actual flows and drops using the cluster’s approved observability workflow. A successful label match does not prove that the application is listening or that routing and DNS are healthy.

During a rollout, compare the old and new pod labels rather than expecting the IP address to remain fixed. If a replacement uses the same policy-relevant labels, the policy should continue to describe the intended worker-to-database relationship. If the replacement unexpectedly has a different label, investigate the Deployment template or release manifest instead of widening policy to an entire pod subnet.

### Address-based and identity-based choices

| Selection basis | Useful for | Operational concern |
|---|---|---|
| Endpoint labels and identity | Dynamic pod-to-pod access | Labels must be trustworthy and specific |
| IP or CIDR | External ranges and address-defined boundaries | Pod address changes can make rules stale |
| Namespace and endpoint labels | Separating same-named roles across teams | Namespace label must be included correctly |

### Diagnostic follow-up: check identity after a workload replacement

A replacement worker Pod has a new IP address and its database connection fails. The database policy selects `app=orders-db`; its ingress rule expects `app=orders-worker` and the `commerce` namespace. First compare the replacement Pod's rendered labels and namespace with the rule, then inspect the observed identity and port. A changed Pod address is expected in a dynamic cluster and is not by itself a reason to edit an identity-based policy. A missing or changed label is a stronger lead because the selector depends on those labels.

If the labels and identity match, verify that the database endpoint is ready, the application is listening on TCP 5432, and the flow reaches the destination. If Hubble reports a policy drop, compare the observed peer with the ingress rule. If no policy drop appears, continue through service selection, routing, and application health. Test from a representative worker and from a deliberately unapproved workload. Keep the policy narrow and record the release that produced the replacement labels.

The review should include the Deployment template, namespace, endpoint selector, port and direction. This lets the application team fix a release-label error without replacing the network boundary with a broad CIDR allowance. If a label change is intentional, update the reviewed policy and test both the new worker path and the denied path during the rollout window.

:::predict The replacement worker's IP changed, but its namespace and policy-relevant labels match the previous Pod. What should be checked before changing the policy, and what evidence would justify a selector update?
Check the endpoint identity, ready database endpoint, protocol and destination port, then inspect the flow verdict. A selector update needs evidence that the intended workload's labels or namespace changed; an IP change alone does not justify replacing identity-based policy with an address rule.
:::

:::warning Common pitfalls
- **Writing policy around a transient pod IP.** Select the workload role by labels for dynamic pod communication.
- **Using a generic label as a security boundary.** Confirm every selected pod has the same intended access role.
- **Forgetting the namespace.** Include namespace context where duplicate application labels may exist.
- **Confusing source and destination selectors.** Read the selected endpoint first, then interpret `fromEndpoints` or `toEndpoints` relative to it.
- **Assuming one allow rule overrides another.** Review the union of rules selecting the endpoint.
- **Treating a network identity as authentication.** Use application authentication and authorization for users and service credentials.
:::

:::exam-lens Exam focus
- Explain why workload labels and Cilium identities are more stable policy selectors than pod IPs.
- Identify when CIDR rules remain appropriate, especially for external address ranges.
- Interpret which endpoint a policy selects and which peer identity it permits.
- Describe why label governance affects the security boundary.
:::

## Summary

- Cilium uses security identities to apply network policy to workload groups.
- Kubernetes labels let policy target roles that survive ordinary pod replacement.
- Namespace and specific workload labels help avoid unintended matches.
- Ingress and egress describe traffic direction relative to the selected endpoint.
- IP-based controls remain useful where the requirement is defined by an external address range.
