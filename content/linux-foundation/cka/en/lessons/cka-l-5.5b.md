---
id: cka-l-5.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: en
title: "Network debugging capstone: DNS, policies, and paths combined"
summary: "Combine DNS, NetworkPolicy, endpoint, and routing evidence to solve multi-cause networking incidents."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes)"
    checked: 2026-12-11
    expect: ["NetworkPolicies allow you to specify rules for traffic flow"]
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-11
    expect: ["Service abstraction enables this decoupling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a change window, three symptoms appear together: some pods fail DNS, one Service is unreachable, and a formerly allowed flow times out. Single cause theories keep failing. The administrator builds an evidence matrix across DNS, policies, endpoints, and node placement, discovering two independent faults from the same window plus one pre-existing selector error. Capstone debugging synthesises the networking curriculum.

## What you need to know

### Multi-cause incidents need evidence matrices

Change windows bundle independent faults routinely. The administrator tables each symptom against DNS answers, slice contents, policy allowances in both directions, and client node placement. Evidence cells eliminate theories per symptom rather than forcing one cause. The scenario matrix shows DNS egress denial for namespace A, empty slices in namespace B from selector drift, and correct policy denial behaviour mistaken for fault in namespace C. Matrix discipline prevents fixing one fault and declaring victory with two remaining.

Table symptoms against layers. Independent faults hide in bundled windows.

### Policy directionality explains half the matrix

Egress allowance at source plus ingress allowance at destination jointly permit flows. DNS egress, database ingress, and return path implications each occupy matrix cells. The scenario timeout flow had egress allowed but destination namespace policy selected wrong pods by stale labels. Label drift after deployments renamed pods silently orphaned policies. Policy audits diff selectors against live pod labels periodically. Combined DNS and policy debugging is the most examinable networking synthesis in domain five.

Both directions plus live labels. Policies select reality, not intentions.

### Node placement scopes many network symptoms

Client pod node determines kube-proxy behaviour, CNI plugin state, and anti-affinity outcomes. Repeating probes from pods on different nodes separates cluster wide faults from node local ones. The scenario one unreachable Service worked from two nodes and failed from the node with stale proxy state. Placement aware repetition is a five minute test saving hours of global guessing. Debug pods should be placed deliberately per test, using node selectors when needed.

Repeat probes across nodes. Placement turns global mysteries into local faults.

### Recovery verification reruns the whole matrix

Fixes land per fault: DNS egress allowance, selector correction, kube-proxy restart. Each fix reruns its failing probe plus regression probes for previously passing flows. The administrator closes only when the full matrix matches intended connectivity, including intentionally denied flows still denied. Exam capstones grade final connectivity matrices, rewarding completeness over single symptom relief. Networking troubleshooting ends with proof tables, not vibes.

Close incidents with full matrix passes, including expected denials.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the three fault change window, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the three fault change window as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Solve a three-symptom networking incident with an evidence matrix.

1. Build the symptom and layer matrix from initial probes.
2. Test DNS, slices, pod IP, and ClusterIP per affected flow.
3. Audit NetworkPolicy selectors against live pod and namespace labels.
4. Repeat key probes from pods on different nodes.
5. Apply per-fault fixes and rerun the full matrix including denials.

```bash
kubectl exec deploy/probe-a -- nslookup postgres.database.svc.cluster.local
kubectl get networkpolicy -A
kubectl get endpointslices -n database
kubectl get pods -A -o wide | head -20
kubectl exec deploy/probe-a -- curl -s --max-time 5 http://api.production.svc.cluster.local/health
```

Matrix probes begin with DNS from the affected namespace, policy listing across namespaces, and slice contents for the unreachable Service. Pod placement listing scopes node local theories. Service curls from separated clients confirm which faults persist after each targeted fix. Full reruns including denied flows close the incident with evidence rather than declarations.

| Evidence | Fault localised | Fix direction |
|---|---|---|
| DNS fails one namespace | Egress policy DNS denial | Allow CoreDNS egress |
| Slices empty, pods ready | Selector label drift | Align Service selector labels |
| One node only fails | kube-proxy stale state | Restart proxy on node |
| Timeout with policies correct | Label drift orphaning policy | Audit selectors live |

## Common pitfalls

- **Single cause insistence.** Change windows bundle faults. Matrix every symptom.
- **Policy YAML without live label audits.** Drift orphans intent silently. Diff reality.
- **One placement probes.** Node faults masquerade as global. Repeat across nodes.
- **Fixing one fault and closing.** Remaining faults stay hidden. Rerun full matrices.
- **Skipping expected denial checks.** Overly open fixes pass applies. Verify denials still deny.

## Exam focus

- Build evidence matrices for multi-cause incidents.
- Audit policy selectors against live labels.
- Scope faults by client node placement.
- Verify recovery with full connectivity matrices.

## Summary

- The three fault change window comes first: read current cluster state before changing anything.
- **Multi-cause incidents need evidence matrices**: Change windows bundle independent faults routinely.
- **Policy directionality explains half the matrix**: Egress allowance at source plus ingress allowance at destination jointly permit flows.
- **Node placement scopes many network symptoms**: Client pod node determines kube-proxy behaviour, CNI plugin state, and anti-affinity outcomes.
- **Recovery verification reruns the whole matrix**: Fixes land per fault: DNS egress allowance, selector correction, kube-proxy restart.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
