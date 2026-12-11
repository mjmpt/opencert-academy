---
id: cka-l-5.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.3]
lang: en
title: "Monitoring resource usage with metrics and top"
summary: "Monitor node and pod resource usage with metrics server, kubectl top, and describe allocated resources."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Users report slowness but nobody can say whether CPU saturation, memory growth, or a single noisy pod is responsible. The administrator installs metrics visibility through kubectl top nodes and pods, correlates with requests and limits, and finds one pod consuming four times its request. Resource monitoring is a named troubleshooting competency including metrics server operation.

## What you need to know

### Metrics server feeds resource metrics

The metrics server aggregates kubelet summary data into the metrics.k8s.io API powering kubectl top and HPA utilisation. It scrapes kubelets periodically, so values lag seconds to a minute. Absence shows top commands failing with metrics not available. Installation is a standard manifest apply in kube-system with TLS settings for kubelet scraping. The scenario verifies metrics server pods Ready before trusting top output. Resource monitoring begins with knowing the pipeline exists and its freshness limits.

Top data is only as fresh as the metrics pipeline. Verify it first.

### kubectl top ranks consumers instantly

kubectl top nodes ranks node CPU and memory utilisation against capacity. kubectl top pods -n namespace ranks pod consumption, sortable by namespace with --sort-by. The scenario ranks the production namespace and finds the noisy pod exceeding requests persistently. Comparison against requests reveals contention risk, against limits reveals throttling or kill proximity. Top output plus describe allocated resources on nodes gives demand versus reservation views together. Exam tasks check top readings and resource field interpretations.

Rank first, interpret against requests second, act third.

### Describe allocated resources shows reservations

kubectl describe node footer lists pods with requests and limits summed against node allocatable, revealing overcommit risk even when current usage looks calm. ResourceQuotas and LimitRanges context from scheduling lessons reappears here diagnostically. The administrator discovers nodes reserved beyond comfortable levels before pressure events force the lesson. Monitoring combines live usage with reserved capacity, two different risk lenses on the same fleet.

Usage rates burn now. Reservations predict pressure later. Read both.

### Monitoring conclusions drive targeted actions

Noisy pods get rightsized requests or CPU limits tuned. Node saturation gets capacity or rescheduling decisions. Memory growth slopes suggest leaks investigated in logs and heap profiles. The scenario rightsizes the noisy pod requests to measured reality and watches top values normalise against new reservations. Monitoring without actions is trivia collection. CKA tasks simulate usage states expecting identification of top consumers and resource corrections, graded through cluster state.

Findings must change requests, limits, or placements. Otherwise monitoring is decoration.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the unidentified slowness, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the unidentified slowness as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Find and correct the noisiest workload from live usage rankings.

1. Verify metrics server health with kubectl top nodes.
2. Rank pods by CPU and memory in the production namespace.
3. Compare top consumers against their requests and limits.
4. Right-size the noisy pod and watch scheduling re-evaluate.
5. Confirm node allocated reservations return to sane levels.

```bash
kubectl top nodes
kubectl top pods -n production --sort-by=cpu
kubectl top pods -n production --sort-by=memory
kubectl describe node node2 | grep -A8 "Allocated resources"
```

Top nodes establish fleet saturation context before pod blame. Sorted pod rankings name the noisy consumer directly. Describe allocated resources shows reservation pressure per node, predicting scheduling trouble beyond current usage. Rightsizing then aligns reservations with measured reality, closing the monitoring loop with a state change graders can observe.

| View | Answers | Blind spot |
|---|---|---|
| top nodes | Fleet saturation ranking | Per workload causes |
| top pods | Consumer ranking | Reservation sums |
| describe allocated | Reserved versus allocatable | Live usage spikes |
| HPA metrics | Scaling inputs | Historical trends |

## Common pitfalls

- **Trusting stale top output.** Pipeline lag misleads peak judgements. Check freshness.
- **Rightsizing from single samples.** Peaks distort. Use sustained readings.
- **Ignoring reservations.** Calm usage can hide overcommit. Read describe footers.
- **Monitoring without action.** Rankings must change specs. Right-size findings.
- **Blaming nodes for pod noise.** Rankings localise consumers. Fix workloads first.

## Exam focus

- Operate metrics server and kubectl top views.
- Rank node and pod consumers by resources.
- Interpret usage against requests and limits.
- Right-size workloads from measured findings.

## Summary

- The unidentified slowness comes first: read current cluster state before changing anything.
- **Metrics server feeds resource metrics**: The metrics server aggregates kubelet summary data into the metrics.
- **kubectl top ranks consumers instantly**: kubectl top nodes ranks node CPU and memory utilisation against capacity.
- **Describe allocated resources shows reservations**: kubectl describe node footer lists pods with requests and limits summed against node allocatable, revealing overcommit risk even when current usage looks calm.
- **Monitoring conclusions drive targeted actions**: Noisy pods get rightsized requests or CPU limits tuned.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
