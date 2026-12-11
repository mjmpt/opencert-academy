---
id: cka-l-2.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.3]
lang: en
title: "Workload autoscaling with HorizontalPodAutoscaler"
summary: "Configure HorizontalPodAutoscaler targets, metrics, and scaling behaviour for Deployments."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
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

Traffic triples during a campaign and the API pods saturate while the cluster sits mostly idle on other nodes. Manual replica increases arrive after the peak. The administrator adds a HorizontalPodAutoscaler targeting CPU utilisation so replicas follow load automatically. Autoscaling configuration is a named CKA competency added in recent curriculum revisions.

## What you need to know

### HPA scales Deployments by metrics

A HorizontalPodAutoscaler references a scale target, usually a Deployment, plus metric specifications. CPU utilisation relative to pod requests is the classic metric. Memory and custom metrics via Prometheus adapter extend the pattern. The HPA controller reads metrics from the metrics APIs and adjusts target replicas within minReplicas and maxReplicas bounds. Scale subresource on Deployments lets HPA write replica counts. Autoscaling complements manual scaling: replicas fields become starting points HPA owns thereafter. The scenario autoscale floor of three and ceiling of twelve bounds cost and capacity sanely.

HPA owns replica count within bounds once attached. Manual scales fight it.

### Metrics depend on requests and metrics server

CPU utilisation percentages compute usage against pod CPU requests, so missing requests break HPA maths. Metrics server installation provides resource metrics for kubectl top and HPA. Without metrics server, HPA shows unknown targets and scaling stalls. Behaviour fields tune stabilisation windows preventing flapping. The administrator verifies requests exist on containers before blaming HPA tuning. Exam environments install metrics server equivalents, and tasks test target percentages with kubectl get hpa showing current and desired replicas during load.

No requests, no meaningful utilisation. Metrics server first, tuning second.

### Scaling behaviour includes stabilisation

Scale-down stabilisation delays shrinking after load drops, preventing oscillation. Scale-up policies control how fast replicas can grow. Behaviour specifications replace older global stabilisation defaults with direction-specific rules. Flapping HPAs waste capacity and churn pods. The scenario sets scaleDown stabilisation minutes so campaign end does not thrash the fleet. Understanding fields at concept level matters more than memorising policy names, since exam tasks check visible scaling outcomes under simulated load.

Stabilisation windows buy calm. Flapping is a tuning failure, not HPA failure.

### Autoscaling boundaries protect clusters and wallets

maxReplicas caps blast radius of runaway metrics. minReplicas guarantees baseline availability. HPA plus cluster autoscaler interplay lets nodes provision for pod demand. Vertical Pod Autoscaler recommendations complement HPA by rightsizing requests, a related but distinct tool. The curriculum competency is configuring workload autoscaling, meaning HPA creation and verification. The administrator proves scaling by generating load and watching replica counts move within bounds, then verifies scale back down after stabilisation.

Bounds are safety design. Prove movement both directions under load.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the campaign traffic surge, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the campaign traffic surge as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Autoscale the API Deployment between three and twelve replicas on CPU load.

1. Set CPU requests on containers so utilisation metrics compute correctly.
2. Ensure metrics server is present with kubectl top proof.
3. Create the HPA targeting CPU utilisation at sixty percent.
4. Generate load and watch replicas scale up within bounds.
5. Remove load and verify stabilised scale down.

```bash
kubectl top pods -n production | head
kubectl autoscale deployment api --cpu-percent=60 --min=3 --max=12 -n production
kubectl get hpa -n production -w
kubectl describe hpa api -n production
```

Container requests make utilisation meaningful. kubectl autoscale creates the HPA with bounds and target in one shape exam tasks use. Watching HPA events and replica movement under load proves the loop closes through metrics server to controller to Deployment scale. Describe output records current metrics and reasons for each scaling decision.

| Field | Meaning | Failure when missing |
|---|---|---|
| scaleTargetRef | Deployment being scaled | HPA attaches to nothing |
| minReplicas | Availability floor | MaxReplicas only guards ceiling |
| maxReplicas | Cost and capacity cap | Runaway scaling risk |
| metrics target | Utilisation percentage | Unknown target without metrics |

## Common pitfalls

- **Missing CPU requests.** Utilisation maths breaks. Requests first, always.
- **No metrics server.** HPA targets stay unknown. Install metrics pipeline.
- **Manual scaling fights HPA.** Replica counts revert. Let HPA own scaling.
- **Unbounded maxReplicas.** Bad metrics scale to disaster. Cap deliberately.
- **No stabilisation tuning.** Flapping churns pods. Set scale-down windows.

## Exam focus

- Create HPAs targeting Deployments with metric goals.
- Ensure requests and metrics server feed utilisation.
- Bound scaling with min and max replicas.
- Verify scale up and down under load behaviour.

## Summary

- The campaign traffic surge comes first: read current cluster state before changing anything.
- **HPA scales Deployments by metrics**: A HorizontalPodAutoscaler references a scale target, usually a Deployment, plus metric specifications.
- **Metrics depend on requests and metrics server**: CPU utilisation percentages compute usage against pod CPU requests, so missing requests break HPA maths.
- **Scaling behaviour includes stabilisation**: Scale-down stabilisation delays shrinking after load drops, preventing oscillation.
- **Autoscaling boundaries protect clusters and wallets**: maxReplicas caps blast radius of runaway metrics.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
