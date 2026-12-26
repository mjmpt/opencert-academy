---
id: cks-l-023
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.3
lang: en
title: Constrain workload egress with Kubernetes NetworkPolicy
summary: Establish a deny by default egress boundary and allow only the DNS and service destinations a workload
  needs.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  checked: '2026-12-13'
  expect:
  - By default, a pod is non-isolated for egress
  - A default deny-all egress policy also blocks DNS traffic
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Kubernetes Security Checklist
  checked: '2026-12-13'
  expect:
  - Default network policies that block all egress and ingress
  - Access from the workloads to the cloud metadata API is filtered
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
A regional payroll service runs in a Kubernetes namespace and calls an internal ledger API. During an incident review, the platform team finds that a compromised application container could also open connections to arbitrary internet hosts. The team must restrict outbound paths without interrupting name resolution or the ledger workflow.
:::


:::predict A selected application Pod can reach its internal database by IP, but its logs show DNS timeouts after a default-deny egress policy; the policy permits TCP 5432 to the database and has no DNS allowance; what is the best next policy change?
Add a narrowly scoped egress allowance for the cluster DNS service on the required DNS protocol and ports, retaining the database destination rule. The Pod already reaches the database by IP, so broadening database access does not address name resolution.
:::

## What you need to know

### Egress is open until a policy selects the Pod

Kubernetes NetworkPolicy describes allowed traffic for selected Pods. A Pod is ordinarily non-isolated for egress, so absence of a matching policy means outbound traffic is not restricted by NetworkPolicy. Once at least one policy selects a Pod for egress, the allowed set becomes the union of egress rules from all policies selecting it. Policies are additive. A later narrow policy cannot subtract permission granted by another broad policy.

An empty `podSelector` selects every Pod in that policy's namespace. A policy with `policyTypes: [Egress]` and no `egress` entries isolates those Pods and permits no new outbound connections. This gives a namespace a deny by default baseline. It does not change ingress isolation, which is an independent direction. Replies for an allowed connection are implicitly permitted, so a client can receive a response without creating a broad inbound exception.

The API object is only a declaration. The cluster network plugin must implement Kubernetes NetworkPolicy enforcement. Creating YAML successfully does not prove that packets are filtered. Confirm the CNI capability and test an allowed and denied destination from a representative Pod. Where an organization needs named external destinations, identity-aware rules, or policy audit modes beyond the standard API, use a CNI feature designed for that purpose and document the added dependency.

### Build a small allow list around actual dependencies

Start from observed and documented application dependencies. Separate DNS, internal service calls, telemetry, package retrieval, and optional integrations. A production workload should not inherit internet access just because a deployment template once needed it. If external APIs are required, determine whether the CNI supports stable DNS-aware policy, or route traffic through a controlled egress proxy. Standard NetworkPolicy rules principally match Pods, namespaces, IP blocks, ports, and protocols. They do not express a universal hostname allow list.

DNS deserves special attention. A default deny egress rule blocks DNS too. Permit UDP and TCP port 53 to the actual DNS Pods or service endpoints used by the cluster. The DNS service's ClusterIP is not handled identically by every network implementation because service translation can change the packet path. Consult the CNI documentation and test from the workload namespace. Allowing all traffic to a broad cluster CIDR just to restore DNS can reopen paths to unrelated services.

Use labels and namespace selectors carefully. A namespace selector that matches a security label can be safer than a list of changing Pod IPs. The label itself must be controlled, because an actor able to add the trusted label may expand access. Avoid relying on source IPs for ordinary Pod identity when selectors are available. For external address ranges, record who owns them and how changes are maintained. Cloud provider ranges can change, so static copies need an owner and review process.

NetworkPolicy is not a full perimeter firewall. It applies to connections involving selected Pods, and node-originated traffic has special treatment. It does not replace node firewall rules, cloud security controls, or restrictions on control-plane and metadata endpoints. Use layers that cover the different packet sources and destinations. In particular, verify that workloads cannot reach cloud metadata services unless a documented design requires it.

### Roll out policy without hiding outages

Inventory traffic before enforcement. Application logs, CNI flow visibility, service dependency records, and a controlled test window can reveal required destinations. Logs are evidence, not a complete specification: quiet scheduled jobs may have dependencies that do not appear in a short observation period. Assign each dependency an owner and a purpose. Then stage the default-deny rule in a canary namespace or a carefully selected workload group.

After enforcement, test application behavior, DNS resolution, health checks, telemetry, and failure handling. A blocked request can look like an application bug if the team does not correlate it with policy changes. Keep a rollback path that restores service while an owner investigates, but do not convert the rollback into an undocumented permanent allow-all rule. Record the temporary exception and its expiry.

## How it works in practice

The payroll team first verifies that its CNI enforces NetworkPolicy. It labels the application Pods with `app: payroll` and confirms that the ledger Pods use `app: ledger` in namespace `finance`. It also confirms the DNS Pod labels from the cluster's actual deployment instead of assuming a particular distribution. The following example permits DNS and the ledger service on TCP port 8443. Replace the DNS selector with verified cluster labels before applying it.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: payroll-egress
  namespace: payroll
spec:
  podSelector:
    matchLabels:
      app: payroll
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
    - to:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: finance
          podSelector:
            matchLabels:
              app: ledger
      ports:
        - protocol: TCP
          port: 8443
```

The team applies this policy only after checking namespace and Pod labels. It inspects the object and selected endpoints, then runs tests from a payroll Pod. DNS lookups should work. A request to the ledger on the documented port should succeed. A request to an unrelated public test endpoint should fail. The team also tests a workload restart, since newly created Pods must receive the same labels and policy treatment.

If the ledger uses a Service, verify how the CNI applies policy to Service traffic and the backend Pods. Kubernetes policies generally select Pods and operate on packet paths, not a DNS service name. The test should exercise the same address and port the application uses. If a policy unexpectedly blocks traffic, inspect selectors, resolved DNS addresses, CNI status, and flow logs before widening the rule. Add a precise exception only after identifying the denied dependency.

| Control | What it selects or observes | Useful for | Important limit |
|---|---|---|---|
| Namespace default-deny egress | Pods in one namespace | Starting an allow-list rollout | Does not define required exceptions |
| Pod and namespace selectors | Kubernetes identities by labels | Internal service paths | Label governance affects the boundary |
| IP block and port rule | Address ranges and transport ports | Stable external endpoints | Address changes require maintenance |
| CNI flow visibility | Observed packet decisions | Troubleshooting and discovery | Observation alone does not enforce policy |
| Node or cloud firewall | Host or network boundary | Node traffic and broader perimeter | Does not replace workload identity policy |

:::warning Common pitfalls
- **Assuming policy objects enforce themselves.** Confirm the active CNI supports enforcement and test packet outcomes.
- **Applying deny egress without a DNS rule.** Allow the actual DNS endpoints over the needed transport protocols.
- **Adding a broad allow rule to repair one failed call.** Identify the destination and port, then add a narrow exception.
- **Using a selector that matches no Pods.** Check labels on live Pods and the policy's namespace before rollout.
- **Treating a permissive second policy as an override.** Rules across selecting policies combine additively, so remove or narrow the broad grant.
- **Assuming Pod policy covers node and control-plane traffic.** Add host and cloud controls for paths outside the Pod policy boundary.
:::

:::exam-lens Exam focus
- Explain why a namespace with no egress policy allows outbound traffic by default.
- Identify how an egress isolation policy changes the permitted connection set.
- Preserve DNS deliberately when introducing default-deny egress.
- Read selectors and ports to determine which workloads and destinations are covered.
- Recognize the CNI enforcement prerequisite and verify actual traffic behavior.
- Distinguish Pod egress rules from node-level and cloud network controls.
:::

## Summary

- NetworkPolicy egress isolation starts only when a policy selects a Pod for egress.
- Applicable policies add their allowed connections together.
- An empty egress list with Egress policy type denies new outbound traffic for selected Pods.
- DNS needs an explicit rule after default-deny egress is introduced.
- The CNI must enforce policy, and tests should cover both permitted and blocked paths.
- Node, control-plane, and metadata paths need suitable controls beyond Pod policy.
