---
id: cks-l-008
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.4
lang: en
title: Bound metadata access with network and host controls
summary: Use network policy carefully and verify node-local endpoint exposure from the actual workload path.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Your cluster must use a network plugin that supports NetworkPolicy enforcement
  - traffic to and from the node where a Pod is running is always allowed
- url: https://kubernetes.io/docs/concepts/services-networking/
  title: Services, Load Balancing, and Networking (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Each pod in a cluster gets its own unique cluster-wide IP address
  - NetworkPolicy is generally also implemented by the pod network implementation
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
A hospital analytics team runs internal services on a managed Kubernetes cluster. A security review asks whether a namespace-wide egress policy prevents a compromised Pod from reaching node-local endpoints. The team discovers that a policy object exists, but the network provider and host-network exceptions were never tested.
:::

## What you need to know

### What NetworkPolicy can and cannot promise

Kubernetes NetworkPolicy is an API for controlling selected Pod traffic. It can restrict ingress or egress by Pod selectors, namespace selectors, and IP blocks. The API object does not itself install packet filters. Enforcement comes from the cluster's network plugin. If the plugin does not implement NetworkPolicy, creating a policy may have no effect. A manifest in version control is not evidence that packets are blocked.

Policies are additive. If several policies select a Pod for egress, the allowed traffic is the union of their egress rules. A default-deny egress policy isolates selected Pods from outbound connections, but required DNS and service destinations must be deliberately allowed. A broad allow rule elsewhere can preserve access despite a restrictive policy. Review all policies selecting the target labels and namespace, not just the newest object.

There is a specific limitation for traffic involving the node. Kubernetes documentation states that traffic to and from the node where a Pod runs is always allowed for IP-block NetworkPolicy matching. That exception means a CIDR deny aimed at a node's metadata address is not a reliable universal block. Host-network Pods add further variation because their traffic may be indistinguishable from node traffic to the network plugin. NetworkPolicy behavior for host-network Pods is undefined by the API and varies by implementation.

### Identify the endpoint and its route

Before writing a rule, identify the service, address family, destination IP or DNS name, port, and source network namespace. A cloud metadata endpoint often uses a link-local address. A node agent may instead expose a local HTTP or Unix socket endpoint. The control must match the path that the workload uses. A rule for Pod-to-Pod traffic cannot be assumed to filter a process using the host network namespace.

Test both IPv4 and IPv6 when the node or cluster supports both. Check whether a proxy, CNI agent, service mesh, or host route changes the path. Review the provider's node configuration and the plugin's documented behavior. On managed platforms, a provider-specific metadata feature can be more reliable than an in-cluster IP rule because it controls access at the virtual machine boundary.

### Build a layered boundary

Start with a default-deny egress policy for the workload namespace, then add narrow egress permits for required services. This reduces general outbound reachability. Pair it with a provider metadata setting, host firewall rule, or supported CNI feature for node-level destinations. Apply the same control to privileged and host-network workloads through admission policy or workload review, because those Pods can have a different path from ordinary Pods.

Do not mistake a policy's selector for identity. Labels can be changed by principals allowed to create or patch Pods. Protect the namespace and workload creation permissions with RBAC and admission controls. A privileged Pod or a Pod mounting host paths may bypass assumptions that apply to an ordinary isolated Pod. The metadata boundary is strongest when workload creation, node settings, and traffic enforcement are reviewed together.

| Situation | Suitable control to evaluate | Verification point |
|---|---|---|
| Ordinary Pod egress to services | Enforced NetworkPolicy | Confirm the CNI enforces the policy and required DNS remains available |
| Pod access to cloud node metadata | Provider metadata restriction or host-level filter | Test from the Pod network and inspect effective cloud identity |
| Host-network Pod | Provider or host control, plus admission restrictions | Test using the same hostNetwork setting and node placement |
| Node agent needs machine metadata | Narrow documented exception or supported identity path | Confirm only the intended agent can use it |

## How it works in practice

The hospital team labels application Pods with `app: reports` in a dedicated namespace. The network plugin is confirmed to enforce standard NetworkPolicy. They add a default-deny egress policy and a separate DNS allowance for the cluster DNS Pods. This is a baseline that limits general Pod egress. It is not presented as the sole metadata control because node-address traffic has special semantics.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: reports-default-egress
  namespace: analytics
spec:
  podSelector:
    matchLabels:
      app: reports
  policyTypes:
  - Egress
```

An empty egress list with `Egress` isolation allows no new egress connections for selected Pods, subject to the Kubernetes policy model and implementation. The team adds a narrowly selected DNS policy using the actual labels and port used by its cluster. It does not copy labels from an example without inspecting the cluster's DNS deployment. It also checks the cumulative result of every policy selecting the reports Pods.

The team then handles metadata at the cloud and node layers. The cloud administrator checks provider guidance for restricting Pod access to the machine identity service. The cluster administrator reviews any host firewall or CNI capability available in the deployed environment. Workload admission rules prohibit application teams from setting `hostNetwork: true`, adding privileged containers, or mounting sensitive host paths without an approved exception. These controls narrow ways to leave the ordinary Pod network boundary.

Validation uses a canary workload scheduled onto each relevant node-pool type. The operator checks whether the policy is enforced by observing a permitted DNS lookup, a permitted application dependency, and a denied test connection. Metadata tests are performed without exposing credential bodies. For a denied request, capture the connection result and destination, not the returned secret. For the allowed application identity, inspect the cloud audit record and verify the principal is the workload identity expected by the service owner.

If a test succeeds unexpectedly, trace the route. Confirm the Pod labels match the policy, inspect all additive policies, check whether a proxy or alternate address family is in use, and verify whether the Pod uses host networking. Then check the CNI version and provider settings. A NetworkPolicy API object may be accepted by the API server while the data plane remains unenforced. Do not close the ticket until the effective path has been tested from the workload's real security context.

### Operating the control over time

Include policy and metadata settings in the node-pool or cluster provisioning process so replacement nodes receive the same protections. Keep a short list of documented exceptions, including owner, reason, workload, node pool, and review date. During upgrades, repeat the canary test because plugin behavior, node images, or managed-service defaults can change. Alert on drift in node metadata options and on unauthorized workload changes that request host networking or privileged settings.

:::warning Common pitfalls
- **Assuming a NetworkPolicy resource enforces itself.** Confirm the active plugin supports and applies the policy.
- **Using an IP block as the only metadata defense.** Node traffic has an explicit exception in the NetworkPolicy model, so use provider or host-level controls too.
- **Ignoring additive policy behavior.** Another selected policy may allow the traffic. Evaluate the union of applicable rules.
- **Testing only an ordinary Pod.** Host-network and privileged workloads have different access paths. Test or prohibit them explicitly.
- **Blocking egress without accounting for DNS.** Add only the DNS path the workload needs, then confirm normal name resolution.
- **Treating policy acceptance as proof of enforcement.** Validate packet behavior from a representative Pod on each node pool.
:::

:::exam-lens Exam focus
- Identify the role of the CNI plugin in enforcing NetworkPolicy.
- Explain why a node metadata path may not be controlled by an ordinary Pod IP rule.
- Distinguish Pod-network policy from host-level and provider metadata controls.
- Validate policy selection, additive permissions, host networking, and required DNS behavior.
:::

## Case evidence and resolution

Network policy is one layer in this investigation. The metadata endpoint may be reachable through a node-local route that behaves differently from ordinary Pod-to-Pod traffic, so a policy object alone is not proof of isolation. Identify the node, runtime network mode, endpoint address, and route used by the affected Pod. Compare behavior on the same node and on another approved test node, while avoiding retrieval of credential material. Review the provider's supported metadata protection control and host-level filtering guidance. If network policy is expected to help, first confirm the plugin enforces it and test the actual endpoint path. Do not add a broad rule that breaks DNS or application traffic without evidence that it blocks metadata. Document each layer's role, apply the supported control through its owner, and repeat the reachability test from the workload context.

:::predict An egress deny policy blocks a test service but the Pod can still reach the node metadata address. What conclusion is supported?
The observed path needs investigation at the node and provider metadata controls; ordinary policy behavior cannot be assumed to cover node-local traffic. Confirm plugin behavior and apply the provider-supported protection, then retest without exposing credentials.
:::

## Summary

- NetworkPolicy is an API whose enforcement depends on the network plugin.
- Policies combine additively, and default-deny egress requires intentional DNS and service permits.
- Node traffic and host-network Pods create important metadata filtering caveats.
- Use provider or host controls for node metadata, with workload identity for cloud permissions.
- Test from representative Pods and verify the effective identity and traffic path.
