---
id: kcn-l-fund-4b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-4
lang: en
title: 'Containerization: lifecycle and resource boundaries'
summary: Diagnose container startup and restart behavior by following the Pod and
  container lifecycle.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/
  title: Containers
  checked: '2026-12-12'
  expect:
  - container runtime
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images
  checked: '2026-12-12'
  expect:
  - ImagePullBackOff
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
A media company moves a thumbnail processor into Kubernetes. During a rollout, new Pods remain Pending, one old Pod repeatedly restarts, and a third reports an image pull error. The operations lead wants one command that fixes all three symptoms. The engineer instead separates scheduling, image retrieval, and process execution, because each stage has different evidence and remediation.
:::

## What you need to know

### A Pod lifecycle contains separate decisions

A Pod is created from a specification and first needs a node assignment. Until it is scheduled, the node runtime cannot start its containers. Once assigned, the kubelet on that node works with the container runtime to ensure the containers are running. The application process can then start, fail, restart, or become ready according to its configuration and behavior.

This sequence is useful during troubleshooting. A Pod in Pending can still be waiting for scheduling, image retrieval, or another setup step. Events provide context about the current blocker. A container in `Waiting` may have a reason such as an image pull problem. A container in `Running` has started, but that does not prove it is ready to receive traffic. Readiness is an application availability signal; liveness is used to determine whether a container should be restarted; startup probes allow slow-starting applications more time before other probes apply.

Restarts are not necessarily a failure of Kubernetes. A container exits, and its restart policy controls what happens next. Workload controllers such as Deployments manage Pods so that the desired number can be recreated. The container process itself should be designed to handle termination and restart correctly. A container is not a permanent server identity.

### Requests and limits affect different outcomes

Container resource requests inform scheduling. A Pod's requested CPU and memory contribute to the capacity the scheduler must find on one node. If the requests cannot fit on any eligible node, the Pod remains unscheduled. This can happen even when a dashboard shows some observed spare usage because scheduling honors declared requests and node allocatable capacity.

Limits constrain resource use. CPU limits can throttle execution, while memory limits can lead to termination when a container exceeds its allowed memory. Requests and limits should be selected from measured workload behavior and operational requirements. Setting requests to zero or tiny values to force placement can create noisy neighbors and does not create physical capacity.

A container can request resources differently from its peers, but the Pod must still fit according to its effective resource needs and scheduling rules. If the workload is blocked by capacity, inspect node allocatable values, Pod requests, affinity, taints, and events. Adding replicas can increase demand and make placement worse when no capacity plan accompanies the change.

### Image retrieval is distinct from process execution

Before a container can run, the runtime must have its image. The node may already have the image cached, or it may need to retrieve it from a registry according to the pull policy. A bad tag, registry outage, missing credentials, or network failure can prevent startup. The Pod events commonly identify a failed pull or authorization problem.

`ImagePullBackOff` means Kubernetes is retrying after image retrieval failed. Changing a readiness probe will not repair an invalid image name. A `CrashLoopBackOff` indicates a container has been repeatedly failing and Kubernetes is delaying another restart. In that case, inspect current and previous logs, command and arguments, environment, mounts, and probe configuration.

Image availability across nodes matters during rescheduling. A Pod moving to a node without the cached image can trigger a registry pull. This is one reason reliable registry connectivity and pull credentials matter even when a workload has run successfully before. A local image on one node is not a cluster-wide artifact store.

### Probes should match the application signal

A readiness probe answers whether the container should receive traffic. Failing readiness removes the Pod from service endpoints while allowing it to continue running. A liveness probe detects a container that should be restarted. If liveness is too aggressive, slow startup or a temporary dependency delay may cause repeated restarts that worsen an outage.

A startup probe is useful when an application needs substantial startup time. It prevents liveness and readiness checks from acting too early while startup is still underway. Probe commands or endpoints must measure the condition they claim to measure. A probe that only checks that a process exists may mark a broken application ready, while a probe that depends on a transient external service may restart healthy processes unnecessarily.

## How it works in practice

The operations team inspects a Pod's current state and recent events before editing its manifest. The commands below separate object status, node placement, container events, and application output.

```sh
kubectl get pods -l app=thumbnailer -o wide
kubectl describe pod thumbnailer-7d9c8b7c5f-x2m4p
kubectl get events --sort-by=.metadata.creationTimestamp
kubectl logs thumbnailer-7d9c8b7c5f-x2m4p -c worker
kubectl logs thumbnailer-7d9c8b7c5f-x2m4p -c worker --previous
```

If the Pod has no node and events report insufficient memory, compare the Pod's requests with each eligible node's allocatable capacity. If events report a failed image pull, verify the registry path, digest or tag, network path, and pull credentials. If the container has restarted, inspect the previous logs and termination details, then review probes and resource limits. Do not make all three changes at once, because that obscures which hypothesis was correct.

For the processor, use measured requests and a startup probe that allows expected initialization time. Keep readiness focused on whether the worker can accept assigned work. A background worker may not need an HTTP readiness endpoint, but its controller and queue integration still need observable health signals. The probe design should match the process contract rather than copying a web server example blindly.

After a correction, watch the rollout and confirm the new Pods become ready. A successful image pull only confirms the artifact was retrieved. A running state only confirms the process exists. Readiness and application-level metrics provide stronger evidence that the workload can do its job.

## Comparison

| Symptom or signal | Lifecycle stage | First evidence to inspect |
|---|---|---|
| Pod Pending with no node | Scheduling | Events, requests, affinity, taints, node capacity |
| `ImagePullBackOff` | Image retrieval | Image reference, registry, credentials, pull events |
| `CrashLoopBackOff` | Repeated process failure | Current and previous logs, exit details, probes, limits |
| Running but not Ready | Availability signal | Readiness probe and application health |
| Liveness failures | Restart decision | Probe target, timing, startup behavior |

### Make diagnosis reproducible

Record the Pod name, node, container state, event text, image reference, and restart count before changing the workload. A replacement Pod may have a different name, so capture the owner and labels as well. If the issue is intermittent, compare a healthy replica and a failing replica for node, image digest, environment references, and resource requests. This comparison often separates a node-local registry or runtime issue from a specification error shared by all replicas.

A rollout can produce mixed versions temporarily. If a new digest fails to start, the Deployment may retain old replicas while new ones fail readiness. Check rollout status and ReplicaSet history, then decide whether rollback is safer than repeated manual edits. A rollback restores a prior Pod template; it does not repair a registry outage or a broken cluster-wide credential. Diagnosis should preserve that distinction.

Probe timing should be grounded in startup observations. A startup probe can allow a slow initialization phase, but overly long thresholds delay detection of a genuinely stuck process. Readiness should reflect the work the Pod is expected to accept. Liveness should detect an unrecoverable local process condition, not every dependency outage. These choices affect user-visible recovery, so verify them during a controlled rollout.

:::warning Common pitfalls
- **Changing probes to fix a scheduling problem.** A Pod without a node has not reached the application probe stage.
- **Treating a cached image as guaranteed availability.** A replacement node may need a fresh registry pull.
- **Confusing Running with Ready.** A process can exist and still be unable to serve traffic or work.
- **Setting aggressive liveness checks.** Premature restarts can prevent a slow application from recovering.
- **Lowering requests without evidence.** This may hide scheduling pressure while causing contention after placement.
:::

:::predict A newly created Pod stays Pending after a deployment. Its events cite a topology spread constraint, while the cluster has free capacity in one zone and the service currently has replicas in two zones. What should be verified before relaxing the constraint?
Inspect the constraint’s topology key, selector, eligible domains, and current matching Pod distribution, then compare node labels and scheduling events. Free capacity in one zone does not prove that the configured spread rule can be satisfied. Preserve the availability goal and correct inaccurate labels or selectors before considering a documented policy change.
:::

```oca-lab
{
  "id": "kcna-fund-4b-spread-review",
  "type": "branch",
  "title": "Review topology spread scheduling",
  "prompt": "A rollout stalls under a topology spread constraint. Determine whether the distribution evidence or node labeling needs correction before changing policy.",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "The scheduler reports an unsatisfied spread constraint. Nodes in zone-c have no topology.kubernetes.io/zone label, while the selector matches all three service replicas. What should happen first?",
      "choices": [
        {
          "label": "Verify the intended zone inventory and restore accurate node labels through the infrastructure change process, then reassess scheduling.",
          "next": "observe",
          "verdict": "best",
          "outcome": "The domain evidence is incomplete",
          "explain": "The constraint depends on topology domains. Correcting verified node metadata preserves the availability policy and addresses incomplete scheduler input."
        },
        {
          "label": "Set the constraint to ScheduleAnyway immediately.",
          "verdict": "avoid",
          "outcome": "The policy is weakened before checking domain data",
          "explain": "Changing enforcement may allow placement while hiding inaccurate topology information and reducing the intended spread guarantee."
        }
      ]
    },
    "observe": {
      "prompt": "Labels are corrected and the Pod schedules. Which follow-up evidence should be captured?",
      "choices": [
        {
          "label": "Record only that the Pending count reached zero.",
          "verdict": "avoid",
          "outcome": "A cleared queue does not prove balanced placement",
          "explain": "No Pending Pods can coexist with poor distribution or unready replicas."
        },
        {
          "label": "Review Pod distribution by zone, readiness, and scheduler events through the rollout.",
          "verdict": "best",
          "outcome": "The intended distribution and workload health are observable",
          "explain": "A successful schedule should be checked against the topology objective and service readiness."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Follow the path from Pod scheduling to image retrieval to process execution.
- Interpret `ImagePullBackOff` and repeated restart symptoms differently.
- Distinguish requests from limits and their operational effects.
- Explain what readiness, liveness, and startup probes communicate.
:::

## Summary

- Scheduling must succeed before a node can run the Pod's containers.
- Image retrieval and application execution are separate failure stages.
- Requests influence placement; limits constrain runtime consumption.
- Readiness controls traffic eligibility, while liveness can trigger restarts.
- Use events and logs to test one diagnosis at a time.
