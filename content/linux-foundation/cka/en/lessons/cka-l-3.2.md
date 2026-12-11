---
id: cka-l-3.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: en
title: "NetworkPolicies: selecting pods and allowing traffic"
summary: "Define NetworkPolicies with pod and namespace selectors, ingress and egress rules, and port specifications."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes)"
    checked: 2026-12-11
    expect: ["NetworkPolicies allow you to specify rules for traffic flow"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Every pod currently reaches every database in the cluster, including development tools reaching production data. The security review demands least connectivity: only the API namespace may reach the database port, and nothing else egresses to it. NetworkPolicies declare that intent, and the administrator applies default deny plus explicit allows. Policy definition is a named CKA competency.

## What you need to know

### Policies select pods in a namespace

A NetworkPolicy applies to pods selected by podSelector within the policy namespace. Empty podSelector selects all pods in the namespace. Policies are additive: placement rules from any selecting policy combine, there is no deny rule syntax. Enforcement depends on the CNI plugin supporting NetworkPolicy, such as Calico, Cilium, or kube-router. Without enforcement plugins, policies are inert YAML. The administrator first verifies the CNI enforces policies before writing rules, because curriculum tasks assume enforcing clusters and inert policies fake success in testing.

Additive allows only. Verify the CNI actually enforces policies.

### Ingress and egress rules shape flows

Ingress rules list allowed sources: pods by label, namespaces by label, combined pod-plus-namespace selectors, IP blocks, and ports. Egress mirrors directions for outbound traffic. A peer with both pod and namespace selectors matches pods in namespaces matching the namespace selector. Ports restrict protocol and port numbers. The scenario allows ingress to the database only from API pods in production namespace on port 5432. Default deny policies with empty rule lists form the baseline other policies then open deliberately.

Peers combine selectors conjunctively. Ports narrow further.

### Namespace selectors target whole teams

Namespace selector peers match every pod in namespaces whose labels match. Combined with pod selectors, policies express cross namespace application flows cleanly. Label namespaces at creation so policies reference stable taxonomy rather than name lists. The administrator labels production namespace app=production and database policy selects it. Label discipline upstream makes policy authoring downstream predictable. Exam tasks check policy YAML selector composition precisely because peer semantics are subtle and commonly confused.

Label namespaces by purpose. Policies reference labels, not folklore.

### Default deny is a posture, not an accident

Clusters without policies allow all pod traffic by default, the permissive baseline the scenario inherits. Security posture flips when default deny lands first, then application allows layer in. Rollout order matters: denies break flows until allows arrive. The administrator stages policies namespace by namespace with connectivity tests after each step. Policy simulation tools differ by CNI, but live curl probes from pods remain universal verification. CKA tasks define and enforce policies, expecting both YAML correctness and traffic proof.

Deny first breaks flows. Stage policies with connectivity tests each step.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the open database reachability, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the open database reachability as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Restrict database access to the API namespace on the database port only.

1. Verify CNI NetworkPolicy enforcement support on the cluster.
2. Apply default deny ingress and egress in the database namespace.
3. Add an allow policy for API pods in production on port 5432.
4. Test allowed flow from API pod and denied flow from staging pod.
5. Record policy selectors and test outcomes in the change ticket.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: db-allow-api, namespace: database}
spec:
  podSelector: {matchLabels: {app: postgres}}
  policyTypes: [Ingress]
  ingress:
  - from:
    - namespaceSelector: {matchLabels: {team: production}}
      podSelector: {matchLabels: {app: api}}
    ports: [{protocol: TCP, port: 5432}]
```

The policy selects postgres pods and allows ingress only from namespace labelled production containing api pods, on TCP 5432. Combined selectors require both namespace label and pod label to match, expressing application flow precisely. Default deny applied beforehand closes every other source. Verification curls from both allowed and forbidden pods prove enforcement rather than YAML intent.

| Peer form | Matches | Surprise factor |
|---|---|---|
| podSelector only | Pods in policy namespace | Same namespace only |
| namespaceSelector only | All pods in matching namespaces | Broader than expected |
| Both selectors | Intersection of both | Frequently misread |
| ipBlock | External CIDRs | Node and pod ranges caution |

## Common pitfalls

- **Assuming policies enforce without CNI support.** Inert YAML fakes security. Verify enforcement plugins.
- **Default deny everywhere at once.** Outages cascade before allows land. Stage per namespace.
- **Misreading combined selectors.** Both must match. Test from each peer type.
- **Forgetting egress direction.** Replies and DNS need egress allowance. Design both directions.
- **Unlabelled namespaces.** Selector policies match nothing. Label taxonomy first.

## Exam focus

- Select pods for policy application correctly.
- Write ingress and egress rules with peers and ports.
- Combine namespace and pod selectors precisely.
- Stage default deny with explicit allows.

## Summary

- The open database reachability comes first: read current cluster state before changing anything.
- **Policies select pods in a namespace**: A NetworkPolicy applies to pods selected by podSelector within the policy namespace.
- **Ingress and egress rules shape flows**: Ingress rules list allowed sources: pods by label, namespaces by label, combined pod-plus-namespace selectors, IP blocks, and ports.
- **Namespace selectors target whole teams**: Namespace selector peers match every pod in namespaces whose labels match.
- **Default deny is a posture, not an accident**: Clusters without policies allow all pod traffic by default, the permissive baseline the scenario inherits.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
