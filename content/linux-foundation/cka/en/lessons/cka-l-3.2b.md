---
id: cka-l-3.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: en
title: "Enforcing and debugging NetworkPolicies in live traffic"
summary: "Verify policy enforcement with live probes, debug blocked flows, and account for policy interaction effects."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes)"
    checked: 2026-12-11
    expect: ["NetworkPolicies allow you to specify rules for traffic flow"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Policies applied cleanly, yet the API cannot reach the database and DNS resolution broke in the same change window. The administrator proves enforcement with curl probes from allowed and denied pods, discovers DNS egress was denied by the default deny egress policy, and adds an allow for CoreDNS. Enforcement verification is the second half of the network policy competency.

## What you need to know

### Live probes prove enforcement, YAML intentions do not

Only traffic tests demonstrate that CNI enforcement matches policy intent. Allowed sources connect; denied sources time out or refuse depending on plugin drop behaviour. Tests run from debug pods in each relevant namespace and label set. The administrator builds a probe matrix: API to database succeeds, staging to database fails, API to internet fails or succeeds per egress design. Exam scenarios simulate the same matrix. Absence of errors during apply says nothing about enforcement without a plugin reading the objects.

Probe matrices are policy proof. Apply output is not.

### DNS egress is the classic collateral break

Default deny egress blocks resolver traffic to CoreDNS, breaking every name lookup even when application ports look right. Policies must allow egress to kube-system DNS on UDP and TCP 53. The scenario failure presented as application unreachable while pod IP connections worked, the signature of DNS egress denial. IPBlock peers for cluster DNS CIDR or namespace selector for kube-system solve it depending on CNI. Every default deny egress rollout must include DNS allowance from the start.

Deny egress without DNS allowance breaks name resolution cluster wide.

### Additive policies interact predictably but subtly

Multiple policies selecting a pod union their allowances. There is no explicit deny, so conflicts resolve as more permissive, surprising administrators expecting overrides. Egress to a pod and ingress from it are separate halves controlled by different namespaces policies both must allow. A flow works only when source egress and destination ingress both permit it. The administrator traces both halves for the database flow before editing. Interaction literacy prevents policy whack-a-mole during incidents.

Flows need egress and ingress halves both allowing. Unions only widen access.

### Debugging descends connection layers

Timeouts with correct policies implicate IP reachability below policy layer: CNI, routes, or host firewalls. Immediate refusals implicate listening ports or reject actions. Working pod IP but failing Service names implicates DNS egress or endpoints. The administrator reorders tests by layer rather than editing policies blindly. CNI specific policy status tools exist, such as Calico policy tiers, but live probes remain portable. This debugging method is domain five troubleshooting applied to networking, closing the loop with policy authoring.

Timeout versus refusal already localises layers. Let symptoms order the tests.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the post-policy DNS outage, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the post-policy DNS outage as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Debug a broken database flow after default deny policies landed.

1. Probe API to database by Service name and by pod IP separately.
2. Probe DNS resolution from an affected pod with nslookup.
3. Compare egress allowance for CoreDNS in the namespace policies.
4. Add DNS egress allow and retest name resolution.
5. Verify denied staging flow still fails after the fix.

```bash
kubectl exec deploy/api -n production -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
kubectl exec deploy/api -n production -- nslookup postgres.database.svc.cluster.local
kubectl get networkpolicy -n production
kubectl exec deploy/debug -n staging -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
```

Name based curl failing while IP approaches and nslookup failing isolate DNS egress as the broken layer. Policy listing confirms default deny egress without DNS allowance. Adding kube-system egress on port 53 restores resolution. The staging probe still failing proves default deny remains enforced for forbidden sources after the surgical fix.

| Symptom | Likely layer | First check |
|---|---|---|
| Name fails, IP works | DNS egress denied | nslookup and egress policies |
| Both timeout | Ingress denied or CNI fault | Probe matrix and pod IP test |
| Immediate refusal | No listener or reject action | Port and endpoint checks |
| Allowed pod also fails | Missing egress half | Both policy directions |

## Common pitfalls

- **Editing policies without probes.** Blind changes break other flows. Matrix-test every edit.
- **Forgetting DNS egress in denies.** Resolution dies cluster wide. Allow CoreDNS first.
- **Expecting deny override rules.** Policies union allows only. Remove permits instead.
- **Checking one direction only.** Flows need both halves. Trace egress and ingress.
- **Blaming policies for CNI loss.** Timeouts below policy layer differ. Test pod IPs early.

## Exam focus

- Probe policy enforcement live from each peer type.
- Allow DNS egress in default deny designs.
- Reason about additive policy interaction.
- Debug flows layer by layer from symptoms.

## Summary

- The post-policy dns outage comes first: read current cluster state before changing anything.
- **Live probes prove enforcement, YAML intentions do not**: Only traffic tests demonstrate that CNI enforcement matches policy intent.
- **DNS egress is the classic collateral break**: Default deny egress blocks resolver traffic to CoreDNS, breaking every name lookup even when application ports look right.
- **Additive policies interact predictably but subtly**: Multiple policies selecting a pod union their allowances.
- **Debugging descends connection layers**: Timeouts with correct policies implicate IP reachability below policy layer: CNI, routes, or host firewalls.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
